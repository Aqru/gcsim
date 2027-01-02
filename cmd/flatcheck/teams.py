"""teams.py <seed> <n> <out.json.gz>: random teams of the ported characters, their gear, constellations and scripts.

Environment: NEW="mavuika yelan" puts one or more of these into every team, GEAR="set1 set2" limits the sets, WEAPONS="w1 w2" the weapons of their classes,
EFFECTS=1 gives every team random effects of pkg/effects,
SCRIPTS=file is a JSON list of rotations (config text from `active` on): half of the teams play one of them, on random gear."""
import random,sys,json,gzip,os,re
R=random.Random(int(sys.argv[1]))
P=json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"ports.json"))) # flatcheck -ports writes it
NEW=os.environ.get("NEW","").split()
SHORT=dict(aratakiitto="itto",kaedeharakazuha="kazuha",kamisatoayato="ayato",kamisatoayaka="ayaka",sangonomiyakokomi="kokomi")
INFUSIONS="bennett-fire-weapon kazuha-c6-infusion dori-c6 xiangling-fire-weapon raidenshogun-c6".split()
FIELDS='bennettburst lunarcharged-cloud xianglingburst xlc6 lisaburst rosariaburst ganyuburst kokomiskill diona-q jean-q laylaburst sucroseburst amcburst travelerelectroburst yuegui'.split() # statuses of the field
def ported(kind): return [(SHORT.get(n,n),h.get("class")) for _,h in sorted(P.items()) if h["kind"]==kind for n in h["names"]]
C=dict(ported("char"))
W={k:[n for n,x in ported("weapon") if x==k] for k in ("spear","catalyst","bow","claymore","sword")}
S=[n for n,_ in ported("set")]
if os.environ.get("GEAR"): S=os.environ["GEAR"].split()
if os.environ.get("WEAPONS"):
    W={k:[x for x in v if x in os.environ["WEAPONS"].split()] or v for k,v in W.items()}
HOLD=dict(
 eula=["[hold=1]"],
 kachina=["[hold=1]","[hold=1]","[recast=1]"],
 chiori=["[hold=1]"],
 itto=["[ushihit=1]","[ushihit=3]","[ushihit=2,travel=9]"],
 ningguang=["[noscreen=1]"],
 sayu=["[short_hold=1]","[hold=1]","[hold=30]","[hold=200]","[hold=600]"],razor=["[hold=1]"],klee=["[bounce=3]","[bounce=2,mine=4]","[mine=0]","[mine_delay=60]","[release=0]","[bounce=0,mine=8,mine_delay=400]"],shikanoinheizou=["[hold=1]"],yunjin=["[hold=1]","[hold=1]","[hold=2]","[perfect=1]"],beidou=["[counter=1]","[counter=2]"],candace=["[hold=1]","[hold=1]","[perfect=1]"],amber=["[hold=1]","[hold=60]"],lanyan=["[hold=1]","[hold=30]","[hold=300]"],charlotte=["[hold=1]","[hold=1]","[hold=200]"],lynette=["[hold=1]","[hold=60]","[hold=200]"],kirara=["[short_hold=1]","[hold=100]","[hold=700]","[hold=1]"],mika=["[hold=1]"],lisa=["[hold=1]","[hold=1]","[hold=2]"],navia=["[hold=1]","[hold=30]","[hold=90]","[hold=300]"],illuga=["[hold=1]"],escoffier=["[travel=1]","[travel=20]"],anastasya=["[hold=1]"],mitya=["[hold=1]"],yumemizukimizuki=["[travel=5]","[skip_ticks=2]","[travel=130,skip_ticks=1]"],luminecryo=["[travel=3]"],aethercryo=["[travel=20]"],rosaria=["[nobehind=1]"],jean=["[hold=1]","[hold=60]","[hold=90]"],tighnari=["[travel=12]"],mavuika=["[hold=1]"],diona=["[hold=1]","[hold=1]","[travel=15]"],dori=["[travel=20]"],shenhe=["[hold=1]"],zhongli=["[hold=1]","[hold=1]","[hold_nostele=1]"],mona=["[hold=1]"],ororon=["[travel=5]"],chevreuse=["[hold=1]","[hold=1]","[hold=40]"],kazuha=["[hold=1]","[glide_cancel=1]","[hold=1,glide_cancel=1]"],odette=["[hold=1]"],sandrone=["[travel=3]"],alyosha=["[hold=1]"],nahida=["[hold=1]","[hold=60]","[hold=300]"],bennett=["[hold=1]","[hold=2]","[hold_c4=1]"])
HOLD["alhaitham"]=["[hold=1]"]
HOLD["lauma"]=["[hold=1]"]
HOLD["jahoda"]=["[travel=0]","[travel=5]","[travel=40]"]
HOLD["emilie"]=["[travel=0]","[travel=12]"]
HOLD["ayato"]=["[illusion_delay=%d]"%x for x in (1,60,350,500)]
HOLD["sigewinne"]=["[hold=1]","[hold=2]","[hold=2]"]
HOLD["aloy"]=["[bomblets=6]","[bomblets=4]","[bomblets=8,bomb_delay=30]","[travel=20,bomblets=5]","[bomblets=0]","[bomb_delay=60]"]
HOLD.update(
 dahlia=["[short_hold=1]"],
 skirk=["[hold=1]","[hold=1]","[hold=30]","[hold=300]"],
 sayu=["[short_hold=1]","[hold=1]","[hold=30]","[hold=200]","[hold=600]"],razor=["[hold=1]"],klee=["[bounce=3]","[bounce=2,mine=4]","[mine=0]","[mine_delay=60]","[release=0]","[bounce=0,mine=8,mine_delay=400]"],shikanoinheizou=["[hold=1]"],yunjin=["[hold=1]","[hold=1]","[hold=2]","[perfect=1]"],beidou=["[counter=1]","[counter=2]"],candace=["[hold=1]","[hold=1]","[perfect=1]"],amber=["[hold=1]","[hold=60]"],lanyan=["[hold=1]","[hold=30]","[hold=300]"],charlotte=["[hold=1]","[hold=1]","[hold=200]"],lynette=["[hold=1]","[hold=60]","[hold=200]"],kirara=["[short_hold=1]","[hold=100]","[hold=700]","[hold=1]"],mika=["[hold=1]"],lisa=["[hold=1]","[hold=1]","[hold=2]"],navia=["[hold=1]","[hold=30]","[hold=90]","[hold=300]"],illuga=["[hold=1]"],escoffier=["[travel=1]","[travel=20]"],anastasya=["[hold=1]"],mitya=["[hold=1]"],yumemizukimizuki=["[travel=5]","[skip_ticks=2]","[travel=130,skip_ticks=1]"],luminecryo=["[travel=3]"],aethercryo=["[travel=20]"],rosaria=["[nobehind=1]"],jean=["[hold=1]","[hold=60]","[hold=90]"],tighnari=["[travel=12]"],mavuika=["[hold=1]"],diona=["[hold=1]","[hold=1]","[travel=15]"],dori=["[travel=20]"],shenhe=["[hold=1]"],zhongli=["[hold=1]","[hold=1]","[hold_nostele=1]"],mona=["[hold=1]"],ororon=["[travel=5]"],chevreuse=["[hold=1]","[hold=1]","[hold=40]"],kazuha=["[hold=1]","[glide_cancel=1]","[hold=1,glide_cancel=1]"],odette=["[hold=1]"],sandrone=["[travel=3]"],alyosha=["[hold=1]"],nahida=["[hold=1]","[hold=60]","[hold=300]"],bennett=["[hold=1]","[hold=2]","[hold_c4=1]"])
for twin in ("aether","lumine"):
    HOLD[twin+"anemo"]=["[hold=1]","[hold=1]"]+["[hold_ticks=%d]"%x for x in range(1,7)]
    HOLD[twin+"geo"]=["[short_hold=1]","[short_hold=1]","[no_meteorite=1]"]
    HOLD[twin+"electro"]=["[hits=2]","[hits=3]","[hits=3]","[hits=3,max_amulets=1]","[hits=0]","[hits=3,amulet_delay=200]"]
    HOLD[twin+"hydro"]=["[hold=1]","[hold=1]","[hold=1,hold_ticks=0]","[hold_ticks=1]","[hold_ticks=5]","[hold_ticks=12,travel=0]","[hold=1,travel=20]"]
    HOLD[twin+"pyro"]=["[hold=1]"]
