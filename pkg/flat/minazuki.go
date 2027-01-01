package flat

import "github.com/genshinsim/gcsim/pkg/core/action"

// Minazuki is template/minazuki: something that follows the normal attacks of the active
// character while a status of its owner lasts. delay is the attacker's AnimationStartDelay. onActive makes
// the ticks wait with the hitlag of the active character, not of the owner.
func (s *Sim) Minazuki(c *Char, status, icd Key, freq int, trigger func(), delay func(*Char) int, onActive bool) {
	wait := func() int {
		a := s.ActiveChar()
		if a.N0 != nil {
			a.N0()
		}
		return delay(a)
	}
	owner := func() *Char {
		if onActive {
			return s.ActiveChar()
		}
		return c
	}
	src := Keep(s, new(int))
	var tick Fn
	tick = func(at int) {
		if !c.StatusIsActive(status) || *src != at || s.State() != action.NormalAttackState {
			return
		}
		if s.ActiveChar().NormalCounter == 1 && s.F-s.started < wait() {
			return
		}
		trigger()
		owner().QueueTask(tick, at, freq)
	}
	start := Fn(func(int) {
		if !c.StatusIsActive(status) || c.StatusIsActive(icd) {
			return
		}
		trigger()
		*src = s.F
		owner().QueueTask(tick, s.F, freq)
	})
	s.OnStateChange(func(_, next action.AnimationState) {
		if next != action.NormalAttackState {
			return
		}
		if d := wait(); d > 0 {
			s.After(start, 0, d)
			return
		}
		start(0)
	})
}
