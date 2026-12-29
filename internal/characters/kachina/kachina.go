// Package kachina implements Kachina, whose Turbo Twirly spends her Nightsoul points: on its own it slams
// the ground every 2s, ridden it turns her Normal Attacks into slams.
package kachina

import (
	"errors"

	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/internal/template/nightsoul"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	nightsoulState *nightsoul.State

	twirly  *twirly // on its own; nil while Kachina rides it
	mounted bool
	rideSrc int

	fieldSrc    int
	fieldCenter info.Point
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.nightsoulState = nightsoul.New(s, w)
	c.nightsoulState.MaxPoints = twirlyPoints
	c.EnergyMax = 70
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.twirlyInit()
	c.a1Init()
	c.c1Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "nightsoul":
		return c.nightsoulState.Condition(fields)
	case "mounted":
		return c.mounted, nil
	case "twirly":
		return c.twirlyActive(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) ActionReady(a action.Action, p map[string]int) (bool, action.Failure) {
	if a == action.ActionSkill {
		// while Turbo Twirly is active the skill only mounts or dismounts it
		if p["recast"] != 0 {
			if c.twirlyActive() {
				return true, action.NoFailure
			}
			return false, action.SkillCD
		}
		if c.twirlyActive() {
			return false, action.SkillCD
		}
	}
	return c.Character.ActionReady(a, p)
}

func (c *char) NextQueueItemIsValid(k keys.Char, a action.Action, p map[string]int) error {
	if c.mounted {
		switch a {
		case action.ActionCharge:
			return player.ErrInvalidChargeAction
		case action.ActionDash:
			return errors.New("kachina cannot dash while riding Turbo Twirly")
		}
	}
	return c.Character.NextQueueItemIsValid(k, a, p)
}
