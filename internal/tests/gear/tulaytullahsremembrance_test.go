package gear

import "testing"

// Normal Attack SPD +20% at R5 covers the first normal attack after another action, and no charged attack.
func TestTulaytullahsRemembranceSpeed(t *testing.T) {
	script := "wanderer dash, attack:2, charge, attack, charge, attack, dash;"
	team := func(weapon string) []member {
		return []member{{name: "wanderer", weapon: weapon, refine: 5}}
	}
	checkSpeed(t, steps(t, team("apprenticesnotes"), script, opts{}), steps(t, team("tulaytullahsremembrance"), script, opts{}), 0, false)
}

// The hold attack of Ifa in the air is a charge action, but a normal attack: every one of them is faster.
func TestTulaytullahsRemembranceIfaHold(t *testing.T) {
	script := "ifa skill, charge:4, attack;"
	team := func(weapon string) []member {
		return []member{{name: "ifa", weapon: weapon, refine: 5}}
	}
	checkSpeed(t, steps(t, team("apprenticesnotes"), script, opts{}), steps(t, team("tulaytullahsremembrance"), script, opts{}), 1, true)
}
