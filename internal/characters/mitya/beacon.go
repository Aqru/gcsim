package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// Gradient Beacons. The game counts time for them in steps of 0.1s: a Stellar-Conduct reaction gives
// 3s (6s with A1 and the Overloaded core) of charging, every 1.5s of which make a beacon.

const (
	beaconKey      = "mitya-beacons" // lasts as long as the beacons, and the field they carry
	beaconStep     = 6
	beaconCost     = 15
	beaconDur      = 6 * 60
	overflowDelay  = 27
	prolongBelow   = 2 * 60
	prolongDur     = 60
	chargeSteady   = 30
	chargeOverload = 60
	maxBeacons     = 4
	maxBeaconsAtC1 = 5
)

func (c *char) beaconInit() {
	c.Core.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		idle := c.beaconToCreate == 0
		c.beaconToCreate = chargeSteady
		if c.Base.Ascension >= 1 && c.core == coreOverloaded {
			c.beaconToCreate = chargeOverload
		}
		if idle {
			c.Core.Tasks.Add(c.beaconTick, beaconStep)
		}
	}, "mitya-beacons")
}

func (c *char) beaconTick() {
	c.beaconProgress++
	if c.beaconProgress >= beaconCost {
		c.beaconProgress -= beaconCost
		c.addBeacon()
	}
	c.beaconToCreate--
	if c.beaconToCreate > 0 {
		c.Core.Tasks.Add(c.beaconTick, beaconStep)
	}
}

func (c *char) maxBeacons() int {
	if c.Base.Cons < 1 {
		return maxBeacons
	}
	return maxBeaconsAtC1
}

func (c *char) addBeacon() {
	dur := beaconDur
	if c.Base.Ascension >= 4 {
		dur += 4 * 60
	}
	c.setBeaconDur(dur)

	if c.beacons < c.maxBeacons() {
		c.beacons++
	} else if c.core != coreNone {
		c.Core.Tasks.Add(c.overflow, overflowDelay)
	}
	c.Core.Log.NewEvent("mitya gained a beacon", glog.LogCharacterEvent, c.Index()).Write("count", c.beacons)

	c.a4OnBeacon()
	c.c1OnBeacon()
	c.c2OnField()
}

// overflow: a beacon over the maximum is consumed by the Steady State core; the Overloaded one wastes it
func (c *char) overflow() {
	if c.core != coreSteady {
		return
	}
	c.stellarHit("Beacon Consumption", skillPrismSurge[c.TalentLvlSkill()]*c.c6SteadyMult(), c.coreArea(), 0)
	c.onBeaconConsumed(true)
}

func (c *char) onBeaconConsumed(bySteadyCore bool) {
	c.c4OnConsume(bySteadyCore)
	c.c6OnConsume()
}

func (c *char) setBeaconDur(dur int) {
	c.AddStatus(beaconKey, dur, false)
	reactable.CarryPolestarField(c.Core, dur)
	c.beaconSrc++
	src := c.beaconSrc
	c.Core.Tasks.Add(func() {
		if c.beaconSrc == src {
			c.beacons = 0
		}
	}, dur)
}

// prolong: the special CA adds 1s to beacons and to the core if they are about to end
func (c *char) prolong() {
	if d := c.StatusDuration(beaconKey); d > 0 && d < prolongBelow {
		c.setBeaconDur(d + prolongDur)
	}
	if d := c.StatusDuration(coreKey); d > 0 && d < prolongBelow {
		c.setCoreDur(d + prolongDur)
	}
}
