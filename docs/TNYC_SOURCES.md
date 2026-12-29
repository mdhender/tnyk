# T'Nyc Source Documents

The `tnyc-*` files in this directory are surviving material from Stephen Tihor's T'Nyc, a computer-moderated play-by-mail game run from NYU starting in 1986.
They are kept as found, byte for byte, including mail headers and typos.
Treat [the v0.1.11 rules](tnyc-rules.v0.1.11.txt) as the rules of the game that was played; the `tnyc-draft.*` files describe a later design that may never have run.

## Where the files came from

Most files reached the net through Rich Skrenta, who collected T'Nyc material while designing Olympia.
Steve Chapin, a T'Nyc player, forwarded him turns and lore sheets from 1991 to 1992.
Skrenta's collection was mirrored by the play-by-mail FTP archive, which survives at <https://www.nic.funet.fi/index/doc/games/play-by-mail/old/tnyc/> (files dated November 1993 to May 1994).
A subset is also published at <https://pbm.com/oly/archive/> under "T'Nyc".

Tihor's original distribution point was anonymous FTP on host NYU, files `pub/tihor/rules` and `pub/tihor/newsletter`, as announced in net.games.pbm on 17 March 1986.
No copy of that FTP directory is known to survive.

## Files

| File | Source | Contents |
| --- | --- | --- |
| [tnyc-rules.v0.1.11.txt](tnyc-rules.v0.1.11.txt) | pbm.com `tnyc/rules`; identical to funet `rules` | The player rules, version 0.1.11. |
| [tnyc-rules-b.txt](tnyc-rules-b.txt) | funet `rules-b` | Supplementary notes to the rules: contacting players, press payments, and the exact turn-submission format. |
| [tnyc-map.txt](tnyc-map.txt) | pbm.com `tnyc/map`; identical to funet `map` | ASCII map of the world. |
| [tnyc-turn.initial.txt](tnyc-turn.initial.txt) | funet `initial.rep`; funet `turn.char` holds the same message | Steve Chapin's setup report for Ingold Merion (entity 420), sent by Tihor on 30 June 1986, as forwarded by Chapin in 1992. |
| [tnyc-turn.t14.txt](tnyc-turn.t14.txt) | pbm.com `tnyc/turn.t14`; funet `turn.t14` and `turn.rep` add only forwarding headers | Chapin's turn T14 report, sent by Tihor on 5 July 1986. |
| [tnyc-skill-lore.txt](tnyc-skill-lore.txt) | funet `skill.tnyc` | Chapin's collected skill lore sheets, mailed to Skrenta on 18 November 1991: the skill summary table and per-skill sheets as players received them. |
| `tnyc-times.v4n1.txt` … `tnyc-times.v5n7.txt` | pbm.com `tnyc/v4n1` … `v5n7`; identical to funet | Eight issues of the T'Nyc Times newsletter. |
| `tnyc-draft.*.txt` | funet `attitude.rules`, `fatigue.rules`, `lore.rules`, `moves.rules`, `navigation.rul`, `order.rules`, `player.rules`, `skill.rules`, `standing.rules` | Draft rules sections for a revised T'Nyc; see below. |
| [tnyc-net.games.pbm-19860311.txt](tnyc-net.games.pbm-19860311.txt) | usenetarchives.com | Tihor's March 1986 call for playtesters, with the first command summary. |
| [tnyc-rec.games.pbm-19901213.txt](tnyc-rec.games.pbm-19901213.txt) | funet `Post`; also Usenet message `<637@amix.commodore.com>` | Skrenta's rec.games.pbm post asking what became of T'Nyc, with Chapin's reply. |
| [tnyc-sffs0501.md](tnyc-sffs0501.md) | FSFnet Vol 5 No 1 | Tihor's article on the origin of the game. |

## The draft rules describe a later version

The `tnyc-draft.*` files are not part of v0.1.11 and almost none of their text appears in it.
They read as working drafts for a second version of the game:

- Section numbers are unfilled placeholders such as `N.N.N.`, and open design questions are marked with `[[ ]]`.
- `tnyc-draft.navigation.txt` contrasts itself with "the previous version of the t'nyc PBM game".
- `tnyc-draft.orders.txt` renumbers the orders from 0 to 60, where v0.1.11 numbers them 0 to 29, and assumes "the 1 day basic cycle".
- `tnyc-draft.player.txt` uses a different turn header (`Player <number>, <version>, <codeword>`) from the format in `tnyc-rules-b.txt`.
- `tnyc-draft.skills.txt` gives skill times in days, while the lore sheets players received give them in weeks.

Chapin wrote on rec.games.pbm in December 1990 that Tihor had planned a version 2 ([tnyc-rec.games.pbm-19901213.txt](tnyc-rec.games.pbm-19901213.txt)).
Nothing found so far shows that it ran.
