package effects

import (
	"slices"
	"strconv"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

type (
	// Host is the engine. Opponents are numbers from 0, -1 is nobody in particular.
	Host interface {
		Frame() int
		Active() int
		ElementOf(char int) attributes.Element
		Shielded(char int) bool
		Polestar(char int) bool
		Quickened(enemy int) bool
		Burning(enemy int) bool
		// HasStacks and KeepStacks are a status of the opponent, which hitlag makes longer.
		HasStacks(enemy, effect int) bool
		KeepStacks(enemy, effect, dur int)
		// TakeRes is RES i of the effect.
		TakeRes(enemy, effect, i, dur int, ele attributes.Element, v float64)
		// After calls Run with arg.
		After(arg, delay int)
		// AddEnergy to a character, or to everybody for -1.
		AddEnergy(char int, v float64)
		Heal(char int, part float64)
		// AddCore is called only from React.
		AddCore(char, enemy int)
		MaxEM() float64
		Blow(effect, char, enemy int, dmg float64, delay int)
	}

	// Team plays the effects of a team. State is the part that a new fight starts anew.
	Team struct {
		Effects []Effect
		State   []State
		host    Host
		enemies int
		each    []float64 // how much more the blow of an effect is with this team
	}

	// State is that of an effect; stacks of opponents have one each.
	State struct {
		stacks, until            int
		next, nextCount, count   int
		waits, running, collects bool
		pool                     float64
	}
)

// What a task has to do.
const (
	taskPicked = iota
	taskAct
	taskTick
	taskPool
)

const nobody = 15

func NewTeam(all []Effect, host Host, chars, enemies int) *Team {
	enemies = max(enemies, 1)
	x := &Team{Effects: all, State: make([]State, len(all)*enemies), host: host, enemies: enemies, each: make([]float64, len(all))}
	for n := range all {
		x.each[n] = 1
		for c := range chars {
			if all[n].Each.Has(host.ElementOf(c)) {
				x.each[n] += all[n].BlowEach
			}
		}
	}
	return x
}

func pack(what, n, who, t int) int { return what | n<<4 | (who&nobody)<<12 | (t+1)<<16 }

// Run is for a task of Host.After.
func (x *Team) Run(arg int) {
	what, n, who, t := arg&15, arg>>4&255, arg>>12&nobody, arg>>16-1
	e, s := &x.Effects[n], &x.State[n]
	switch what {
	case taskPicked:
		s.waits = false
		x.count(n, who, t)
	case taskAct:
		x.act(n, who, t)
	case taskTick:
		if x.Level(e.While, t) == 0 || e.Full && !x.full(e.While, t) {
			s.running = false
			return
		}
		x.host.After(arg, e.Every)
		x.act(n, x.host.Active(), t)
	case taskPool:
		s.collects = false
		part := e.PoolPart
		if e.Per >= 0 {
			part += e.PoolStack * x.Level(e.Per, t)
		}
		x.host.Blow(n, x.host.Active(), t, s.pool*part, 0)
	}
}

// own are the stacks of an effect, on the opponent if they are there.
func (x *Team) own(n, t int) *State {
	if !x.Effects[n].Enemy {
		t = 0
	}
	s := &x.State[max(t, 0)*len(x.Effects)+n]
	switch e := &x.Effects[n]; {
	case s.stacks == 0:
	case e.Enemy:
		if !x.host.HasStacks(max(t, 0), n) {
			s.stacks = 0
		}
	case e.Dur > 0 && x.host.Frame() >= s.until:
		s.stacks = 0
	}
	return s
}

func (x *Team) full(n, t int) bool { return x.own(n, t).stacks >= x.Effects[n].Stacks }

// Level is how many times an effect gives what it gives.
func (x *Team) Level(n, t int) float64 {
	e, v := &x.Effects[n], 1.0
	switch {
	case e.Holds():
		v = float64(x.own(n, t).stacks)
	case e.While >= 0 && e.Full:
		if !x.full(e.While, t) {
			return 0
		}
	case e.While >= 0:
		v = x.Level(e.While, t)
	}
	if e.Flat {
		v = min(v, 1)
	}
	return v
}

func (x *Team) allowed(e *Effect, who, t int) bool {
	active := x.host.Active()
	switch {
	case e.By != 0 && (who == nobody || !e.By.Has(x.host.ElementOf(who))),
		e.Active && who != active && who != nobody,
		e.OffField && who == active,
		e.Shielded && !x.host.Shielded(active),
		e.Polestar && !x.host.Polestar(active),
		e.While >= 0 && (x.Level(e.While, t) == 0 || e.Full && !x.full(e.While, t)),
		e.Quickened && !x.host.Quickened(max(t, 0)),
		e.Burning && !x.host.Burning(max(t, 0)):
		return false
	}
	return true
}

// tell is for something that has happened.
func (x *Team) tell(n, who, t int) {
	if x.allowed(&x.Effects[n], who, t) {
		x.count(n, who, t)
	}
}

// clock has the waits of an effect, for each opponent their own if the stacks are.
func (x *Team) clock(n, t int) *State {
	if x.Effects[n].Enemy {
		return &x.State[max(t, 0)*len(x.Effects)+n]
	}
	return &x.State[n]
}

func (x *Team) count(n, who, t int) {
	e, f := &x.Effects[n], x.host.Frame()
	s := x.clock(n, t)
	if f >= s.nextCount { // it counts while it waits, but not more than it needs
		s.count = min(s.count+1, e.Need)
		s.nextCount = f + e.Gap
	}
	wait := s
	if e.CDOf >= 0 {
		wait = x.clock(e.CDOf, t)
	}
	if s.count < e.Need || f < wait.next {
		return
	}
	s.count = 0
	wait.next = f + e.Wait
	if e.Lag > 0 {
		x.host.After(pack(taskAct, n, who, t), e.Lag)
		return
	}
	x.act(n, who, t)
}

func (x *Team) act(n, who, t int) {
	e := &x.Effects[n]
	if who == nobody {
		who = x.host.Active()
	}
	if e.Holds() {
		x.gain(n, t)
	}
	if e.Adds >= 0 {
		x.gain(e.Adds, t)
	}
	if e.Energy != 0 {
		x.host.AddEnergy(-1, e.Energy)
	}
	if e.EnergyActive != 0 {
		x.host.AddEnergy(x.host.Active(), e.EnergyActive)
	}
	if e.HealPart != 0 {
		x.host.Heal(x.host.Active(), e.HealPart)
	}
	if e.Cores {
		x.host.AddCore(who, max(t, 0))
	}
	switch {
	case e.Pool != 0:
		x.State[n].collects = true
		x.host.After(pack(taskPool, n, who, t), e.Delay)
	case e.HasBlow():
		dmg := e.Blow
		if e.BlowStack != 0 {
			dmg += e.BlowStack * x.Level(e.Per, t)
		}
		if e.BlowEM != 0 {
			dmg += e.BlowEM * x.host.MaxEM()
		}
		dmg *= x.each[n]
		if dmg > 0 {
			for i := range e.Times {
				x.host.Blow(n, who, t, dmg, e.Delay+i*e.Apart)
			}
		}
	}
	if e.Takes >= 0 {
		if s := x.own(e.Takes, t); s.stacks > 0 {
			s.stacks--
		}
	}
	if e.Spend >= 0 {
		x.own(e.Spend, t).stacks = 0
	}
}

func (x *Team) gain(n, t int) {
	e, f := &x.Effects[n], x.host.Frame()
	s := x.own(n, t)
	if s.stacks < e.Stacks {
		s.stacks++
		if e.Group > 0 {
			x.share(n, t)
		}
	}
	s.until = f + e.Dur
	if e.Enemy {
		x.host.KeepStacks(max(t, 0), n, e.Dur)
		v := float64(s.stacks)
		if e.Flat {
			v = 1
		}
		if e.Per >= 0 {
			v *= x.Level(e.Per, t)
		}
		for i, r := range e.Res {
			x.host.TakeRes(max(t, 0), n, i, e.Dur, r.Element, -r.Value*v)
		}
		return
	}
	for i := n + 1; i < len(x.Effects); i++ {
		o, so := &x.Effects[i], &x.State[i]
		if o.Every > 0 && o.While == n && !so.running && (!o.Full || x.full(n, t)) {
			so.running = true
			x.host.After(pack(taskTick, i, nobody, t), 1)
		}
	}
}

// share takes a stack of another effect of the group, of the one that ends first, if there are too many.
func (x *Team) share(n, t int) {
	g := x.Effects[n].Group
	all, old := 0, -1
	for i := range x.Effects {
		if x.Effects[i].Group != g || !x.Effects[i].Holds() {
			continue
		}
		s := x.own(i, t)
		all += s.stacks
		if i != n && s.stacks > 0 && (old < 0 || s.until < x.own(old, t).until) {
			old = i
		}
	}
	if all > x.Effects[n].Stacks && old >= 0 {
		x.own(old, t).stacks--
	}
}

// React tells of Reactions[r]. t is the opponent.
func (x *Team) React(r, who, t int) {
	for n := range x.Effects {
		for _, have := range x.Effects[n].Reactions {
			if have != r {
				continue
			}
			e, s := &x.Effects[n], &x.State[n]
			if e.Pick == 0 || !strings.HasPrefix(Reactions[r].Name, "crystallize") {
				x.tell(n, who, t)
			} else if !s.waits && x.allowed(e, who, t) {
				s.waits = true
				x.host.After(pack(taskPicked, n, who, t), e.Pick-x.host.Frame()%e.Pick)
			}
		}
	}
}

// Landed tells of DMG to an opponent. blow is the effect it comes from, or -1.
func (x *Team) Landed(blow, who, t int, ele attributes.Element, tag attacks.AttackTag, crit bool) {
	for n := range x.Effects {
		e := &x.Effects[n]
		if blow >= 0 && e.After == blow || blow < 0 && e.Hit && e.Of.Match(ele, tag) && (!e.Crit || crit) {
			x.tell(n, who, t)
		}
	}
}

// Healed tells that a character has received so much HP.
func (x *Team) Healed(char int, hp float64) {
	for n := range x.Effects {
		e := &x.Effects[n]
		if !e.Heal || hp <= 0 {
			continue
		}
		s := &x.State[n]
		was := s.collects
		if !was {
			x.tell(n, char, -1)
			if !s.collects {
				continue
			}
			s.pool = 0
		}
		s.pool = min(s.pool+hp, e.Pool)
	}
}

// Swapped tells who comes to the field, CoreAppeared of a Dendro Core, InHarmony of Moondrift Harmony and InDebt of the Bond of Life.
func (x *Team) Swapped(next int) {
	for n := range x.Effects {
		if x.Effects[n].Swap {
			x.tell(n, next, -1)
		}
	}
}

// Acted tells that the active character has started Acts[a].
func (x *Team) Acted(a, who int) {
	for n := range x.Effects {
		if slices.Contains(x.Effects[n].Acts, a) {
			x.tell(n, who, -1)
		}
	}
}

func (x *Team) CoreAppeared() {
	for n := range x.Effects {
		if x.Effects[n].Core {
			x.tell(n, nobody, -1)
		}
	}
}

func (x *Team) InHarmony(who, t int) {
	for n := range x.Effects {
		if x.Effects[n].Harmony {
			x.tell(n, who, t)
		}
	}
}

func (x *Team) InDebt(char int) {
	for n := range x.Effects {
		if x.Effects[n].Debt {
			x.tell(n, char, -1)
		}
	}
}

// HitBonus is what effect n gives to a hit of this character.
func (x *Team) HitBonus(n, char, t int, ele attributes.Element, tag attacks.AttackTag) (dmg, cd float64) {
	e := &x.Effects[n]
	if !e.To.Match(ele, tag) || !x.forChar(e, char) {
		return 0, 0
	}
	v := x.Level(n, t)
	return e.Dmg * v, e.CDmg * v
}

// ReactBonus is what it gives to a reaction.
func (x *Team) ReactBonus(n, char int, tag attacks.AttackTag, amp info.ReactionType) float64 {
	e, sum := &x.Effects[n], 0.0
	for i := range e.React {
		if e.React[i].Match(tag, amp) {
			sum += e.React[i].Value
		}
	}
	if sum == 0 || !x.forChar(e, char) {
		return 0
	}
	return sum * x.Level(n, -1)
}

// Stat is what it gives to stat i of its list.
func (x *Team) Stat(n, i, char int) float64 {
	e := &x.Effects[n]
	if !x.forChar(e, char) {
		return 0
	}
	return e.Stats[i].Value * x.Level(n, -1)
}

func (x *Team) forChar(e *Effect, char int) bool {
	return (e.For == 0 || e.For.Has(x.host.ElementOf(char))) && (!e.ForActive || char == x.host.Active()) && (!e.ForShielded || x.host.Shielded(char))
}

// Names of the blows, and back: -1 for a hit of somebody else.
func BlowName(n int) string { return Abil + strconv.Itoa(n+1) }

func BlowOf(abil string) int {
	if len(abil) <= len(Abil) || abil[:len(Abil)] != Abil {
		return -1
	}
	n, err := strconv.Atoi(abil[len(Abil):])
	if err != nil {
		return -1
	}
	return n - 1
}
