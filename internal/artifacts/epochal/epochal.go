package epochal

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Set struct {
	Index     int
	Count     int
	char      *character.CharWrapper
	core      *core.Core
	starSpark int
	src       int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{
		Count: count,
		char:  char,
		core:  c,
	}

	if count < 2 {
		return &s, nil
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.18
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("epochal-2pc", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			return m
		},
	})

	if s.Count < 4 {
		return &s, nil
	}

	cryoCR := 0.2
	stellarCryoCR := 0.4
	m2 := make([]float64, attributes.EndStatType)
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("epochal-4pc", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.Element != attributes.Cryo {
				return nil
			}

			if s.starSpark == 0 {
				return nil
			}

			if !atk.Info.AttackTag.IsStellar() {
				m2[attributes.CR] = cryoCR
				return m2
			}

			m2[attributes.CR] = stellarCryoCR
			return m2
		},
	})

	// AttackMods don't reach the character's share of stellar reactions
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != char.Index() || ae.Info.Element != attributes.Cryo {
			return
		}
		if s.starSpark == 0 || !ae.Info.AttackTag.IsStellarReact() {
			return
		}
		ae.Snapshot.Stats[attributes.CR] += stellarCryoCR
	}, "epochal-4pc-"+char.Base.Key.String())

	gainStarSpark := func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		// a new spark doesn't restart the timer that is already running
		if s.starSpark == 0 {
			s.startConsumeTimer()
		}
		s.starSpark = min(s.starSpark+1, 2)
	}
	c.Events.Subscribe(event.OnSkill, gainStarSpark, "epochal-4pc-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnBurst, gainStarSpark, "epochal-4pc-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnAttack, gainStarSpark, "epochal-4pc-"+char.Base.Key.String())

	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		next := args[1].(int)

		if next != s.char.Index() {
			return
		}

		if s.starSpark == 0 {
			return
		}
		s.startConsumeTimer()
	}, "epochal-4pc-"+char.Base.Key.String())

	return &s, nil
}

// startConsumeTimer replaces the previous timer. src is a counter and not the frame: a swap and the first action after it
// share a frame.
func (s *Set) startConsumeTimer() {
	s.src++
	src := s.src
	s.char.QueueCharTask(func() { s.starSparkReduceTicker(src) }, 3*60)
}

func (s *Set) starSparkReduceTicker(src int) {
	if s.core.Player.Active() != s.char.Index() {
		return
	}

	if s.src != src {
		return
	}

	s.starSpark -= 1
	if s.starSpark > 0 {
		s.char.QueueCharTask(func() { s.starSparkReduceTicker(src) }, 3*60)
	}
}
