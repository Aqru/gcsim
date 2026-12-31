package aquila

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AquilaFavonia, newFlat, "6dbee16fbd05bbcd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("aquila favonia"), Dur: -1, Stat: attributes.ATKP, Val: .15 + .05*r})
	heal, icd := .85+.15*r, s.Key("aquila-icd")
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Aquila Favonia",
		AttackTag:  attacks.AttackTagWeaponSkill,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       1.7 + .3*r,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	s.OnHPDrain(func(d flat.Drained) {
		if !d.External || d.Amount <= 0 || d.Char != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 900, true)
		x := ai
		var st attributes.Stats
		c.Snapshot(&x, &st)
		s.QueueAttackWithSnap(&x, &st, c.Base.Level, 1)
		s.Heal(c.Index, s.Active(), st.TotalATK()*heal, c.Stat(attributes.Heal))
	})
	return nil
}
