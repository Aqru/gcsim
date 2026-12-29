// Package valeriy implements Valeriy, who stores Impact Momentum with his skill (and his party's Electro
// hits during his burst) and spends it on a cannon shot that adds flat DMG to the party's Electro hits.
package valeriy

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

type char struct {
	*tmpl.Character

	momentum float64

	directiveStacks int
	// momentum the last cannon shot consumed, for A4
	directiveMomentum float64

	burstSrc int
	// momentum gained through A1 since the last burst
	a1Gained float64

	skillShield *valeriyShield

	c1Used bool
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.NormalCon = 3
	c.SkillCon = 5

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.directiveInit()
	c.a1Init()
	c.c6Init()
	return nil
}

func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	// the cannon shot can follow the skill and the burst directly
	if a == action.ActionCharge && c.mortarReady() {
		last := c.Core.Player.LastAction
		if last.Char == c.Index() && (last.Type == action.ActionSkill || last.Type == action.ActionBurst) {
			return nil
		}
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "momentum":
		return c.momentum, nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 17
	}
	return c.Character.AnimationStartDelay(k)
}

// inStellarConduct: Valeriy is in Radiance: Stellar-Conduct
func (c *char) inStellarConduct() bool {
	return c.StatusIsActive(reactable.PolestarFieldKey)
}
