package flat

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const nightsoulBlessing = "nightsoul-blessing"

// Nightsoul is the state of a Natlan character, internal/template/nightsoul.
type Nightsoul struct {
	nightsoulState
	c      *Char
	key    Key
	fnExit Fn
	// Max, if set, is the most points there can be
	Max float64
	// Exit is what happens when the time of a blessing is over
	Exit func()
	// Extend are the states that do not let the time run out
	Extend []action.AnimationState
}

type nightsoulState struct {
	points float64
	exitAt int // frame the running timer is for, -1
	waits  int // the same of a timer that waits for the end of the animation, 0
}

// NewNightsoul is called once, while the team is built.
func (c *Char) NewNightsoul() *Nightsoul {
	n := &Nightsoul{c: c, key: c.S.Key(nightsoulBlessing)}
	c.ns = n
	n.exitAt = -1
	n.Exit = n.ExitBlessing
	Keep(c.S, &n.nightsoulState)
	n.fnExit = func(src int) {
		if n.exitAt != src {
			return
		}
		if !slices.Contains(n.Extend, c.S.State()) || c.S.active != c.Index {
			n.Exit()
			return
		}
		n.waits = src
		c.AddStatus(n.key, -1, false)
	}
	c.S.OnStateChange(func(_, _ action.AnimationState) {
		if src := n.waits; src != 0 {
			if n.exitAt == src {
				n.Exit()
			}
			n.waits = 0
		}
	})
	return n
}

func (n *Nightsoul) HasBlessing() bool { return n.c.StatusIsActive(n.key) }
func (n *Nightsoul) Points() float64   { return n.points }
func (n *Nightsoul) Duration() int     { return n.c.StatusDuration(n.key) }

func (n *Nightsoul) SetExitTimer(dur int) {
	if !n.HasBlessing() {
		return
	}
	if n.Duration() != dur {
		n.c.AddStatus(n.key, dur, true)
	}
	n.exitAt = n.c.S.F + dur
	n.c.QueueTask(n.fnExit, n.exitAt, dur)
}

// Enter gives the blessing for dur frames, -1 for ever.
func (n *Nightsoul) Enter(points float64, dur int) {
	n.points = points
	n.c.AddStatus(n.key, dur, true)
	if dur > 0 {
		n.SetExitTimer(dur)
	}
}

func (n *Nightsoul) ExitBlessing() {
	n.exitAt = -1
	n.c.DeleteStatus(n.key)
}

func (n *Nightsoul) clamp() {
	if n.Max > 0 && n.points > n.Max {
		n.points = n.Max
	} else if n.points < 0 {
		n.points = 0
	}
}

func (n *Nightsoul) Generate(x float64) {
	pre := n.points
	n.points += x
	n.clamp()
	for _, f := range n.c.S.on.generate {
		f(n.c.Index, n.points-pre)
	}
}

func (n *Nightsoul) Consume(x float64) {
	pre := n.points
	n.points -= x
	n.clamp()
	for _, f := range n.c.S.on.consume {
		f(n.c.Index, pre-n.points)
	}
}

func (n *Nightsoul) Clear() { n.points = 0 }

// Blessed tells whether the character is in a nightsoul's blessing.
func (c *Char) Blessed() bool { return c.StatusIsActive(c.S.nightsoul) }

// OnNightsoulBurst runs when the team triggers one.
func (s *Sim) OnNightsoulBurst(f func(h *Hit)) { s.on.burst = append(s.on.burst, f) }

// NightsoulBurst is one that a character makes with a hit.
func (s *Sim) NightsoulBurst(h *Hit) {
	for _, f := range s.on.burst {
		f(h)
	}
}

// OnNightsoulConsume runs when a character spends points.
func (s *Sim) OnNightsoulConsume(f func(char int, points float64)) {
	s.on.consume = append(s.on.consume, f)
}

// OnNightsoulGenerate runs when a character gets points, not when a blessing starts with some.
func (s *Sim) OnNightsoulGenerate(f func(char int, points float64)) {
	s.on.generate = append(s.on.generate, f)
}

// NightsoulPoints are those of the whole team.
func (s *Sim) NightsoulPoints() float64 {
	v := 0.0
	for _, c := range s.Chars {
		if c.ns != nil {
			v += c.ns.points
		}
	}
	return v
}

func (s *Sim) nightsoulBurst() {
	n := 0
	for _, c := range s.Chars {
		if c.Ref.CharZone == info.ZoneNatlan {
			n++
		}
	}
	if n == 0 {
		return
	}
	icd, k := [...]int{0, 18 * 60, 12 * 60, 9 * 60, 9 * 60}[n], s.Key("nightsoul-burst-icd")
	s.OnEnemyDamage(func(h *Hit) {
		if s.StatusDuration(k) > 0 || h.Element == attributes.Physical || h.Element == attributes.NoElement {
			return
		}
		for _, f := range s.on.burst {
			f(h)
		}
		s.StatusAdd(k, icd)
	})
}
