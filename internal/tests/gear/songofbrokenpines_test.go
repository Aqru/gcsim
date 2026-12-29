package gear

import "testing"

// Normal ATK SPD +24% at R5 for the whole team covers the first normal attack after another action, and
// no charged attack.
func TestSongOfBrokenPinesSpeed(t *testing.T) {
	script := "eula attack:5, dash, attack, walk; noelle attack:2, charge, attack:2;"
	team := func(weapon string) []member {
		return []member{{name: "eula", weapon: weapon, refine: 5}, {name: "noelle", weapon: "wastergreatsword"}}
	}
	checkSpeed(t, steps(t, team("wastergreatsword"), script, opts{}), steps(t, team("songofbrokenpines"), script, opts{}), 5, false)
}