UPGRADES=dict(hexerei="albedo klee razor fischl mona sucrose nicole durin".split(),revelation="cyno diona yumemizukimizuki qiqi wriothesley yaemiko".split())
UPGRADES["hexerei"]+=["prune"]
UPGRADES["hexerei"]+=["varka","lohen"]
ELE="pyro hydro electro cryo anemo geo dendro physical".split()
REACTIONS="overload superconduct melt vaporize frozen electrocharged shatter swirl_hydro swirl_cryo swirl_electro swirl_pyro crystallize_hydro crystallize_cryo crystallize_electro crystallize_pyro aggravate spread quicken bloom burning lunarcharged lunarbloom lunarcrystallize stellarconduct stellarswirl".split()
KINDS="normal charged plunge skill burst overload superconduct electrocharged swirl burning bloom burgeon hyperbloom lunarcharged lunarbloom lunarcrystallize stellarconduct stellarswirl".split()
STATS="atk hp def em er heal cr cd dmg pyro hydro electro cryo anemo geo dendro physical".split()
def effects():
    """Random effects of pkg/effects: each points only at those before it."""
    out=[]; seen=[] # (stacks, enemy, blow) of those before
    for n in range(1,R.randint(2,9)):
        e={}; some=lambda f: [i+1 for i,x in enumerate(seen) if f(x)]; ask=lambda p: R.random()<p
        hold=some(lambda x:x[0]); team=some(lambda x:x[0] and not x[1]); blown=some(lambda x:x[2])
        on=R.choice(["react"]*5+["hit"]*3+["heal","swap","core","harmony","debt","skill","burst","dash","jump","after","after","every","every",""])
        if on=="after" and not blown or on=="every" and not team: on="react"
        if on=="react":
            for r in R.sample(REACTIONS,R.choice([1,3,8])): e["on_"+r]=1
            if ask(.3): e["pick"]=R.choice([60,240])
        elif on=="after": e["after"]=R.choice(blown)
        elif on=="every": e["every"]=R.choice([30,120,240]); e["while"]=R.choice(team)
        elif on: e["on_"+on]=1
        if on=="hit":
            if ask(.5): e["of_"+R.choice(ELE)]=1
            if ask(.4): e["of_"+R.choice(KINDS[:5]+KINDS)]=1
            if ask(.2): e["crit"]=1
        if on and on!="every":
            e["wait"]=R.choice([0,6,60,120,240]) if on not in("hit","after","debt") else R.choice([30,120,240])
            for k,p in dict(active=.15,offfield=.1,shielded=.08,polestar=.05,quickened=.05,burning=.05).items():
                if ask(p): e[k]=1
            if ask(.15): e["by_"+R.choice(ELE[:7])]=1; e["by_"+R.choice(ELE[:7])]=1
            if ask(.15): e["need"]=R.choice([2,4]); e["gap"]=R.choice([0,6])
            if ask(.15) and n>1: e["cdof"]=R.randint(1,n-1)
            if ask(.2): e["lag"]=R.choice([1,20])
        if "while" not in e and hold and ask(.5):
            e["while"]=R.choice(hold)
        if "while" in e and ask(.25): e["full"]=1
        foe=ask(.3) and on!=""; holds=on!="" and ask(.75)
        if holds:
            e["sec"]=R.choice([1,3,6,12]) if foe or ask(.9) else 0; e["stacks"]=R.choice([1,2,3,6])
            if foe: e["enemy"]=1
            elif ask(.3): e["group"]=1
        if ask(.15): e["flat"]=1
        if ask(.15): e["tenths"]=1
        if holds and foe:
            for x in R.sample(ELE,2): e["res_"+x]=R.choice([5,10,25])
            if team and ask(.2): e["per"]=R.choice(team)
        follows=not holds and "while" in e and seen[e["while"]-1][1]
        if holds or not on:
            if ask(.5): e[R.choice(["dmg","cdmg"])]=R.choice([15,50]); e.update({"to_"+x:1 for x in R.sample(ELE,R.randint(0,2))+R.sample(KINDS,R.choice([0,0,1]))})
            if not (holds and foe) and not follows:
                if ask(.4): e.update({"react_"+x:R.choice([30,150]) for x in R.sample(KINDS[5:]+["melt","vaporize"],3)})
                if ask(.4): e.update({"stat_"+x:R.choice([8,40]) for x in R.sample(STATS,2)})
            if ask(.2): e[R.choice(["for_active","for_shielded","for_pyro","for_hydro","for_cryo"])]=1
        blow=on!="" and ask(.45)
        if on and ask(.1): e[R.choice(["energy","energy_active"])]=2
        if on and on!="heal" and ask(.08): e["heal"]=5
        if on=="react" and "lag" not in e and "pick" not in e and ask(.1): e={k:v for k,v in e.items() if k[:3]!="on_"}; e.update(on_bloom=1,on_lunarbloom=1,cores=1)
        if blow:
            e["blow"]=R.choice([10000,40195])
            if ask(.8): e["blow_"+R.choice(ELE)]=1
            if hold and ask(.3): e["per"]=e.get("per") or R.choice(hold); e["blow_stack"]=5000
            if ask(.1): e["blow_em"]=25
            if ask(.1): e.update({"blow_each":16,"each_"+R.choice(ELE[:7]):1})
            if ask(.3): e.update(times=R.choice([2,3]),apart=R.choice([0,12]))
            if ask(.3): e["delay"]=R.choice([1,30])
            if on=="heal" and ask(.7): e={k:v for k,v in e.items() if k!="lag"}; e.update(pool=40000,pool_part=15,delay=270,blow_hydro=1); [e.pop("blow_"+x,0) for x in ELE if x!="hydro"]
        if on and hold and ask(.15): e[R.choice(["spend","adds","takes"])]=R.choice(hold)
        e=e or dict(stat_atk=20)
        seen.append((holds,foe and holds,blow)); out+=["fx%d_%s=%d"%(n,k,v) for k,v in e.items()]
    return ",".join(out)
def params(c):
    o=[]
    up=[u+"=%d"%R.choice([0,0,0,1]) for u,cs in UPGRADES.items() if c in cs and R.random()<.5]
    if c=="lyney" and R.random()<.4: up.append(R.choice(["c2_stacks=%d"%R.randint(-1,4),"pyrotechnic_travel=%d"%R.choice([0,1,20,60])]))
    if c[:6] in ("aether","lumine"): up+=[x+"=%d"%R.choice([0,0,1,2]) for x in ("base_atk_buff","skirk_story_buff","true_moon_story_buff") if R.random()<.15]
    if R.random()<.15: o.append("start_energy=%d"%R.choice([0,0,0,20,60,100,300]))
    if R.random()<.2: o+=["abyss_dmg_%s=%d"%(x,R.choice([10,20,35,75])) for x in R.sample(["normal","skill","burst"],R.randint(1,3))]
    if R.random()<.1: o.append("abyss_cdr=%d"%R.choice([10,15,30]))
    if R.random()<.15: o+=["react_%s=%d"%(x,R.choice([20,50,200])) for x in R.sample(["superconduct","stellar","stellarconduct","stellarswirl","lunar","lunarcharged","lunarbloom","lunarcrystallize"],R.randint(1,2))]
    if R.random()<.1: o.append("abyss_shock=%d,abyss_shock_stacks=%d,abyss_shock_cd=%d,abyss_shock_gap=%d"%(R.choice([36171,65108]),R.choice([1,1,3,6]),R.choice([60,180,360]),R.choice([0,6]))+"".join(",abyss_shock_on_%s=1"%x for x in R.sample(["shielded","superconduct","stellarconduct","stellarswirl","lunar","lunarcharged","lunarbloom","lunarcrystallize"],R.randint(1,3))))
    if R.random()<.1: o.append("abyss_swirl=75,abyss_swirl_dur=%d"%R.choice([120,240]))
    if R.random()<.07: o.append("theater_vaporize=25,theater_vaporize_sec=%d"%R.choice([3,6]))
    if R.random()<.1: e=R.choice("pyro hydro electro cryo".split()); o.append("theater_crystal_%s=20,theater_crystal_%s_sec=%d,theater_crystal_%s_pick=%d"%(e,e,R.choice([5,10]),e,R.choice([0,3,8]))+(",theater_crystal_hydro_lunar=60" if e=="hydro" and R.random()<.5 else ""))
    def steps(name,origin,*more): o.append(",".join("theater_%s%s=%s"%(name,k,v) for d in (origin,*[m for m in more if R.random()<.5]) for k,v in d.items()))
    if R.random()<.1: steps("superconduct",{"":R.choice([5,6]),"_phys":R.choice([10,12]),"_sec":R.choice([2,12]),"_stacks":6},R.choice([dict(_hits=1,_wait=R.choice([0,30,120]),_dmg=12,_stellar=15),dict(_hits=2,_wait=180,_physdmg=15)]))
    if R.random()<.1: steps("stormgale",{"":80,"_stellar":8,"_sec":R.choice([2,6]),"_stacks":3,"_energy":R.choice([0,2]),"_wait":R.choice([0,180])},dict(_burst=20),dict(_plunge=20))
    if R.random()<.1: steps("frostsquall",{"":80,"_stellar":8,"_sec":R.choice([2,6]),"_stacks":3,"_cd":16},dict(_res=10,_res_sec=R.choice([1,5])))
    if FX and FX[0]==c: o.append(FX[1])
    o=(o if SEASON else [])+up
    return " +params=[%s]"%",".join(o) if o else ""
