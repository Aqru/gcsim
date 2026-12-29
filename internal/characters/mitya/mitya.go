package mitya

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	core             coreState
	coreSrc          int // changes when the core's lifetime does
	pulseSrc         int // changes when the Steady State pulse has to stop
	beacons          int
	beaconSrc        int
	beaconProgress   int // in 0.1s
	beaconToCreate   int // in 0.1s
	specialChargeDur int
	a4Stacks         int
	a4Buff           []float64
	c2Ticking        bool
	c4Consumed       int
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.SkillCon = 3
	c.NormalCon = 5
	c.NormalHitNum = normalHitNum

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.beaconInit()
	c.stellarInit()
	c.a1Init()
	c.a4Init()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	switch k {
	case info.AnimationXingqiuN0StartDelay:
		return 15
	case info.AnimationYelanN0StartDelay:
		return 14
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill && p["recast"] != 0 {
		if c.StatusIsActive(skillRecastCDKey) {
			return false, action.SkillCD
		}
		return true, action.NoFailure
	}

	return c.Character.ActionReady(a, p)
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge && c.canSpecialCharge() {
		return 0
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "beacons":
		return c.beacons, nil
	case "core":
		// 0: none, 1: Steady State, 2: Overloaded
		return int(c.core), nil
	default:
		return c.Character.Condition(fields)
	}
}
