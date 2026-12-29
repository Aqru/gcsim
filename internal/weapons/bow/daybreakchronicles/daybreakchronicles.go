package daybreakchronicles

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	maxStacks    = 6
	normalICDKey = "daybreak-chronicles-normal-icd"
	skillICDKey  = "daybreak-chronicles-skill-icd"
	burstICDKey  = "daybreak-chronicles-burst-icd"
	hexICDKey    = "daybreak-chronicles-hexerei-icd"
	// 0.1s: a status still blocks on its last frame, so 5 lets a hit exactly 6 frames later count
	icdDur = 5
)

type Weapon struct {
	Index       int
	naStacks    int
	skillStacks int
	burstStacks int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine
	w.naStacks = maxStacks
	w.skillStacks = maxStacks
	w.burstStacks = maxStacks

	m := make([]float64, attributes.EndStatType)
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("stirring-dawn-breeze", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			dmgPerStack := 0.075 + float64(r)*0.025
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal:
				m[attributes.DmgP] = dmgPerStack * float64(w.naStacks)
			case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
				m[attributes.DmgP] = dmgPerStack * float64(w.skillStacks)
			case attacks.AttackTagElementalBurst:
				m[attributes.DmgP] = dmgPerStack * float64(w.burstStacks)
			default:
				return nil
			}

			return m
		},
	})

	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal:
			w.addStacks(c, char, &w.naStacks, normalICDKey)
			c.Log.NewEvent("daybreak-chronicles-normal", glog.LogWeaponEvent, char.Index()).
				Write("stacks", w.naStacks)
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			w.addStacks(c, char, &w.skillStacks, skillICDKey)
			c.Log.NewEvent("daybreak-chronicles-skill", glog.LogWeaponEvent, char.Index()).
				Write("stacks", w.skillStacks)
		case attacks.AttackTagElementalBurst:
			w.addStacks(c, char, &w.burstStacks, burstICDKey)
			c.Log.NewEvent("daybreak-chronicles-burst", glog.LogWeaponEvent, char.Index()).
				Write("stacks", w.burstStacks)
		}
	}, fmt.Sprintf("daybreak-chronicles-buff-refresh-%v", char.Base.Key.String()))

	w.queueDecay(char)

	return w, nil
}

// queueDecay takes a stack off every damage type each second; hits do not restart this timer.
func (w *Weapon) queueDecay(char *character.CharWrapper) {
	char.QueueCharTask(func() {
		w.naStacks = max(w.naStacks-1, 0)
		w.skillStacks = max(w.skillStacks-1, 0)
		w.burstStacks = max(w.burstStacks-1, 0)
		w.queueDecay(char)
	}, 60)
}

func (w *Weapon) addStacks(c *core.Core, char *character.CharWrapper, stacks *int, icdKey string) {
	// with Hexerei: Secret Rite any hit raises all three types, and they share one cooldown
	if c.Player.GetHexereiCount() >= 2 {
		if char.StatusIsActive(hexICDKey) {
			return
		}
		char.AddStatus(hexICDKey, icdDur, true)
		w.naStacks = min(w.naStacks+2, maxStacks)
		w.skillStacks = min(w.skillStacks+2, maxStacks)
		w.burstStacks = min(w.burstStacks+2, maxStacks)
		return
	}

	if char.StatusIsActive(icdKey) {
		return
	}
	char.AddStatus(icdKey, icdDur, true)
	*stacks = min(*stacks+1, maxStacks)
}
