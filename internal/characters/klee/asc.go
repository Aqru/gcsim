package klee

import (
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	a1IcdKey        = "a1-icd"
	a1SparkKey      = "a1-spark"
	a1SparkDuration = 30 * 60
)

// When Jumpy Dumpty and Normal Attacks deal DMG, Klee has a 50% chance to obtain an Explosive Spark.
// This Explosive Spark is consumed by the next Charged Attack, which costs no Stamina and deals 50% increased DMG.
// Hexerei: Klee can hold up to 3 Explosive Sparks.
func (c *char) makeA1CB() info.AttackCBFunc {
	if c.Base.Ascension < 1 {
		return nil
	}
	return func(a info.AttackCB) {
		if c.StatusIsActive(a1IcdKey) {
			return
		}
		if c.Core.Rand.Float64() < 0.5 {
			return
		}
		c.AddStatus(a1IcdKey, 60*5, true)

		c.addSpark()
	}
}

func (c *char) hasSpark() bool {
	return c.StatusIsActive(a1SparkKey)
}

func (c *char) addSpark() {
	if !c.hasSpark() {
		c.sparks = 0
	}
	maxSparks := 1
	if c.IsHexerei {
		maxSparks = 3
	} else if c.sparks == maxSparks {
		return
	}
	c.sparks = min(c.sparks+1, maxSparks)
	// all sparks share one timer, which every new spark refreshes
	c.AddStatus(a1SparkKey, a1SparkDuration, true)
}

// Hexerei: using her Elemental Skill or Elemental Burst also grants 1 Explosive Spark.
func (c *char) addCastSpark() {
	if c.Base.Ascension < 1 || !c.IsHexerei {
		return
	}
	c.addSpark()
}

// C6 Hexerei: Secret Rite: when Klee uses an Explosive Spark, there is a 50% chance it will not be consumed.
func (c *char) consumeSpark() {
	if c.Base.Cons >= 6 && c.isSecretRite() && c.Core.Rand.Float64() < 0.5 {
		return
	}
	c.sparks--
	if c.sparks <= 0 {
		c.DeleteStatus(a1SparkKey)
	}
}

const a4ICDKey = "klee-a4-icd"

// When Klee's Charged Attack results in a CRIT Hit, all party members gain 2 Elemental Energy.
func (c *char) makeA4CB() info.AttackCBFunc {
	if c.Base.Ascension < 4 {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if !a.IsCrit {
			return
		}
		if c.StatusIsActive(a4ICDKey) {
			return
		}
		c.AddStatus(a4ICDKey, 0.6*60, true)
		for _, x := range c.Core.Player.Chars() {
			x.AddEnergy("klee-a4", 2)
		}
	}
}
