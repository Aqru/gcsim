"""Checks single ports of the flat engine hit by hit, each in thousands of teams made around it.

ports.py check <dir>...    these ports, e.g. characters/klee weapons/bow/rust; also when gcsim has changed since
ports.py stamp <dir>...    the same, and stamps them if not one fight differs. `core` stamps the shared code after a run of everything
ports.py changed <commit>  checks the ports whose files differ from that commit
ports.py list <commit>     only names them
Options in the environment: TEAMS (6000) for each group, SEED (1)."""
import json,os,re,subprocess,sys,tempfile
HERE=os.path.dirname(os.path.abspath(__file__)); ROOT=os.path.dirname(os.path.dirname(HERE))
TEAMS=int(os.environ.get("TEAMS","6000")); SEED=os.environ.get("SEED","1")
GROUP=dict(char=("NEW",3),weapon=("WEAPONS",12),set=("GEAR",12)) # how many share the teams of a run
def run(*a,**k): return subprocess.run(a,cwd=ROOT,check=True,**k)
def check(dirs):
    tmp=tempfile.mkdtemp(); exe=os.path.join(tmp,"flatcheck")
    run("go","run","./cmd/flathash"); run("go","build","-o",exe,"./cmd/flatcheck")
    ports=subprocess.run([exe,"-ports"],cwd=ROOT,check=True,capture_output=True).stdout
    with open(os.path.join(HERE,"ports.json"),"wb") as f: f.write(ports)
    ports=json.loads(ports); lost=[d for d in dirs if d not in ports and d!="core"]
    if lost: sys.exit(f"no port in {' '.join(lost)}")
    runs=[({},TEAMS*4,"everything")] if "core" in dirs else []
    for kind,(env,n) in GROUP.items():
        d=[x for x in dirs if x in ports and ports[x]["kind"]==kind]
        for i in range(0,len(d),n): runs.append(({env:" ".join(m for x in d[i:i+n] for m in ports[x]["names"])},TEAMS," ".join(d[i:i+n])))
    bad=0
    for i,(env,teams,what) in enumerate(runs):
        f=os.path.join(tmp,"teams.json.gz"); seed=str(int(SEED)+i*1000)
        print(what,flush=True)
        run(sys.executable,"-I",os.path.join(HERE,"teams.py"),seed,str(teams),f,env={**os.environ,**env})
        bad+=subprocess.run([exe,"-stale","-teams",f,"-seed",seed,"-min",str(teams//4)],cwd=ROOT).returncode!=0
    if bad: sys.exit(f"{bad} of {len(runs)} runs failed: nothing is stamped")
def changed(ref):
    files=subprocess.run(["git","diff","--name-only",ref,"--","internal"],cwd=ROOT,check=True,capture_output=True,text=True).stdout.split()
    dirs={re.sub("^internal/","",os.path.dirname(x)) for x in files}
    with open(os.path.join(HERE,"ports.json")) as f: ports=json.load(f)
    return sorted(d for d in dirs if d in ports)
if len(sys.argv)<3 or sys.argv[1] not in("check","stamp","changed","list"): sys.exit(__doc__)
if sys.argv[1]=="list": print(*changed(sys.argv[2]),sep="\n"); sys.exit(0)
dirs=changed(sys.argv[2]) if sys.argv[1]=="changed" else [re.sub("^(./)?internal/","",d).strip("/") for d in sys.argv[2:]]
if not dirs: sys.exit(0)
check(dirs)
if sys.argv[1]=="stamp":
    run("go","run","./cmd/flathash","-stamp",*[d if d=="core" else "internal/"+d for d in dirs])
