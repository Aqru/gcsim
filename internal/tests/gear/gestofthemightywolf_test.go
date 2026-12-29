package gear

import "testing"

// ATK SPD +10% covers the first normal attack after another action, and no charged attack.
func TestGestOfTheMightyWolfSpeed(t *testing.T) {
	script := "noelle dash, attack:2, charge, attack:2, charge, attack:2;"
	team := func(weapon string) []member {
		return []member{{name: "noelle", weapon: weapon}}
	}
	checkSpeed(t, steps(t, team("wastergreatsword"), script, opts{}), steps(t, team("gestofthemightywolf"), script, opts{}), 0, false)
}
