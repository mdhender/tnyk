# Origin of a "PBM" game

I have been involved in fantasy gaming and, to a lesser extent, wargaming since the late 60s when I started dropping by the old SPI offices in New York for their Friday night playtest sessions. A number of my friends also playtested for SPI and some of them, such as Greg Costikyan, went on to become professional game designers. It is only natural to want to design one's own game after seeing so much happen in this environment, but I always found the heavily competitive style and the WW II orientation of traditional wargaming uncomfortable.

With the arrival of D&D in late 1974 I found a medium in which I was comfortable working, and have been involved in running various rolegames ever since. Edi Birsan, another NY area gamer with a more wargaming bias, changed his campaign from face to face to a fantasy wargame/miniatures campaign (reversing the evolutionary path of D&D) which many NY area players found interesting. Unfortunately it had a strong flavor of gamesmaster intervention which was generally felt to be a "bad thing."

Most of my effort (and that of our group) went into evolving our local rules systems first from D&D and the later our own design in a project for SPI, part of which was eventually degenerated into their RPG, Dragonquest. The idea of a "play by mail" style game in a fantasy envrionment continued to intrigue me. Last summer a couple of my friends who were playing in a number of commercial PBM games suggested that it would be interesting to do our own game. The idea immediately appealed to me but I felt that it had to be designed for computer moderation from the begining. After a couple of brainstorming sessions we agreed on a number of game principles:

1. Each player would BE a single character in the world

2. Every character or unit could only control up to FIVE other characters, units, or provinces, but those characters or units could control up to FIVE other characters, or units, or provinces, etc

3. No control would be perfect and permanent but we are playing a fantasy game, not Computer Illuminati, so it would not be easy to seize control of a fifth of player's entire hierarchy of control

4. While a unit remained loyal then command and control would be perfect (telepathy is a wonderful spell)

5. Each character would have skills which could be improved over time and new skills could be learned

6. The game would be set in an Earth-like world where the technology was that of the middle ages, magic worked, and intelligent species other than humanity existed.

7. The basic turn would be one month

8. A person, unit, stack of units, or province could execute one order per month

9. A lone rider on horse back could cover four provinces in one month if not attacked

10. The game would be entirely computer moderatable with no human intervention in the adjudication of individual orders needed (i.e. no special orders; if it's worth doing it's worth making a part of the program)

11. There is limited information about the world, the actions of other players, and the exact values of the various skills

12. More information could be discovered in the course of play

13. The multi-player diplomatic aspects and limited information would provide the major initial challenges

14. A player need not fight for "world domination" to enjoy playing; movement and combat should be credible for both armies and small parties of adventurers

15. The wargaming aspects would be done first since they would draw more people into the game

16. New rules modules and thus activities and playing styles will be added transparently

17. New players can join at any time

18. People and places are basically the same things and many of the same options apply to both, thus you can control a city directly and it in turn may have mercenary units working for it

It turned out that I was the only one of the designers in a position to code extensively so I ended up writing the entire 12k lines of C. I chose "portably written" C rather than LISP as the implementation language to insure that the game would be very portable, there would be adequate fast implementations available for the top of the line microcomputers on which the game would eventually have to live if it worked well enough to move it beyond a hobby project. My general goal would be for it to expand to the point that it can be run be a NY area game company as a "for-profit" project and I can stop having to run the turns myself and concentrate on development.

This winter I felt the program was solid enough that I started collecting local playtesters. The first six turns were run weekly but as people gradually came to want longer turn deadlines we moved to biweekly turns. Then people wanted more actions so I moved the basic action from units of a month with four weekly movement/combat phases to units of a week, with some actions taking more than one unit. The underlying implementation of time was designed to to handle very small quantums of action since I felt uncomfortable with large turns containing many smaller phases and more comfortable with actions taking place in continuous time. Breaking the monolithic month required only changing a couple of constants.

With the move to a longer turnaround it became possible to have players not within shouting distance and I solicited some additional playtesters using the Usenet newsgroup net.games.frp. We currently have 21 active playerships and perhaps 14 semi-active ones. Many of the more active players are network players since they have faster communications than even some of the "face-to-face" players do. It has been interesting watching the flow of message from player to player as initally everyone took advantage of the anonymity of messages sent though the gamesmaster and the newsletter rather than simply exchanging phone numbers and addresses. In the last few turns the communications rate has climbed steadily as one player seized the capitol and others began aligning themselves against his position. As I send this off the Game is turning the year counter over. People are now writing orders for the first "lune" of the second year of play.

One effect of the continuing nature of the playtest is that players continue to join the game as time goes on.  To adjust for the inital position effect the starting resources a player was given increased steadily over the first seven turns to compensate for not being able to submit moves for the earlier turns.  Some players are also being placed on a second land mass to separate them from then rather messy war starting on the mainland until they get their sea legs, as it were. (Most players take a couple of turns to get the feel for how things are done.)

Lately my efforts have been divided fairly evenly between expanding the world by adding additional places and NPCs; adding documentation such as lore sheets on provinces, players, and skills; and, expanding the basic game options by adding additional uses for skills, enhancing the underlying economic model and sections of the game that are only now being used (the first player ship on the high seas prompted me to finish the "Storms at Sea module", and add new major modules. The current big project is the Heroic Adventures, random encounter sequences which present options for actions and support for attacking Dragons with one Hero rather than one Legion.  We lost a few players when the spring term ended at several schools. It is time to add a some additional players with stable network access.

If anyone wants to contact me I can be reached at:

    UUCPnet: {ihnp4,seismo,...}!cmcl2!tihor
    ARPAnet: TIHOR@NYU-ACF1 or TIHOR@NYU
    BITnet: TIHOR@NYUACF

Copies of the setup package are available on request but are fairly lengthy to send over UUCP links. They can be picked up via anonymous FTP from NYU.ARPA (or NYU.EDU) as ~ftp/pub/tihor/rules.

The current newsletter is .../tihor/newsletter and is included with setups. The costs for network turns are negligable so there is no charge for people getting their turns in person or by e-mail but it is recommended that most network players send me a couple of SASEs for hand written responses if they include an ad in the T'NYC Times (the newsletter) which solicit responses since some players will be giving me handwritten replies.

-Stephen Tihor <TIHOR @ NYUACF>

From https://newtotse.com/oldtotse/en/ego/science_fiction/sffs051.html
