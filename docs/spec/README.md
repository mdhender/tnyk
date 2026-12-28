# T'Nyc Engine Reference Manual

This is the technical specification for the engine in `tnyk`.
It combines the [original rules (v0.1.11)](../tnyc-rules.v0.1.11.txt) with the engine decisions inherited from [tnyh](https://github.com/playbymail/tnyh/tree/d36dda027ace777e44a7b5084a3c575c40192d43/spec).
For SQLite history, turn release and gamemaster changes, see [Temporal game data](../TEMPORAL_DATA.md) and [Corrections](../CORRECTIONS.md).

---

## Document Map

Read only the file(s) needed for your task:

| File | Scope | Primary Code Counterparts |
|---|---|---|
| [state.md](state.md) | State schemas, derived queries, global invariants, constants | `tnyc/model/`, `tnyc/internal/store/validate.go` |
| [lifecycle.md](lifecycle.md) | Turn pipeline, discrete-event clock, tie-breaking, system/periodic transitions | `tnyc/datastore/turns.go`, `tnyc/engine/engine.go`, `tnyc/orders/character.go` |
| [subroutines.md](subroutines.md) | Travel, desertion, combat, control transfer, garrisons, spotting, magic and economy | `tnyc/engine/` |
| [orders.md](orders.md) | Per-order transition contracts (preconditions, reads, mutations, failures, reports) | `tnyc/engine/`, `tnyc/model/order.go` |
| [io.md](io.md) | Legacy turn directories, JSON schemas, order file grammar, report projections | `tnyc/internal/store/store.go`, `tnyc/orders/parser.go`, `tnyc/engine/report.go`, `tnyc/engine/render.go` |
| [registries.md](registries.md) | Static ID tables (calendar, terrains, species, directions, attitudes, loyalty, skills) & Open Gap Index | `tnyc/model/ids.go`, `tnyc/model/loyalty.go` |

---

## Specification Conventions

### Status Tags

Every state attribute, subroutine, order, and phase carries an explicit implementation status:

- **`LOCKED`**:
  Concrete mechanics finalized and implemented (or ready for exact implementation).
  Code must match the contract exactly.
- **`STUBBED`**:
  Scheduled/parsed by the engine with deterministic placeholder behavior (emits `"not implemented"` or bypasses complex math) while preserving turn-loop invariants.
- **`GAP`**:
  Unspecified in the original rules and not yet locked.
  Do **not** invent silent behavior; surface as a design decision before implementing.

### Domain Mental Model (Why Key Rules Exist)

- **Unified Entity Model**:
  Characters, troop units, places (provinces/cities/castles), vehicles (ships), things (goods/horses/artifacts), and persistent events are all `Entity` records sharing one ID space.
  Places can have lords, hold subordinates, and receive orders; Things cannot act independently except `0`-day `JOIN`/`DROP`.
- **Indivisible Entities**:
  Entities are never split (a 20-soldier unit cannot divide into two 10-soldier units).
- **Two Independent Trees**:
  1. **Control Tree (`Entity.Lord`)**:
     Telepathy/allegiance hierarchy (max 5 direct subordinates per non-Thing entity).
     Governs order authorization, reporting scope, loyalty, and inherited attitudes.
  2. **Stack Tree (`Entity.StackParent`)**:
     Physical vertical grouping in the same `Place`.
     Governs joint movement, combat participation, downward upkeep flow, and carrying Things.
- **Deterministic Discrete-Event Turn**:
  One turn = 1 Lune = 28 days. Zero-day orders run round-robin to quiescence; timed orders complete on exact event days with ascending `EntityID` tie-breaking.
  Failed orders never abort subsequent queued orders.
- **Limited Information**:
  Original T'Nyc intentionally hides exact formulas and entity attributes behind spotting/skill checks; spotting decides which stacks and colors a report shows (see [subroutines.md](subroutines.md#7-observation--spotting)).

### Notation

- `State.Entities[id]` denotes lookup in the world entity map.
- `e.Field` denotes stored state; `Query(args)` denotes a pure derived query defined in [state.md](state.md).
- Integer division truncates toward zero (standard Go `int` division) unless `floor(...)` / `sqrt(...)` is written explicitly.
- All entity IDs are strictly positive (`> 0`); `0` is the sentinel for "none / unset / free agent / self / local market" depending on field context.
