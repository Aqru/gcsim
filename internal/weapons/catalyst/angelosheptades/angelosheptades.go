package angelosheptades

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	angelosHeptadesEnergyICDKey  = "angelos-heptades-energy-icd"
	angelosHeptadesEnergyKey     = "angelos-heptades-energy"
	angelosHeptadesHolderBuffKey = "angelos-heptades-buff"
)

type Weapon struct {
	Index   int
	core    *core.Core
	char    *character.CharWrapper
	buffSrc int
	litAt   int // frame the current uninterrupted Pathfinder's Light started
	buffAmt float64
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error {
	n := make([]float64, attributes.EndStatType)
	secretRite := w.core.Player.GetHexereiCount() >= 2
	for _, c := range w.core.Player.Chars() {
		c.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase("pathfinders-light", -1),
			Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
				lit := w.activeLight()
				if lit == nil {
					return nil
				}

				n[attributes.DmgP] = lit.buffAmt
				if c.Index() != w.core.Player.Active() {
					if secretRite && c.IsHexerei {
						n[attributes.DmgP] *= 0.5
						return n
					}
					return nil
				}

				return n
			},
		})
	}

	return nil
}

// activeLight returns the weapon whose Pathfinder's Light is in effect, nil if none.
// The buff is unique: with several holders it does not add up, and the light that is already up
// stays until it ends. All holders share one mod key, so it does not matter whose mod survives.
func (w *Weapon) activeLight() *Weapon {
	var lit *Weapon
	for _, c := range w.core.Player.Chars() {
		other, ok := c.Equip.Weapon.(*Weapon)
		if !ok || !c.StatusIsActive(angelosHeptadesHolderBuffKey) {
			continue
		}
		if lit == nil || other.litAt < lit.litAt {
			lit = other
		}
	}
	return lit
}

func NewWeapon(core *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{
		core:    core,
		char:    char,
		buffSrc: -1,
		buffAmt: 0,
	}
	r := p.Refine

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.09 + float64(r)*0.03
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("angelos-heptades-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			return m
		},
	})

	energyAmount := 13.0 + float64(r)

	core.Events.Subscribe(event.OnShielded, func(args ...any) {
		shd := args[0].(shield.Shield)
		if shd.ShieldOwner() != char.Index() {
			return
		}

		w.buffSrc = core.F
		if !char.StatusIsActive(angelosHeptadesHolderBuffKey) {
			w.litAt = core.F
		}
		char.AddStatus(angelosHeptadesHolderBuffKey, 20*60, true)

		w.updateBuff(char, core, r, w.buffSrc)

		if char.StatusIsActive(angelosHeptadesEnergyICDKey) {
			return
		}

		char.AddStatus(angelosHeptadesEnergyICDKey, 14*60, true)
		char.AddEnergy(angelosHeptadesEnergyKey, energyAmount)
	}, fmt.Sprintf("angelos-heptades-shielded-%v", char.Base.Key.String()))
	return w, nil
}

func (w *Weapon) updateBuff(char *character.CharWrapper, core *core.Core, r, src int) {
	if w.buffSrc != src {
		return
	}

	if !char.StatusIsActive(angelosHeptadesHolderBuffKey) {
		w.buffAmt = 0
		return
	}

	buff := 0.07 + float64(r)*0.03
	buffCap := 0.18 + float64(r)*0.08
	w.buffAmt = min(char.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK).TotalATK()/1000.0*buff, buffCap)

	core.Log.NewEvent("angelos heptades buff updated", glog.LogWeaponEvent, char.Index()).
		Write("src", w.buffSrc).
		Write("value", w.buffAmt).
		Write("holder-atk", char.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK).TotalATK())

	core.Tasks.Add(func() {
		w.updateBuff(char, core, r, src)
	}, 0.5*60)
}
