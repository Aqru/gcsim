package widsith

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheWidsith, newFlat, "f1d05311aa40cc64") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	icd := s.Key("widsith-icd")
	state := flat.Keep(s, new(int))
	em, atk, dmg := 180+r*60, .45+r*0.15, .36+r*.12
	var m []flat.StatMod
	add := func(name string, stat attributes.Stat, song int, v float64) {
		m = append(m, flat.StatMod{Key: s.Key(name), Dur: 600, Hitlag: true, Stat: stat, Fn: func() float64 {
			if *state == song {
				return v
			}
			return 0
		}})
	}
	add("widsith", attributes.EM, 0, em)
	add("widsith#atk", attributes.ATKP, 2, atk)
	for i := attributes.PyroP; i <= attributes.DendroP; i++ {
		add("widsith#"+i.String(), i, 1, dmg)
	}
	s.OnSwap(func(_, next int) {
		if next != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 1800, true)
		*state = s.Rand.Intn(3)
		for _, x := range m {
			c.AddStatMod(x)
		}
	})
	return nil
}
