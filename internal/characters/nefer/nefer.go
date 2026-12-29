// Package nefer implements Nefer, whose Charged Attacks in the Shadow Dance state spend Verdant Dew on
// Phantasm Performance, a string of direct Lunar-Bloom hits.
package nefer

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
)

type char struct {
	*tmpl.Character
	ascendantGleam bool

	phantasmCharges int
	danceSrc        int // start of the current Shadow Dance
	veil            *stacks.MultipleRefreshNoRemove
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5
	c.Moonsign = 1
	c.SetNumCharges(action.ActionSkill, 2)

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.ascendantGleam = c.Core.Player.GetMoonsignLevel() >= 2
	c.resetVeil()
	c.lunarbloomInit()
	c.a1Init()
	c.a4Init()
	c.c4Init()
	c.c6Init()

	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		if args[0].(int) == c.Index() {
			c.endShadowDance()
		}
	}, "nefer-exit")
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "veil":
		return c.veil.Count(), nil
	case "phantasm":
		return c.phantasmCharges, nil
	case "shadow-dance":
		return c.StatusIsActive(shadowDanceKey), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationYelanN0StartDelay {
		return 10
	}
	return c.Character.AnimationStartDelay(k)
}
