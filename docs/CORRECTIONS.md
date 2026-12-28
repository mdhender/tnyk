# Gamemaster corrections

Gamemasters use **Corrections** to change the closing world of the open turn.
The forms target entities from the last release because IDs assigned during a provisional run can change on replay.

| Form | Operations | Allowed result |
| --- | --- | --- |
| Unit silver | Update or adjust | Nonnegative balance |
| Place population | Update or adjust | Nonnegative population |
| Unit skill | Insert, update, adjust, or delete | Level 1–10 or absent |
| Entity attitude | Insert, update, or delete | Friendly, neutral, hostile, or absent |

A correction is an instruction for the open turn, just like an order or a character design.
Every run starts from the last released world and replays the active corrections for the open turn.
If a gamemaster discovers an error in a released turn, they correct its consequences in the open turn and leave the released world and its reports intact.

## One table holds the instructions

The `corrections` table describes changes to logical game-state rows.
The keys and values vary by table, so the correction stores them as JSON objects in SQLite `TEXT` columns.
The game state itself stays relational.

| Column | Type | Meaning |
| --- | --- | --- |
| `id` | INTEGER PK | Permanent correction ID |
| `turn_no` | INTEGER FK | Open turn to which the correction applies |
| `operation` | TEXT | `insert`, `update`, `adjust`, or `delete` |
| `table_name` | TEXT | Supported logical game-state table |
| `keys` | TEXT | JSON object identifying one logical row |
| `data` | TEXT, nullable | JSON object of replacement values or signed adjustments, or SQL `NULL` for a delete |
| `expected` | TEXT, nullable | Optional JSON object of values that must still match before an update, adjustment, or delete |
| `reason` | TEXT | Required explanation of the ruling |
| `created_by`, `created_at` | User FK, timestamp | Gamemaster who recorded the instruction and when |
| `voided_by`, `voided_at`, `void_reason` | User FK, timestamp, text, all nullable | Who withdrew the instruction, when, and why |

Check the allowed operations, JSON object types, and required fields.
Assign increasing correction IDs and replay active instructions for the open turn in ascending ID order after simulation.
The ID orders instructions across tables but never determines a row's effective sequence.

### Example: turn 14

| ID | Operation | Table | Keys | Data |
| ---: | --- | --- | --- | --- |
| 1 | update | `unit_states` | `{"entity_id":101}` | `{"silver":4500}` |
| 2 | insert | `unit_skills` | `{"entity_id":101,"skill_id":13}` | `{"level":3}` |
| 3 | delete | `entity_attitudes` | `{"entity_id":101,"target_id":201}` | `NULL` |
| 4 | adjust | `unit_states` | `{"entity_id":101}` | `{"silver":-100}` |

For correction 1, `expected` could be `{"silver":4000}`.
If the balance is no longer 4,000 when the instruction runs, stop and ask the gamemaster to review the ruling rather than overwrite an unexpected balance.

## The keys identify a logical row

The `keys` object omits `turn_no` and `effective_seq` because the instruction names the turn and the datastore assigns the version.
For example, the last stored version of unit 101 might date from turn 9, but a correction for turn 14 acts on unit 101 as it exists at that point in the run.
It never changes the turn 9 row.

Use an explicit registry of supported tables, keys, fields, types, and operations to apply instructions to `model.State`.
Reject unknown fields, incomplete keys, key changes, unsupported operations, and invalid values.
Never execute SQL supplied by a gamemaster or interpolate submitted table or column names into SQL.
Account assignments, orders, character designs, reports, sightings, and audit records have separate workflows and are outside the registry.

| Operation | Preconditions and effect |
| --- | --- |
| `insert` | Require an absent row and supply all required values. |
| `update` | Require an existing row and replace only the supplied fields. |
| `adjust` | Require an existing row and add signed amounts to approved numeric fields. |
| `delete` | Require an existing row and remove it from the logical world. |

Check each instruction against the result of the preceding instructions.
Validate the whole world after applying all corrections.
On failure, identify the offending correction or violated invariant and roll back the run.

## Each record starts at sequence zero each turn

Add `effective_seq INTEGER NOT NULL DEFAULT 0 CHECK (effective_seq >= 0)` to each temporal table as its correction forms become available.
Append it to the primary key, for example `(entity_id, skill_id, turn_no, effective_seq)` for `unit_skills`.
Existing rows and normal simulation results have sequence zero.
Only a correction increments the sequence, independently for each table, complete logical key, and turn.

