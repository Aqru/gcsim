"""teams.py <seed> <n> <out.json.gz>: random teams of the ported characters, their gear, constellations and scripts.

Environment: NEW="mavuika yelan" puts one or more of these into every team, GEAR="set1 set2" limits the sets, WEAPONS="w1 w2" the weapons of their classes,
SCRIPTS=file is a JSON list of rotations (config text from `active` on): half of the teams play one of them, on random gear."""
import random,sys,json,gzip
R=random.Random(int(sys.argv[1]))
W=dict(spear="blackcliffpole thecatch dialoguesofthedesertsages favoniuslance songofthevigil dragonsbane skywardspine crimsonmoonssemblance blacktassel missivewindspear halberd whitetassel deathmatch balladofthefjords dragonspinespear footprintoftherainbow vortexvanquisher symphonistofscents fracturedhalo frostbreath sacrificersstaff prospectorsshovel".split(),
 catalyst="emeraldorb waveridingwhirl thewidsith tomeoftheeternalflow sacrificialfragments thrillingtalesofdragonslayers skywardatlas starsealededict athousandfloatingdreams hymnofthemaelstrom angelosheptades cashflowsupervision lostprayertothesacredwinds wanderingevenstar wintersheavyheart sacrificialjade nocturnescurtaincall ashgravendrinkinghorn balladoftheboundlessblue blackcliffagate blackmarrowlantern clashofkings cranesechoingcall dawningfrost dodocotales echoesoftheheart etherlightspindlelute favoniuscodex flowingpurity frostbearer fruitoffulfillment hakushinring jadefallssplendor kagurasverity magicguide mappamare memoryofdust everlastingmoonglow nightweaverslookingglass oathsworneye otherworldlystory eyeofperception pocketgrimoire prototypeamber reliquaryoftruth ringofyaxche royalgrimoire solarpearl starcallerswatch sunnymorningsleepin surfsup tulaytullahsremembrance twinnephrite vividnotions wineandsong".split(),
 bow="rainbowserpentsrainbow thestringless sacrificialbow prototypecrescent favoniuswarbow skywardharp elegyfortheend silverdawn polarstar thedaybreakchronicles breezebornerefrain jadevista".split(),
 claymore="earthshaker serpentspine favoniusgreatsword ateaspoonoftranscendence skywardpride torrentsofspring songofbrokenpines wolfsgravestone gestofthemightywolf athousandblazingsuns verdict forgedbythegoldenmelody makhairaaquamarine tidalshadow".split(),
 sword="ironsting freedomsworn coolsteel sturdybone toukaboushigure sacrificialsword thealleyflash wolffang favoniussword finaleofthedeep mistsplitterreforged theblacksword whitelakefrostfeather summitshaper keyofkhajnisut peakpatrolsong urakumisugiri aquilafavonia azurelight newbough fluteofezpitzal absolution amenomakageuchi athameartis beyondthechrysalis blackclifflongsword calamityofeshu cinnabarspindle darkironsword thedockhandsassistant emberwell exaiphanesblade festeringdesire filletblade fleuvecendreferryman theflute lightoffoliarincision harangeppakufutsu harbingerofdawn hereticsmoltenblade kagotsurubeisshin lightbearingmoonshard lionsroar moonweaversdawn primordialjadecutter prototyperancour royallongsword sapwoodblade serenityscall silverlight silversword skyridersword skywardblade splendoroftranquilwaters swordofdescension swordofnarzissenkreuz travelershandysword xiphosmoonlight".split())
for k,v in dict(bow="alleyhunter amosbow aquasimulacra astralvulturescrimsonplumage blackcliffwarbow chainbreaker cloudforged compoundbow covenantoffrostandsnow endoftheline thefirstgreatmagic flowerwreathedfeathers goldenfrostboundoath hamayumi silvershowerheartstrings hunterspath ibispiercer kingssquire messenger mitternachtswaltz mouunsmoon predator rangegauge ravenbow recurvebow royalbow rust scionoftheblazingsun seasonedhuntersbow sequenceofsolitude sharpshootersoath slingshot snarehook songofstillness thunderingpulse fadingtwilight theviridescenthunt windblumeode",
 claymore="akuoumaru beaconofthereedsea thebell blackcliffslasher bladeofatonement bloodtaintedgreatsword debateclub fangofthemountainking ferrousshadow flameforgedinsight forestregalia fruitfulhook lithicblade mailedflower masterkey katsuragikirinagamasa oldmercspal portablepowersaw prototypearchaic rainslasher redhornstonethresher royalgreatsword sacrificialgreatsword luxurioussealord skyridergreatsword snowtombedstarsilver talkingstick ultimateoverlordsmegamagicsword theunforged whiteblind whiteirongreatsword",
 spear="bloodsoakedruins calamityqueller crescentpike disasterandremorse engulfinglightning staffofhoma ironpoint kitaincrossspear lithicspear lumidouceelegy moonpiercer mountainbracingbolt primordialjadewingedspear prospectorsdrill prototypestarglitter rightfulreward royalspear staffofthescarletsands tamayurateinoohanashi wavebreakersfin").items(): W[k]+=v.split()
