# Temporal game data

T'Nyk stores the world as a history of changes to individual records.
To reconstruct the world at the close of a turn, the datastore takes the latest version of each record at or before that turn.
The engine receives one `model.State` and does not need to know when each value last changed.

The current schema versions records by turn.
An [effective sequence](#effective-sequences-version-one-record-within-a-turn) adds a second version number only to tables that support gamemaster corrections.

## A logical key identifies what can change independently

The [game schema](../database/migrations/game.sql) separates an entity's identity from its changing properties.
`entities` records the ID, kind, and creation turn.
An entity keeps its kind throughout its lifetime, while its name, location, and other common properties live in `entity_states`.
Each kind has its own table for additional properties.

The primary key of a versioned table combines its logical key with `turn_no`.
The logical key includes every column needed to distinguish records within that table.

| Table | Logical key | What one version describes |
| --- | --- | --- |
| `game_settings` | One record for the game | Random seed, capital, and next entity ID |
| `entity_states` | `entity_id` | Common properties and whether the entity is active |
| `unit_states`, `place_states`, `vehicle_states`, `thing_states`, `event_states` | `entity_id` | Properties specific to the entity's kind |
| `unit_skills` | `entity_id, skill_id` | One skill level for a unit |
| `entity_attitudes` | `entity_id, target_id` | One entity's attitude toward another |
| `place_exits` | `place_id, direction` | One exit from a place |
| `market_entries` | `place_id, position` | One market slot |
| `order_queue` | `entity_id, position` | One queued order slot |
| `active_orders` | `entity_id` | An order in progress |

For example, changing a unit's silver creates a `unit_states` version without copying its skills.
Changing one skill creates a `unit_skills` version without copying the unit's other skills.

## Unchanged values carry forward

The [writer](../tnyc/datastore/save.go) compares the simulated world with the previous released world and writes complete rows only for changes.
There is no end-turn column: the next version of the same logical record ends the previous version's validity.

Consider these stored rows for unit 101:

| Entity | Skill | Turn | Level |
| ---: | ---: | ---: | ---: |
| 101 | 13 | 7 | 2 |
| 101 | 21 | 8 | 4 |
| 101 | 13 | 9 | 0 |
| 101 | 13 | 11 | 3 |

At the close of turn 8, unit 101 has skill 13 at level 2 and skill 21 at level 4.
At turn 10, only skill 21 remains, even though neither skill has a turn 10 row.
At turn 11, skill 13 returns at level 3.

The [loader](../tnyc/datastore/load.go) selects the greatest `turn_no` less than or equal to `asOf` for each complete logical key.
It checks for removal **after** selecting that version.
Filtering out level zero first would incorrectly restore the turn 7 skill at turn 10.

| Record removed | Marker in the new version |
| --- | --- |
| Entity, exit, or market entry | `is_active = 0` |
| Skill | `level = 0` |
| Explicit attitude | `attitude = 0` |
| Queued or active order | `command IS NULL` |

Removing an entity makes its earlier detail rows inaccessible through the active world while preserving them for historical reads.
Visits follow a different rule: `visited_places` records the first visit once per entity and place, and all visits through the requested turn count.

## Only the open turn can be replaced

Turn 0 holds the imported setup.
Releasing it opens turn 1, and each subsequent release opens the next turn in the same transaction.
The database permits at most one turn with `released_at IS NULL`.

| Turn status | `run_at` | `released_at` | Available results |
| --- | --- | --- | --- |
| Open, unrun or discarded | `NULL` | `NULL` | None for this turn |
| Open, run | Set | `NULL` | Provisional results that can be released only while `stale = 0` |
| Released | Set | Set | Fixed results used to start the next turn |

The [turn runner](../tnyc/datastore/turns.go) starts turn T from the close of T−1, even on a rerun.
It reads order files and character designs for T, simulates the turn, and applies active corrections before final observations.
It saves the resulting world, account assignments, report facts, engine log, and audit records in one transaction.
A failed rerun leaves the previous successful results intact.
Changing orders, designs, or corrections marks existing results stale and blocks release through both the web and console until a successful rerun.

Discard removes the open turn's results, including entity identities created by that run, and clears `run_at`.
Order files, character designs, correction instructions, and audit records survive a discard.
An ID allocated only in discarded results can be reused on a later run.
Released turns remain unchanged.

## Player knowledge has its own history

For each released turn, the latest `player_accounts` assignment at or before that turn determines who can read a character's report and map.
A null assignment revokes access from that turn onward until another assignment takes effect.
The map follows the character's knowledge, including observations made before a change of ownership.

The [report reader](../tnyc/datastore/reports.go) reconstructs a report from facts recorded for one player and one exact turn.
It never fills gaps with current world data that the player may not have seen.

A player's map instead carries knowledge forward through the requested turn.
For that player, it selects the latest sighting of each place and independently the latest sighting of each exit by place and direction.
The [sighting schema](../database/migrations/reports.sql) uses `seq` to order observations within a turn, so a later observation can supersede an earlier one.
This ordering is independent of corrections to world records.

## Effective sequences version one record within a turn

The [corrections migration](../database/migrations/corrections.sql) adds `effective_seq` as the last primary-key column of `unit_states`, `unit_skills`, `place_states`, and `entity_attitudes`.
Existing versions receive the default value of zero.
For example, the key for `unit_skills` is `(entity_id, skill_id, turn_no, effective_seq)`.

Each logical record starts each turn at sequence zero, representing the simulation result.
Only a correction to that record increments its sequence.

| Unit record | Turn | Stored effective sequences |
| --- | ---: | --- |
| Joe | 9 | 0, 1, 2, 3, 4 |
| Mary | 9 | 0 |
| Joe | 10 | 0 |

Mary's first correction on turn 9 would write sequence 1.
Joe's turn 10 sequence 0 supersedes his turn 9 sequence 4 because the turn takes precedence.
If the simulation leaves a record unchanged, sequence zero is implicit: the first correction writes sequence 1 without copying the inherited value first.

For each logical key, choose the latest eligible turn, then the highest sequence **on that turn**, then check the removal marker.
An effective sequence has meaning only for that record and turn.
The correction ID separately determines replay order across records.

All corrections apply after simulation and before final observations and report capture.
The corrected closing world carries forward on release.
See [Gamemaster corrections](CORRECTIONS.md) for the supported operations, replay and rollback rules, and application audit trail.