def char(c):
    L=R.choice([1,20,40,50,60,70,80,90]); M=R.choice([m for m in(20,40,50,60,70,80,90) if m>=L][:2])
    if c=="dahlia" and M<70 and R.random()<.95: L,M=R.choice([(60,70),(70,70),(80,90)]) # below ascension 4 he is refused
    o=[f"{c} char lvl={L}/{M} cons={R.choice([0,1,2,3,4,5,6,6])} talent={R.randint(1,10)},{R.randint(1,10)},{R.randint(1,10)}{R.choice(['']*6+[' start_hp%%=%d'%R.choice([1,20,35,50,70]),' start_hp=1'])}{params(c)};",
       f'{c} add weapon="{R.choice(W[C[c]])}" refine={R.randint(1,5)} lvl={R.choice(["1/20","20/40","50/60","70/70","80/90"]+["90/90"]*5)};'.replace('serpentspine"','serpentspine" +params=[stacks=%d]'%R.randint(0,5)).replace('sacrificialjade"','sacrificialjade" +params=[stacks=%d]'%R.randint(0,1)).replace('sapwoodblade"','sapwoodblade"'+R.choice(['',' +params=[pickup_delay=%d]'%R.choice([0,1,60])])).replace('swordofdescension"','swordofdescension"'+R.choice(['',' +params=[passive=1]',' +params=[passive=1]'])).replace('exaiphanesblade"','exaiphanesblade"'+R.choice(['',' +params=[elements=%d]'%R.randint(0,9)])).replace('narzissenkreuz"','narzissenkreuz"'+R.choice(['',' +params=[arkhe=%d]'%R.randint(0,1)])).replace('goldenmelody"','goldenmelody" +params=[buff_type=%d]'%R.randint(0,3)).replace('alleyhunter"','alleyhunter" +params=[stacks=%d]'%R.randint(0,12)).replace('"predator"','"predator" +params=[passive=%d]'%R.randint(0,1)).replace('magicsword"','magicsword" +params=[melusines=%d]'%R.randint(0,8)).replace('forestregalia"','forestregalia" +params=[pickup_delay=%d]'%R.choice([0,1,120])).replace('"moonpiercer"','"moonpiercer" +params=[pickup_delay=%d]'%R.choice([0,60]))]
    if R.random()<.7: o.append(f'{c} add set="{R.choice(S)}" count=4;')
    elif R.random()<.8: o+= [f'{c} add set="{x}" count=2;' for x in R.sample(S,2)]
    st=["atk=311","hp=4780"]
    for k,m in [("atk%",1),("cr",.8),("cd",1.6),("em",400),("er",1.5),("hp%",1.2),("def%",.6),("pyro%",.466),("hydro%",.466),("electro%",.466),("dendro%",.466),("phys%",.583),("cryo%",.466),("anemo%",.466),("geo%",.466),("heal",.359)]:
        if k in ("em","hp%") and R.random()<.08: m*=4 # what is capped
        if c=="prune" and k=="atk%" and R.random()<.3: m*=5
        if R.random()<.55: st.append(f"{k}={R.random()*m:.3f}")
    o.append(f"{c} add stats {' '.join(st)};")
    return o
