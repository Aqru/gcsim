package disasterandremorse

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DisasterAndRemorse, newFlat, "b73be849cd98fcea") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	bonus := 0.40 + 0.10*float64(c.Refine-1)
	path, icd := s.Key(pathOfConflict), s.Key(procICD)
	type half struct {
		k, wait flat.Key
		mod     func(*flat.Hit)
	}
	var normal, skill half // the buff of these hits and the wait of those that prolong the other
	isSkill := func(h *flat.Hit) bool { return common.FlatIsSkill(h) || common.FlatIsBurst(h) }
	prolong := func(x *half, wait flat.Key) {
		if c.StatusIsActive(wait) {
			return
		}
		c.AddStatus(wait, 0.1*60, true)
		if c.AttackModIsActive(x.k) {
			c.ExtendAttackMod(x.k, 60)
		} else {
			c.AddAttackMod(x.k, 60, true, x.mod)
		}
	}
	end := func() {
		c.DeleteAttackMod(normal.k)
		c.DeleteAttackMod(skill.k)
		c.DeleteStatus(path)
	}
	over := flat.Fn(func(int) { end() })
	common.FlatOnUse(s, c, action.ActionSkill, func() {
		if c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 18*60, true)
		c.AddStatus(path, 17*60, true)
		c.AddAttackMod(normal.k, 3*60, true, normal.mod)
		c.AddAttackMod(skill.k, 3*60, true, skill.mod)
		c.QueueTask(over, 0, 17*60)
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		switch {
		case h.ActorIndex != c.Index || !c.StatusIsActive(path):
		case common.FlatIsNormalOrExtra(h):
			prolong(&skill, normal.wait)
		case isSkill(h):
			prolong(&normal, skill.wait)
		}
	})
	s.OnSwap(func(prev, _ int) {
		if prev == c.Index {
			end()
		}
	})
	return func() {
		if s.Ref.Player.GetHexereiCount() >= 2 {
			bonus *= 1.75
		}
		normal = half{s.Key(unforgivable), s.Key(naCaICD), common.FlatAdd(attributes.DmgP, bonus, common.FlatIsNormalOrExtra)}
		skill = half{s.Key(irreparable), s.Key(skillBurstICD), common.FlatAdd(attributes.DmgP, bonus, isSkill)}
	}
}
