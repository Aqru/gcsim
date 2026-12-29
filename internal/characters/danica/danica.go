// Package danica implements Danica, whose Storm Anchor keeps helping off field and whose special
// skill puts her in one of two forms: Royal Guard (on swapping in) or Cleaner (on field).
package danica

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type formState int

const (
	formNone formState = iota
	formGuard
	formCleaner
)

type char struct {
	*tmpl.Character
	will      float64
	form      formState
	anchorSrc int
	guardSrc  int
	// Will to Purge uses in the current form; the anchor breaks after purgeMax of them
	purges      int
	nextNormal  int
	entering    bool
	guardShield *danicaShield

	formalSrc    int
	formalFilled bool
	formalAtk    float64

	a4Stacks int

	c2EntryReady bool
	c2Chorus     []int
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 5
	c.BurstCon = 3

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.stellarInit()
	c.skillInit()
	c.burstInit()
	c.a4Init()
	c.c2Init()
	c.c4Init()
	c.c6Init()
	return nil
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	// Will to Purge does not share the skill's CD
	if a == action.ActionSkill && c.purgeReady() {
		return true, action.NoFailure
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "will":
		return c.will, nil
	case "form":
		// 0: none, 1: Maid: Royal Guard, 2: Maid: Cleaner
		return int(c.form), nil
	case "purge-ready":
		return c.purgeReady(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	switch k {
	case info.AnimationXingqiuN0StartDelay:
		return 24
	case info.AnimationYelanN0StartDelay:
		return 18
	default:
		return c.Character.AnimationStartDelay(k)
	}
}
