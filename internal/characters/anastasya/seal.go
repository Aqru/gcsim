package anastasya

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	loveUnsealMax     = 100
	loveSealDur       = 20 * 60
	loveTriumphGrace  = 5 * 60
	loveHitPoints     = 2
	loveHitICD        = 6
	loveHitICDKey     = "anastasya-unseal-hit-icd"
	loveHitWindow     = 2 * 60
	loveHitWindowCap  = 10
	honorUnsealMax    = 120
	honorSealDur      = 14 * 60
	unsealTick        = 6
	unsealPerTick     = 0.5
	accoladeAfterSeal = 8 * 60
)

// sealSession is what a burst leaves behind: Anastasya seals herself (love) or the others (honor)
// until the unseal meter is full or the session times out.
type sealSession struct {
	src          int
	active       bool
	blessing     blessingState
	points       float64
	windowPoints float64
	dooms        int
}

func (c *char) sealInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev, next := args[0].(int), args[1].(int)
		if prev == c.Index() {
			c.sealOnExit()
		}
		if next == c.Index() && c.triumphReady {
			// swapping to her with a full meter uses Triumph on the spot
			err := c.Core.Player.Exec(action.ActionSkill, c.Base.Key, map[string]int{})
			if err != nil {
				panic(err)
			}
		}
	}, "anastasya-seal-swap")

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		if !c.Sealed || !args[1].(*info.AttackEvent).Info.AttackTag.IsStellar() {
			return
		}
		if c.StatusIsActive(loveHitICDKey) || c.seal.windowPoints >= loveHitWindowCap {
			return
		}
		c.AddStatus(loveHitICDKey, loveHitICD, false)
		c.seal.windowPoints += loveHitPoints
		c.addUnsealPoints(loveHitPoints)
	}, "anastasya-seal-hit")
}

func (c *char) sealOnExit() {
	switch {
	case c.getBlessing() == honor:
		// leaving the field ends the Blessing of Honor together with the seals
		c.endHonor()
	case c.seal.active && c.seal.blessing == love:
		c.Sealed = true
		c.Core.Log.NewEvent("swap sealed", glog.LogCooldownEvent, c.Index())
		c.accoladesShared[c.Index()] = true
		c.unsealTicker(c.seal.src)
		c.unsealWindow(c.seal.src)
	}
}

// startSeal opens a session. Love seals Anastasya only once she leaves the field.
func (c *char) startSeal(blessing blessingState) {
	c.endSeal()
	c.triumphReady = false
	c.seal = sealSession{src: c.Core.F, active: true, blessing: blessing}
	src := c.seal.src

	dur := loveSealDur
	if blessing == honor {
		dur = honorSealDur
		for _, char := range c.Core.Player.Chars() {
			if char.Index() == c.Index() {
				continue
			}
			char.Sealed = true
			c.Core.Log.NewEvent("swap sealed", glog.LogCooldownEvent, char.Index())
			char.SealBreaker = nil
			c.accoladesShared[char.Index()] = true
		}
		c.unsealTicker(src)
	}

	c.QueueCharTask(func() {
		if c.seal.src != src || !c.seal.active {
			return
		}
		c.endSeal()
		if !c.triumphReady {
			return
		}
		c.Core.Tasks.Add(func() {
			if c.seal.src == src {
				c.triumphReady = false
			}
		}, loveTriumphGrace)
	}, dur)
}

// endSeal closes the session and lifts whatever seals are left.
func (c *char) endSeal() {
	if !c.seal.active {
		return
	}
	c.seal.active = false
	for _, char := range c.Core.Player.Chars() {
		c.unseal(char)
	}
}

func (c *char) endHonor() {
	c.endSeal()
	c.DeleteStatus(skillHoldKey)
	c.c6HonorEnd()
}

func (c *char) unseal(char *character.CharWrapper) {
	if !c.accoladesShared[char.Index()] {
		return
	}
	c.accoladesShared[char.Index()] = false
	char.Sealed = false
	char.SealBreaker = nil
	c.Core.Log.NewEvent("swap unsealed", glog.LogCooldownEvent, char.Index())
	c.a1OnUnseal(char)
}

func (c *char) sealedCount() int {
	count := 0
	for _, char := range c.Core.Player.Chars() {
		if char.Sealed {
			count++
		}
	}
	return count
}

func (c *char) unsealMax() float64 {
	if c.seal.blessing == honor {
		return honorUnsealMax
	}
	return loveUnsealMax
}

func (c *char) unsealTicker(src int) {
	c.Core.Tasks.Add(func() {
		if c.seal.src != src || !c.seal.active {
			return
		}
		if c.seal.blessing == honor {
			// the blessing's own timer stands still for as long as the session lasts
			c.ExtendStatus(skillHoldKey, unsealTick)
		}
		c.addUnsealPoints(unsealPerTick)
		c.unsealTicker(src)
	}, unsealTick)
}

func (c *char) unsealWindow(src int) {
	c.seal.windowPoints = 0
	c.Core.Tasks.Add(func() {
		if c.seal.src == src && c.seal.active {
			c.unsealWindow(src)
		}
	}, loveHitWindow)
}

func (c *char) addUnsealPoints(amt float64) {
	if !c.seal.active || c.seal.points >= c.unsealMax() {
		return
	}
	c.seal.points = min(c.seal.points+amt, c.unsealMax())
	if c.Core.Flags.LogDebug {
		c.Core.Log.NewEvent("unseal points", glog.LogCharacterEvent, c.Index()).
			Write("amt", amt).
			Write("total", c.seal.points)
	}
	if c.seal.points < c.unsealMax() {
		return
	}

	if c.seal.blessing == love {
		// she can be swapped to; her accolades stay shared until the session ends
		c.triumphReady = true
		c.Sealed = false
		return
	}
	for _, char := range c.Core.Player.Chars() {
		if char.Sealed {
			char.SealBreaker = map[string]int{"unseal": char.Index() + 1}
		}
	}
}

// checkUnseal returns the sealed character that skill[unseal=N] is for
func (c *char) checkUnseal(unseal int) (*character.CharWrapper, error) {
	if unseal < 1 || unseal > len(c.Core.Player.Chars()) {
		return nil, fmt.Errorf("invalid unseal index: %v", unseal)
	}
	char := c.Core.Player.ByIndex(unseal - 1)
	if !char.Sealed || char.Index() == c.Index() {
		return nil, fmt.Errorf("character %v is not sealed", char.Base.Key.String())
	}
	return char, nil
}