def act(c):
    x=R.random()
    if R.random()<.06 and c in TRAVEL: return f"attack[travel={R.randint(0,20)}]"
    if c=="venti" and x<.15: return R.choice(["skill[hold=1], high_plunge","skill[hold=1], high_plunge","skill[hold=1]"])
    if c=="tartaglia" and (x<.27 or .5<=x<.87): return R.choice(["skill","skill","skill, attack:%d"%R.randint(1,6),"skill, attack:%d, charge"%R.randint(1,5),"skill, attack:3, charge[hitWeakPoint=1]","skill, attack:%d, charge, burst"%R.randint(1,5),"skill, attack:6, attack:6, burst","dash, skill","walk, skill","walk[f=7], skill, attack:2","attack:%d"%R.randint(1,6),"attack:%d, charge"%R.randint(1,5),"aim","aim","aim[weakspot=1]","aim[hold=0]","aim[travel=%d], skill"%R.randint(1,30),"aim[hold=0,travel=30], skill"])
    if c in ("chiori","chasca","ifa","aetherpyro","aethercryo") and "xianyun" in TEAM and R.random()<.01: return "jump, "+R.choice(["low_plunge","high_plunge"]) # an error
    if c in FLY and R.random()<(.5 if c=="xiao" else .4 if "xianyun" in TEAM else 0):
        j="jump, "+R.choice(["low_plunge","high_plunge"])+R.choice(["","","[collision=1]"])
        if c=="xianyun" and R.random()<.7: return R.choice(["skill, high_plunge","skill, low_plunge","skill, skill, high_plunge","skill, skill, low_plunge","skill, skill, skill, high_plunge","skill, skill, skill, high_plunge","skill, skill, skill","skill","burst","burst","attack:%d, charge"%R.randint(1,4),"charge[travel=3]","skill, high_plunge, skill, skill, high_plunge","burst, "+", ".join(["skill, high_plunge"]*9),"burst, "+", ".join(["jump, "+R.choice(["low_plunge","high_plunge"])]*9)])
        if c=="xilonen" and R.random()<.5: return R.choice(["skill, ","skill, dash, "])+R.choice([j.replace("low","high"),j.replace("low","high"),j.replace("low","high")+", attack:3",j])
        if c in ("itto","cyno") and R.random()<.4: return j+", "+R.choice(["charge, charge, charge","burst","skill, "+j])
        if c!="xiao": return R.choice([j,j,j,"attack:%d, "%R.randint(1,3)+j,"dash, "+j,j+", "+R.choice(["attack:3","charge" if C[c]!="claymore" else "attack","skill","burst","dash","walk",j])])
        return R.choice([j,j,"burst, "+", ".join([j]*R.randint(1,4)),"burst, "+j+", attack:%d, charge, skill, jump, high_plunge, jump, attack"%R.randint(1,6),j+", "+j,"skill, skill, "+j,"attack:6, charge","jump, attack:2"])
    if c=="wanderer" and R.random()<.6: return R.choice(["skill","skill","skill, attack:%d"%R.randint(1,6),"skill, attack:%d, charge"%R.randint(1,3),"skill, attack:3, dash, attack:3, dash, attack:3, dash, attack:3, dash, attack:3, dash, attack:3","skill, dash, dash, dash, charge, dash, dash, dash","attack:3, charge","charge, charge","dash, charge","jump, charge","jump, attack:2","dash, attack","dash, dash","burst","burst","burst, charge","skill, attack:3, burst","skill, low_plunge","low_plunge" if R.random()<.05 else "attack:2, skill, low_plunge[collision=1]","skill, attack:2, skill, low_plunge, charge","walk"])
    if R.random()<.05 and c=="hutao": return f"skill, attack:{R.randint(1,6)}, charge, "+R.choice(["dash","jump","attack","burst","charge","skill"])
    if R.random()<.03 and c not in("wriothesley","ayaka"): return R.choice(["dash, attack","attack:%d, jump"%R.randint(1,5),"dash, skill","dash, dash","jump, dash","skill, dash","attack:%d, skill"%R.randint(1,5)])
    if x<.25 and c=="gaming": return R.choice(["skill","dash","jump","burst"])+", "+R.choice(["low_plunge","high_plunge"]) if R.random()<.02 else "skill, "+R.choice(["low_plunge","low_plunge","high_plunge","low_plunge[man_chai_delay=%d]"%R.randint(1,150),"low_plunge[collision=1]"])
    if .27<=x<.5 and c=="gaming" and R.random()<.3: return "burst[man_chai_delay=%d]"%R.randint(1,150)
    if .5<=x and c=="dehya" and R.random()<.4: return R.choice(["dash, jump","attack:2, dash, jump","skill, skill","attack:4, dash","jump"])
    if x<.12 and c=="kazuha": return R.choice(["skill, high_plunge","skill[hold=1], high_plunge","skill, high_plunge[collision=1]","skill[hold=1], high_plunge[collision=1]"])
    if .75<=x<.87 and c=="ayaka" and R.random()<.93: x=.6
    if .75<=x<.87 and c in('sayu','razor','freminet','chongyun','navia','noelle','dori','diluc','dehya','gaming','xinyan','beidou','kaveh','eula'): x=.6
    if c=="jahoda" and .5<=x<.65: return R.choice(["skill, skill","skill, burst","skill","skill, attack:3","attack:3, aim","skill, dash"])
    if c=="linnea" and .5<=x<.87: return R.choice(["skill, skill, skill, skill, skill","skill, skill, skill, skill, skill, burst","skill, skill:%d"%R.randint(1,3),"skill, burst","skill","attack:%d"%R.randint(1,4),"skill, attack:2","burst, skill"]) # she has no aim in gcsim
    if c=="prune" and .5<=x<.92: return R.choice(["skill, skill","skill, skill, burst","burst, skill, skill","attack:%d, charge"%R.randint(1,2),"attack:%d"%R.randint(1,5),"skill, attack:2, charge","attack, burst","attack; delay(%d); prune charge"%R.randint(20,90)]+["charge"]*(R.random()<.03))
    if .75<=x<.87 and c in ('aino',): x=.6 # no charged attack in gcsim
    if c=="anastasya" and .5<=x<.94: return R.choice(["skill[hold=1], attack:5","skill[hold=1], burst, attack:5, attack:5","skill, burst","attack:5","dash","attack[travel=%d]"%R.randint(1,30),"burst","dash, jump","skill[hold=1], skill"]+(["aim","aim[hold=0]","aim[weakspot=1]","skill[unseal=%d]"%R.randint(1,4)] if R.random()<.15 else []))
    if c=="ayato" and x<.27: return R.choice(["skill","skill"+R.choice(HOLD[c])])+R.choice(["",", attack:%d"%R.randint(3,15)])
    if c=="clorinde" and x<.35: return "skill, "+R.choice(["attack:3, skill, attack:3, skill, attack:3, skill","burst, skill, attack:2, skill","attack:%d, skill, attack:%d, skill"%(R.randint(1,6),R.randint(1,3)),"skill, attack:4","dash, attack:5, skill","attack:3"])
    if c=="mualani" and x<.45: return ("walk, " if R.random()<.2 else "")+"skill, "+R.choice(["dash, attack, dash, attack, walk[f=30], attack","walk[f=%d], attack, jump, attack, dash, jump, attack"%R.randint(1,150),"walk[f=%d], attack, walk[f=%d], attack, walk[f=60], attack, dash"%(R.randint(20,150),R.randint(1,120)),"attack:3","skill","jump, dash, jump, attack, skill","burst, attack"]+["attack[travel=3], burst[travel=%d]"%R.randint(1,300)])
    if c=="sigewinne" and .27<=x<.42: return R.choice(["burst","burst, dash[pickup_droplets=2]","skill, burst, attack","burst[ticks=%d], %s"%(R.randint(0,16),R.choice(["dash","jump, attack","dash[pickup_droplets=1]","dash, attack:2"]))]+["burst[ticks=3], attack"]*(R.random()<.03))
    if c=="sigewinne" and .5<=x<.94 and R.random()<.7: return R.choice(["aim[hold=2]","aim[hold=2,weakspot=1]","aim[hold=2,travel=%d]"%R.randint(0,30),"aim","dash[pickup_droplets=%d]"%R.randint(0,5),"skill, dash[pickup_droplets=2]","dash[pickup_droplets=9], attack:3","skill, dash","walk"])
    if c=="aloy" and .75<=x<.87: return R.choice(["aim","aim[hold=0]","aim[weakspot=1]","aim[travel=%d,weakspot=1]"%R.randint(0,30)])
    if c=="citlali" and .75<=x<.8: return "charge[travel=%d]"%R.randint(0,30)
    if c=="lyney" and .5<=x<.9: return R.choice(["aim","aim, aim","aim[weakspot=1], aim[weakspot=1]","aim[weakspot=1], aim[weakspot=1]","aim, skill","aim[weakspot=1]","aim[travel=%d,c6_travel=%d]"%(R.randint(0,40),R.randint(0,40)),"aim[hold=1]","aim[hold=0,weakspot=1]","aim[hold=1,travel=%d,weakspot=1]"%R.randint(0,30),"attack:%d, aim"%R.randint(1,3)]+["attack:4, aim"]*(R.random()<.03))
    if c=="lyney" and .27<=x<.4: return "burst, skill"
    if c=="wriothesley" and .5<=x<.94: return R.choice(["skill, attack:5","skill, attack:5, charge","attack:5, charge","attack:3, charge","attack:2, dash, attack:3","attack:3, skill, attack:3","attack:5, attack:5","attack, charge","burst"]+["charge"]*(R.random()<.05))
    if c=="mitya" and .5<=x<.87: return R.choice(["charge","attack:2, charge","charge, charge","attack:3","skill[hold=1], charge","skill[recast=1]","skill, skill[recast=1], charge","burst, charge" if R.random()<.2 else "charge"])
    if c=="flins" and .5<=x<.87: return R.choice(["skill, attack:5","skill, skill, burst","skill, attack:3, skill","skill, charge","skill, skill, attack:5, burst","attack:5","charge"])
    if c=="varka" and .2<=x<.94 and R.random()<.7: return R.choice(["skill, attack:5, skill, charge, attack:5","skill, skill, charge, attack:5, skill","skill, charge, skill, attack:5, attack:5, charge, attack:5, skill","skill, attack:%d, skill"%R.randint(1,5),"skill, charge, charge, charge","skill, attack:5, attack:5, attack:5, attack:5, skill, charge","skill, burst, attack:3, skill, attack:3, charge","skill, walk, attack:2, dash, attack:2, skill","charge","attack:%d, charge"%R.randint(1,5)])
    if c=="vesna" and .2<=x<.94 and R.random()<.7: return R.choice(["skill, skill, skill, attack:6, skill, attack:6, skill","skill, attack:6, skill, skill, skill","skill, attack:3, charge, skill, burst, skill, skill","skill, skill, skill, attack:4, attack:4","skill, attack:%d, skill"%R.randint(1,6),"skill","burst, skill","attack:%d, charge"%R.randint(1,5),"skill, "+", ".join(["attack:5, skill"]*7)])
    if c=="lohen" and .2<=x<.94 and R.random()<.7: return R.choice(["skill, attack:5, attack:3, skill, burst","skill, attack:3, charge, attack:4, charge, skill","skill, burst, attack:5, skill","skill, attack:%d, charge"%R.randint(1,4),"attack:%d, charge"%R.randint(1,4),"skill, "+", ".join(["attack:5, attack:2, skill"]*R.randint(1,6)),"skill"])
    if c=="valeriy" and .2<=x<.94 and R.random()<.7: return R.choice(["skill, charge","skill, burst, charge","skill, burst","burst","skill","attack:%d, charge"%R.randint(1,2),"skill, attack:%d, charge"%R.randint(1,2),"skill, charge","burst, skill, charge"])
    if c=="columbina" and .75<=x<.87: return R.choice(["charge","charge, charge, charge","attack:3, charge","skill, charge, charge"])
    if c=="lauma" and .4<=x<.9: return R.choice(["charge","charge, walk[f=%d]"%R.randint(1,300),"charge, jump, walk[f=60], attack","charge, attack:2","charge, charge","burst, skill[hold=1]","skill[hold=1], burst","burst, charge","skill[hold=1]","skill, attack:3","attack:3, attack:3","burst, attack:5"])
    if c=="nefer" and .1<=x<.9:
        ca=lambda: "charge"+R.choice(["","","[early_cancel=1]","[hold=%d]"%R.randint(1,160),"[hold=%d,early_cancel=1]"%R.randint(1,160),"[hold=150]"])
        return R.choice(["skill, walk[f=%d], "%R.randint(380,520)+ca()+", "+ca()+", "+ca()]*2+["skill, "+ca(),"skill, "+ca()+", "+ca(),"skill, "+ca()+", "+ca()+", "+ca(),"skill, "+ca()+", "+ca()+", "+ca()+", "+ca(),"skill, "+ca()+", burst, "+ca(),"attack:%d, "%R.randint(1,4)+ca(),"burst, "+ca(),ca()+", dash",ca(),"skill, burst","skill, skill","burst","attack:4, attack:2"])
    if c=="zibai" and .1<=x<.9:
        e=lambda: "attack:%d, skill"%R.randint(3,9)
        return R.choice(["skill, "+e(),"skill, "+e()+", "+e(),"skill, "+", ".join(e() for _ in range(R.randint(3,6))),"skill, attack:%d, dash, attack:3"%R.randint(1,4),"skill, attack:3, charge, attack:3","skill, burst, "+e()+", attack:4","skill, attack:5","attack:4, attack:2","burst","attack:%d, charge"%R.randint(1,3),"dash"])
    if c=="danica" and .75<=x<.87: return R.choice(["attack[hold=1]","attack[hold=1], attack:3","skill, attack:4","attack:4, skill"])
    if c=="alhaitham" and .5<=x<.87 and R.random()<.5: return R.choice(["skill, attack:5","skill[hold=1], low_plunge","skill[hold=1], low_plunge[short=1]","skill[hold=1], low_plunge, attack:4, charge","attack:3, charge","burst, attack:5, attack:5, attack:5"]+["low_plunge"]*(R.random()<.02))
    if c=="cyno" and .5<=x<.94: return R.choice(["burst, attack:5, skill, attack:4, charge","burst, attack:3, skill, dash, attack:2, skill","skill, attack:4, charge","skill, attack:5, attack:4, skill","skill, attack:3, skill, attack:4","attack:4, charge","burst, attack:5, attack:5, skill, attack:5, attack:5, skill, attack:5, attack:5","dash"])
    if c=="nilou" and .5<=x<.94: return R.choice(["skill, attack:3","skill, attack:3","skill, skill:3","skill, skill:3","skill, attack, skill:2","skill, skill:2, attack","skill, skill:2, burst","skill, attack:2, attack[travel=%d]"%R.randint(0,30),"attack:5","attack:3, charge"])
    if c=="amber" and .75<=x<.82: return R.choice(["aim[bunny=1]","aim[bunny=1,travel=3]","skill, aim[bunny=1]","skill, aim"])
    if c=="sethos" and .75<=x<.87: return "aim"+R.choice(["","","[hold=1]","[hold=0]","[weakspot=1]","[hold=1,weakspot=1]","[travel=%d]"%R.randint(1,30)])
    if c=="itto" and .5<=x<.94: # with nothing to spend a second charged attack in a row stops the fight
        n=R.randint(1,6)
        return R.choice(["dash","attack:2, dash, attack:3","attack:3, skill, attack:2","skill, charge","attack:4","burst[prestack=1]","attack, burst[prestack=1]","charge"])  if R.random()<.35 else "attack:%d, "%R.randint(2,4)+", ".join(["charge"]*(n if R.random()<.03 else 1))
    if c=="chiori" and x<.4: return R.choice(["skill, skill","skill[hold=1], skill","skill, attack:4","skill[hold=1], low_plunge","skill[hold=1], low_plunge","burst","skill, dash","attack:3, charge"])
    if c=="xilonen" and x<.4: return R.choice(["skill, attack:4","skill, attack:4, attack:4","skill, attack:4, attack:4","skill, attack:2, dash, attack:4","skill, dash, jump, attack:3","attack:5","skill, attack:4, attack:4, attack:4, attack:4, attack:4, attack:4, attack:4","skill, attack:2, burst, attack:2","skill, attack:3, skill, attack:2","skill, attack:4, charge" if R.random()<.05 else "attack:2, charge"])
    if c=="kachina" and x<.35: return R.choice(["skill[hold=1], attack:4, attack:4","skill[hold=1], attack:2, skill[recast=1], attack:2","skill, skill[recast=1], attack:4","skill, burst","burst, skill","skill[hold=1], burst","skill[recast=1], attack:3","attack:2, charge"])
    if c=="skirk" and .5<=x<.94: return R.choice(["skill, attack:%d"%R.randint(1,6),"skill, attack:5, attack:5","skill, burst, attack:5, attack:5","skill, attack:%d, charge"%R.randint(1,4),"skill, dash, attack:3, dash","charge","burst, attack:3","attack:%d, charge"%R.randint(1,4),"attack:5"]) if R.random()<.5 else R.choice(["attack:5, attack:5","charge","dash","attack:%d, charge"%R.randint(1,4)])
    if c=="ifa" and .27<=x<.97 and R.random()<.8:
        shot=lambda: R.choice(["attack:%d"%R.randint(1,6),"charge","charge, charge","charge, charge, charge, charge","charge[travel=%d]"%R.randint(1,20),"attack[travel=%d]"%R.randint(1,20),"dash"]); low="low_plunge"+R.choice(["","[collision=1]"])
        return R.choice(["skill, "+", ".join(shot() for _ in range(R.randint(1,6))),"skill, "+shot()+", skill, "+low,"skill, "+shot()+", "+R.choice(["skill[hold=1]","skill[hold=1,collision=1]"])+", "+shot(),"skill, burst, "+shot(),"skill, dash:6, "+low,"skill, charge:15, "+low,"burst, "+shot(),"skill, "+shot()+", burst, skill","skill, walk","attack:%d, charge"%R.randint(1,3)])
    if c=="varesa" and .27<=x<.97 and R.random()<.85:
        high="high_plunge"+R.choice(["","","[collision=1]"]); go=lambda: R.choice(["charge","attack","charge"])+", "+high
        return R.choice(["skill, "+go(),"skill, "+go()+", skill, "+go(),"skill, "+go()+", skill, "+go()+", burst","skill, "+go()+", skill, "+go()+", skill, "+go()+", burst, attack:3","skill, burst, "+go(),"burst, "+go()+", burst","burst, skill, "+go()+", burst, "+go(),"attack:%d, "%R.randint(1,5)+"charge, "+high,"charge","attack:%d"%R.randint(1,6),"burst, attack:%d"%R.randint(1,6),"charge, "+high+", dash","skill, "+go()+", attack:4"]+(["high_plunge","low_plunge"] if R.random()<.02 else []))
    if c=="iansan" and .27<=x<.97 and R.random()<.6:
        return R.choice(["skill, charge","skill, attack","skill, charge, burst","burst, skill, charge","skill, dash, jump, charge","burst, attack:3, dash, jump","skill, attack:%d, charge"%R.randint(2,4),"skill, burst, dash, dash, dash","burst","skill, dash:6","attack:%d, charge"%R.randint(1,3)])
    if c=="chasca" and .27<=x<.97 and R.random()<.8:
        aim=lambda: "aim"+R.choice(["","","","[bullets=%d]"%R.randint(1,6),"[weakspot=1]","[hold=0]"]); low="low_plunge"+R.choice(["","[collision=1]"])
        return R.choice(["skill, "+", ".join(aim() for _ in range(R.randint(1,6))),"skill, attack:%d, "%R.randint(1,4)+aim(),"skill, "+aim()+", dash, "+aim()+", dash, attack","skill, burst, "+aim()+", skill, "+low,"skill, "+aim()+", skill, "+low,"skill, dash:6, "+low,"skill, attack:%d, skill, attack:2"%R.randint(1,20),"burst, "+low,aim()+", attack:3","skill, "+", ".join([aim()]*6)+", "+low,"skill, delay","burst, skill"]).replace("delay",R.choice(["attack","walk"]))
    if c[6:]=="geo" and .27<=x<.4: return "burst[%s=%d]"%R.choice([("hits",0),("hits",2),("construct_limit",0),("construct_limit",2),("hits",1)])
    if c[6:]=="hydro" and .5<=x<.94 and R.random()<.4: return R.choice(["skill[hold=1], dash[pickup_droplets=%d]"%R.randint(0,5),"dash[pickup_droplets=2]","dash[pickup_droplets=9], attack:3","skill[hold=1], attack:2, dash[pickup_droplets=1], burst"])
    if x<.27: return "skill"+(R.choice(HOLD[c]) if c in HOLD and R.random()<.4 else "")
    if x<.33 and c=="ningguang": return R.choice(["dash, attack","attack:3, charge","attack:2, charge","burst[travel=%d]"%R.randint(1,30),"burst[jade=3,screen=2]","burst, charge","skill, burst"])
    if x<.5: return "burst"+("[travel=%d]"%R.randint(1,30) if c=="durin" and R.random()<.3 else "")
    if x<.75: return f"attack:{R.randint(1,6)}"
    if x<.87 and c=="neuvillette": return "charge"+R.choice(["","","[short=1]"]) if R.random()<.7 else f"charge[ticks={R.randint(1,20)}], "+R.choice(["dash","skill","jump"])
    if c=="mavuika" and .6<x<.94: return R.choice(["charge","charge, charge","charge, charge, charge[final=1]","charge[final=1]","charge[hold=%d]"%R.randint(1,60),"dash","dash[travel=%d]"%R.randint(1,26),"dash[collision=0]","dash, charge","attack:%d, charge"%R.randint(1,4)])
    if x<.87 and c=="arlecchino" and R.random()<.6: return R.choice(["charge","charge[early_cancel=1], dash","attack:2, charge"])
    if x<.87 and c=="yoimiya" and R.random()<.4: return "aim"+R.choice(["[hold=2]","[hold=3]","[hold=4]","[hold=4,kindling_travel=%d]"%R.randint(0,50),"[hold=4,weakspot=1]"])
    if x<.87 and C[c]=="bow": return R.choice(["aim","aim[weakspot=1]","aim[hold=0]","aim[travel=%d]"%R.randint(1,30)]+(["aim[hold=2]","aim[wreath=20]","aim, aim, aim"] if c=="tighnari" else [])) if c!="yelan" else "aim"
    if x<.87 and c=="wriothesley": return "attack:5, charge"
    if x<.87: return "charge"+R.choice(["","","[frames=%d]"%R.randint(20,400),"[beams=%d]"%R.randint(1,3)]) if c=="sandrone" else f"attack:{R.randint(1,3)}, charge" if (C[c] in("sword","spear") or c=="shikanoinheizou") and c!="furina" else "charge"
    if x<.94: return "dash"
    return R.choice(["jump","attack, dash","jump, attack","walk","walk[f=%d], attack"%R.randint(1,40),"attack:2, walk"])