C=dict(sayu="claymore",faruzan="bow",gorou="bow",klee="catalyst",razor="claymore",layla="sword",alyosha="spear",yelan="bow",nahida="catalyst",durin="sword",furina="sword",hutao="spear",xingqiu="sword",
 lisa="catalyst",lynette="sword",kirara="sword",mika="spear",raidenshogun="spear",xiangling="spear",bennett="sword",qiqi="sword",yaemiko="catalyst",odette="sword",sandrone="claymore",fischl="bow",arlecchino="spear",kazuha="sword",neuvillette="catalyst",ayaka="sword",zhongli="spear",mona="catalyst",ororon="bow",chevreuse="spear",sucrose="catalyst",diona="bow",noelle="claymore",kokomi="catalyst",ganyu="bow",dori="claymore",shenhe="spear",mavuika="claymore",barbara="catalyst",jean="sword",keqing="sword",kujousara="bow",diluc="claymore",thoma="spear",yanfei="catalyst",tighnari="bow",rosaria="spear",kukishinobu="sword",yumemizukimizuki="catalyst",luminecryo="sword",aethercryo="sword",dehya="claymore",gaming="claymore",danica="claymore",mitya="catalyst",anastasya="bow",vodyanitsa="catalyst",nicole="catalyst",escoffier="spear",wriothesley="catalyst",illuga="spear",navia="claymore",candace="spear",xinyan="claymore",kaeya="sword",beidou="claymore",kaveh="claymore",yunjin="spear",shikanoinheizou="catalyst")
import os
NEW=os.environ.get("NEW","").split()
S="nymphsdream silkenmoonsserenade gladiatorsfinale paleflame marechausseehunter archaicpetra noblesseoblige nightoftheskysunveiling emblemofseveredfate heartofthefurnace tenacityofthemillelith disenchantmentindeepshadow fragmentofharmonicwhimsy unfinishedreverie goldentroupe viridescentvenerer deepwoodmemories echoesofanoffering obsidiancodex scrolloftheheroofcindercity blizzardstrayer shimenawasreminiscence instructor maidenbeloved scholar wandererstroupe thunderingfury theexile oceanhuedclam adaycarvedfromrisingwinds berserker crimsonwitchofflames desertpavilionchronicle heartofdepth gildeddreams aubadeofmorningstarandmoon flowerofparadiselost thundersoother lavawalker vourukashasglow vermillionhereafter scarletproof nighttimewhispersintheechoingwoods epochaladvent songofdayspast huskofopulentdreams finaleofthedeepgalleries retracingbolide bloodstainedchivalry longnightsoath celestialgift empyreansojourn martialartist braveheart defenderswill resolutionofsojourner gambler".split()
if os.environ.get("GEAR"):
    S=S[23:] if os.environ["GEAR"]=="1" else os.environ["GEAR"].split()
    W={k:[x for x in v if x in "emeraldorb earthshaker ironsting halberd whitetassel deathmatch balladofthefjords dragonspinespear footprintoftherainbow skywardatlas favoniuswarbow skywardharp skywardpride theblacksword".split()] for k,v in W.items()}
if os.environ.get("WEAPONS"):
    W={k:[x for x in v if x in os.environ["WEAPONS"].split()] or v for k,v in W.items()}