| Record | Turn | Stored effective sequences |
| --- | ---: | --- |
| Joe | 9 | 0, 1, 2, 3, 4 |
| Mary | 9 | 0 |
| Joe | 10 | 0 |

Mary's first correction on turn 9 would create sequence 1 regardless of Joe's four corrections.
In the turn 14 example, instructions 1 and 4 produce versions 1 and 2 of unit 101's state.
The skill and attitude each get their own version 1.

Keep sparse storage: write a sequence-zero row only when the simulation changes the record relative to the previous release.
If the record carries forward unchanged or is absent, its turn-opening version is implicit and the first correction still writes sequence 1.
Append a complete row for each correction, including a removal marker for a delete.
For example, deleting a skill writes a level of zero so an earlier level cannot reappear.

For each logical key, select the greatest `turn_no` at or before the requested turn, then the greatest `effective_seq` for that key on that turn.
Filter removal markers only after selecting the latest version.
An effective sequence identifies a point in one record's history and cannot identify a snapshot of the whole world.

## Corrections change the closing world

For open turn T, run the following steps in one transaction:

1. Load the released world as of T−1.
2. Ingest character designs and orders for T.
3. Simulate days 0 through 28 and complete the end-of-Lune rules.
4. Apply active corrections in memory and retain each record's before and after values.
5. Take final observations and capture report sections from the corrected world.
6. Validate the world and save the simulation's changes at sequence zero using the first before value for each corrected record.
7. Save the correction versions, report facts, engine log, run record, and correction applications together.

The corrected closing world becomes the next turn's starting world on release.
Earlier sightings and events remain as the characters experienced them.
For example, the report can show the silver lost in battle and a corrected closing balance without rewriting the battle.
Administrative reasons stay private by default.

## Each application has its own audit record

One correction can take effect in several runs of the same turn.
A single `applied_at` on the instruction would lose the earlier applications.

| Table | Columns | Purpose |
| --- | --- | --- |
| `turn_runs` | `id`, `turn_no`, `started_by`, `started_at`, `completed_at`, `discarded_by`, `discarded_at` | Identify each successful execution, who ran it, and who discarded or superseded it and when |
| `correction_applications` | `run_id`, `correction_id`, `effective_seq`, `applied_at`, `before_data`, `after_data` | Record the resulting record version and the logical row immediately before and after each application |

Use `(run_id, correction_id)` as the application primary key, with foreign keys to the run and instruction.
Store the row snapshots as JSON objects, with SQL `NULL` for the absent side of an insert or delete.
These snapshots capture the effect of each instruction even when another instruction later changes the same row.
Failed runs leave no committed applications; keep any failure diagnostics separate.

The turn references its current successful run and retains that reference permanently on release.
Discarding or superseding a run removes its game results but preserves its audit history and all turn inputs.
Discard clears the current run reference; a successful rerun replaces it.

## Changes require a fresh run

Gamemasters can create or void instructions only while the turn is open.
To change an instruction, record who voided it, when, and why, then append a replacement with a new ID.
Never edit the original payload or delete the instruction.
On rerun, discard the open turn's results and rebuild each record's versions from the simulation and active instructions.
Voiding an earlier correction can change later adjustments and their effective sequences, so retain the original applications under their original run ID.

Creating or voiding a correction makes any existing results ineligible for release.
The same rule applies when an order file or character design changes.
Release requires a successful run against the current inputs and freezes the instructions, results, and audit trail for that turn.

The gamemaster page shows instructions in replay order within each turn, their target, status, and resulting record version, and flags when a rerun is required.
The preview uses the last run or release, so pending changes and a new simulation can alter the result.
The server enforces each form's allowed fields and operations.
The gamemaster cannot submit arbitrary table edits or raw JSON through the interface.

## Relative adjustments preserve the intended amount

Use `adjust` with `{"silver":500}` to give a unit 500 silver or `{"silver":-500}` to take 500 away.
If a rerun changes the balance before the correction from 4,000 to 3,800, adding 500 produces 4,300, while an `update` to 4,500 still produces 4,500.
Apply each adjustment once per run to the value at that point in the sequence.
Reject arithmetic expressions, overflow, and results outside the field's allowed range.
