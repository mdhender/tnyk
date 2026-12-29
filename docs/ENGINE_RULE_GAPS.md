# Engine rule gap plan

For Rulebook v2, follow the [nine-phase implementation plan](V2_IMPLEMENTATION_PLAN.md) instead of the legacy playtest sequence below.

**Recommendation:** start with a limited land-based playtest and tell players which orders work before they choose skills or submit orders.
Prioritize rules that can cost a player a Lune or change the starting economy.
The sequence below is a proposal, not a change to the [engine specification](spec/README.md).

## Six orders currently consume time or report no effect

The [order catalog](spec/orders.md#6-stubbed--deferred-orders-stubbed), [scheduler](../tnyc/engine/engine.go) and [fallback handlers](../tnyc/engine/stubs.go) agree on these six deferred verbs.
When a valid order reaches its fallback, it reports `not implemented` to the entity and GM.
The [default durations](../tnyc/model/order.go) matter because a later order can lose its chance to run.

| Orders | Current cost | Missing outcome |
| --- | --- | --- |
| `TELL` | 0 days | Deliver a message or answer an adventure prompt |
| `BUY`, `SELL` | 7 days each | Exchange goods and silver or enter the local market |
| `FOLLOW` | 28 days | Mirror another entity's action |
| `USE` | 28 days | Apply a skill to a target |
| `EXECUTE` | 28 days | Resolve the fate of a captive |

The weekly check runs combat but skips prisoner escape.
At the end of the Lune, market clearing, price changes, magic decay, healing and drowning still log placeholders.
Existing market sightings do not imply that players can trade.
Unit `ARMOR` works, but a place cannot use it to improve walls.

## R0. Set the playtest boundary before enrollment

Publish a supported-order list alongside [game setup](GAME_INITIALIZATION.md), including the difference between passive skill benefits and active `USE` effects.
Warn on both text and uploaded orders, including numeric commands, before accepting a file with deferred actions.
Recommend keeping the current parser and timing for legacy replays until a different submission policy is approved.
Use a scenario that does not require sea crossings, functioning trade, prisoners or spells to survive.
If trade is central to the first game, make R2 a launch requirement.

**Acceptance:** players see which actions would waste time before replacing a file, supported orders still work, and a warning reveals no hidden world information.

## Rule decisions and implementation order

The IDs below cover the [open gap index](spec/registries.md#8-open-gap-index).
Each row names the decision to settle before coding and a case that should distinguish competing interpretations.

| Batch | Gap | Decision | Acceptance example |
| --- | --- | --- | --- |
| R1 | G3.4 | Define Shipbuilding (18) and Fishing (25); decide whether Engineering (57) is a real skill or an obsolete example. | Design validation, study and displayed skill names agree on each ID. |
| R1 | G3.3 | Choose one target order or a full Lune for `FOLLOW`; specify visibility, cycles, cancellation and disappearance. | A target moves twice and the follower stops at the agreed point, even across day 28. |
| R1 | G3.5 | Define `USE` parameters, target checks, duration, risk, cost and disclosure per skill, starting with one nonmagical skill. | An eligible action changes the intended target; a hidden or invalid target leaks no extra facts. |
| R2 | G6.5 | Separate direct trades from bazaar bids; define reservations, ties, partial fills, unsold goods, price drift and trade pioneering. | Two buyers compete for one item without duplicating it or spending the same silver twice. |
| R2 | G3.7 | Identify the treasury that pays for walls, who may spend it and how damage affects cost and timing. | A place with insufficient funds cannot improve walls or debit a unit by mistake. |
| R3 | G1.3, G1.2 | Assign named weeks to days and decide which seasonal effects apply at departure, arrival or a periodic check. | A journey crossing a season boundary applies the agreed modifier exactly once. |
| R3 | G2.1 | Set terrain travel and battle modifiers and their interaction with existing speed and combat tuning. | The same stack on two terrains gets the agreed travel times and battle modifiers. |
| R3 | G2.3 | Define ship classes, prices, capacity, captain, sailing and storm loss before enabling naval scenarios. | A ship at capacity sails; the same ship overloaded by one unit follows the agreed refusal or loss rule. |
| R4 | G4.2 | Decide how duels and assassination isolate a target and when the rest of the stack intervenes. | An unsuccessful isolation attempt follows the agreed escalation rule. |
| R4 | G4.5 | Specify capture, repeated attacks, prisoner control, escape, captor death and `EXECUTE` ordering. | Escape and execution due on the same day leave one consistent outcome and no dangling captor. |
| R4 | G4.6 | Define personal wounds, natural and Medicine healing, and drowning after loss of transport. | A wounded passenger loses a ship on day 28; resolve survival and healing in the agreed order. |
| R5 | G2.5 | Define how persistent events attach, tick, expire and react to a lost target. | An event spanning two turns expires once, including after a rerun. |
| R5 | G3.8 | Decide whether `TELL` delivers messages, answers adventures or both, with recipient and replay rules. | One answer advances only its intended adventure and cannot be applied twice. |
| R6 | G7.2 | Specify spell families, resistance, illusion exposure, undead decay, demon binding, rebellion and upkeep. | A binding expires on an upkeep day and resolves without charging twice or retaining invalid control. |
| R6 | G7.3 | Define inferred skills and attitudes, market accuracy, scrying range and illusion detection. | Two observers learn different facts about the same place, and later changes cannot rewrite their released reports. |

Start market visibility decisions with R2 and drowning decisions with R3 if those features ship before the rest of their batch.
Keep new `USE` effects separate so one approved skill does not imply that every spell or combat action works.

## Two startup gaps fall outside the numbered index

The [character lifecycle](spec/lifecycle.md) also defers lore sheets and second-generation characters.
For setup, decide what location, species and skill information a player receives and preserve the issued version with their report.
For replacement characters, agree on eligibility, a different starting region, reduced resources and whether any prior knowledge carries over before the first permanent player loss.
Treat taking over a vacant character separately: account access changes by turn, while existing map knowledge follows that character.

## Completion criteria for each rule

1. Record the approved rule, examples and unresolved cases in the relevant spec chapter before changing the engine.
   Use the [source rules](tnyc-rules.v0.1.11.txt) to distinguish historical behavior from new decisions.
2. Implement the smallest playable outcome and test success, failure, timing boundaries and deterministic resolution of ties.
   Preserve the relative order of simulation, [corrections](CORRECTIONS.md) and final observations.
3. For state that survives a turn, test a [datastore](TEMPORAL_DATA.md) round trip, rerun, discard and release.
   Verify both what the GM can inspect and what each player can learn.
4. Keep unaffected parity cases unchanged and document intentional differences from the legacy engine.
   Decide how pending orders and active effects cross a rules change before enabling it in a running game.
5. Update the command index, player guidance and gap index together.
   Retire a gap only when all of its effects are covered or explicitly ruled out.