HOLD=dict(sayu=["[short_hold=1]","[hold=1]","[hold=30]","[hold=200]","[hold=600]"],razor=["[hold=1]"],klee=["[bounce=3]","[bounce=2,mine=4]","[mine=0]","[mine_delay=60]","[release=0]","[bounce=0,mine=8,mine_delay=400]"],shikanoinheizou=["[hold=1]"],yunjin=["[hold=1]","[hold=1]","[hold=2]","[perfect=1]"],beidou=["[counter=1]","[counter=2]"],candace=["[hold=1]","[hold=1]","[perfect=1]"],lynette=["[hold=1]","[hold=60]","[hold=200]"],kirara=["[short_hold=1]","[hold=100]","[hold=700]","[hold=1]"],mika=["[hold=1]"],lisa=["[hold=1]","[hold=1]","[hold=2]"],navia=["[hold=1]","[hold=30]","[hold=90]","[hold=300]"],illuga=["[hold=1]"],escoffier=["[travel=1]","[travel=20]"],anastasya=["[hold=1]"],mitya=["[hold=1]"],yumemizukimizuki=["[travel=5]","[skip_ticks=2]","[travel=130,skip_ticks=1]"],luminecryo=["[travel=3]"],aethercryo=["[travel=20]"],rosaria=["[nobehind=1]"],jean=["[hold=1]","[hold=60]","[hold=90]"],tighnari=["[travel=12]"],mavuika=["[hold=1]"],diona=["[hold=1]","[hold=1]","[travel=15]"],dori=["[travel=20]"],shenhe=["[hold=1]"],zhongli=["[hold=1]","[hold=1]","[hold_nostele=1]"],mona=["[hold=1]"],ororon=["[travel=5]"],chevreuse=["[hold=1]","[hold=1]","[hold=40]"],kazuha=["[hold=1]","[glide_cancel=1]","[hold=1,glide_cancel=1]"],odette=["[hold=1]"],sandrone=["[travel=3]"],alyosha=["[hold=1]"],nahida=["[hold=1]","[hold=60]","[hold=300]"],bennett=["[hold=1]","[hold=2]","[hold_c4=1]"])
UPGRADES=dict(hexerei="klee razor fischl mona sucrose nicole durin".split(),revelation="diona yumemizukimizuki qiqi wriothesley yaemiko".split())
def params(c):
    o=[]
    up=[u+"=%d"%R.choice([0,0,0,1]) for u,cs in UPGRADES.items() if c in cs and R.random()<.5]
    if R.random()<.15: o.append("start_energy=%d"%R.choice([0,0,0,20,60,100,300]))
    if R.random()<.2: o+=["abyss_dmg_%s=%d"%(x,R.choice([10,20,35,75])) for x in R.sample(["normal","skill","burst"],R.randint(1,3))]
    if R.random()<.1: o.append("abyss_cdr=%d"%R.choice([10,15,30]))
    if R.random()<.15: o+=["react_%s=%d"%(x,R.choice([20,50,200])) for x in R.sample(["superconduct","stellar","stellarconduct","stellarswirl","lunar"],R.randint(1,2))]
    if R.random()<.1: o.append("abyss_shock=%d,abyss_shock_stacks=%d,abyss_shock_cd=%d,abyss_shock_gap=%d"%(R.choice([36171,65108]),R.choice([1,1,3,6]),R.choice([60,180,360]),R.choice([0,6]))+"".join(",abyss_shock_on_%s=1"%x for x in R.sample(["shielded","superconduct","stellarconduct","stellarswirl"],R.randint(1,3))))
    if R.random()<.1: o.append("abyss_swirl=75,abyss_swirl_dur=%d"%R.choice([120,240]))
    if R.random()<.07: o.append("theater_vaporize=25,theater_vaporize_sec=%d"%R.choice([3,6]))
    if R.random()<.1: e=R.choice("pyro hydro electro cryo".split()); o.append("theater_crystal_%s=20,theater_crystal_%s_sec=%d,theater_crystal_%s_pick=%d"%(e,e,R.choice([5,10]),e,R.choice([0,3,8])))
    o=(o if SEASON else [])+up
    return " +params=[%s]"%",".join(o) if o else ""
