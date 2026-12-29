package lohen

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	joy         int
	will        float64
	willSrc     [info.MaxChars][willKinds]int // frame each teammate last gave each kind of will on
	raidsUsed   int
	c6ExtraRaid bool // the next special skill extends the mode
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)
	c.SkillCon = 3
	c.BurstCon = 5

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum

	w.Character = &c

	hexerei, ok := p.Params["hexerei"]
	if !ok {
		hexerei = 1
	}
	c.IsHexerei = hexerei > 0

	return nil
}

func (c *char) Init() error {
	c.exitInit()
	c.willInit()
	c.a4Init()
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 16
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && c.StatusIsActive(skillKey) {
		if c.joy < joyMax {
			return false, action.SkillCD
		}
		return true, action.NoFailure
	}

	return c.Character.ActionReady(a, p)
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge && c.StatusIsActive(skillKey) {
		return 10
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) Condition(fields []string) (any, error) {
	active := c.StatusIsActive(skillKey)
	switch fields[0] {
	case "joy":
		if !active {
			return 0, nil
		}
		return c.joy, nil
	case "will-to-win":
		if !active {
			return 0.0, nil
		}
		return c.will, nil
	case "special-skills":
		if !active {
			return 0, nil
		}
		return c.maxRaids() - c.raidsUsed, nil
	default:
		return c.Character.Condition(fields)
	}
}
