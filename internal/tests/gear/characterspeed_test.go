package gear

import "testing"

// Normal attack speed buffs of characters cover the first normal attack after another action too.
func TestCharacterSpeedOnFirstNormal(t *testing.T) {
	for _, tc := range []struct {
		name    string
		weapon  string
		cons    int
		without int // constellation without the buff
		script  string
		from    int
	}{
		{"diluc", "wastergreatsword", 6, 5, "diluc skill, attack:3;", 1},
		// every hit is a CRIT, so the burst gives C1 before the first normal attack
		{"rosaria", "beginnersprotector", 1, 0, "rosaria burst, attack:3;", 1},
		{"cyno", "beginnersprotector", 1, 0, "cyno burst, attack:4;", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			team := func(cons int) []member {
				return []member{{name: tc.name, weapon: tc.weapon, cons: cons, stats: "cr=1"}}
			}
			checkSpeed(t, steps(t, team(tc.without), tc.script, opts{}), steps(t, team(tc.cons), tc.script, opts{}), tc.from, false)
		})
	}
}

// Dahlia's burst speeds up the whole team, the first normal attack after another action too.
func TestDahliaSpeedOnFirstNormal(t *testing.T) {
	play := func(first string) []step {
		return steps(t, []member{{name: first, weapon: "dullblade"}, {name: "noelle", weapon: "wastergreatsword"}},
			first+" burst; noelle dash, attack:3;", opts{})
	}
	checkSpeed(t, play("bennett"), play("dahlia"), 2, false)
}

// Xinyan's C1 starts on a CRIT hit.
func TestXinyanSpeedOnFirstNormal(t *testing.T) {
	team := func(cons int) []member {
		return []member{{name: "xinyan", weapon: "wastergreatsword", cons: cons, stats: "cr=1"}}
	}
	script := "xinyan attack:2, dash, attack:3;"
	checkSpeed(t, steps(t, team(0), script, opts{}), steps(t, team(1), script, opts{}), 2, false)
}
