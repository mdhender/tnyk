# T'Nyc Rulebook v2

*A reconstructed player’s edition of Stephen Tihor’s play-by-mail game*

You begin as one person with a purse of silver and the ability to speak to five followers by telepathy.
One follower might be a scout, another a company of archers, a third a province.
Each can command five more.
What you build with that power is up to you: keep a trading company solvent, find a gate to the Silver Isles, or restore the Empire.

Each turn, read your report, give orders to the entities you control, and send them to the gamemaster (GM) by the campaign deadline.
Everyone acts during the same four weeks.
You will see only what your people discover.

**Which rules apply?** This edition uses the PBM II drafts wherever they revise the earlier game and fills gaps from v0.1.11, the supplement and player lore.
It is an editorial reconstruction, neither a recovered final edition nor a list of features implemented in T'Nyk.
The [referee notes](#referee-notes) identify editorial choices and rules the campaign must supply.

[Start a character](#start-a-character) · [Write a turn](#write-a-turn) · [Resolve a month](#resolve-a-month) · [Command a faction](#command-a-faction) · [Travel](#travel) · [Fight](#fight) · [Earn and govern](#earn-and-govern) · [Use skills](#use-skills) · [Manage a position](#manage-a-position) · [Read old turns](#read-old-turns)

## Start a character

Three hundred years after the Dark King wars, the Golden City still collects tolls on the river Gold.
Its imperial guards live on proceeds from the zoo, the other cities seldom pay their taxes, and bandits roam within a few weeks’ ride of the capital.
The [continental map](tnyc-map.txt) shows what people believe about the world.
Your report tells you which roads you can actually take.

Send the GM your contact details privately and a design like this:

```text
Name: Mara of the Ferries
Description: A river pilot with a brass sounding weight on her belt.
Starting location: Golden City
Attitude: Neutral 40
Armor: 3
Skills: Sailing 6, Trading 5, Gatecraft 4, Tracking 3,
        Melee 3, Magic Resistance 2, Lore 2
```

- Spend up to **25 levels across at most seven skills** from the [skill register](#skill-register).
  The normal ceiling is 10 per skill.
  A skill you omit starts at zero unless the campaign grants an aptitude.
- Choose armor 1–9: light 1–3, medium 4–6 or heavy 7–9.
  Armor reduces casualties but slows travel and increases upkeep.
  The original rules protect an armor-9 player from death in army combat, while leaving duels and assassination dangerous.
- Choose a [default attitude](#attitudes), normally Neutral.
  Request a random city if you prefer to start away from the capital.
- Give the GM a public description and decide which contact details, if any, may appear in print.

Your setup report assigns your number, location, purse, visible markets, routes and lore.
Early characters received about 4,000 silver, sometimes twice that for a late entrant with no skill above 8.
Use the reported balance: [Ingold Merion’s setup](tnyc-turn.initial.txt) shows 6,000 silver in Sudabuk, province 26.

The Imperial year has thirteen 28-day months called **lunes**.
YearTurn marks the boundary between years.

| Lunes | Imperial names | Planning considerations |
| --- | --- | --- |
| 1–3 | Seeds to the Soil (1–2), Clouds of War (3) | Planting and spring rains |
| 4–6 | Clouds of War (4), Doom Thunder (5–6) | Planting ends and armies take the field |
| 7–8 | Safe Harbor | Storms can keep ships in port |
| 9–11 | Sunstrike, Wanderer’s Night, Harvest Nights | Storms end and levies return for harvest |
| 12–13 | Ice Death, Sunreturning | Winter and the shortest day |

## Write a turn

Use the numbers on your latest report.
An **entity** is a numbered person, troop, object, place or persistent event.
A troop acts as one entity even when it contains many individuals, called **figures**.
You cannot send half a troop down one road and half down another.

This example assumes Mara is player 601, leads scout 614 in the same place, has at least 300 silver, and knows a route numbered 16.
Replace the example codeword with the one on your last report.

```text
Player 601, 1, RIVER
Entity 601, X
PAY 614 100 200
USE 38 4 0
REPEAT 1 2
WORK 22 0
End Entity 601
Entity 614, Reed Watch
LEAVE 0
MOVE 16 1
EXPLORE
End Entity 614
Done Player 601
```

Mara pays the scout while keeping at least 200 silver, spends 14 days sensing gates, then works at Trading for two seven-day shifts.
`REPEAT 1 2` runs the next order twice, filling the remaining 14 days.
The scout leaves the group without breaking fealty, searches along route 16, then explores wherever the move ends.
If the move fails, the scout explores the starting province instead.
If the move takes more than 21 days, the exploration carries into next month.

### Submission rules

1. Start every line in column one.
   Write keywords in capitals, lowercase or initial capitals and preserve the exact case of names.
   Start with `Player number, version, codeword` and end with `Done Player number` for the same player.
2. Start at version 1 and increase it for each replacement, up to 100.
   **Edition rule:** the highest valid version received before the deadline replaces the entire submission for this deadline.
   Resend all blocks you want to keep.
3. Put position instructions first, then a block for each entity, then any [organization blocks](#organizations).
   `Entity number` or `Entity number, X` keeps a name; a different name replaces it.
   Close with `End Entity` or `End Entity number`.
4. New orders follow work already pending from earlier months.
   Put `CANCEL` first in an entity block to clear its carried queue before adding new orders.
   Omitting an entity leaves its queue alone.

Write the command **word**, followed by its arguments in order.
The numbers in the tables identify draft entries for reference.
Brackets mark optional arguments; omit the brackets themselves and use zero to skip an optional argument before another one.
Do not mix in the old `Orders:` counts or `Names:` footer.

## Resolve a month

The GM processes position instructions and assembles queues before advancing the clock.
Read each entity’s queue from the front.

1. Each ready entity takes one fast action, then each gets a chance at a second, and so on.
   These nominal ten-minute actions establish sequence without using a week.
   `WAIT 0` spends one such opportunity.
2. Start timed actions and advance to the next completion.
   Full-week orders take seven days unless a rule specifies otherwise.
   Resolve incompatible simultaneous actions by group initiative, breaking equal ties arbitrarily.
3. A **group** order occupies the leader and companions together.
   Hold members’ conflicting actions until it ends; `WAIT` and `WAITFOR` continue to run.
   A blocked order stays pending, while a failed order leaves the queue and the next order can start.
4. Check encounters at week’s end and give prisoners their escape opportunity.
   At month’s end resolve outstanding market bids and offers, income, maintenance and spell decay.
   Carry unfinished work forward and automatically survey each entity’s surroundings.

The leader commits the group when ordering `MOVE`, `FOLLOW`, `EXPLORE`, `BOARD`, `DISEMBARK`, `UNLOAD`, `ATTACK`, `SUPPRESS`, `PATROL`, `PILLAGE`, `TERRORIZE`, `OCCUPY` or `PRODUCE`.
Some uses of `USE`, including theft, also involve everyone.
`TAXRATE` cannot be blocked, while an individual’s `STUDY`, `TRAIN` or `WORK` can be delayed by the leader’s actions.

Check the report for order echoes, dated outcomes, wounds, purse, loyalties, command links, pending work, sightings and changes to travel times before submitting again.

| ID | Timing and communication | Effect |
| --- | --- | --- |
| 9 | `WAIT days` | Wait the stated interval; after a positive wait ending midweek, resume at week’s end |
| 10 | `WAITFOR day year` | Wait until the date has arrived or passed, with the same week boundary |
| 11 | `TELL entity item1 item2` | Give a local entity up to two numbers, conventionally 1 for yes and 2 for no; normally fast, but an adventure can impose consequences |
| 20 | `REPEAT count times` | Run the following count of orders the specified total number of times |

ID 0 records an unrecognized order as `TYPO`.
IDs 12–19, 49–53 and 58 are reserved.

## Command a faction

**Fealty** determines who gives orders, even at a distance.
**Grouping** determines who travels and fights together.
A lord can have five immediate followers, each with five of their own.
A group or stack has no number of its own: use its leader’s number.
Your distant lieutenant remains your follower, while a visiting ally may join your stack without swearing to you.

| ID | Fast order | Effect |
| --- | --- | --- |
| 1 | `TAKE thing [number]` | Pick up a local loose or owned object; take the whole lot for zero or at least the available quantity, otherwise split off that many items |
| 2 | `GIVE thing recipient` | Hand over a carried object; a Neutral recipient may refuse and a Distrustful one will refuse |
| 3 | `JOIN leader` | Leave your group and join a willing Friendly or closer leader; a joining leader merges groups |
| 4 | `LEAVE [member]` | Leave alone for zero, or expel the named member as leader; a departing leader leaves a successor chosen from the group |
| 5 | `SWEAR [lord]` | Transfer allegiance with your dependents or become independent for zero |
| 6 | `PAY entity amount [reserve]` | Pay a local recipient from your purse while retaining the reserve; zero amount transfers all available above the reserve |
| 7 | `DECLARE entity attitude` | Set an exception, use entity zero for your default, or attitude zero to remove a specific exception; never supply two zeros |
| 8 | `STANDING number [state]` | Set a standing order with 1 or remove it with 0 or omission |

Changing lords costs loyalty.
Breaking fealty cancels later `SWEAR` orders; a nonplayer switching away from its controlling player loses subsequent orders.
An unacceptable oath leaves the unit free in this edition, so check the receiving lord’s capacity first.
Demons, illusions and militia may have special release conditions.

### Attitudes

Use higher numbers within a band to give an enemy higher attack priority.
The GM can change attitudes following injuries, persuasion, skill use or events.

| Value | Attitude | Consequences for the other party |
| --- | --- | --- |
| 10–19 | Unswerving Allegiance | Allied by a binding tie; cannot be set or changed by declaration |
| 20–29 | Allied | May swear, join and draw group funds for salary and orders except `PAY`; no voluntary first attack |
| 30–39 | Friendly | May join and give goods, but has no automatic funding or right to swear; protected from incidental individual attack |
| 40–49 | Neutral | Neither automatic combat nor close cooperation; default for independents |
| 50 | No Opinion | Look to higher authorities; usual follower default |
| 51–69 | Distrustful | No direct exchange or automatic ransom; duels go at least to first blood |
| 70–79 | Hostile | Attack when odds are at least even |
| 80–89 | Vendetta | May interrupt work to attack at unfavorable odds; execute captives at the first lawful opportunity |
| 90–99 | Implacable Hatred | Vendetta that cannot be bought off or changed by declaration |

For automatic encounters compare **leaders**, so an enemy among a friendly leader’s followers may pass safely.
Self and same-faction encounters count as Friendly.
Otherwise take the first specific opinion other than 50 in this sequence, using only the nearest faction membership:

1. Check the leader and then their faction against the other leader, then both against the other faction.
2. Check leader and faction against the other religion, then own religion against the other faction and religion.
3. Check leader, faction, religion and species against the other species.
4. Try default opinions of leader, faction and religion, then an adverse home-province opinion of the other leader, then the species default.
   Treat a remaining absence of opinion as Neutral.

### Standing orders

These persist alongside ordinary work.
For example, `STANDING 1 1` sets a garrison and `STANDING 1 0` ends it.

| Number | Behavior |
| --- | --- |
| 1 | Garrison: respond to pillage or terror without giving up other work |
| 2 | Border Patrol: challenge incoming land groups |
| 3 | Port Watch: fight disembarking groups on land |
| 4 | Harbor Patrol: challenge ships by total figures aboard, risking naval combat |
| 5 | No Quarter: execute when permitted; expect fiercer resistance and loyalty costs |
| 6 | Free Prisoners: strip weapons and portable wealth, then release |
| 7 | Take Objects: pick up loose things on sight, even if they slow you down |
| 8, 9 | Bargain when captured (8) or with prisoners (9): disclose your player contact for ransom negotiations |
| 10 | Never Attack: try to disengage even when attacked |
| 11 | Guard Prisoners: prioritize custody over attack, but defend yourself |
| 12–15 | Refuse voluntary flight (12), walking or riding (13), swimming (14) or teleportation (15) |

For 2–4, treat a spotted group **over** the threshold as Hostile.
Allies are exempt and existing enemies keep their status.
Use the patrol’s default attitude to select the row.

| Default | Armed | Unarmed |
| --- | ---: | ---: |
| Friendly | 25 | 30 |
| Neutral | 15 | 20 |
| Distrustful | 5 | 10 |

At Neutral, 15 armed travelers do not trigger the patrol; 16 do.
The patrol can miscount.
For other defaults use explicit `PATROL` limits where no row applies.

## Travel

A province is a political territory or large city, often a week’s ride across.
Within it are places such as mines, city districts and castles.
Track whether you are on the road or off it, and inside or outside a place.
Connections have length, width and terrain; some are hidden, fortified at a narrow point or restricted by magic.
**Direction numbers are local exits**, not destination numbers.

| ID | Order | Effect |
| --- | --- | --- |
| 21 | `MOVE direction [mode]` | Move the group; a nonleader first slips out alone, which can hurt morale |
| 40 | `EXPLORE [option]` | Survey the location, inspect a place, pursue a known adventure or search using a known skill number |
| 46 | `HIDE [days]` | Use local cover to reduce both detection and your own spotting |
| 54 | `LOAD [entity]` | A ship permits boarding for a week, by a named entity or by Friendly and closer travelers |
| 55 | `BOARD direction ship` | Board here for zero or via a direct water exit with the ship’s permission |
| 56 | `DISEMBARK [direction]` | Enter port for zero or land across a coastal exit while the ship stays put for a week |
| 57 | `UNLOAD entity` | A ship in port puts a group ashore, or everyone for zero |
| 60 | `FOLLOW entity` | Copy the target group’s apparent moves while you can spot it |

The slowest member limits the group, including carried goods.
Typical times are seven days for a small ship, light cavalry or entering a local stronghold; 14 for heavier cavalry or light infantry; 21 for medium infantry; 28 for heavy infantry or unaided freight.
Use reported times over these estimates: terrain, supply train, group size, skills and mode can change them.
Significant losses on entry can repel the move.

| Mode | Speed and visibility |
| --- | --- |
| 0 Normal | Keep casual watch and engage spotted enemies at week’s end |
| 1 Searching | Slow down to spot more and become easier to see |
| 2 Hiding | Sacrifice speed, spotting and road bonuses for concealment |
| 3 Fast | Force the march at risk of injury, fatigue, lost animals and poorer spotting and concealment |

In port, members of the ship’s faction and allies can board without `LOAD`.
At sea coordinate the ship’s and passengers’ orders explicitly.
Deep-sea arrival depends on Sailing and Navigation; budget an extra turn to reach port or arrange a landing.
An adventure requiring a decision can halt further orders until the next report, so explore late if other business must finish first.

## Fight

A figure with at least one level of Archery, Cavalry or Melee counts as armed.
Most attacks engage the whole defending group; personal challenges, assassination and magical duels can single someone out.
Terrain, species, equipment, fatigue, the leader’s tactics and the mix of weapons matter.

| ID | Order | Effect |
| --- | --- | --- |
| 22 | `ATTACK entity [mode]` | Force combat with the spotted group containing the target during the week |
| 27 | `SUPPRESS [monster]` | Hunt a monster or suppress bandits for zero; assist Neutral or closer victims of crime and become more visible |
| 38 | `EXECUTE prisoner` | Kill a captive held at the start of the turn; otherwise block until next turn to allow ransom |
| 45 | `BESIEGE target` | Cut inbound supply to a local place or along a traversable exit; blockade water routes instead |
| 47 | `PATROL armed [unarmed]` | Attack spotted Neutral or undecided entrants above the specified numbers; one limit applies to both if the second is omitted |
| 48 | `RESCUE [prisoner]` | Attempt a local rescue using available skills; blocks other work |
| 59 | `ARMOR rating` | Retrain a unit for one week per rating changed, risking loyalty and extra expense; the player character changes freely |

Suppression fails in a hostile province or after a significant setback.
A siege consumes the defender’s stores but does not itself stop escape or a sortie.
Victors recover part of defeated wealth according to terrain and loyalty; locals take the remainder.
Prisoners try to escape weekly.
Honor the initial capture grace period even under No Quarter or Vendetta.

**Fatigue** represents wounds, exertion and disorder.
A battle adds one fifth of the opponent’s relative combat value to the burden.
It reduces spotting and attack strength and affects defense half as much.
At about 20% remaining endurance, units normally avoid further fighting and delay strenuous work.
Idle time, capable leadership and prosperous friendly territory speed recovery; deserts, forced marches, hostile ground and poor pay hinder it.

## Earn and govern

Separate the silver in a person’s purse from the group treasury and provincial funds.
Salary and upkeep can flow down the group, but permission to share expenses does not authorize gifts from the common purse.
Use provincial funds only under your faction’s control or that of an allied group leader whose faction holds the province.

| ID | Order | Effect |
| --- | --- | --- |
| 26 | `WORK skill employer` | Earn income; gaming and arena work can also lose money or cause wounds |
| 28, 29 | `BUY thing seller offer` / `SELL thing buyer price` | Trade one lot with the local market for partner zero or match another party’s offer |
| 30 | `TAXRATE rate excise` | Set annual holdings tax collected monthly and transaction tax, normally 0–9 percent each |
| 31 | `ADVERTISE skill pay` | Seek employment at a monthly salary; publication only unless the campaign enables contracts |
| 32 | `HIRE species pay skill` | Engage one local individual, requesting a specialty or zero for no preference |
| 33 | `FORMUNIT species pay number` | Raise a new local troop of up to the specified size |
| 34 | `RECRUIT number pay` | Add figures to the issuing troop, possibly diluting its skills |
| 35, 36 | `PILLAGE entity rate` / `TERRORIZE entity rate` | Extract wealth or coerce loyalty; zero targets the location, risk runs from 1 to 9 |
| 37 | `PERSUADE entity skill bribe` | Reinforce loyalty within your faction or undermine it outside, emphasizing one skill at double weight |
| 39 | `OCCUPY rate excise` | Use uncontested military control to collect part of provincial income |
| 41 | `RULE location [attributes]` | Hold court and improve loyalty; zero means here |
| 42, 43 | `RAISE skill` / `RELEASE [entity]` | Call up a levy or return it to its home province |
| 44 | `PRODUCE commodity` | Direct a suitable province to make a possible good at the cost of loyalty and stability |

### Trade and production

Market quotes vary with regional conditions and bargaining skill.
Trading can return a buyer’s rebate or a seller’s bonus.
For a private sale the seller must carry the exact numbered item and both sides must name it.
Allow a spread at least as large as the excise on the larger price: at 5%, a bid of 100 against an ask of 95 just covers tax.
The parties divide any surplus according to bargaining ability.

Mines and towns have maximum, current and active output.
Seasons, depletion, local resources and prerequisites limit production.
Only a popular ruler or occupying force can redirect it; production alone gives no title to the goods.
Seizing them by pillage must wait until a later turn.

### Followers and provinces

For hiring and recruitment, zero pay removes the spending limit; zero size requests as many as affordable.
Budget at least 1,000 silver plus a year’s maintenance for a specialist, 1,000 plus two months’ maintenance for a troop, and three months’ wages for recruits.
New followers require room in the command tree and join their creator’s group.
Supply a name promptly if the report assigns a placeholder.
Mercenary companies handle their own recruiting and depend on contract pay above upkeep.

Persuasion affects one entity, never a whole stack.
Loyal followers can take many months to win, and accepting a bribe does not guarantee defection.
Players must consent to changing sides.
If you win a follower without room to accept it, it becomes independent.

Occupation requires military control without combat losses; 7% of the population is a rough force estimate, not a guarantee.
For lasting control, cultivate loyalty.
A ruler present in a loyal province can raise troops, reducing local defenses and loyalty until release.
Keep service within ten weeks a year and avoid planting and harvest.
Release a followerless levy at home in your group; releasing a regular unit can remove its whole command tree from your faction.

## Use skills

| ID | Order | Effect |
| --- | --- | --- |
| 23 | `USE skill option [target] [modifier]` | Perform a numbered use; supply zero when no target is needed |
| 24 | `STUDY skill [master] [maximum-fee]` | Practice for a week, optionally naming a teacher and a weekly fee ceiling |
| 25 | `TRAIN skill students minimum-fee` | Offer weekly instruction; zero students means unlimited places and zero fee accepts any offer |

The teacher should be more skilled and both parties must be at least Neutral toward each other.
Provide tuition, equipment and study costs for every figure; for Cavalry keep one horse per student in the group under friendly control.
Study slows sharply above level 3 without a teacher.
Using a skill against a worthy opponent can teach more than practice.
Budget roughly 10–100 silver per figure per month for ordinary study before tuition; magic can cost up to 1,000 just to acquire.

### Skill register

Numbers before names are **skill IDs** inherited from v0.1.11.
Numbers inside descriptions are **options**, normally requiring at least the same skill level unless another minimum is given.
Passive effects apply without an order.
Times below are days; an active use normally takes seven unless specified.

| Skill | Uses |
| --- | --- |
| 1 Administration | 1 improve a city (28) |
| 2 Archery, 3 Cavalry, 13 Melee | Passive combat; 2 contest for honor with a bow or to death in joust or duel, 3 first blood, 4 stake, 5 silver, 6 opposing stakes, 7 assassination; Cavalry reverses 4 and 5 |
| 4 Courtliness | Judge character and influence nobles; 3 befriend |
| 5 Entertainment | 1 entertain an individual at chosen risk |
| 6 Farming, 8 Herding, 20 Stewardship, 23 Forestry | 1 improve plains, hills or plains, fortifications, or forest respectively (28) |
| 7 Gaming | Influence players and assess tactics; earn or lose silver at games |
| 9 Intrigue | At level 3 assess skills (1), discover influences (2), investigate or create conspiracies (3); 5 trace followers (14 each) |
| 10 Lore | 1 gather local knowledge (7) or investigate a target (14) |
| 11 Oratory | 1 oppose ruler, 2 support ruler, 3 survey, 4 promote faith, 5 promote self, 6 denounce faith, 7 rally peasants, 8 worsen or 9 improve opinions, 10 denounce or 11 praise a skill (14 each) |
| 12 Medicine | Aid own recovery; 1 treat another’s wounds (duration disputed) |
| 14 Military Leadership | Improve marches, morale and recovery; 1 assess province or unit, 6 rate combat effectiveness |
| 15 Military Tactics, 16 Naval Tactics | Combat bonuses; 1 assess ground (7) or waters (14); land 5 assess troop mix, 9 rate effectiveness |
| 17 Sailing, 18 Shipbuilding | Sailing helps in storms and maneuvers; Shipbuilding lists all four uses at level 1: 1 repair, 2 raft, 3 boat, 4 ship (tentative 320) |
| 19 Stealth | 1 theft, 2 find in city, 3 assassinate, 4 free prisoner, 5 scout route, 6 take prisoner (14 each) |
| 21 Tracking, 22 Trading | Tracking counters concealment and supports hunting and forest or hill improvement; Trading assesses markets and improves prices |
| 24 Mining, 25 Fishing | 1 improve mountain or cave, or coastal economy (28); 3 prospect or catch fish; Fishing 5 locate schools |
| 50 Scribe | 3 recognize magic, 4 read ancient texts, 5 identify spell, 6 write or 8 add spell (28), 7 copy book (56), 9 copy scroll (84), 10 imbue text (tentative) |
| 51 Pottery, 52 Herbalist | Judge markets and produce goods; Herbalist 3 judge plants, 6 seek healing herbs |
| 65 Swimming | Cross rivers, then larger bodies of water at level 6 |

For theft, the leader acts for the stack.
`USE 19 1 740 0` attempts quiet theft of entity 740 if it is a thing, or silver if it is a person.
Positive risk means robbery; every companion can expose the attempt.
Tracking of comparable level counters Stealth, while Scrying works at half effectiveness over greater distances.

### Magic

Level 3 marks the end of apprenticeship and levels 6–7 mark mastery.
Magic Resistance (32) protects passively.
For the four elemental arts, 1 detects magic, 2 challenges a wizard and 9 dispels locally or on a target.

| School | Further options and effects |
| --- | --- |
| 33 Fire | 4 flame blast, 5 drought on land, 6 counter drought, storms or earthfires, 8 sunstrike across an exit |
| 34 Earth | 4 immobilize, 5 earthquake, 6 heal disaster, 7 quake across an exit |
| 35 Air | Passive flight at 3 and group flight at 7; 4 attack, 5 storm, 6 counter disaster, 8 distant storm |
| 36 Water | Walk on water at 3; 4 desiccate, 5 flood or whirlpool, 6 calm water or storm or summon springs, 8 strike across an exit |
| 37 Scrying | See concealed things; 1 duel, 3 detect terrain, 4 check commodity, 5 inspect exit, 6 check entity, 7 see two exits away, 9 dispel invisibility, 10 locate entity |
| 38 Gatecraft | 1 detect magic, 3 cross alone (7), 4 sense, 5 locate, 6 seal (14 each), 7 cross with companions, 9 unseal (21 each), 10 create half-gate (48) |
| 39 Illusions | 1 detect, 2 duel, 3 adopt species form, 4 mimic target species, 5 dispel illusion, 6 hide self or target, 7 disguise unit, 8 create likeness, 9 block scrying, 10 mass invisibility |
| 40 Summoning | 3 servant, 5 dismissal, 6 skilled demon, 7 renew binding, 8 demon army, 9 demon mounts, 10 demon lord |
| 41 Necromancy | 1 detect, 2 duel, 3 skeletons, 4 zombies, 5 destroy undead, 6 mounted dead, 7 clear a place, 8 Hel Warriors, 9 undead monster, 10 undead character (14 each) |

`USE 38 4 0` tells you whether gates exist here, not where they lead.
Use option 5 for directions; a gate’s apparent direction in the Void need not match its destination.
For option 7 the caster travels too, and companions must be stacked and fit through the gate.
Chapin’s lore suggests up to five other entities are safe; larger parties risk wounds.

Summoning rituals for options 3, 6, 8, 9 and 10 cost 1,000 silver apiece in the player lore.
A skilled demon normally stays loyal about one month per level of the summoner’s skill.
Renew before the binding weakens; dismissal must overcome the binding’s power.

### Skills without published numbers

Ask the GM for local IDs before ordering these.
Engineering assesses defenses, builds siege equipment and makes roads at option 5.
Beastmastery can befriend animals (1), entertain (2–3, both require level 3), spot a target (4), find friendly animals (6), humiliate a target (7, tentative), attack indirectly (8), rouse animals (9) or befriend monsters (10).
The drafts also name Flying, Navigation, Glassblower, Lumberjack, Weaver and riding specializations for horses, dragons, griffins, pegasi, rocs and sea serpents.
They list bardic, heroic, military and trading reputations and twelve paired [character traits](tnyc-draft.skills.txt), without a complete scoring procedure.

## Manage a position

Use `Name text` for future individual hires and `Unit text` for troop names.
`Option option state` controls campaign-defined report and privacy options, including order echoes, timestamps, subordinate reports, summaries and next-turn forms.
`Designate heir` names an eligible single figure in your faction to succeed you.
The heir receives your votes and immediate followers, subject to rearrangement for command limits, but does not automatically chair your organizations.
Without succession, a dead lord’s immediate followers become free at turn’s end; ask the GM about reentry elsewhere.

### Organizations

1. `Found representative name` requires a free representative with 5,000 silver and at least two other players using `Support representative name` with the identical name in the same place that turn.
   Each supporter must be free and have 1,000 silver.
   Each founding participant pays the corresponding amount and receives one vote.
   Supply lore at levels 0, 1 and 10.
2. `Propose organization player` nominates a new member who must also support admission and qualify for the 1,000-silver vote.
   A majority must propose admission, and an eligible voter submitting a turn without proposing it defeats the proposal.
   Do not both propose and support the same organization in one turn.
3. `Give organization votes player` transfers votes at 100 silver each, up to the votes held.
   Specify a positive number.
4. After founding, support and proposals, `Vote organization chairman` assigns your votes.
   Only a majority of **all outstanding votes** gives control.
   Without one, nobody can issue new orders; a vote for zero in that case also clears pending organization orders.
5. After personal entity blocks, write `Organization number` followed by its entity blocks.
   The GM ignores these blocks if you do not win the chair.

### Lore, messages and the Times

Submit `Lore entity level`, then text, then `EOL` on its own line for an entity you controlled at turn start.
Level 0 gives a visible description and typical quotation; supply it before higher levels.
Level 1 adds first impressions and rumors, available through Lore in the same province or a major city.
Higher levels reveal increasingly reliable skills, history and motives; level 10 must be complete and accurate.
Use `Copy item level` to reprint previously learned lore.

Use `Message recipient [sender]` followed by text and a separate `EOM` line.
Without a sender the message comes from your faction, yourself or the current organization as applicable.
Avoid lines resembling orders inside either text block.
The GM can also forward a note by box or entity number to the first player overlord, so allow a turn each way.
Signed material for the *T'Nyc Times* can earn up to 1,000 silver per player for the entity submitting the best item.

## Read old turns

The original format used `Player number`, counted `Orders: N` blocks and a final `Names:` list keyed by creator.
`CANCEL` counted as an order and the colon had to touch `Orders`.
Preserve those conventions when reading archived submissions, but translate them before writing a v2 turn.

| Earlier play | This edition |
| --- | --- |
| Friendly 1, Neutral 2, Hostile 3 | Use 30, 40, 70 respectively as representative values |
| `HOLD`, `DROP`, `GARRISON` | `WAIT 7`, `LEAVE` for group separation, `STANDING 1 1` for garrison duty |
| `ATTACK direction` | Move through the exit and attack a spotted entity by number |
| `FORM armor species silver count` with embedded orders | Use `HIRE` or `FORMUNIT`, then address the reported new number for funding, armor and training |
| `STUDY skill days` | Repeat weekly `STUDY`; the second argument now names a teacher |
| `USE skill target option` | `USE skill option target`; verify what the option does before transposing |
| `TAX` as a form of pillage | `TAXRATE` for continuing levies, `PILLAGE` for a single extraction |

In [turn T14](tnyc-turn.t14.txt), Ingold issued `USE 38 0 4` and learned on day 42 that Sudabuk had no gates.
The same inquiry here is `USE 38 4 0`.
The report also shows why old numbers are unsafe: `RECRUIT` was 20, now the number for `REPEAT`.
Some effects changed outright: Earth 5 prevented combat in the collected lore but causes an earthquake in the draft.

## Referee notes

**Edition choices.** Use the revised player blocks, highest valid full submission, and a leading `CANCEL` for carried orders.
Use draft option order and day costs, converting compatible older lore from weeks at seven days each.
Use weekly automatic encounters in place of the older monthly encounter limit, with daily progress for variable work.
The draft allows up to twelve fights per pair per week but does not explain their scheduling.
This edition keeps the older free-agent outcome for failed oaths, treats fatigue as a rising burden against remaining endurance, and makes the last enabled prisoner policy (5 or 6) replace the other.
Contact disclosure defaults off.

**Set before play.** Publish the deadline, starting resources, available species, local IDs, initiative and combat procedures, fatigue recovery, study progression, prices, upkeep and any special adventure or contract rules.
The drafts leave Medicine at 7 or 28 days, Oratory 11 beyond the usual training ceiling, and several skill, attack and government options unfinished.
Use only options the GM has defined.

The [province notes in the Times](tnyc-times.v5n6.txt) describe Humans and Vorlacks as generalists, Wood Elves as forest archers, Dwarrows as miners and resistant melee fighters, Hllisians as armored jungle fighters, Slleshack as stealthy swamp dwellers and Ogrun as suited to harsh country.
These are population and aptitude descriptions, not a promise that every species is available at creation.

The [army combat discussion](tnyc-times.v5n7.txt) records the earlier damage equation, including armor, tactics, luck and superiority.
It awards cavalry and magic superiority at 2:1 or better when that strength also reaches 10% of the enemy total, and lists overrun at 5:1 and surrender at 10:1.
It proposes separate flying cavalry and a general’s personal combat contribution for PBM II.
Do not treat the tentative triple weight for flying cavalry or the incomplete equation as a final v2 algorithm.

### Source key

- [Archive provenance](TNYC_SOURCES.md), [design history](tnyc-sffs0501.md) and [playtester recollections](tnyc-rec.games.pbm-19901213.txt) establish the relationship between the games.
- [v0.1.11](tnyc-rules.v0.1.11.txt), [supplement](tnyc-rules-b.txt) and [Chapin’s skill sheets](tnyc-skill-lore.txt) supply the setting, original play procedures and examples.
- [Player instructions](tnyc-draft.player.txt), [orders](tnyc-draft.orders.txt), [standing orders](tnyc-draft.standing.txt) and [attitudes](tnyc-draft.attitudes.txt) supply the revised command system.
- [Movement](tnyc-draft.moves.txt), [navigation](tnyc-draft.navigation.txt), [fatigue](tnyc-draft.fatigue.txt), [lore](tnyc-draft.lore.txt) and [skills](tnyc-draft.skills.txt) supply the specialized rules.
