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

const buffKey = "nighttimewhispers-4pc"

type Set struct {
	Index           int
	core            *core.Core
	char            *character.CharWrapper
	tickerSrcF      int
	moondriftNearby bool // as of the last tick
	lastF           int  // the extra bonus stays until this frame after its conditions are lost
	Count           int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{
		core:  c,
		char:  char,
		lastF: 0,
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
		c.Events.Subscribe(event.OnShieldBreak, s.OnShieldBreak(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
		c.Events.Subscribe(event.OnCharacterSwap, s.OnCharacterSwap(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
		c.Events.Subscribe(event.OnSkill, s.OnSkill(), fmt.Sprintf("nighttimewhispers-4pc-%v", char.Base.Key.String()))
	}

	return &s, nil
}

// boosted reports whether a condition of the extra bonus holds now.
func (s *Set) boosted() bool {
	return s.moondriftNearby || s.core.Player.Shields.Get(shield.Crystallize) != nil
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
		s.lastF = s.core.F + 60
	}
}

func (s *Set) OnCharacterSwap() func(args ...any) {
	return func(args ...any) {
		prev := args[0].(int)
		active := args[1].(int)
		switch s.char.Index() {
		case active:
			s.tickerSrcF = s.core.F
			s.moondriftTicker(s.tickerSrcF)
		case prev:
			if s.boosted() {
				s.lastF = s.core.F + 60
			}
			s.moondriftNearby = false
		}
	}
}

func (s *Set) OnSkill() func(args ...any) {
	m := make([]float64, attributes.EndStatType)
	return func(args ...any) {
		if s.core.Player.Active() != s.char.Index() {
			return
		}
		if !s.char.StatModIsActive(buffKey) {
			// nothing is left of the previous buff
			s.moondriftNearby = false
			s.lastF = 0
		}
		s.char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(buffKey, 10*60),
			AffectedStat: attributes.GeoP,
			Amount: func() []float64 {
				m[attributes.GeoP] = 0.2
				if s.core.F <= s.lastF || s.core.Player.Active() == s.char.Index() && s.boosted() {
					m[attributes.GeoP] = 0.2 * 2.5
				}
				return m
			},
		})
		// the ticker stops without the buff
		s.tickerSrcF = s.core.F
		s.moondriftTicker(s.tickerSrcF)
	}
}

// moondriftTicker looks for moondrifts at once and then every 2s while the holder is on field with the buff.
func (s *Set) moondriftTicker(src int) {
	if s.tickerSrcF != src {
		return
	}
	if s.core.Player.Active() != s.char.Index() {
		return
	}
	if !s.char.StatModIsActive(buffKey) {
		return
	}
	nearby := false
	moondrifts, _ := s.core.Constructs.ConstructsByType(construct.GeoConstructLunarCrystallize)
	playerPos := s.core.Combat.Player().Pos()
	for _, moondrift := range moondrifts {
		if playerPos.Distance(moondrift.Pos()) < 16 {
			nearby = true
			break
		}
	}
	if s.moondriftNearby && !nearby {
		s.lastF = s.core.F + 60
	}
	s.moondriftNearby = nearby
	s.core.Tasks.Add(func() { s.moondriftTicker(src) }, 60*2)
}