def char(c):
    L=R.choice([1,20,40,50,60,70,80,90]); M=R.choice([m for m in(20,40,50,60,70,80,90) if m>=L][:2])
    o=[f"{c} char lvl={L}/{M} cons={R.choice([0,1,2,3,4,5,6,6])} talent={R.randint(1,10)},{R.randint(1,10)},{R.randint(1,10)}{R.choice(['']*6+[' start_hp%%=%d'%R.choice([1,20,35,50,70])])}{params(c)};",
       f'{c} add weapon="{R.choice(W[C[c]])}" refine={R.randint(1,5)} lvl={R.choice(["1/20","20/40","50/60","70/70","80/90"]+["90/90"]*5)};'.replace('serpentspine"','serpentspine" +params=[stacks=%d]'%R.randint(0,5)).replace('sacrificialjade"','sacrificialjade" +params=[stacks=%d]'%R.randint(0,1)).replace('sapwoodblade"','sapwoodblade"'+R.choice(['',' +params=[pickup_delay=%d]'%R.choice([0,1,60])])).replace('swordofdescension"','swordofdescension"'+R.choice(['',' +params=[passive=1]',' +params=[passive=1]'])).replace('exaiphanesblade"','exaiphanesblade"'+R.choice(['',' +params=[elements=%d]'%R.randint(0,9)])).replace('narzissenkreuz"','narzissenkreuz"'+R.choice(['',' +params=[arkhe=%d]'%R.randint(0,1)])).replace('goldenmelody"','goldenmelody" +params=[buff_type=%d]'%R.randint(0,3)).replace('alleyhunter"','alleyhunter" +params=[stacks=%d]'%R.randint(0,12)).replace('"predator"','"predator" +params=[passive=%d]'%R.randint(0,1)).replace('magicsword"','magicsword" +params=[melusines=%d]'%R.randint(0,8)).replace('forestregalia"','forestregalia" +params=[pickup_delay=%d]'%R.choice([0,1,120])).replace('"moonpiercer"','"moonpiercer" +params=[pickup_delay=%d]'%R.choice([0,60]))]
    if R.random()<.7: o.append(f'{c} add set="{R.choice(S)}" count=4;')
    elif R.random()<.8: o+= [f'{c} add set="{x}" count=2;' for x in R.sample(S,2)]
    st=["atk=311","hp=4780"]
    for k,m in [("atk%",1),("cr",.8),("cd",1.6),("em",400),("er",1.5),("hp%",1.2),("def%",.6),("pyro%",.466),("hydro%",.466),("electro%",.466),("dendro%",.466),("phys%",.583),("cryo%",.466),("anemo%",.466),("geo%",.466),("heal",.359)]:
        if R.random()<.55: st.append(f"{k}={R.random()*m:.3f}")
    o.append(f"{c} add stats {' '.join(st)};")
    return o
def act(c):
    x=R.random()
    if R.random()<.06 and c in TRAVEL: return f"attack[travel={R.randint(0,20)}]"
    if R.random()<.05 and c=="hutao": return f"skill, attack:{R.randint(1,6)}, charge, "+R.choice(["dash","jump","attack","burst","charge","skill"])
    if R.random()<.03 and c not in("wriothesley","ayaka"): return R.choice(["dash, attack","attack:%d, jump"%R.randint(1,5),"dash, skill","dash, dash","jump, dash","skill, dash","attack:%d, skill"%R.randint(1,5)])
    if x<.25 and c=="gaming": return R.choice(["skill","dash","jump","burst"])+", "+R.choice(["low_plunge","high_plunge"]) if R.random()<.02 else "skill, "+R.choice(["low_plunge","low_plunge","high_plunge","low_plunge[man_chai_delay=%d]"%R.randint(1,150),"low_plunge[collision=1]"])
    if .27<=x<.5 and c=="gaming" and R.random()<.3: return "burst[man_chai_delay=%d]"%R.randint(1,150)
    if .5<=x and c=="dehya" and R.random()<.4: return R.choice(["dash, jump","attack:2, dash, jump","skill, skill","attack:4, dash","jump"])
    if x<.12 and c=="kazuha": return R.choice(["skill, high_plunge","skill[hold=1], high_plunge","skill, high_plunge[collision=1]","skill[hold=1], high_plunge[collision=1]"])
    if .75<=x<.87 and c=="ayaka" and R.random()<.93: x=.6
    if .75<=x<.87 and c in('sayu','razor','navia','noelle','dori','diluc','dehya','gaming','xinyan','beidou','kaveh'): x=.6
    if c=="anastasya" and .5<=x<.94: return R.choice(["skill[hold=1], attack:5","skill[hold=1], burst, attack:5, attack:5","skill, burst","attack:5","dash","attack[travel=%d]"%R.randint(1,30),"burst","dash, jump","skill[hold=1], skill"]+(["aim","aim[hold=0]","aim[weakspot=1]","skill[unseal=%d]"%R.randint(1,4)] if R.random()<.15 else []))
    if c=="wriothesley" and .5<=x<.94: return R.choice(["skill, attack:5","skill, attack:5, charge","attack:5, charge","attack:3, charge","attack:2, dash, attack:3","attack:3, skill, attack:3","attack:5, attack:5","attack, charge","burst"]+["charge"]*(R.random()<.05))
    if c=="mitya" and .5<=x<.87: return R.choice(["charge","attack:2, charge","charge, charge","attack:3","skill[hold=1], charge","skill[recast=1]","skill, skill[recast=1], charge","burst, charge" if R.random()<.2 else "charge"])
    if c=="danica" and .75<=x<.87: return R.choice(["attack[hold=1]","attack[hold=1], attack:3","skill, attack:4","attack:4, skill"])
    if x<.27: return "skill"+(R.choice(HOLD[c]) if c in HOLD and R.random()<.4 else "")
    if x<.5: return "burst"+("[travel=%d]"%R.randint(1,30) if c=="durin" and R.random()<.3 else "")
    if x<.75: return f"attack:{R.randint(1,6)}"
    if x<.87 and c=="neuvillette": return "charge"+R.choice(["","","[short=1]"]) if R.random()<.7 else f"charge[ticks={R.randint(1,20)}], "+R.choice(["dash","skill","jump"])
    if c=="mavuika" and .6<x<.94: return R.choice(["charge","charge, charge","charge, charge, charge[final=1]","charge[final=1]","charge[hold=%d]"%R.randint(1,60),"dash","dash[travel=%d]"%R.randint(1,26),"dash[collision=0]","dash, charge","attack:%d, charge"%R.randint(1,4)])
    if x<.87 and c=="arlecchino" and R.random()<.6: return R.choice(["charge","charge[early_cancel=1], dash","attack:2, charge"])
    if x<.87 and C[c]=="bow": return R.choice(["aim","aim[weakspot=1]","aim[hold=0]","aim[travel=%d]"%R.randint(1,30)]+(["aim[hold=2]","aim[wreath=20]","aim, aim, aim"] if c=="tighnari" else [])) if c!="yelan" else "aim"
    if x<.87 and c=="wriothesley": return "attack:5, charge"
    if x<.87: return "charge"+R.choice(["","","[frames=%d]"%R.randint(20,400),"[beams=%d]"%R.randint(1,3)]) if c=="sandrone" else f"attack:{R.randint(1,3)}, charge" if (C[c] in("sword","spear") or c=="shikanoinheizou") and c!="furina" else "charge"
    if x<.94: return "dash"
    return R.choice(["jump","attack, dash","jump, attack","walk","walk[f=%d], attack"%R.randint(1,40),"attack:2, walk"])
