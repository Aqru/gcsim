package silverdawn

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	atkpKey         = "silverdawn-atkp"
	cdKey           = "silverdawn-cd"
	energyICDKey    = "silverdawn-energy-icd"
	extensionICDKey = "silverdawn-extension-icd"
	buffDur         = 6 * 60
	extension       = 3 * 60
	maxExtensions   = 8
)

type Weapon struct {
	Index          int
	extensionsLeft int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

// The equipping character gains White Crown's Bequest for 6s after using an Elemental Skill or
// Elemental Burst, increasing their ATK by 40% and Stellar Glimmer reaction CRIT DMG by 40%. Its
// duration is extended by 3s when the equipping character triggers a Stellar Glimmer reaction or
// deals Stellar Glimmer reaction DMG while White Crown's Bequest is active. This extension can occur
// once every 0.1s, up to 8 times per instance of White Crown's Bequest. Additionally, the equipping
// character regenerates 10 Elemental Energy when they trigger a Stellar Glimmer reaction or deal
// Stellar Glimmer reaction DMG, up to once every 18s. These effects can be triggered even when the
// equipping character is off-field.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := float64(p.Refine)
	key := "silverdawn-" + char.Base.Key.String()

	mAtk := make([]float64, attributes.EndStatType)
	mAtk[attributes.ATKP] = 0.28 + r*0.12
	mCD := make([]float64, attributes.EndStatType)
	mCD[attributes.CD] = 0.28 + r*0.12
	energy := 9.5 + r*0.5

	onSkillBurst := func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}

		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(atkpKey, buffDur),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return mAtk
			},
		})
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag(cdKey, buffDur),
			Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
				if !atk.Info.AttackTag.IsStellarDirect() {
					return nil
				}
				return mCD
			},
		})
		w.extensionsLeft = maxExtensions
	}
	c.Events.Subscribe(event.OnSkill, onSkillBurst, key)
	c.Events.Subscribe(event.OnBurst, onSkillBurst, key)

	// the CRIT DMG for the character's share of stellar reactions, which AttackMods don't reach
	c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		if !ae.Info.AttackTag.IsStellarReact() || ae.Info.ActorIndex != char.Index() {
			return
		}
		if !char.StatModIsActive(cdKey) {
			return
		}
		ae.Snapshot.Stats[attributes.CD] += mCD[attributes.CD]
	}, key)

	onStellar := func(args ...any) {
		if args[0].(info.Target).Type() != info.TargettableEnemy {
			return
		}
		if args[1].(*info.AttackEvent).Info.ActorIndex != char.Index() {
			return
		}

		if !char.StatusIsActive(energyICDKey) {
			char.AddStatus(energyICDKey, 18*60, true)
			char.AddEnergy("silverdawn-energy", energy)
		}

		if w.extensionsLeft == 0 || !char.StatModIsActive(atkpKey) || char.StatusIsActive(extensionICDKey) {
			return
		}
		char.AddStatus(extensionICDKey, 0.1*60, true)
		char.ExtendStatus(atkpKey, extension)
		char.ExtendStatus(cdKey, extension)
		w.extensionsLeft--
	}
	c.Events.Subscribe(event.OnStellarConduct, onStellar, key)
	c.Events.Subscribe(event.OnStellarSwirl, onStellar, key)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if !args[1].(*info.AttackEvent).Info.AttackTag.IsStellar() {
			return
		}
		onStellar(args...)
	}, key)

	return w, nil
}
