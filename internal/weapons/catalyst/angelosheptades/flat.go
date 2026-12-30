package angelosheptades

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AngelosHeptades, newFlat, "a559306ef19933df") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	// one light for the team, whoever wears the weapon
	type light struct {
		on    [4]bool // who wears it
		since [4]int
		src   [4]int
		amt   [4]float64
	}
	st := flat.Shared(s, "pathfinders-light", func() *light { return &light{src: [4]int{-1, -1, -1, -1}} })
	st.on[c.Index] = true
	holder, icd := s.Key(angelosHeptadesHolderBuffKey), s.Key(angelosHeptadesEnergyICDKey)
	c.AddStatMod(flat.StatMod{Key: s.Key("angelos-heptades-atk"), Dur: -1, Stat: attributes.ATKP, Val: 0.09 + r*0.03})
	per, most := 0.07+r*0.03, 0.18+r*0.08
	var update flat.Fn
	update = func(src int) {
		if st.src[c.Index] != src {
			return
		}
		if !c.StatusIsActive(holder) {
			st.amt[c.Index] = 0
			return
		}
		st.amt[c.Index] = min(c.NonExtraAtk()/1000.0*per, most)
		s.After(update, src, 0.5*60)
	}
	s.OnShielded(func(x *flat.Shield) {
		if x.Owner != c.Index {
			return
		}
		st.src[c.Index] = s.F
		if !c.StatusIsActive(holder) {
			st.since[c.Index] = s.F
		}
		c.AddStatus(holder, 20*60, true)
		update(s.F)
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 14*60, true)
			c.AddEnergy(13.0 + r)
		}
	})
	return func() {
		rite := s.Ref.Player.GetHexereiCount() >= 2
		k := s.Key("pathfinders-light")
		for i, x := range s.Chars {
			x.AddAttackMod(k, -1, false, func(h *flat.Hit) {
				lit := -1
				for j, y := range s.Chars {
					if st.on[j] && y.StatusIsActive(holder) && (lit < 0 || st.since[j] < st.since[lit]) {
						lit = j
					}
				}
				switch {
				case lit < 0:
				case i == s.Active():
					h.Stats[attributes.DmgP] += st.amt[lit]
				case rite && x.Ref.IsHexerei:
					h.Stats[attributes.DmgP] += st.amt[lit] * 0.5
				}
			})
		}
	}
}
