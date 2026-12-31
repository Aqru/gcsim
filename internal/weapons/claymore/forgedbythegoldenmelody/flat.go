package forgedbythegoldenmelody

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ForgedByTheGoldenMelody, newFlat, "ad90a18f62e29c1b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	stellar := 0.21 + r*0.07
	bonus := func(ai *flat.Info) float64 {
		if ai.AttackTag.IsStellar() {
			return stellar
		}
		return 0
	}
	type movement struct {
		atk, em flat.StatMod
		stellar flat.Key
		dur     int
	}
	of := func(middle string, dur int) movement {
		return movement{
			atk:     flat.StatMod{Key: s.Key(weaponKey + middle + atkBuffSuffix), Dur: dur, Hitlag: true, Stat: attributes.ATKP, Val: 0.135 + r*0.045},
			em:      flat.StatMod{Key: s.Key(weaponKey + middle + emBuffSuffix), Dur: dur, Hitlag: true, Stat: attributes.EM, Val: 90 + r*30},
			stellar: s.Key(weaponKey + middle + stellarSuffix),
			dur:     dur,
		}
	}
	harmonic, contrapuntal, icd := of("", 10*60), of("-contrapuntal", 12*60), s.Key(contraICDKey)
	first := BuffType(c.WeaponParam("buff_type") % 3)
	if first < 0 {
		flat.Refuse("buff_type of golden melody")
	}
	cur := flat.Keep(s, &first)
	apply := func(m *movement) {
		switch *cur {
		case EmBuff:
			c.AddStatMod(m.em)
		case StellarBuff:
			c.AddReactBonusMod(m.stellar, m.dur, true, bonus)
		case AtkBuff:
			c.AddStatMod(m.atk)
		}
	}
	var next flat.Fn
	next = func(int) {
		*cur = cur.Next()
		apply(&harmonic)
		c.QueueTask(next, 0, 10*60)
	}
	apply(&harmonic)
	c.QueueTask(next, 0, 10*60)
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 12*60, true)
		apply(&contrapuntal)
	}, flat.StellarConduct, flat.StellarSwirl)
	return nil
}
