package nighttimewhispersintheechoingwoods

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Set struct {
	Index      int
	core       *core.Core
	char       *character.CharWrapper
	tickerSrcF int
	shieldF    int
	moondriftF int
	Count      int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{
		core:  c,
		char:  char,
		Count: count,
	}

	if count >= 2 {
		m := make([]float64, attributes.EndStatType)
		m[attributes.ATKP] = 0.18
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("nighttimewhispers-2pc", -1),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return m
			},
		})
	}

	if count >= 4 {
		c.Events.Subscribe(event.OnShielded, s.OnShielded(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
		c.Events.Subscribe(event.OnShieldBreak, s.OnShieldBreak(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
		c.Events.Subscribe(event.OnCharacterSwap, s.OnCharacterSwap(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
		c.Events.Subscribe(event.OnSkill, s.OnSkill(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
	}

	return &s, nil
}

func (s *Set) OnShielded() func(args ...any) {
	return func(args ...any) {
		shd := args[0].(shield.Shield)
		if s.core.Player.Active() != s.char.Index() {
			return
		}
		if shd.Type() == shield.Crystallize {
			s.shieldF = shd.Expiry()
		}
	}
}

func (s *Set) OnShieldBreak() func(args ...any) {
	return func(args ...any) {
		shd := args[0].(shield.Shield)
		if shd.Type() != shield.Crystallize {
			return
		}
		if s.core.Player.Active() != s.char.Index() {
			return
		}
		s.shieldF = s.core.F + 60
	}
}

func (s *Set) OnCharacterSwap() func(args ...any) {
	return func(args ...any) {
		prev := args[0].(int)
		active := args[1].(int)
		shd := s.core.Player.Shields.Get(shield.Crystallize)
		switch s.char.Index() {
		case active:
			s.tickerSrcF = s.core.F
			s.moondriftTicker(s.tickerSrcF)
			if shd != nil {
				s.shieldF = shd.Expiry()
			}
		case prev:
			if shd != nil {
				s.shieldF = s.core.F + 60
			}
			s.moondriftF = min(s.moondriftF, s.core.F+60)
		}
	}
}

func (s *Set) OnSkill() func(args ...any) {
	m := make([]float64, attributes.EndStatType)
	return func(args ...any) {
		if s.core.Player.Active() != s.char.Index() {
			return
		}
		s.char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("nighttimewhispers-4pc", 10*60),
			AffectedStat: attributes.GeoP,
			Amount: func() []float64 {
				if s.core.F <= max(s.shieldF, s.moondriftF) {
					m[attributes.GeoP] = 0.2 * 2.5
				} else {
					m[attributes.GeoP] = 0.20
				}
				return m
			},
		})
		s.tickerSrcF = s.core.F
		s.moondriftTicker(s.tickerSrcF)
	}
}

func (s *Set) moondriftTicker(src int) {
	if s.tickerSrcF != src {
		return
	}
	if s.core.Player.Active() != s.char.Index() {
		return
	}
	if !s.char.StatModIsActive("nighttimewhispers-4pc") {
		return
	}
	// 1s after a check that finds none
	s.moondriftF = min(s.moondriftF, s.core.F+60)
	moondrifts, _ := s.core.Constructs.ConstructsByType(construct.GeoConstructLunarCrystallize)
	playerPos := s.core.Combat.Player().Pos()
	for _, moondrift := range moondrifts {
		if playerPos.Distance(moondrift.Pos()) < 16 {
			// until the next check and 1s after it
			s.moondriftF = s.core.F + 60*2 + 60
			break
		}
	}
	s.core.Tasks.Add(func() { s.moondriftTicker(src) }, 60*2)
}
