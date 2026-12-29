package nefer

import (
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gadget"
)

const (
	seedDur           = 12 * 60 // not in Nefer's game file, taken from the open gcsim PR
	seedConvertRadius = 20
	seedAbsorbRadius  = 15
)

// seed is a Seed of Deceit. It takes the place of a Dendro Core but neither bursts nor reacts.
type seed struct {
	*gadget.Gadget
}

func (s *seed) HandleAttack(*info.AttackEvent) float64 { return 0 }

func isSeed(g info.Gadget) bool {
	_, ok := g.(*seed)
	return ok
}

func (c *char) convertCores() {
	area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, seedConvertRadius)
	cores := c.Core.Combat.GadgetsWithinArea(area, func(g info.Gadget) bool {
		return g.GadgetTyp() == info.GadgetTypDendroCore && !isSeed(g)
	})
	for _, core := range cores {
		s := &seed{gadget.New(c.Core, core.Pos(), 2, info.GadgetTypDendroCore)}
		s.Duration = seedDur
		s.SetKey(core.Key())
		c.Core.Combat.ReplaceGadget(core.Key(), s)
	}
}

func (c *char) absorbSeeds() {
	if c.Base.Ascension < 1 || !c.ascendantGleam {
		return
	}
	area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, seedAbsorbRadius)
	for _, s := range c.Core.Combat.GadgetsWithinArea(area, isSeed) {
		c.Core.Combat.RemoveGadget(s.Key())
		c.addVeil()
	}
}
