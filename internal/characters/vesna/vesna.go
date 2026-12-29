package vesna

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	swordEssence int   // in wind pinions, essencePerStack each stack
	swordLvl     int   // level of the next Windborne Sword
	maxLvlUses   int   // Windborne Swords at the highest level used in this mode
	modeSrc      int   // frame the current mode started on
	a1Stacks     []int // TimePassed each stack expires on
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.BurstCon = 5
	c.SkillCon = 3
	c.NormalHitNum = normalHitNum

	c.modeSrc = -1
	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.exitInit()
	c.a4Init()
	c.stellarInit()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 9
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a != action.ActionSkill {
		return c.Character.ActionReady(a, p)
	}

	switch {
	case c.StatusIsActive(c6Key):
		return true, action.NoFailure
	case c.StatusIsActive(skillKey):
		if !c.canUseSword() {
			return false, action.SkillCD
		}
		return true, action.NoFailure
	default:
		return c.Character.ActionReady(a, p)
	}
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "sword-essence":
		return c.swordEssence / essencePerStack, nil
	case "sword-essence-parts":
		return c.swordEssence, nil
	case "sword-level":
		if !c.StatusIsActive(skillKey) {
			return 0, nil
		}
		return c.swordLvl, nil
	case "disciplinary-action":
		return c.a1StackCount(), nil
	default:
		return c.Character.Condition(fields)
	}
}
