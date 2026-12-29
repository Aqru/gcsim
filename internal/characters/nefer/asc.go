package nefer

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	veilDur      = 9 * 60
	veilStacks   = 3
	veilBonus    = 0.08
	veilEMKey    = "nefer-veil-em"
	veilEMDur    = 8 * 60
	seedStateKey = "nefer-seed-state"
	seedStateDur = 15 * 60

	a4WindowKey = "nefer-a4-window"
	a4WindowDur = 5 * 60
)

// When she unleashes her Elemental Skill, any Dendro Cores on the field are converted to Seeds of Deceit, and
// Lunar-Bloom reactions in the following 15s create Seeds of Deceit instead of Dendro Cores or Bountiful Cores.
func (c *char) a1Init() {
	if c.Base.Ascension < 1 || !c.ascendantGleam {
		return
	}
	c.Core.Events.Subscribe(event.OnDendroCore, func(...any) {
		if c.StatusIsActive(seedStateKey) {
			// next frame, after Nilou has turned the core into a Bountiful Core
			c.Core.Tasks.Add(c.convertCores, 1)
		}
	}, "nefer-a1-seeds")
}

func (c *char) a1OnSkill() {
	if c.Base.Ascension < 1 || !c.ascendantGleam {
		return
	}
	c.AddStatus(seedStateKey, seedStateDur, true)
	c.convertCores()
}

func (c *char) resetVeil() {
	n := veilStacks
	if c.Base.Cons >= 2 {
		n = c2VeilStacks
	}
	c.veil = stacks.NewMultipleRefreshNoRemove(n, c.QueueCharTask, &c.Core.F)
}

func (c *char) addVeil() {
	limit, dur, em := veilStacks, veilDur, 100.0
	if c.Base.Cons >= 2 {
		limit, dur, em = c2VeilStacks, veilDur+c2VeilDur, c2VeilEM
	}
	c.veil.Add(dur)
	if !c.ascendantGleam || c.veil.Count() < limit {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = em
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(veilEMKey, veilEMDur),
		AffectedStat: attributes.EM,
		Amount: func() []float64 {
			return m
		},
	})
}

func (c *char) phantasmVeilBonus() float64 {
	return 1 + veilBonus*float64(c.veil.Count())
}

// In the Shadow Dance state, for 5s after a party member triggers Lunar-Bloom, Slither provides additional Verdant
// Dew. Every 100 Elemental Mastery beyond 500 strengthens this by 10%, up to 50%.
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.Core.Events.Subscribe(event.OnLunarBloom, func(...any) {
		c.AddStatus(a4WindowKey, a4WindowDur, true)
	}, "nefer-a4")
}

// The game file adds this on top of the regular generation, at a speed of 6 per second. Taken to be the regular
// speed (one Verdant Dew every 2.5s), which has not been checked in game.
func (c *char) a4Slither() {
	if !c.StatusIsActive(shadowDanceKey) || !c.StatusIsActive(a4WindowKey) {
		return
	}
	bonus := min(max(c.Stat(attributes.EM)-500, 0)*0.001, 0.5)
	c.Core.Player.GainPartialVerdantDew(1 + bonus)
}

// Bloom becomes Lunar-Bloom, and every point of Nefer's Elemental Mastery increases its Base DMG by 0.0175%, up to 14%.
func (c *char) lunarbloomInit() {
	c.Core.Flags.Custom[reactable.LunarBloomEnableKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectLunarBloom {
			return
		}
		bonus := min(c.Stat(attributes.EM)*0.000175, 0.14)
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("nefer adding lunarbloom base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}
		atk.Info.BaseDmgBonus += bonus
	}, "nefer-lunarbloom-bonus")
}
