# flat: a second engine for teams it knows

`pkg/flat` plays the same fight as gcsim, hit by hit and bit by bit, several times faster when a team plays many fights. It knows only what
was ported by hand. `flat.New` refuses every other team before the first fight (`Unsupported`), and that team runs on gcsim.
There is no approximate mode.

## Why it is fast

One `Sim` is built per config and plays all its fights; a fight starts by copying back the saved state. Tasks are
`Fn(arg int)` made once, buffs and statuses are found by number, the script is compiled to closures, auras decay
only when somebody looks, and frames in which nothing can happen are taken together.

## Porting a character, a weapon or a set

1. Put `flat.go` next to the gcsim code, in the same package, so that frames, multipliers and keys are shared, not copied.
2. `init` registers `newFlat`. It does what the gcsim constructor does and returns what `Init` does.
3. All that changes during a fight lives in `st := flat.Keep(s, &struct{...}{})`. A plain captured variable that
   changes is a bug: it leaks into the next fight.
4. Closures and `flat.Info` are made once in `newFlat`. What differs from call to call goes into the `arg` of the
   task; a float goes through `flat.Slots`.
5. Keep the order of gcsim: of subscriptions, of tasks and above all of `s.Rand` calls.
6. `c.Check` refuses parameters you did not port. If something can not be right, call `flat.Refuse` while the team is built.
7. If it has parameters or a habit of its own (holds, aims, a jump), teach them to `cmd/flatcheck/teams.py`; it knows the port itself from `ports.json`.
8. `python3 cmd/flatcheck/ports.py stamp characters/<name>` plays it in thousands of teams made around it and stamps it only if not one fight
   differs. Use more teams and new seeds for a character: `TEAMS=50000 SEED=7000`.

## The check

```
NEW="mavuika yelan" python3 cmd/flatcheck/teams.py 1 5000 /tmp/teams.json.gz   # NEW: they are in every team
go run ./cmd/flatcheck -teams /tmp/teams.json.gz -seed 1 -why
go run ./cmd/flatcheck -teams /tmp/teams.json.gz -seed 1 -one 17               # where the engines part
```

It plays every team on both engines with the same seed and compares every bit of every hit. 5000 teams take about three
seconds, and rare mistakes show once in thousands of fights, so take many new seeds.

## Traps already met

- gcsim keeps buffs and statuses in one list. `StatusIsActive` of a key may ask about an attack mod
  (`AttackModIsActive`), and `.char.status.key` of a script about a stat mod.
- Hyperbloom and burgeon happen to a dendro core. A gcsim listener that wants an enemy never hears them:
  leave them out (`flat.EnemyReaction`).
- A mistake of gcsim is ported too, with a comment, and fixed in both places together.
- A pattern has a direction only if its source is an `info.Target`; anything else silently looks forward.
- What a character does depends on the state before it: a jump out of a walk is another jump on Mavuika's bike.
- Teams people play never find everything. One wrong pattern showed in 14 of 12 434 random fights.

## When gcsim changes

Every port carries the hash of the gcsim code it was made from. `cmd/flathash` runs before each build and writes the
hashes of now to `sources_gen.go`; a port with another hash is off by itself, and a change of the shared code turns the
whole engine off. Comments and the lists of imports do not count. `ports.py stamp <dir>...` plays such a port again and stamps it if it is still
right; `ports.py stamp core` does that for the shared code. `ports.py changed <commit>` checks all ports that differ from a commit: a random
run of everything has too few teams with one port to find a small mistake in it.
