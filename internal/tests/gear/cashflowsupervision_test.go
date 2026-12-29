package gear

import "testing"

// ATK SPD +16% at 3 stacks (R5) covers the first normal attack after another action, and no charged attack.
func TestCashflowSupervisionSpeed(t *testing.T) {
	script := "wait(150); wanderer dash, attack:2, charge, attack, charge, attack, dash;"
	team := func(weapon string) []member {
		return []member{{name: "wanderer", weapon: weapon, refine: 5, stats: "hp=50000"}}
	}
	o := opts{extra: "hurt every interval=30,31 amount=1,2 element=physical;"}
	checkSpeed(t, steps(t, team("apprenticesnotes"), script, o), steps(t, team("cashflowsupervision"), script, o), 0, false)
}
