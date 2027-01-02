> [!NOTE]
> This is a modified version of [gcsim](https://github.com/genshinsim/gcsim), not the official one. Modified since 2026-12-29.
> `main` mirrors the original. `lab` holds the changes, one pull request per change. The changes were written with AI tools.
> The license is the same, [AGPL-3.0](LICENSE). Please do not report problems of this version to the gcsim authors.

## What this version adds

Everything `lab` has on top of the original gcsim. One line is one change, with a link to its pull request: the description there has the
game text or the game data behind it, the numbers before and after, and how it was checked. "Before → now" in a line means the original → this version.

| | |
|---|---|
| [Speed](#speed) | About 22% less CPU per iteration with the same results, and a second engine for programs that play many fights |
| [Engine fixes](#engine-fixes) | Crashes, leaks and mistakes that are not tied to one character |
| [Character fixes](#character-fixes) | More than 50 characters |
| [Weapon and artifact fixes](#weapon-and-artifact-fixes) | More than 70 weapons and sets |
| [New characters and weapons](#new-characters-and-weapons) | Anastasya, Danica, Kachina, Lohen, Mitya, Nefer, Valeriy, Vesna, 2 weapons and 2 artifact sets |
| [New options](#new-options) | Spiral Abyss and Imaginarium Theater effects, reaction bonuses, decision trace |
| [Different on purpose](#different-on-purpose) | One place where the original is newer and this version keeps the old value |

Based on gcsim of 2026-12-28 (commit `f9fe5f2da`). Compared with the original on 2027-01-01 (commit `f5fcd806d`): lines marked *(also in the original)*
are fixed there too by now. Newer commits of the original are not here unless a line says so.

Taking a fix for your own copy: add `.diff` to the link of a pull request, or run `git log --first-parent lab`. Later changes can touch the same file,
so check the file in `lab` too. Tests are in `internal/tests/fixes` (characters, effects) and `internal/tests/gear` (weapons, artifacts).

### Speed

Same answers bit for bit, checked on 11,255 team configs for the first four and 23,880 for the other three (in a few the last bit of a sum differs, as it does for the original against itself). Time is CPU per iteration; multiplied together the seven give about −22%.

- Attack events come from a pool that lives for one sim: −5.7% ([#125](https://github.com/Aqru/gcsim/pull/125))
- Buffs are looked up by key without interface calls: −8.7% ([#126](https://github.com/Aqru/gcsim/pull/126))
- Core tasks wait in a calendar queue instead of a heap: −1.7% ([#127](https://github.com/Aqru/gcsim/pull/127))
- ICD states are kept in a list instead of a map: −1.8% ([#128](https://github.com/Aqru/gcsim/pull/128))
- Lookup tables are built once, team buffers share one allocation: about −2.5% ([#131](https://github.com/Aqru/gcsim/pull/131))
- Numbers in scripts no longer take an allocation each: about −2.5% ([#132](https://github.com/Aqru/gcsim/pull/132))
- Fewer allocations for stat buffs and delay logs: about −1% ([#133](https://github.com/Aqru/gcsim/pull/133))
- **A second engine, [`pkg/flat`](pkg/flat/README.md).** It plays the same fight hit by hit and bit by bit, several times faster when one team plays many fights. It knows every character, weapon and set against one enemy, and hands what it does not know back before the first fight: several enemies, `set_player_pos`, script actions with computed arguments, a few rare pairs of characters. Off by default: only the comparison tool `cmd/flatcheck` uses it, `cmd/gcsim` plays as before ([#141](https://github.com/Aqru/gcsim/pull/141), [#144](https://github.com/Aqru/gcsim/pull/144), [#145](https://github.com/Aqru/gcsim/pull/145), [#146](https://github.com/Aqru/gcsim/pull/146))

### Engine fixes

- Running many sims in one process left goroutines behind: 300–400 after 200 runs with a script error, now 1 ([#47](https://github.com/Aqru/gcsim/pull/47), [#124](https://github.com/Aqru/gcsim/pull/124))
- A run that failed returned while its other workers were still playing, so their fights could reach a collector of the next run in the same process. Now it waits for them ([#150](https://github.com/Aqru/gcsim/pull/150))
- `energy every` and `hurt every` with equal bounds (`interval=300,300`) crashed the sim ([#13](https://github.com/Aqru/gcsim/pull/13))
- When a buff expired while stats were being read, another buff could be skipped or counted twice ([#123](https://github.com/Aqru/gcsim/pull/123))
- Attack speed bonuses limited to normal or charged attacks missed the first attack of a string. Itto, Cyno, Dahlia, Diluc, Rosaria, Xinyan, Yun Jin, Chongyun, Ifa and five weapons and sets use the new check ([#123](https://github.com/Aqru/gcsim/pull/123))
- Geo resonance never gave its 15% shield strength ([#14](https://github.com/Aqru/gcsim/pull/14))
- Artifact sets were set up in random order, so the same seed could differ in the last bit of the result ([#129](https://github.com/Aqru/gcsim/pull/129))
- `golang.org/x/tools` 0.50: the event tests failed on Go 1.27.5. By srliao, from the original gcsim *(also in the original)* ([#140](https://github.com/Aqru/gcsim/pull/140))

### Character fixes

- **Albedo** C1 (+50% DEF after the Skill, with Hexerei) was missing ([#122](https://github.com/Aqru/gcsim/pull/122)); C6 ignored Moondrifts ([#39](https://github.com/Aqru/gcsim/pull/39)); the Charged Attack counted as a Normal Attack ([#40](https://github.com/Aqru/gcsim/pull/40))
- **Alhaitham** Burst EM scaling used the Skill level *(also in the original)* ([#2](https://github.com/Aqru/gcsim/pull/2))
- **Amber** C6 lasted 15s → 10s ([#4](https://github.com/Aqru/gcsim/pull/4))
- **Baizhu** Skill healing used the Burst level *(also in the original)* ([#2](https://github.com/Aqru/gcsim/pull/2)); the C6 shield did not heal or trigger A4 ([#42](https://github.com/Aqru/gcsim/pull/42))
- **Barbara** C2 buffed the whole party for a fixed 15s → the active character while the Skill is up ([#8](https://github.com/Aqru/gcsim/pull/8)); C6 revived with 1 HP, and any HP drain used up its 15 min cooldown ([#15](https://github.com/Aqru/gcsim/pull/15))
- **Chasca** C4 gave energy for Anemo shells too ([#17](https://github.com/Aqru/gcsim/pull/17)); C6 triggered on shells 4–6 ([#30](https://github.com/Aqru/gcsim/pull/30)) and stopped the sim with an error with the instant charge ([#122](https://github.com/Aqru/gcsim/pull/122))
- **Chongyun** C4 gave 2 energy → 1 ([#6](https://github.com/Aqru/gcsim/pull/6))
- **Collei** A4 stopped extending the Burst after the first three times in a fight ([#25](https://github.com/Aqru/gcsim/pull/25))
- **Columbina** C4 gave its energy five times per Lunar-Bloom trigger, and its bonus to one hit of five ([#26](https://github.com/Aqru/gcsim/pull/26))
- **Cyno** C2 cleared the wrong stacks on Burst ([#27](https://github.com/Aqru/gcsim/pull/27)) and was checked as C1 ([#122](https://github.com/Aqru/gcsim/pull/122)); C4 gave energy outside the Burst ([#17](https://github.com/Aqru/gcsim/pull/17))
- **Dahlia** C6 cooldown was used up by any HP drain without a revive ([#15](https://github.com/Aqru/gcsim/pull/15)); the Charged Attack counted as a Normal Attack ([#40](https://github.com/Aqru/gcsim/pull/40))
- **Diluc** C6 counted enemies instead of attacks ([#28](https://github.com/Aqru/gcsim/pull/28))
- **Durin** dark Skill: all three hits had the multiplier of the third ([#136](https://github.com/Aqru/gcsim/pull/136)); the Charged Attack counted as a Normal Attack ([#40](https://github.com/Aqru/gcsim/pull/40))
- **Emilie** Scents came every 2.5s → 2s ([#32](https://github.com/Aqru/gcsim/pull/32))
- **Escoffier** C4 extra healing was ×1.72 → ×2 ([#16](https://github.com/Aqru/gcsim/pull/16))
- **Eula** A4 stack had no timer and was lost; C4 buffed the first Burst hit instead of the Lightfall Sword ([#31](https://github.com/Aqru/gcsim/pull/31))
- **Flins** Charged Attack in the Skill used the Normal Attack level *(also in the original)* ([#2](https://github.com/Aqru/gcsim/pull/2))
- **Freminet** Level 4 Shattering Pressure gave 2 particles → 1 ([#18](https://github.com/Aqru/gcsim/pull/18)); it still worked after the Pers Timer ran out ([#44](https://github.com/Aqru/gcsim/pull/44))
- **Ganyu** C1 lasted 5s → 6s ([#4](https://github.com/Aqru/gcsim/pull/4))
- **Heizou** Skill always gave 2 particles, also with 2 or more stacks ([#18](https://github.com/Aqru/gcsim/pull/18)); C4 gave energy without a Windmuster Iris ([#17](https://github.com/Aqru/gcsim/pull/17))
- **Hu Tao** C4 needed C5 ([#3](https://github.com/Aqru/gcsim/pull/3))
- **Iansan** C2 buffed off-field characters ([#8](https://github.com/Aqru/gcsim/pull/8)); Swift Stormflight used the Skill level. By MaycelP, from the original gcsim *(also in the original)* ([#139](https://github.com/Aqru/gcsim/pull/139))
- **Ifa** C2 gave 3 points per Nightsoul point → 4; A1 Stellar Swirl bonus 0.2% → 0.24% per point ([#24](https://github.com/Aqru/gcsim/pull/24))
- **Illuga** A1 CRIT bonus for Lunar-Crystallize was always on; C1 did not trigger on Pyro Crystallize ([#10](https://github.com/Aqru/gcsim/pull/10))
- **Ineffa** C4 had no cooldown ([#7](https://github.com/Aqru/gcsim/pull/7))
- **Jahoda** Burst robots dealt 0 damage without a Pyro teammate; a C1 bounce could lose its element ([#9](https://github.com/Aqru/gcsim/pull/9))
- **Kazuha** C4 energy was missing ([#48](https://github.com/Aqru/gcsim/pull/48))
- **Kinich** A4 stacks never expired ([#19](https://github.com/Aqru/gcsim/pull/19))
- **Kirara** A1 stacks were kept after the shield ([#43](https://github.com/Aqru/gcsim/pull/43))
- **Klee** Hexerei upgrades (Explosive Sparks, Boom Badges, constellations) were missing ([#142](https://github.com/Aqru/gcsim/pull/142)); `hexerei=0` plays her without them ([#122](https://github.com/Aqru/gcsim/pull/122))
- **Kokomi** C6 lasted 8s → 4s ([#4](https://github.com/Aqru/gcsim/pull/4))
- **Lauma** C4 gave 5 energy → 4 ([#6](https://github.com/Aqru/gcsim/pull/6)); the Spirit Envoy form cost no stamina ([#49](https://github.com/Aqru/gcsim/pull/49))
- **Lisa** C4 lost its first arc against 3 or more targets ([#33](https://github.com/Aqru/gcsim/pull/33))
- **Lyney** C2 did not work when he starts on field, and `c2_stacks` was ignored ([#37](https://github.com/Aqru/gcsim/pull/37))
- **Mavuika** C1 lasted 10s → 8s; C6 ring dealt 400% → 500% ([#5](https://github.com/Aqru/gcsim/pull/5)); Normal Attacks on the bike used the Normal Attack level instead of the Skill level. By MaycelP, from the original gcsim *(also in the original)* ([#139](https://github.com/Aqru/gcsim/pull/139))
- **Mizuki** C6 gave at least 20% CRIT Rate and 80% CRIT DMG instead of at most ([#1](https://github.com/Aqru/gcsim/pull/1))
- **Mualani** A4 stacks never expired ([#19](https://github.com/Aqru/gcsim/pull/19)); C1 buffed any bite, not only Sharky's Surging Bite ([#29](https://github.com/Aqru/gcsim/pull/29))
- **Neuvillette** A4 was 0 until his HP changed for the first time ([#137](https://github.com/Aqru/gcsim/pull/137))
- **Ororon** A1 hit nobody with 4 or more enemies in range, and its trigger limit was not reset by the next Skill ([#11](https://github.com/Aqru/gcsim/pull/11))
- **Prune** team ATK buff did not trigger on Stellar Swirl ([#38](https://github.com/Aqru/gcsim/pull/38))
- **Razor** C6 CRIT buff worked at C0 ([#3](https://github.com/Aqru/gcsim/pull/3)); Surge of Lightning triggered outside the Burst ([#41](https://github.com/Aqru/gcsim/pull/41))
- **Sandrone** A1 needed 5 Decoding Power → 50 ([#36](https://github.com/Aqru/gcsim/pull/36))
- **Sayu** Burst lost its last tick: 6 → 7 ([#45](https://github.com/Aqru/gcsim/pull/45))
- **Sigewinne** Burst used the Normal Attack level *(also in the original)* ([#2](https://github.com/Aqru/gcsim/pull/2))
- **Thoma** A1 shield strength never worked ([#14](https://github.com/Aqru/gcsim/pull/14))
- **Traveler (Anemo)** Burst multipliers were wrong: 37.6% → 80.8% per tick at level 1. By Charlie-Zheng, from the original gcsim *(also in the original)* ([#138](https://github.com/Aqru/gcsim/pull/138)); absorbed Burst damage had no ICD ([#21](https://github.com/Aqru/gcsim/pull/21)); A1 was infusable ([#20](https://github.com/Aqru/gcsim/pull/20))
- **Traveler (Electro)** three blades made 3 particles → 1 ([#18](https://github.com/Aqru/gcsim/pull/18))
- **Traveler (Geo)** Charged Attack: Rockfell was missing ([#51](https://github.com/Aqru/gcsim/pull/51)); A4 was infusable ([#20](https://github.com/Aqru/gcsim/pull/20))
- **Traveler (Hydro)** A4 bonus went to the next Skill, and `hold_ticks` was ignored ([#22](https://github.com/Aqru/gcsim/pull/22)); Suffusion cost 4% of current HP → of Max HP ([#23](https://github.com/Aqru/gcsim/pull/23))
- **Varesa** crash on a Skill right after the Fiery Passion plunge ([#12](https://github.com/Aqru/gcsim/pull/12))
- **Venti** high plunge worked after a tap Skill and failed after a hold ([#34](https://github.com/Aqru/gcsim/pull/34))
- **Xianyun** C4 healed for 0 ([#16](https://github.com/Aqru/gcsim/pull/16)); C2 buff was shared between parallel sims *(also in the original)* ([#135](https://github.com/Aqru/gcsim/pull/135))
- **Xinyan** the level 1 shield overwrote level 2 and 3 ([#35](https://github.com/Aqru/gcsim/pull/35))
- **Yaoyao** Burst radishes healed only inside the explosion ([#16](https://github.com/Aqru/gcsim/pull/16)); a radish landing after the Burst kept Burst damage ([#50](https://github.com/Aqru/gcsim/pull/50))
- **Yelan** `burst[travel=N]` leaked into the next sims of the same process *(also in the original)* ([#135](https://github.com/Aqru/gcsim/pull/135))
- **Yoimiya** A4 counted expired A1 stacks ([#19](https://github.com/Aqru/gcsim/pull/19)); the C6 arrow was snapshot too early for Slingshot and Amos' Bow ([#87](https://github.com/Aqru/gcsim/pull/87))
- **Zhongli** A1 shield strength never worked ([#14](https://github.com/Aqru/gcsim/pull/14)); at C1 both steles shared one snapshot ([#46](https://github.com/Aqru/gcsim/pull/46))

### Weapon and artifact fixes

Damage, healing and stacks:

- **Sturdy Bone** refinements gave 52–212% of ATK → 16–32%, and only flat ATK was counted ([#52](https://github.com/Aqru/gcsim/pull/52))
- **Eye of Perception** bolt dealt 63% → 240% at R1, had no 50% roll and hit 5 times → 4 ([#53](https://github.com/Aqru/gcsim/pull/53))
- **Prototype Starglitter** gave ATK instead of Normal and Charged Attack DMG ([#59](https://github.com/Aqru/gcsim/pull/59))
- **The Viridescent Hunt** hit 9 times → 8 ([#83](https://github.com/Aqru/gcsim/pull/83))
- **Halberd** hit one enemy per swing ([#78](https://github.com/Aqru/gcsim/pull/78))
- **Fractured Halo** buff did not reach characters after the holder in the team ([#58](https://github.com/Aqru/gcsim/pull/58))
- **Skyward Pride** blades had no cooldown ([#79](https://github.com/Aqru/gcsim/pull/79))
- **Dragonspine Spear, Frostbearer, Snow-Tombed Starsilver** took the Cryo multiplier from the enemy that was hit, for all enemies ([#80](https://github.com/Aqru/gcsim/pull/80))
- **Flowing Purity** counted the same Bond of Life twice ([#100](https://github.com/Aqru/gcsim/pull/100))
- **Talking Stick** passive was missing ([#67](https://github.com/Aqru/gcsim/pull/67))
- **Magic Guide** also worked against Cryo ([#65](https://github.com/Aqru/gcsim/pull/65))
- **Gambler** 2pc ignored hold Skills; **Flower of Paradise Lost** counted reactions on gadgets ([#61](https://github.com/Aqru/gcsim/pull/61))
- **Ocean-Hued Clam** collected healing while there was no foam ([#75](https://github.com/Aqru/gcsim/pull/75))
- **Recurve Bow, White Iron Greatsword, Otherworldly Story, Traveler's Handy Sword** healed the first character of the team instead of the holder, and the last two healed once per batch of particles; **Frostbreath** gave energy to its holder ([#95](https://github.com/Aqru/gcsim/pull/95))
- **Master Key, Snare Hook, Serenity's Call, Starsealed Edict** did not trigger on Hyperbloom and Burgeon ([#99](https://github.com/Aqru/gcsim/pull/99))
- **Obsidian Codex** 2pc bonus was snapshot and stayed after a swap ([#89](https://github.com/Aqru/gcsim/pull/89)); **Ring of Yaxche** fixed Max HP at the cast ([#102](https://github.com/Aqru/gcsim/pull/102))
- **Thundering Pulse** ATK ([#85](https://github.com/Aqru/gcsim/pull/85)) and **Berserker** 4pc CRIT Rate ([#96](https://github.com/Aqru/gcsim/pull/96)) were attack bonuses, so effects that read the stats did not see them
- **Primordial Jade Cutter, Engulfing Lightning** extra ATK was counted by Ascendant Gleam ([#88](https://github.com/Aqru/gcsim/pull/88))
- **Wandering Evenstar, Makhaira Aquamarine, Xiphos' Moonlight**: the first buff missed the EM of artifact sets ([#101](https://github.com/Aqru/gcsim/pull/101))

Triggers that fired for the wrong character or hit:

- **Serpent Spine, The Bell, Vermillion Hereafter** reacted to HP loss of teammates ([#57](https://github.com/Aqru/gcsim/pull/57))
- **Crimson Moon's Semblance** triggered on Charged Attacks of teammates ([#55](https://github.com/Aqru/gcsim/pull/55))
- **Vivid Notions** triggered on actions of teammates ([#69](https://github.com/Aqru/gcsim/pull/69))
- **Archaic Petra** 4pc triggered on Lunar-Crystallize of teammates ([#56](https://github.com/Aqru/gcsim/pull/56))
- **Uraku Misugiri** triggered on off-field Geo DMG ([#90](https://github.com/Aqru/gcsim/pull/90))
- **Blizzard Strayer, Whitelake Frostfeather** gave their bonus to other characters in the same reaction ([#62](https://github.com/Aqru/gcsim/pull/62)); the Frostfeather refund did not need its 3 stacks ([#63](https://github.com/Aqru/gcsim/pull/63))
- **Bloodstained Chivalry, Wine and Song** cut stamina costs of the whole team ([#64](https://github.com/Aqru/gcsim/pull/64))
- **Ballad of the Boundless Blue** got stacks from Skill and Burst hits ([#68](https://github.com/Aqru/gcsim/pull/68))
- **Silvershower Heartstrings** got a stack from any heal ([#54](https://github.com/Aqru/gcsim/pull/54))
- **Slingshot** buffed one melee hit of Tartaglia ([#60](https://github.com/Aqru/gcsim/pull/60))
- **Cloudforged** did not see the energy spent on a Burst ([#66](https://github.com/Aqru/gcsim/pull/66))
- **Scarlet Proof, Hunter's Path, Toukabou Shigure** triggered while the holder was off field ([#123](https://github.com/Aqru/gcsim/pull/123))

Two holders in one team:

- **Angelos' Heptades, Nightweaver's Looking Glass, Vermillion Hereafter** ([#70](https://github.com/Aqru/gcsim/pull/70))
- **Scholar, Song of Days Past, Starcaller's Watch** ([#71](https://github.com/Aqru/gcsim/pull/71))
- **Prototype Amber, The Exile** ([#72](https://github.com/Aqru/gcsim/pull/72))
- **Breezeborne Refrain** ([#123](https://github.com/Aqru/gcsim/pull/123))

Timers and cooldowns:

- **Sacrificer's Staff** lasted 5s → 6s ([#60](https://github.com/Aqru/gcsim/pull/60))
- **Nighttime Whispers** Moondrift and shield checks ([#73](https://github.com/Aqru/gcsim/pull/73))
- **Daybreak Chronicles** stacks: cooldown, decay, Hexerei ([#74](https://github.com/Aqru/gcsim/pull/74))
- **Disaster and Remorse** buffs did not come back after they ran out ([#76](https://github.com/Aqru/gcsim/pull/76))
- **Gest of the Mighty Wolf** got one stack per enemy ([#77](https://github.com/Aqru/gcsim/pull/77))
- **Cinnabar Spindle** came every 1.6s → 1.5s ([#81](https://github.com/Aqru/gcsim/pull/81))
- **Mitternachts Waltz** ignored a hit on the next frame ([#82](https://github.com/Aqru/gcsim/pull/82))
- **Hymn of the Maelstrom** stacks have their own timers ([#84](https://github.com/Aqru/gcsim/pull/84))
- **Unfinished Reverie** changed every 1.5s → 1s, search radius 8 → 10 ([#86](https://github.com/Aqru/gcsim/pull/86))
- **Angelos' Heptades** off-field buff needs 2 Hexerei characters ([#91](https://github.com/Aqru/gcsim/pull/91))
- **Serpent Spine** stack timer restarts on a hit ([#92](https://github.com/Aqru/gcsim/pull/92))
- **Alley Hunter** lost its first stacks 1s early; a holder who starts on field kept the starting stacks of Alley Hunter and the buff of **Sacrificial Jade** all fight ([#93](https://github.com/Aqru/gcsim/pull/93))
- **Amenoma Kageuchi** seeds share one timer, energy comes after 3s → 2s ([#94](https://github.com/Aqru/gcsim/pull/94))
- **Calamity Queller** got stacks twice as fast after a second Skill ([#97](https://github.com/Aqru/gcsim/pull/97))
- **Deathmatch** lost its enemy count on a swap ([#98](https://github.com/Aqru/gcsim/pull/98))
- **Flower-Wreathed Feathers** stacks grow with the time in Aiming Mode; **Athame Artis** buffs the active character on every hit; **Sacrificial** weapons waste their trigger while the Skill is ready ([#123](https://github.com/Aqru/gcsim/pull/123))

Changed defaults ([#123](https://github.com/Aqru/gcsim/pull/123)): leaves of **Forest Regalia, Sapwood Blade, Moonpiercer** are picked up after 2s (`pickup_delay=0`: never); passives of **Predator** and **Sword of Descension** are off unless `passive=1`.

### New characters and weapons

Multipliers are checked against the 7.3 game data. **Animation frames are not verified**, except Anastasya's Normal Attacks.

- Anastasya, Silverdawn, Epochal Advent ([#109](https://github.com/Aqru/gcsim/pull/109)); her Normal Attack frames were measured in the game ([#134](https://github.com/Aqru/gcsim/pull/134))
- Danica, Torrents of Spring ([#110](https://github.com/Aqru/gcsim/pull/110))
- Mitya ([#112](https://github.com/Aqru/gcsim/pull/112), [#111](https://github.com/Aqru/gcsim/pull/111))
- Vesna ([#113](https://github.com/Aqru/gcsim/pull/113))
- Lohen ([#114](https://github.com/Aqru/gcsim/pull/114))
- Valeriy ([#116](https://github.com/Aqru/gcsim/pull/116))
- Empyrean Sojourn ([#119](https://github.com/Aqru/gcsim/pull/119))
- Kachina ([#117](https://github.com/Aqru/gcsim/pull/117)) and Nefer ([#118](https://github.com/Aqru/gcsim/pull/118)), based on open pull requests of the original gcsim

All but the last line are ported from [`KQM-git/kqmsim`](https://github.com/KQM-git/kqmsim) (AGPL-3.0) and reworked. The engine hooks they need are in ([#108](https://github.com/Aqru/gcsim/pull/108)).

### New options

Without them nothing changes. `+params=[...]` goes on a character.

- `react_lunarcharged=50` and others: reaction DMG bonus in percent ([#104](https://github.com/Aqru/gcsim/pull/104)), `react_superconduct` ([#143](https://github.com/Aqru/gcsim/pull/143))
- `abyss_shock*`, `abyss_dmg_*`, `abyss_cdr`: Spiral Abyss shockwaves, DMG bonus by attack type, cooldown reduction ([#106](https://github.com/Aqru/gcsim/pull/106)); `abyss_shock_on_shielded`, `abyss_swirl`: effects of the 7.3 Abyss ([#143](https://github.com/Aqru/gcsim/pull/143))
- `theater_vaporize`, `theater_crystal_*`: Imaginarium Theater blessings ([#115](https://github.com/Aqru/gcsim/pull/115))
- `options late_decision=true;`: the script picks the next action when it can really start, not when the queue opens ([#105](https://github.com/Aqru/gcsim/pull/105))
- `GCSIM_DECISION_TRACE=<file>`: one JSON line per decision of the script ([#107](https://github.com/Aqru/gcsim/pull/107))
- `Core.Tape`: a Go hook that sees every damage calculation ([#121](https://github.com/Aqru/gcsim/pull/121))

### Different on purpose

- **Mavuika**'s first Charged Attack hit on the bike stays on frame 35. The original moved it to 34, and 49 of 398 existing team rotations lost more than 3% ([#120](https://github.com/Aqru/gcsim/pull/120))

<!-- Merged, but nothing to list: 103, 130, 147 -->

# Overview

gcsim is a Monte Carlo simulation tool used to model Genshin Impact's combat. The user can input a set of characters, targets, options, and actions to perform, and then gcsim executes these actions. It outputs a variety of results, such as mean DPS and the DPS distribution across iterations. The user can also scroll through a sample of 1 iteration, which comprehensively lists every action, damage instance, reactions, buffs, etc. frame by frame.

# Getting Started

Primary usage of gcsim is through the webapp: [https://gcsim.app](https://gcsim.app). You also can download the latest build and run it as a CLI [here](https://github.com/genshinsim/gcsim/releases). Our [docs](https://docs.gcsim.app/guides/building_a_simulation_basic_tutorial) explain how to write and understand configs.

Any issues or questions can be shared on our [Discord](https://discord.gg/m7jvjdxx7q), where experienced users can take a look.

## Project Status

The project is entirely volunteer driven and under constant development as Genshin Impact is a live service game. A large majority of units, items, and game mechanics have been implemented, however there are limitations described in our [issues](https://github.com/genshinsim/gcsim/issues?q=is%3Aopen+is%3Aissue). Additionally, manpower is limited to provide timely releases especially as 5.8+ units require significant changes to the codebase to support.

## Contributing

Here are a few ways to help improve the quality of gcsim:
- Record exhaustive frame counts of new unit actions, methodology detailed [here](https://docs.gcsim.app/mechanics/frames/).
- Validate gameplay and sim results, ensure the sim can reproduce damage calculations, reactions, and buff uptimes faithfully.
- Build action lists aka "rotations" for any team composition and submit them to our [Config Database](https://simpact.app/) via [Discord](https://discord.gg/m7jvjdxx7q).
- Use gcsim for gear, rotation, and team comparisons, while scrutinizing both expected and unexpected results. This is the best way potential issues can be spotted.

gcsim is always looking for volunteers and developers. If you would like to contribute, please inquire on our [Discord](https://discord.gg/m7jvjdxx7q) and look at the [contributing guidelines](CONTRIBUTING.md).
