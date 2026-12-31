package common

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// FlatMoves are the normal and charged attacks, which every element has in tables of its own.
type FlatMoves struct {
	AttackFrames       [][][]int
	AttackHitmarks     [][]int
	AttackHalt         [][]float64
	Hitboxes           [][][]float64
	Offsets, FanAngles [][]float64
	Attack             [][]float64
	ChargeFrames       [][]int
	ChargeHitmarks     [][]int
	Charge             [][][]float64
	Final              func()                           // after the last attack of the chain
	OnAttack           func(ai *flat.Info)              // of a copy, in the fight
	OnCharge           func(hits *[2]flat.Info) flat.CB // the same
}

// FlatTraveler is what all Travelers have in common.
func FlatTraveler(s *flat.Sim, c *flat.Char, gender int, m FlatMoves) {
	c.NormalHits = len(m.Attack)
	c.N0Xingqiu = 8 - gender
	if n := flat.Shared(s, "traveler"+c.Base.Element.String(), func() *int { return new(int) }); *n > 0 {
		flat.Refuse("two %v travelers", c.Base.Element) // one takes the listeners of the other
	} else {
		*n = 1
	}

	normals := make([]flat.Info, len(m.Attack))
	for n := range normals {
		off, box := info.Point{Y: m.Offsets[gender][n]}, m.Hitboxes[gender][n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], m.FanAngles[gender][n])
		if len(box) > 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               m.Attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   m.AttackHalt[gender][n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		ai, mark := normals[n], m.AttackHitmarks[gender][n]
		if m.OnAttack != nil {
			m.OnAttack(&ai)
		}
		s.QueueAttack(&ai, mark, mark)
		if m.Final != nil && n == len(normals)-1 {
			m.Final()
		}
		a := c.NormalAnim(m.AttackFrames[gender], mark)
		c.AdvanceNormal()
		return a
	}

	var charged [2]flat.Info
	for i := range charged {
		charged[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       m.Charge[gender][i][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.2)),
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		hits, marks := charged, m.ChargeHitmarks[gender]
		var cb flat.CB
		if m.OnCharge != nil {
			cb = m.OnCharge(&hits)
		}
		for i, mark := range marks {
			s.QueueAttack(&hits[i], mark, mark, cb)
		}
		return flat.AbilAnim(m.ChargeFrames[gender], marks[len(marks)-1], action.ChargeAttackState)
	}
}

// FlatStory is TravelerStoryBuffs. It tells whether the Traveler has the special charged attack too.
func FlatStory(s *flat.Sim, c *flat.Char) bool {
	param := func(k string) int {
		if v, ok := c.Param(k); ok {
			return v
		}
		return 1
	}
	stats := []attributes.Stat{
		attributes.BaseATK, attributes.EM, attributes.BaseHP, attributes.CR, attributes.DEFP, attributes.ER, attributes.HPP, attributes.ATKP, attributes.CD,
	}
	var v [9]float64
	if param("base_atk_buff") == 1 {
		v[0] += 3
	}
	if param("skirk_story_buff") == 1 {
		v[0] += 7
		v[1] += 15
		v[2] += 50
	}
	moon := param(TrueMoonParam)
	if moon == 1 {
		v[1] += 60
		v[3] = 0.1
		for i := 4; i < len(v); i++ {
			v[i] = 0.2
		}
	}
	s.StatMods("traveler-story-quest-buffs", -1, false, stats, func(i int) float64 { return v[i] })(c)
	return moon > 0
}
