package gear

import "testing"

// A1 speeds up consecutive slashes only: the normal attack right after them has its usual length.
func TestIttoA1SpeedNotOnNormal(t *testing.T) {
	team := []member{{name: "itto", weapon: "wastergreatsword"}}
	got := steps(t, team, "itto attack:4, charge:3, attack:2, dash;", opts{})
	if first, after := got[0].gap, got[7].gap; after != first {
		t.Errorf("N1 after the final slash: %v frames, want %v", after, first)
	}
	if first, second := got[4].gap, got[5].gap; second >= first {
		t.Errorf("slashes: %v then %v frames, want the second one faster", first, second)
	}
}

// Normal Attack SPD +10% of the burst covers the first normal attack after it, and no charged attack.
func TestIttoBurstSpeed(t *testing.T) {
	team := []member{{name: "itto", weapon: "wastergreatsword", stats: "er=3"}}
	base := steps(t, team, "itto attack:4, charge, dash;", opts{})
	got := steps(t, team, "itto burst, attack:4, charge, dash;", opts{})[1:]
	for i := range 4 {
		if got[i].gap >= base[i].gap {
			t.Errorf("N%v: %v frames in the burst, %v without", i+1, got[i].gap, base[i].gap)
		}
	}
	if got[4].gap != base[4].gap {
		t.Errorf("charged attack: %v frames in the burst, %v without", got[4].gap, base[4].gap)
	}
}

// "Each slash increases the ATK SPD of the next slash by 10%": 0, 10, 20 and 30% for the first four.
func TestIttoA1SpeedPerSlash(t *testing.T) {
	// two full combos of normal attacks and a skill fill the 5 stacks
	got := steps(t, []member{{name: "itto", weapon: "wastergreatsword"}}, "itto attack:8, skill, charge:5, dash;", opts{})
	slashes := got[len(got)-6:]
	// 40, 29, 29 and 29 frames without the speed; the rest is hitlag
	for i, want := range []int{48, 34, 31, 32} {
		if slashes[i].gap != want {
			t.Errorf("slash %v: %v frames, want %v", i+1, slashes[i].gap, want)
		}
	}
}
