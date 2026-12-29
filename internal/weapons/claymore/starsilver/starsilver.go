package starsilver

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	icicleAbil  = "Starsilver Proc"
	icicleDelay = 24 // the icicle appears and falls 0.4s later
)

type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine

	m := 0.65 + float64(r)*0.15
	mc := 1.6 + float64(r)*0.4
	prob := 0.5 + float64(r)*0.1

	const icdKey = "starsilver-icd"

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		t, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if c.Player.Active() != char.Index() {
			return
		}
		if char.StatusIsActive(icdKey) {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagNormal && atk.Info.AttackTag != attacks.AttackTagExtra {
			return
		}
		if c.Rand.Float64() < prob {
			char.AddStatus(icdKey, 600, true)
			ai := info.AttackInfo{
				ActorIndex: char.Index(),
				Abil:       icicleAbil,
				AttackTag:  attacks.AttackTagWeaponSkill,
				ICDTag:     attacks.ICDTagNone,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Physical,
				Durability: 100,
				Mult:       m,
			}
			c.QueueAttack(ai, combat.NewCircleHitOnTarget(t, nil, 3), 0, icicleDelay)
		}
	}, fmt.Sprintf("starsilver-%v", char.Base.Key.String()))

	// the icicle checks every opponent for Cryo when it lands, not the one that triggered it
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		t, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		ae := args[1].(*info.AttackEvent)
		if ae.Info.ActorIndex != char.Index() || ae.Info.Abil != icicleAbil {
			return
		}
		if t.AuraContains(attributes.Cryo, attributes.Frozen) {
			ae.Info.Mult = mc
		}
	}, fmt.Sprintf("starsilver-icicle-%v", char.Base.Key.String()))

	return w, nil
}