def line(c):
    a=[act(c) for _ in range(R.randint(1,4))]
    if c=="yumemizukimizuki": a=["walk" if x.startswith("walk") else x for x in a]
    # a burst that is not ready stops the fight until the energy comes: rare, but there
    s=" ".join(f"if .mitya.status.mitya-skill-recast {{ {c} {x}; }}" if x.startswith("skill[recast") and R.random()<.97 else f"if .{c}.burst.ready {{ {c} {x}; }}" if x[:5]=="burst" and R.random()<.95 else f"{c} {x};" for x in a)
    x=R.random()
    if x<.25: return f"if .{c}.{R.choice(['skill','burst'])}.ready {{ {s} }}"
    if x<.33: return f"if .{c}.skill.ready && .{c}.burst.ready {{ {s} }} else {{ {line(c)} }}"
    if x<.42: return f"delay({R.randint(1,40)}); {s}"
    if x<.47: return f"delay(randnorm() * 4 + 6); {s}"
    if x<.5 and c=="hutao": return f"if !(.hutao.status.paramita > 0) {{ {s} }}"
    return s
ST=['a4-stacks', 'alley-flash-lockout', 'alyosha-a4', 'alyosha-burst', 'alyosha-c1', 'alyosha-c1-icd', 'alyosha-c6', 'alyosha-hunters-mark', 'alyosha-hunters-precision', 'alyosha-particle-icd', 'alyosha-ssc', 'archaic-2pc', 'archaic-4pc', 'bennett-c2', 'bennett-field', 'bennett-fire-weapon', 'bennett-hold-particle-icd', 'bennett-press-particle-icd', 'blackcliff-stack-1', 'blackcliff-stack-2', 'blackcliff-stack-3', 'blood-blossom', 'c6-count', 'center-of-attention', 'confirmation-of-purity', 'denial-of-darkness', 'dialoguesofthedesertsages-icd', 'durin-a1-black', 'durin-a1-hook-on-dmg', 'durin-burst-black', 'durin-burst-white', 'durin-c1', 'durin-c1-black-hook', 'durin-c1-white-hook', 'durin-c2-hook-on-dmg', 'durin-c4', 'durin-c6', 'durin-essential-transformation', 'durin-particle-icd', 'durin-skill', 'durin-skill-energy-icd', 'emblem-2pc', 'emblem-4pc', 'favonius-cd', 'freedom-dmg', 'freedom-sworn-cooldown', 'freedom-sworn-sigil-icd', 'furina-a1', 'furina-a4', 'furina-burst', 'furina-burst-damage-buff', 'furina-burst-heal-buff', 'furina-c2-hp', 'furina-c4', 'furina-c4-icd', 'furina-c6-icd', 'furina-c6-ousia-heal', 'furina-fanfare-debounce', 'furina-fanfare-on-heal', 'furina-fanfare-on-hp-drain', 'furina-skill', 'furina-skill-particle-icd', 'furnace-2pc', 'furnace-4pc', 'glad-2pc', 'glad-4pc', 'gleaming-moon-devotion-em', 'gleaming-moon-devotion-reaction', 'gleaming-moon-intent-cr', 'gleaming-moon-intent-reaction', 'golden-majesty', 'golden-majesty-icd', 'hutao-a1', 'hutao-a4', 'hutao-c4', 'hutao-c6', 'hutao-c6-icd', 'hutao-exit', 'mh-2pc', 'mh-4pc', 'nahida-a1', 'nahida-a4', 'nahida-c2', 'nahida-c2-def-shred-aggravate', 'nahida-c2-def-shred-quicken', 'nahida-c2-def-shred-spread', 'nahida-c2-lunarbloom', 'nahida-c2-reaction-dmg-buff', 'nahida-c4', 'nahida-c6', 'nahida-c6-icd', 'nahida-e', 'nahida-e-icd', 'nahida-e-particle-icd', 'nahida-q', 'nahida-q-within', 'nahida-tri-karma', 'nd-2pc', 'nd-4pc', 'nd-4pc-hydro', 'nd-burst', 'nd-charged', 'nd-normal', 'nd-plunge', 'nd-skill', 'nob-2pc', 'nob-4pc', 'paramita-ball-icd', 'pf-2pc', 'pf-4pc', 'pf-4pc-icd', 'raiden-a4', 'raiden-burst', 'raiden-burst-clear', 'raiden-c2-hook', 'raiden-c4', 'raiden-e', 'raiden-eye', 'raiden-particle-icd', 'raiden-particle-stacks', 'raiden-stacks', 'rainbow-serpent-bow', 'royal-icd', 'sacrificial-cd', 'silken-moon-2pc', 'silken-moon-4pc', 'skys-unveiling-2pc', 'skys-unveiling-4pc', 'song-of-the-vigil-atk', 'song-of-the-vigil-energy', 'song-of-the-vigil-energy-icd', 'spiritbreath-thorn-icd', 'sturdy-bone', 'surging-blade-icd', 'the-catch', 'toukaboushigure-cursed-parasol', 'toukaboushigure-icd', 'waveridingwhirl-buff', 'waveridingwhirl-icd', 'xiangling-a4', 'xiangling-c1', 'xiangling-c2', 'xiangling-c6', 'xiangling-particle-icd', 'xingqiu-a4', 'xingqiu-burst-icd', 'xingqiu-c2', 'xingqiu-c6', 'xingqiu-orbital', 'xingqiu-particle-icd', 'yelan-a1', 'yelan-a4', 'yelan-c4', 'yelan-particle-icd', 'yelan-skill-marked']
NUM=["normal","swap.ready","dash.ready","skill.ready","weapon","energy","energymax","hpratio","hp","hpmax","cons","onfield","bol","bolratio","skill.cd","burst.cd","skill.charge"]
OWN=dict(faruzan=["hurricane-count"],shikanoinheizou=["declension"],vodyanitsa=["lead-vocal","chorus"],nicole=["projections"],escoffier=["c2-count","c4-count","c6-count"],wriothesley=["gracious-rebuke","gracious-rebuke-unveiling"],mitya=["beacons","core"],durin=["a4-stacks"],luminecryo=["frostglow","icepoint"],aethercryo=["frostglow","icepoint"],
 navia=["shrapnel"],zhongli=["shielded"],mona=["astral-glow","c6-stacks"],fischl=["oz","oz-source"],yanfei=["seal-count"],chevreuse=["overcharged-ball"],mavuika=["nightsoul.state","nightsoul.points","fightingspirit"],
 danica=["will","form","purge-ready"],neuvillette=["droplets","droplets-c6"],odette=["a1-stacks-self","a1-stacks-other"])
