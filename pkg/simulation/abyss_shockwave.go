package simulation

// The shockwave family of the Spiral Abyss "Blessing of the Abyssal Moon", e.g. 7.3 Glistening Moon:
// "When a character deals Stellar-Conduct or Stellar Swirl DMG on an opponent, they gain 1 stack; at 6 stacks
// a shockwave deals True DMG. Up to 1 stack every 0.1s, one shockwave every 6s."
//
//	flins char lvl=90/90 cons=0 talent=9,9,9 +params=[abyss_shock=65108,abyss_shock_stacks=6,abyss_shock_cd=360,abyss_shock_gap=6,abyss_shock_on_stellarconduct=1,abyss_shock_on_stellarswirl=1];
//
// The effect belongs to the team, so the params go on any one character. abyss_shock is the damage of one wave,
// abyss_shock_cd and abyss_shock_gap are frames, abyss_shock_on_<group> uses the groups of reactBonusGroups.
//
// abyss_shock_on_shielded=1 is the condition of 7.3 Crowning Moon: "While the active character is protected by a
// Shield, when they deal DMG to opponents, their attacks will unleash a shockwave. This can trigger once every 3s."

import (
	"strings"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	shockParam       = "abyss_shock"
	shockOnPrefix    = "abyss_shock_on_"
	shockOnShielded  = "abyss_shock_on_shielded"
	shockwaveRadius  = 6
	shockwaveAbility = "Abyss Blessing Shockwave"
)

func setupAbyssShockwave(c *core.Core, profiles []info.CharacterProfile) {
	for _, p := range profiles {
		if p.Params[shockParam] > 0 {
			addAbyssShockwave(c, p.Params)
			return
		}
	}
}

func addAbyssShockwave(c *core.Core, params map[string]int) {
	onShielded := params[shockOnShielded] != 0
	var triggers []func(attacks.AttackTag) bool
	for k, v := range params {
		if v == 0 || !strings.HasPrefix(k, shockOnPrefix) {
			continue
		}
		if m, ok := reactBonusGroups[strings.TrimPrefix(k, shockOnPrefix)]; ok {
			triggers = append(triggers, m)
		}
	}
	need := max(params["abyss_shock_stacks"], 1)
	stacks, nextStack, nextWave := 0, 0, 0

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		target := args[0].(info.Target)
		atk := args[1].(*info.AttackEvent)
		if args[2].(float64) <= 0 {
			return
		}
		active := c.Player.Active()
		hit := onShielded && atk.Info.ActorIndex == active && c.Player.Shields.CharacterIsShielded(active, active)
		for _, m := range triggers {
			hit = hit || m(atk.Info.AttackTag)
		}
		if !hit {
			return
		}
		// stacks keep building during the cooldown (up to the cap) and are spent by the wave
		if c.F >= nextStack {
			stacks = min(stacks+1, need)
			nextStack = c.F + params["abyss_shock_gap"]
		}
		if stacks < need || c.F < nextWave {
			return
		}
		stacks = 0
		nextWave = c.F + params["abyss_shock_cd"]
		c.QueueAttackWithSnap(info.AttackInfo{
			ActorIndex:       atk.Info.ActorIndex,
			Abil:             shockwaveAbility,
			AttackTag:        attacks.AttackTagNone,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.NoElement, // True DMG: no RES, no DEF, no crit, no bonuses
			FlatDmg:          float64(params[shockParam]),
			IgnoreDefPercent: 1,
			SourceIsSim:      true,
			IsDeployable:     true,
		}, info.Snapshot{}, combat.NewCircleHitOnTarget(target, nil, shockwaveRadius), 0)
	}, "abyss-blessing-shockwave")
}
