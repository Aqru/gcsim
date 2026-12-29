package amenoma

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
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

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine

	// all seeds share one timer, every new seed restarts it
	seeds := 0
	refund := 4.5 + 1.5*float64(r)
	const seedKey = "amenoma-seed"
	const icdKey = "amenoma-icd"

	// TODO: this used to be on postskill. make sure nothing broke here
	c.Events.Subscribe(event.OnSkill, func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		// add 1 seed
		if char.StatusIsActive(icdKey) {
			return
		}
		if !char.StatusIsActive(seedKey) {
			seeds = 0
		}
		seeds = min(seeds+1, 3)
		char.AddStatus(seedKey, 30*60, true)

		c.Log.NewEvent("amenoma proc'd", glog.LogWeaponEvent, char.Index()).
			Write("seeds", seeds)

		char.AddStatus(icdKey, 300, true) // 5 sec icd
	}, fmt.Sprintf("amenoma-skill-%v", char.Base.Key.String()))

	// TODO: this used to be on postburst. make sure nothing broke here
	c.Events.Subscribe(event.OnBurst, func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		if !char.StatusIsActive(seedKey) {
			return
		}
		count := seeds
		char.DeleteStatus(seedKey)
		// regen energy after 2 seconds
		char.QueueCharTask(func() {
			char.AddEnergy("amenoma", refund*float64(count))
		}, 2*60)
	}, fmt.Sprintf("amenoma-burst-%v", char.Base.Key.String()))
	return w, nil
}