TRAVEL="faruzan gorou klee diona ganyu kokomi yumemizukimizuki ororon kujousara tighnari yanfei yelan fischl vodyanitsa".split()
def num(t,d=0):
    x=R.random(); c=R.choice(t)
    if c in OWN and R.random()<.3: return f".{c}.{R.choice(OWN[c])}"
    if d>2 or x<.2: return str(R.choice([0,1,2,3,5,10,.5,2.5]))
    if x<.5: return f".{c}.{R.choice(NUM)}"
    if x<.55: return R.choice([".stam",".keys.weapon.favoniuslance",".airborne",".status.bennettburst",".gadgets.crystallizeshard."+R.choice(["all","pyro","hydro","electro","cryo"]),"is_even(rand()*10)",'pick_up_crystallize("any")'])
    if x<.6: return R.choice(["rand()",".element.t0."+R.choice("pyro hydro electro dendro cryo quicken frozen".split())])
    if x<.68: return "f()"
    if x<.8: return f"val({num(t,d+1)}, {num(t,d+1)})"
    if x<.84: return f"({num(t,d+1)}) / {R.choice([2,3,1.5])}"
    if x<.86: return f"({num(t,d+1)}) / ({num(t,d+1)} + {R.choice(['20','.5','0','7'])})"
    if x<.89: return R.choice(["-","!"])+f"({num(t,d+1)})"
    return f"({num(t,d+1)} {R.choice('+-*')} {num(t,d+1)})"
