# T'Nyc Rulebook v2 implementation plan

Start by separating v2 submissions from legacy orders, then build a playable month before adding travel, combat and campaign politics.
This plan proposes an opt-in ruleset for new games.
The [engine specification](spec/README.md) still governs current games, and the [land playtest plan](ENGINE_RULE_GAPS.md) still applies to legacy play.

The [rulebook](rulebook-v2.md) combines several [historical sources](TNYC_SOURCES.md).
Use its edition choices as the v2 target and record each new referee decision separately from the source evidence.
Resolve the decisions in each phase before enabling the affected behavior.

## Why the submission boundary comes first

Of 46 actionable v2 entity commands, 16 have a working namesake, six reach a fallback and 24 have no matching legacy verb.
None of the 22 shared names keeps its number, and matching names can take different arguments.
Legacy order 20 recruits figures; draft entry 20 repeats orders.
The [Mara turn](rulebook-v2.md#write-a-turn) on the legacy path skips `LEAVE` and `REPEAT`, reads `MOVE 16 1` as two moves and spends 28 days on an ineffective `USE`.

Keep the existing engine and select the ruleset at [game initialization](GAME_INITIALIZATION.md).
Treat existing and unversioned games as legacy, reject unknown rulesets and keep the selection fixed for the game.
Use the same selection for validation, execution, stored queues, active work, reports and replay.
Never renumber legacy records or infer a ruleset from the submission version, which only ranks replacements for one deadline.

## Phase 1. Accept a v2 character and turn safely

**Requires:** a legacy save with pending and active orders and a separate v2 test game.
Decide the starting species, resources, skill availability, local IDs, setup disclosures, deadline and equal-version policy.

- Add ruleset selection to setup, import and reload, and show it to the GM and player.
- Define the v2 command register by word, argument roles, scope, timing and support status, including individual `USE` options.
  Keep draft numbers for reference only.
- Validate character designs and issue a turn-zero report with the starting routes, visible markets and approved lore.
  Preserve the issued information with the report.
- Share validation between pasted and uploaded turns, including matching player blocks, codeword, control, names, section order and leading `CANCEL`.
  Retain the highest valid complete submission, independent of carried work.
  Reject unsupported actions with line-specific feedback before replacement, without disclosing hidden entities or scheduling a fallback.

**Exit check:** accept Mara's seven skills totaling 25 and Neutral 40, then reject a 26th level.
Submit valid versions 1 and 3, late or invalid 4 and then 2 for the same deadline; only 3 should run.
Reload the legacy save and verify order 20 still recruits while v2 rejects numeric command input.

## Phase 2. Resolve a month and carry unfinished work

**Requires:** phase 1 queues.
Set initiative, reproducible tie breaks, repeat limits, date rollover and the treatment of interrupted work.

- Run fast actions in rounds, then advance timed actions to their completion dates with weekly and month-end checkpoints.
  Implement `WAIT`, `WAITFOR`, bounded `REPEAT` and cancellation of carried work.
- Reserve the group for leader actions, let waits run and exempt `TAXRATE` from blocking.
  Preserve blocked work, remove failed work and report each outcome with its date.

**Exit check:** give two ready actors fast actions and verify `WAIT 0` yields one opportunity without costing a day.
End a positive wait midweek and verify work resumes at the week boundary.
Run `REPEAT 1 2` on a seven-day action with seven days left; after reload the second execution must run exactly once unless canceled.

## Phase 3. Separate allegiance from group membership

**Requires:** phase 2 scheduling.
Set successor selection, loyalty costs, refusal rules and how to resolve conflicting simultaneous transfers.

- Implement `TAKE`, `GIVE`, `PAY`, `JOIN`, `LEAVE` and `SWEAR` with ownership, reserves, group succession, command limits and loss of control.
- Resolve `DECLARE` through the [attitude hierarchy](rulebook-v2.md#attitudes) and persist `STANDING` settings.
  Enable each policy only when its effect works, including travel restrictions in phase 6 and prisoner policies in phase 7.
  Default contact sharing to off.

**Exit check:** have scout 614 leave Mara's group and verify Mara can still command the scout remotely.
From 300 silver, `PAY 614 0 200` transfers 100 and a second identical order transfers nothing.
Test a fifth and sixth direct follower and verify an unacceptable oath leaves the applicant independent.

## Phase 4. Recruit, teach and use ordinary skills

**Requires:** phases 2–3 for time, authority and payment.
Set local skill numbers, training progression, fees, recruitment limits, dilution and the available nonmagical options.
Resolve the Medicine duration and exceptional skill ceilings before offering them.

- Implement `HIRE`, `FORMUNIT` and `RECRUIT` separately, checking population, money and command capacity.
  Report new IDs and apply queued `Name` and `Unit` instructions.
- Match `STUDY` and `TRAIN` by teacher, seats, aptitude, equipment and fee limits.
  Dispatch `USE skill option [target] [modifier]` by supported option, including its duration, risks, costs and observations.
  Distinguish passive benefits from active uses in character creation.

**Exit check:** recruit into an existing troop without allocating a second troop, then form a distinct unit with a reported ID.
Match a teacher's minimum at the student's ceiling and reject a fee one silver higher.
Verify Cavalry students short one horse cannot train as if fully equipped.

## Phase 5. Settle trade and govern provinces

**Requires:** phase 4 figures, skills and costs.
Set prices, rounding, bid priority, settlement order, depletion, maintenance, levy calendars and the evidence required for military control.
Decide whether place walls and employment contracts belong in this campaign.

- Separate purse, group and provincial funds; implement `WORK`, `ADVERTISE`, `BUY`, `SELL`, `TAXRATE` and month-end clearing with skill-dependent quotes.
- Implement `PRODUCE`, `RULE`, `PERSUADE`, `RAISE` and `RELEASE` with loyalty, consent, resources and home-province checks.
  Define economic outcomes for `PILLAGE`, `TERRORIZE` and `OCCUPY`, but wait for phase 7 to resolve resistance and losses before enabling contested actions.

**Exit check:** at 5% excise, match a private bid of 100 against 95 for the same carried lot, then verify 96 fails.
Reconcile goods, silver and tax after clearing and replay.
Verify production grants no ownership and the producer cannot pillage the output that turn.

## Phase 6. Move groups over land and water

**Requires:** group scheduling, movement skills, cargo and the phase 5 calendar.
Set terrain and seasonal costs, named weeks, ship capacities, navigation error, storm risk and when `FOLLOW` ends.

- Resolve `MOVE` by local direction and mode, tracking roads, place boundaries, load, slowest member, visibility and travel estimates.
  Implement `HIDE`, ordinary `EXPLORE` and `FOLLOW` using only apparent movement while the target remains visible.
- Implement `LOAD`, `BOARD`, `DISEMBARK` and `UNLOAD` with permission, port exceptions, coastal routes and ship commitments.
  Record hazards for phase 7 and reserve adventure searches for phase 8.
  Keep dangerous crossings and forced marches out of live play until their consequences work.

**Exit check:** provide exits 16 and 1 and verify `MOVE 16 1` searches along 16 only.
Block an overloaded boarding attempt without moving passengers, then land across a coastal exit and verify the ship stays put for a week.

## Phase 7. Resolve battles, losses and captivity

**Requires:** phases 3, 5 and 6 for policies, control, terrain and hazards.
Set encounter frequency, attack modes, casualty and capture formulas, fatigue recovery, healing, drowning and siege supply rules.
Do not adopt the tentative historical combat equation without a referee decision.

- Resolve weekly encounters, `ATTACK`, `PATROL`, `SUPPRESS`, `BESIEGE`, `ARMOR`, booty, retreats and the contested actions from phase 5.
  Apply fatigue to spotting, combat and strenuous work, and reconcile wounds and water losses.
- Track turn-start custody, weekly escape, ransom permissions, `RESCUE` and `EXECUTE`.
  Apply the last enabled No Quarter or Free Prisoners policy without overriding the capture grace period.

**Exit check:** with accurate counts, a Neutral border patrol challenges 16 armed Neutral entrants but lets 15 pass.
Capture someone under No Quarter and verify execution blocks until the next turn, then test continued custody and successful escape separately.

## Phase 8. Resolve magic, lore and adventures

**Requires:** phase 4 skill dispatch, phase 6 visibility and phase 7 effects.
Approve each spell's arguments, costs, failure cases, duration, information limits and cleanup rules.
Define which adventure responses pause or resume a queue.

- Implement magical `USE`, scrying, gates, binding, special units, persistent events and month-end decay.
  Track ownership, attachment and expiry across saves, death and release.
- Handle `Lore`, `Copy`, adventure `EXPLORE` and local `TELL` responses.
  Limit disclosure to knowledge earned by the recipient and distinguish a local reply from player correspondence.

**Exit check:** `USE 38 4 0` consumes 14 days and reports gate information to the entitled actor only.
Pause at an adventure choice, reload and answer once; verify the effect occurs once and an expired effect no longer changes observation.

## Phase 9. Transfer authority and publish communications

**Requires:** phase 3 control, phase 5 funds, phase 7 death and phase 8 knowledge.
Set reentry eligibility, starting region, reduced resources, inherited knowledge, contact consent and editorial awards before allowing permanent player loss in live play.

- Process `Found`, `Support`, `Propose`, vote transfers and `Vote` before authorizing organization queues.
  Distinguish position-level `Give` from an entity handing over an object.
- Implement `Designate`, succession, leaderless followers and replacement characters separately from account takeover of a continuing character.
  Apply report `Option` settings, route `Message` blocks and support signed Times submissions and GM awards.

**Exit check:** found an organization with one eligible founder and two supporters, checking charges of 5,000, 1,000 and 1,000 silver.
With four outstanding votes, two votes cannot elect a chair and three can.
Verify an heir receives votes without automatically receiving the chair, and a new account cannot read a previous holder's private correspondence.

## Track existing gaps without changing legacy rules

Use the [open gap index](spec/registries.md#8-open-gap-index) to find the affected specifications.
The phase on the right owns the final v2 decision, including an explicit exclusion if the draft does not support the legacy feature.

| Gap IDs | Work and handoff | Final phase |
| --- | --- | --- |
| `G3.4` | Register Engineering, Fishing and Shipbuilding in 4; settle naval uses and IDs | 6 |
| `G6.5` | Clear markets, update prices and decide pioneering | 5 |
| `G1.2`, `G1.3` | Coordinate harvest and levies in 5 with seasons and named weeks | 6 |
| `G2.3`, `G3.3` | Set ship rules, foundering and pursuit limits | 6 |
| `G2.1`, `G4.6` | Pass terrain and exposure from 6 to combat, wounds, healing and drowning | 7 |
| `G3.7` | Decide wall funding in 5 and whether place `ARMOR` applies in sieges | 7 |
| `G4.2`, `G4.5` | Resolve isolated attacks, capture, escape and execution | 7 |
| `G3.5`, `G7.3` | Extend ordinary skill uses from 4 and market observations from 5 to magic and hidden information | 8 |
| `G2.5`, `G3.8`, `G7.2` | Resolve persistent events, adventure replies and magical upkeep | 8 |

## Release only what players can use

For every phase, turn the exit examples into automated tests and document intentional differences in the relevant spec chapter and supported-order list.
Run legacy fixtures alongside v2 tests, including a saved turn resumed across a month boundary.
For persistent changes, exercise [turn history](TEMPORAL_DATA.md), discard, rerun with the same seed, [GM corrections](CORRECTIONS.md) before final observation, and release.
Compare dated outcomes, balances, pending work and visibility in GM and player reports, including a player who should learn nothing.

After phase 5, try an isolated land scenario limited to supported orders, with no required combat, sea travel, magic or succession.
After phase 8, run the unedited Mara submission from setup through release: start with 300 silver, transfer 100, retain 200 before subsequent costs, sense gates for 14 days and work two seven-day shifts.
Verify the scout retains fealty, searches one exit and explores at the origin on failure or at the destination on success.
Compare a 21-day journey with a longer one to check exploration carryover.
After phase 9, rehearse a multi-player handover and replay the same deadline before opening a full campaign.
Publish remaining exclusions and referee choices before enrollment.