def flies(c,x): # a plunge on the ground ends the fight
    if R.random()<.005 or x[:5]=="burst": return ""
    return f"if .{c}.status.xianyun-airborne-buff > 0{' || .xiao.status.xiaoburst > 0' if c=='xiao' else ''} "
def stance(x): # his bow and his blades have actions of their own
    if R.random()<.03: return ""
    if "aim" in x: return "if !(.tartaglia.status.tartagliamelee > 0) "
    if ", charge" in x: return "if .tartaglia.status.tartagliamelee %s 0 "%("<=" if "skill" in x else ">")
    return ""
def kinich():
    """in his nightsoul's blessing a skill without all the points and a charged attack stop the fight"""
    sk=lambda: "skill"+R.choice(["","","","[hold=%d]"%R.choice([1,2,40,200,400]),"[travel=%d]"%R.randint(0,40)])
    end=R.choice(["","",f"if .kinich.nightsoul.points > {R.randint(5,19)} {{ break; }}","if .kinich.burst.ready { kinich burst; }",R.choice(TEAM)+" attack;"])
    return f"if .kinich.skill.ready && !.kinich.nightsoul.state {{ kinich {sk()}; }} while .kinich.nightsoul.state {{ kinich attack[direction={R.choice([1,-1])}]"+R.choice(["",", dash",", attack",", jump"])+f"; if .kinich.nightsoul.points == 20 {{ kinich {sk()}; }} {end} }}"