def cond(t,v):
    x=R.random(); c=R.choice(t)
    if v and x<.4: return f"{R.choice(v)} {R.choice(['==','!=','<','>','<=','>='])} {R.choice([0,1,2,3])}"
    if x<.6: return f".{c}.energy {R.choice(['==','>=','<'])} .{c}.energymax"
    if x<.7: return f".{c}.skill.cd {R.choice(['<','>'])} {R.randint(1,300)}"
    if x<.75: return f"!({cond(t,v)}) {R.choice(['&&','||'])} {cond(t,v)}"
    return f"{num(t)} {R.choice(['<','>','>=','!='])} {num(t)}"
def lines(t,v,d,fns,loop):
    o=[]
    for _ in range(R.randint(1,3)):
        x=R.random(); c=R.choice(t); n=f"v{len(v)}_{R.randint(0,10**6)}"
        if d>3 or x<.4: o.append(line(c))
        elif x<.52: o+=[f"for let {n} = 0; {n} < {R.randint(1,3)}; {n} = {n} + 1 {{"]+lines(t,v+[n],d+1,fns,1)+["}"]
        elif x<.64: o+=[f"if {cond(t,v)} {{"]+lines(t,v,d+1,fns,loop)+(["} else {"]+lines(t,v,d+1,fns,loop) if R.random()<.4 else [])+["}"]
        elif x<.73 and v:
            o.append(f"switch {R.choice(v)} {{")
            for k in R.sample(range(4),R.randint(1,3)): o+=[f"case {k}:"]+lines(t,v,d+1,fns,1)+([R.choice(["fallthrough;","break;"])] if R.random()<.4 else [])
            if R.random()<.6: o+=["default:"]+lines(t,v,d+1,fns,loop)
            o.append("}")
        elif x<.86 and fns: f,k=R.choice(fns); o.append(f"{f}({', '.join(num(t) for _ in range(k))});")
        elif x<.89: o+=[f"let {n} = {num(t)};",f"if {n} > {num(t)} {{ {n} = {n} + 1; {line(c)} }}"]
        elif x<.92: o.append(f'set_particle_delay("{c}", {R.choice([0,20,60,100,130])});')
        elif x<.93: o.append(f"{R.choice(['wait','sleep','delay'])}({R.choice([0,1,5,30,num(t)])});")
        elif x<.94: o.append(f'print("x", {num(t)});')
        elif x<.97 and loop: o.append(f"if {cond(t,v)} {{ {R.choice(['break','continue'])}; }}")
        else: o.append(line(c))
    return o
