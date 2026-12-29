package empyrean

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Set struct {
	Index int
	Count int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{Count: count}

	if count < 2 {
		return &s, nil
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ER] = 0.20
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("empyrean-2pc", -1),
		AffectedStat: attributes.ER,
		Amount: func() []float64 {
			return m
		},
	})

	if count < 4 {
		return &s, nil
	}

	m2 := make([]float64, attributes.EndStatType)
	m2[attributes.DmgP] = 0.25

	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("empyrean-4pc", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			switch atk.Info.AttackTag {
			case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
				return m2
			default:
				return nil
			}
		},
	})

	// As of version 7.3 that is the whole effect. The fork also gives Enlightened party members an elemental bonus:
	// neither that text nor the Enlightened state is in the released game.

	return &s, nil
}