GUARD=dict( # what a script asks before an action that is an error at the wrong moment
 skirk=dict(skill="!(.skirk.status.seven-phase-flash > 0)"),
 ifa=dict(jump="!.ifa.nightsoul.state",low_plunge=".ifa.status.ifa-plunge-available > 0"),
 iansan=dict(charge=".iansan.normal > 1 || .iansan.status.fast-skill > 0"),
 lauma=dict(dash="!(.lauma.status.lauma-spirit-envoy > 0)",jump="!(.lauma.status.lauma-spirit-envoy > 0)"),
 chasca=dict(jump="!.chasca.nightsoul.state",low_plunge=".chasca.status.chasca-plunge-available > 0"),
)
def line(c):
    if c=="kinich" and R.random()<.5: return kinich()
    a=[act(c) for _ in range(R.randint(1,4))]
    if c in GUARD and R.random()<.98: a=[p for x in a for p in x.split(", ")]
    if c=="yumemizukimizuki": a=["walk" if x.startswith("walk") else x for x in a]
    # a burst that is not ready stops the fight until the energy comes: rare, but there
    s=" ".join(f"{flies(c,x)}{{ {c} {x}; }}" if "jump, " in x and "_plunge" in x and c in FLY and flies(c,x) else f"{stance(x)}{{ {c} {x}; }}" if c=="tartaglia" and stance(x) else f"if .wanderer.status.windfavored-state > 0 {{ {c} {x}; }}" if c=="wanderer" and "plunge" in x and R.random()<.99 else f"if .dew > 0 {{ {c} {x}; }}" if c=="lauma" and "hold" in x and R.random()<.98 else f"if {GUARD[c][x.split('[')[0]]} {{ {c} {x}; }}" if x.split("[")[0] in GUARD.get(c,()) and R.random()<.995 else f"if !(.clorinde.status.clorinde-night-watch > 0) {{ {c} {x}; }}" if c=="clorinde" and "charge" in x and R.random()<.97 else f"if !(.mualani.nightsoul.state) {{ {c} {x}; }}" if c=="mualani" and "charge" in x and R.random()<.97 else f"if !(.ayato.status.soukaikanka > 0) {{ {c} {x}; }}" if c=="ayato" and "charge" in x and R.random()<.97 else f"if .mitya.status.mitya-skill-recast {{ {c} {x}; }}" if x.startswith("skill[recast") and R.random()<.97 else f"if !(.sethos.status.sethos-burst > 0) {{ {c} {x}; }}" if c=="sethos" and x[:3]=="aim" and R.random()<.97 else f"if .{c}.burst.ready {{ {c} {x}; }}" if x[:5]=="burst" and R.random()<.95 else f"{c} {x};" for x in a)
    if c=="kachina": # a ride has neither of these: they stop the fight; a skill that is not ready waits long
        s=" ".join(f"if {'!.kachina.mounted' if x in ('charge','dash') else '.kachina.twirly' if 'recast' in x else '!.kachina.twirly'} {{ kachina {x}; }}" if (x in ("charge","dash") or x[:5]=="skill") and R.random()<.97 else f"if .kachina.burst.ready {{ kachina {x}; }}" if x=="burst" and R.random()<.95 else f"kachina {x};" for x in ", ".join(a).split(", "))
    if c=="kinich": s=s.replace("kinich skill","if .kinich.skill.ready && (!.kinich.nightsoul.state || .kinich.nightsoul.points == 20) { kinich skill").replace("kinich charge;","if !.kinich.nightsoul.state { kinich charge; }"); s=re.sub(r"(points == 20\) \{ kinich skill[^;]*;)",r"\1 }",s)
    x=R.random()
    if c=="itto" and x<.5: return s+f" while .itto.tags.strStack > {R.choice([0,1,1])} {{ itto charge; {R.choice(['','','itto dash;','itto attack;'])} }}"
    if x<.25: return f"if .{c}.{R.choice(['skill','burst'])}.ready {{ {s} }}"
    if x<.33: return f"if .{c}.skill.ready && .{c}.burst.ready {{ {s} }} else {{ {line(c)} }}"
    if x<.42: return f"delay({R.randint(1,40)}); {s}"
    if x<.47: return f"delay(randnorm() * 4 + 6); {s}"
    if x<.5 and c=="hutao": return f"if !(.hutao.status.paramita > 0) {{ {s} }}"
    return s