WRAP="""let prev_c = -1; let prev_a = -1;
fn rand_delay(mean, dev) { let del = randnorm() * dev + mean; if del > (mean + mean) { del = mean + mean; } delay(del); }
let _execute_action = execute_action;
fn execute_action(char_id number, action_id number, p map) {
  %s
  if prev_c != char_id && action_id != .action.swap { execute_action(char_id, .action.swap, []); }
  if action_id == .action.swap { rand_delay(12, 3); } else if prev_a == .action.attack && action_id != .action.attack && action_id != .action.charge { rand_delay(3, 1); } else if prev_a != .action.attack { rand_delay(4, 2); }
  prev_c = char_id; prev_a = action_id;
  return _execute_action(char_id, action_id, p);
}"""
def script(t):
    o=[f"active {R.choice(t)};"]
    if R.random()<.12:
        w=WRAP%R.choice(["",'if action_id == .action.dash || ( char_id == .keys.char.'+t[0]+' && action_id == .action.skill ) { pick_up_crystallize("any"); }'])
        return o+["while 1 {",w]+["  "+line(R.choice(t)) for i in range(R.randint(4,10))]+[f"  {R.choice(t)} attack;","}"]
    if R.random()<.5:
        n=R.randint(4,10); seq=t[:]; R.shuffle(seq)
        return o+["while 1 {"]+["  "+line(seq[i%4] if R.random()<.8 else R.choice(t)) for i in range(n)]+[f"  {R.choice(t)} attack;","}"]
    o+=["fn val(a, b) {",f"  if a > b {{ return {R.choice(['a','b','a - b','a * 2'])}; }}"]+(["  return b + 1;"] if R.random()<.7 else [])+["}"]
    fns=[]
    for k in range(R.randint(0,3)):
        a=[f"p{j}" for j in range(R.randint(0,2))]
        o+=[f"fn rot{k}({', '.join(a)}) {{"]+lines(t,a,2,list(fns),0)+([f"  if {cond(t,a)} {{ return 1; }}"] if R.random()<.3 else [])+lines(t,a,2,list(fns),0)+["}"]
        fns.append((f"rot{k}",len(a)))
    if R.random()<.7: o+=["for let i = 0; i < %d; i = i + 1 {"%R.choice([2,4,6,9])]+[x for _ in range(3) for x in lines(t,["i"],0,fns,1)]+[f"{R.choice(t)} attack;","}"]
    o+=["while 1 {"]+[x for _ in range(2) for x in lines(t,[],0,fns,0)]+[f"  {R.choice(t)} attack;","}"]
    if R.random()<.2: o=[x for x in o]
    return o
LIB=[]
if os.environ.get("SCRIPTS"):
    import re
    for x in json.load(open(os.environ["SCRIPTS"])):
        t=[c for c in C if re.search(r"\b%s\b"%c,x)]
        if len(t)==4 and re.search(r"active (\w+)",x)[1] in t and (not NEW or set(NEW)&set(t)): LIB.append((t,x))
def job():
    global SEASON
    SEASON=R.random()<.4 # effects of a season of the game, on anybody
    kill=R.random()<.3 # until the enemy is dead or the script ends
    known=LIB and R.random()<.5
    t=R.sample(list(C),4)
    if NEW:
        t=R.sample(NEW,R.randint(1,min(len(NEW),4))); t+=R.sample([x for x in C if x not in t],4-len(t)); R.shuffle(t)
    if "luminecryo" in t and "aethercryo" in t: t[t.index("aethercryo")]=R.choice([x for x in C if x not in t])
    if known: t,known=R.choice(LIB)
    res=" ".join(f"{e}={R.choice([.1,.1,-.2,.5,.8])}" for e in "pyro hydro electro dendro anemo geo cryo physical".split())
    o=[f"options iteration=1 {'damage_mode_duration=%d '%R.choice([30,60,90,120]) if kill and R.random()<.97 else '' if R.random()<.02 else 'duration=%d '%R.choice([30,60,90,90,120])}swap_delay={R.choice([1,4,12,12])};",
       f"target lvl={R.choice([80,95,100,103])} {res} radius={R.choice([.5]+[1,2,2,3]*4)} pos=0,{R.choice([3.5,6.0] if R.random()<.08 else [1.0,1.0,1.0,2.0,2.4,2.4,2.4,2.4,2.4,2.4,2.4,2.4,2.4,2.6])} particle_threshold={R.choice([50000,250000,1000000])} particle_drop_count={R.choice([1,1,1,2,.5])}{' hp=%d'%R.choice([200000,500000,1000000,2000000,4000000,999999999]) if kill else ''}{R.choice([""]*9+[" freeze_resist=1"," freeze_resist=.5"])};"]
    if R.random()<.7: o.append(R.choice(["energy every interval=480,720 amount=1;","energy every interval=300,300 amount=3;","energy every interval=100,200 amount=4;"]))
    for c in t: o+=char(c)
    x=known.split("\n") if known else script(t)
    if not known and R.random()<.7 and {"odette","sandrone"}&set(t): x=[l.replace("jump","dash") for l in x]
    if kill and R.random()<.5: # let the script end
        i=max(i for i,l in enumerate(x) if l.startswith("while")) if any(l.startswith("while") for l in x) else -1
        if i>=0: x[i]="for let once = 0; once < %d; once = once + 1 {"%R.randint(1,4)
    o+=x
    return "\n".join(o)
json.dump([job() for i in range(int(sys.argv[2]))],gzip.open(sys.argv[3],"wt"))
