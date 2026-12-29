package cinnabar

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

const (
	icdKey      = "cinnabar-icd"
	durationKey = "cinnabar-buff-active"
)

// Elemental Skill DMG is increased by 40% of DEF. The effect will be triggered
// no more than once every 1.5s and will be cleared 0.1s after the Elemental
// Skill deals DMG.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine

	defPer := .3 + float64(r)*.1
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagElementalArt && atk.Info.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}
		// the first hit starts both the icd and the 0.1s window, later hits of the window get the bonus too
		if !char.StatusIsActive(durationKey) {
			if char.StatusIsActive(icdKey) {
				return
			}
			char.AddStatus(icdKey, 1.5*60, false)
			char.AddStatus(durationKey, 0.1*60, false)
		}
		damageAdd := char.TotalDef(false) * defPer
		atk.Info.FlatDmg += damageAdd

		c.Log.NewEvent("Cinnabar Spindle proc dmg add", glog.LogPreDamageMod, char.Index()).
			Write("damage_added", damageAdd)
	}, fmt.Sprintf("cinnabar-%v", char.Base.Key.String()))

	return w, nil
}
