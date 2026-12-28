# Game initialization plan

**Recommendation:** give founding players a private setup report and a chance to submit orders before the first Lune runs.
Build one reviewed scenario, open enrollment, then publish the world and its founding roster together as turn 0.
Keep one game per installation and the existing [turn and release rules](TEMPORAL_DATA.md).

## What works today

The [import command](../commands/game.go) accepts `game:import <folder>` with `meta.json`, `map.json` and `entities.json`.
The [datastore](../tnyc/datastore/turns.go) imports a snapshot as turn 0, releases it and opens turn 1 in one transaction.
It refuses a second initialization.
The optional `--user` flag attributes imported orders and designs to one existing account for turn 1.
It does **not** assign existing characters to accounts or generate setup reports.
Keep that path for legacy imports and parity tests.

Today a player can file a design for turn 1, but the engine creates the character during that run.
Orders require a character controlled by the account in the last released state, so that player's first opportunity to issue orders is turn 2.
That is a workable fallback for a short test game if players agree to spend the first Lune without orders.
It differs from the setup report described in [the original rules, §4.2](tnyc-rules.v0.1.11.txt).

## I1. Prepare a playable world

Start with the Golden City and a connected set of nearby provinces from the [historical map](tnyc-map.txt).
Treat the drawing as a reference, not a specification of every exit, travel time or economic value.
Record the GM's choices in a versioned scenario outside the public web root.
Keep unrevealed geography and the live seed out of public fixtures.
The [sample game](../tnyc/datastore/testdata/turn-0000/) contains example players and orders and is only a test fixture.

| Input | Review before enrollment |
| --- | --- |
| `meta.json` | Turn 0, Year 1, Lune 1, fixed seed, capital city ID and next ID greater than every existing ID |
| `map.json` | Stable place IDs, terrain, population, walls, wealth, markets and directional exits with travel times |
| `entities.json` | NPCs, holdings, goods, allegiances and stacks, with no test players or leftover orders |

Add a read-only preflight that uses the [existing validator](../tnyc/internal/store/validate.go) and checks launch-specific requirements before any write.
Reject a missing capital, invalid starting city, duplicate identity, broken exit or control cycle.
List unreachable places, one-way routes and isolated random starts for GM review rather than silently adding reverse exits.
Show counts by entity type, eligible starts and the scenario fingerprint so the GM can identify the exact revision reviewed.

**Acceptance:** a valid scenario passes without changing the database, and invalid examples identify the offending file and entity or field.

## I2. Enroll the founding roster

Administrators invite accounts and grant the player role.
Gamemasters select the validated scenario and open enrollment through `ManageGames`.
Players use `PlayGames` to create, edit or withdraw their own designs before enrollment closes.
Keep drafts separate from released state and ordinary turn inputs so enrollment cannot accidentally start a turn.

Recommend one founding character per account for the first playtest.
Reuse the [character rules](../tnyc/orders/character.go): unique name, armor 1–9, up to seven skills totaling 25 points, capital or random start, and 8,000 silver if no skill exceeds 8, otherwise 4,000.
Check names against both the scenario and the roster.
Keep descriptions and rumors private until their disclosure rules are agreed.

**Acceptance:** two players can submit independently, cannot inspect each other's drafts, and cannot reserve a conflicting name or supply an entity ID.
The GM can see incomplete entries and exclude a withdrawn or ineligible account before publication.

## I3. Preview and publish setup once

1. Freeze the roster and materialize designs in stable submission-ID order using the engine's character creation rules.
   Use a deterministic setup random stream distinct from turn 1 and pin the scenario, seed and roster revision for preview.
2. Place everyone before taking observations so an early submitter sees the same starting population as a late submitter with equivalent visibility.
   Generate each player's own section, starting resources, visible occupants, exits and available market information using the normal observation rules.
   Do not advance the clock, collect upkeep, process orders or apply corrections.
3. Let the GM inspect assignments, starts and individual reports before confirming publication.
   Reopening enrollment or changing any input invalidates the preview.
4. In one transaction, recheck the preview and account roles, require an empty game, save turn 0, write `player_accounts` and report facts, release setup and open turn 1.
   Record the publishing GM, time and scenario revision.
   A failed publication leaves the drafts intact and no partial game.
5. Label turn 0 **Setup** in the dashboard, report selector and renderer.
   Bypass the normal report calendar calculation for setup so players never see Lune 0 or a negative turn.
   Keep the public rough map separate from the character's [observed knowledge](TEMPORAL_DATA.md#player-knowledge-has-its-own-history).

**Acceptance:** the same inputs reproduce IDs, starts and reports across previews and publication.
Concurrent confirmations publish once, a stale preview fails, and neither players nor ordinary turn commands can access provisional setup.
Each founder can read only their own setup report and submit orders for turn 1.

## I4. Rehearse before opening production

Run a disposable game with two accounts, one capital start and one random start.
Verify cross-account denial, first-visit exits, a turn 1 order, a rerun, a discard and release through turn 2.
Check that setup remains readable and unchanged and that a later entrant follows the existing design workflow.
Test failure during publication and recovery from a backup on a separate database.

Before live publication, confirm the reviewed scenario and roster, the [playtest rule limits](ENGINE_RULE_GAPS.md), a fresh database backup and the GM's approval.
After publication, verify the released setup and single open turn before announcing the order deadline.
Do not provide a reset button or overwrite turn 0 with a second import.
Restoring a backup would also rewind account changes and submissions, so it requires a separate operator decision.

## Decisions before implementation

- Should founders receive a setup report before turn 1, or is a design-only first Lune acceptable for this playtest?
- Which provinces, NPCs and starting cities belong in the first scenario, and which parts of the map are public?
- Should the first game allow multiple founding characters per account or assignment of prebuilt characters?
- Which location, species and skill lore sheets must accompany setup, and can later entrants wait until their first release to issue orders?