ST=['a4-stacks', 'alley-flash-lockout', 'alyosha-a4', 'alyosha-burst', 'alyosha-c1', 'alyosha-c1-icd', 'alyosha-c6', 'alyosha-hunters-mark', 'alyosha-hunters-precision', 'alyosha-particle-icd', 'alyosha-ssc', 'archaic-2pc', 'archaic-4pc', 'bennett-c2', 'bennett-field', 'bennett-fire-weapon', 'bennett-hold-particle-icd', 'bennett-press-particle-icd', 'blackcliff-stack-1', 'blackcliff-stack-2', 'blackcliff-stack-3', 'blood-blossom', 'c6-count', 'center-of-attention', 'confirmation-of-purity', 'denial-of-darkness', 'dialoguesofthedesertsages-icd', 'durin-a1-black', 'durin-a1-hook-on-dmg', 'durin-burst-black', 'durin-burst-white', 'durin-c1', 'durin-c1-black-hook', 'durin-c1-white-hook', 'durin-c2-hook-on-dmg', 'durin-c4', 'durin-c6', 'durin-essential-transformation', 'durin-particle-icd', 'durin-skill', 'durin-skill-energy-icd', 'emblem-2pc', 'emblem-4pc', 'favonius-cd', 'freedom-dmg', 'freedom-sworn-cooldown', 'freedom-sworn-sigil-icd', 'furina-a1', 'furina-a4', 'furina-burst', 'furina-burst-damage-buff', 'furina-burst-heal-buff', 'furina-c2-hp', 'furina-c4', 'furina-c4-icd', 'furina-c6-icd', 'furina-c6-ousia-heal', 'furina-fanfare-debounce', 'furina-fanfare-on-heal', 'furina-fanfare-on-hp-drain', 'furina-skill', 'furina-skill-particle-icd', 'furnace-2pc', 'furnace-4pc', 'glad-2pc', 'glad-4pc', 'gleaming-moon-devotion-em', 'gleaming-moon-devotion-reaction', 'gleaming-moon-intent-cr', 'gleaming-moon-intent-reaction', 'golden-majesty', 'golden-majesty-icd', 'hutao-a1', 'hutao-a4', 'hutao-c4', 'hutao-c6', 'hutao-c6-icd', 'hutao-exit', 'mh-2pc', 'mh-4pc', 'nahida-a1', 'nahida-a4', 'nahida-c2', 'nahida-c2-def-shred-aggravate', 'nahida-c2-def-shred-quicken', 'nahida-c2-def-shred-spread', 'nahida-c2-lunarbloom', 'nahida-c2-reaction-dmg-buff', 'nahida-c4', 'nahida-c6', 'nahida-c6-icd', 'nahida-e', 'nahida-e-icd', 'nahida-e-particle-icd', 'nahida-q', 'nahida-q-within', 'nahida-tri-karma', 'nd-2pc', 'nd-4pc', 'nd-4pc-hydro', 'nd-burst', 'nd-charged', 'nd-normal', 'nd-plunge', 'nd-skill', 'nob-2pc', 'nob-4pc', 'paramita-ball-icd', 'pf-2pc', 'pf-4pc', 'pf-4pc-icd', 'raiden-a4', 'raiden-burst', 'raiden-burst-clear', 'raiden-c2-hook', 'raiden-c4', 'raiden-e', 'raiden-eye', 'raiden-particle-icd', 'raiden-particle-stacks', 'raiden-stacks', 'rainbow-serpent-bow', 'royal-icd', 'sacrificial-cd', 'silken-moon-2pc', 'silken-moon-4pc', 'skys-unveiling-2pc', 'skys-unveiling-4pc', 'song-of-the-vigil-atk', 'song-of-the-vigil-energy', 'song-of-the-vigil-energy-icd', 'spiritbreath-thorn-icd', 'sturdy-bone', 'surging-blade-icd', 'the-catch', 'toukaboushigure-cursed-parasol', 'toukaboushigure-icd', 'waveridingwhirl-buff', 'waveridingwhirl-icd', 'xiangling-a4', 'xiangling-c1', 'xiangling-c2', 'xiangling-c6', 'xiangling-particle-icd', 'xingqiu-a4', 'xingqiu-burst-icd', 'xingqiu-c2', 'xingqiu-c6', 'xingqiu-orbital', 'xingqiu-particle-icd', 'yelan-a1', 'yelan-a4', 'yelan-c4', 'yelan-particle-icd', 'yelan-skill-marked']
MOON={"ineffa","columbina","flins","lauma","nefer","zibai","linnea","jahoda","aino"} # who make reactions lunar
NUM=["normal","swap.ready","dash.ready","skill.ready","weapon","energy","energymax","hpratio","hp","hpmax","cons","onfield","bol","bolratio","skill.cd","burst.cd","skill.charge"]
OWN=dict(
 kachina=["mounted","twirly","nightsoul.points","nightsoul.state"],
 xilonen=["nightsoul.points","nightsoul.state"],
 itto=["tags.strStack","slash.current","slash.next","will-c6-proc"],
 albedo=["elevator","c2stacks"],
 ningguang=["jadeCount","prevAttack"],
 faruzan=["hurricane-count"],shikanoinheizou=["declension"],vodyanitsa=["lead-vocal","chorus"],nicole=["projections"],escoffier=["c2-count","c4-count","c6-count"],wriothesley=["gracious-rebuke","gracious-rebuke-unveiling"],mitya=["beacons","core"],durin=["a4-stacks"],luminecryo=["frostglow","icepoint"],aethercryo=["frostglow","icepoint"],
 alhaitham=["mirrors","c2-stacks"],
 kinich=["nightsoul.state","nightsoul.points","nightsoul.duration","blind_spot"],
 chasca=["bullet1","bullet3","bullet6","nightsoul.state","nightsoul.points","nightsoul.duration"],
 ifa=["nightsoul.state","nightsoul.points","nightsoul.duration"],
 varesa=["nightsoul.state","nightsoul.points","nightsoul.duration"],
 iansan=["nightsoul.state","nightsoul.points","nightsoul.duration"],
 skirk=["serpents_subtlety","void_rifts","a4_stacks","c6_stacks"],
 navia=["shrapnel"],zhongli=["shielded"],mona=["astral-glow","c6-stacks"],fischl=["oz","oz-source"],yanfei=["seal-count"],chevreuse=["overcharged-ball"],mavuika=["nightsoul.state","nightsoul.points","fightingspirit"],
 zibai=["radiance"],
 nefer=["veil","phantasm","shadow-dance"],
 columbina=["gravity","a1-stacks"],
 clorinde=["normal"],lyney=["propSurplusStacks"],aloy=["coil"],citlali=["stellar-blade","opal-fire","c6-stacks","nightsoul.state","nightsoul.points","nightsoul.duration"],
 mualani=["momentum","nightsoul.state","nightsoul.points","nightsoul.duration"],
 danica=["will","form","purge-ready"],neuvillette=["droplets","droplets-c6"],odette=["a1-stacks-self","a1-stacks-other"])
BLOOM="nilou barbara xingqiu kokomi mona yelan candace furina neuvillette collei kaveh kirara nahida tighnari yaoyao alhaitham baizhu emilie kinich lauma nefer columbina".split()
BLOOM+=["aino"]
TRAVEL="ningguang aloy sigewinne citlali lyney ifa chasca faruzan gorou klee amber collei sethos diona ganyu kokomi yumemizukimizuki ororon kujousara tighnari yanfei yelan fischl vodyanitsa".split()
TRAVEL+=["yoimiya","venti","tartaglia","wanderer"]
OWN["wanderer"]=["skydweller-points"]
OWN["xianyun"]=["adeptal-assistance"]
TRAVEL+=["xianyun"]
TRAVEL+=["jahoda"]
TRAVEL+=["linnea"]
OWN["vesna"]=["sword-essence","sword-essence-parts","sword-level","disciplinary-action"]
OWN["lohen"]=["joy","will-to-win","special-skills"]
OWN["valeriy"]=["momentum"]
for twin in ("aether","lumine"):
    OWN[twin+"geo"]=["tags.wall"]
    OWN[twin+"electro"]=["tags.generated"]
    OWN[twin+"pyro"]=["nightsoul.state","nightsoul.points","nightsoul.duration"]
TEAM=[]
FLY="xiao xianyun arlecchino ayaka barbara bennett candace charlotte chongyun dehya diluc dori escoffier freminet furina gaming shikanoinheizou hutao kaeya kaveh kazuha keqing klee lanyan lisa lynette navia noelle qiqi raidenshogun razor rosaria sucrose wriothesley xiangling xinyan yaemiko yanfei".split() # their plunges after a jump under the burst of Xianyun are ported
FLY+=["luminepyro","luminecryo"]
FLY+=["albedo","alhaitham","ayato","cyno","emilie","eula","itto","varesa","xilonen"]
def num(t,d=0):
    x=R.random(); c=R.choice(t)
    if c in OWN and R.random()<.3: return f".{c}.{R.choice(OWN[c])}"
    if d>2 or x<.2: return str(R.choice([0,1,2,3,5,10,.5,2.5]))
    if x<.5: return f".{c}.{R.choice(NUM)}"
    if x<.55: return R.choice([".stam",".keys.weapon.favoniuslance",".airborne",".status."+R.choice(FIELDS),f".{R.choice(t)}.infusion."+R.choice(INFUSIONS),".previous-action == .action."+R.choice(["skill","burst","attack","swap","charge"]),".previous-char == .keys.char."+R.choice(t),".gadgets.crystallizeshard."+R.choice(["all","pyro","hydro","electro","cryo"]),"is_even(rand()*10)",'pick_up_crystallize("any")'])
    if x<.57 and MOON&set(t): return "."+R.choice(["dew","verdant-dew","moonridge-dew","status.lunarcharged-cloud","construct.count.lunar_crystallize","construct.duration.lunar_crystallize"])
    if x<.57 and R.random()<.4: return ".construct."+R.choice(["count.","duration."])+R.choice("ningguang zhongli albedo itto kachina traveler_skill traveler_burst".split())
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
TEAM=[]
FX=[]
def script(t):
    TEAM[:]=t
    o=[f"active {R.choice(t)};"]
    if MOON&set(t) and R.random()<.1: o.append(f"set_starting_verdant_dew({R.randint(0,3)});")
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
    for x in json.load(open(os.environ["SCRIPTS"])):
        t=[c for c in C if re.search(r"\b%s\b"%c,x)]
        if len(t)==4 and re.search(r"active (\w+)",x)[1] in t and (not NEW or set(NEW)&set(t)): LIB.append((t,x))
def job():
    global SEASON
    SEASON=R.random()<(1 if os.environ.get("EFFECTS") else .4) # effects of a season of the game, on anybody
    kill=R.random()<.3 # until the enemy is dead or the script ends
    known=LIB and R.random()<.5
    t=R.sample(list(C),4)
    if NEW:
        t=R.sample(NEW,R.randint(1,min(len(NEW),4))); t+=R.sample([x for x in C if x not in t],4-len(t)); R.shuffle(t)
    if "nilou" in t and R.random()<.7: # her cores need a team of hydro and dendro
        t=["nilou"]+[x for x in t if x in NEW and x in BLOOM and x!="nilou"]; t+=R.sample([x for x in C if x in BLOOM and x not in t],4-len(t)); R.shuffle(t)
    if {"lauma","nefer"}&set(NEW) and R.random()<.6: # they need hydro
        t=[x for x in t if x in NEW]; t+=R.sample([x for x in C if x in BLOOM and x not in t],4-len(t)); R.shuffle(t)
    if "zibai" in NEW and R.random()<.6: # she needs hydro and geo
        t=[x for x in t if x in NEW]; t+=R.sample([x for x in C if x in BLOOM[:9]+"columbina illuga gorou zhongli albedo chiori kachina ningguang noelle navia yunjin xilonen itto ayato mualani sigewinne".split() and x not in t],4-len(t)); R.shuffle(t)
    if "luminecryo" in t and "aethercryo" in t: t[t.index("aethercryo")]=R.choice([x for x in C if x not in t])
    for x in t: # no twins of one element
        if x[:6]=="aether" and "lumine"+x[6:] in t: t[t.index(x)]=R.choice([y for y in C if y not in t and y[:6]!="aether"])
    if known: t,known=R.choice(LIB)
    TEAM[:]=t
    res=" ".join(f"{e}={R.choice([.1,.1,-.2,.5,.8])}" for e in "pyro hydro electro dendro anemo geo cryo physical".split())
    o=[f"options iteration=1 {'damage_mode_duration=%d '%R.choice([30,60,90,120]) if kill and R.random()<.97 else '' if R.random()<.02 else 'duration=%d '%R.choice([30,60,90,90,120])}swap_delay={R.choice([1,4,12,12])};",
       f"target lvl={R.choice([80,95,100,103])} {res} radius={R.choice([.5]+[1,2,2,3]*4)} pos=0,{R.choice([3.5,6.0] if R.random()<.08 else [1.0,1.0,1.0,2.0,2.4,2.4,2.4,2.4,2.4,2.4,2.4,2.4,2.4,2.6])} particle_threshold={R.choice([50000,250000,1000000])} particle_drop_count={R.choice([1,1,1,2,.5])}{' hp=%d'%R.choice([200000,500000,1000000,2000000,4000000,999999999]) if kill else ''}{R.choice([""]*9+[" freeze_resist=1"," freeze_resist=.5"])};"]
    if R.random()<.7: o.append(R.choice(["energy every interval=480,720 amount=1;","energy every interval=300,300 amount=3;","energy every interval=100,200 amount=4;"]))
    FX[:]=[R.choice(t),effects()] if SEASON and R.random()<float(os.environ.get("EFFECTS",".5")) else []
    for c in t: o+=char(c)
    x=known.split("\n") if known else script(t)
    if not known and R.random()<.7 and {"odette","sandrone"}&set(t): x=[l.replace("jump","dash") for l in x]
    if kill and R.random()<.5: # let the script end
        i=max(i for i,l in enumerate(x) if l.startswith("while")) if any(l.startswith("while") for l in x) else -1
        if i>=0: x[i]="for let once = 0; once < %d; once = once + 1 {"%R.randint(1,4)
    o+=x
    return "\n".join(o)
json.dump([job() for i in range(int(sys.argv[2]))],gzip.open(sys.argv[3],"wt"))
