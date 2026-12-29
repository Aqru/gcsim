package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// attackDmg is the DMG bonus that attack mods give to a hit the character makes now.
func attackDmg(c *core.Core, char int) float64 {
	atk := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: char}}
	c.Player.ByIndex(char).ApplyAttackMods(atk, nil)
	return atk.Snapshot.Stats[attributes.DmgP]
}

// peakDmg plays the script and returns the highest attackDmg of every character.
func peakDmg(t *testing.T, team []member, script string) []float64 {
	t.Helper()
	out := make([]float64, len(team))
	play(t, team, script, opts{seconds: 10, tick: func(c *core.Core) {
		for i := range out {
			out[i] = max(out[i], attackDmg(c, i))
		}
	}})
	return out
}

func TestAngelosHeptadesOffFieldNeedsSecretRite(t *testing.T) {
	holder := member{name: "citlali", weapon: "angelosheptades"}
	klee := member{name: "klee", weapon: "apprenticesnotes"}
	const script = "citlali skill; wait(60);"

	got := peakDmg(t, []member{holder, klee, {name: "bennett", weapon: "dullblade"}}, script)
	if got[0] == 0 || got[1] != 0 {
		t.Errorf("one Hexerei: active %v, Klee off-field %v, want a bonus and 0", got[0], got[1])
	}
	got = peakDmg(t, []member{holder, klee, {name: "albedo", weapon: "dullblade"}}, script)
	if got[0] == 0 || math.Abs(got[1]-got[0]/2) > 1e-9 {
		t.Errorf("two Hexerei: active %v, Klee off-field %v, want half", got[0], got[1])
	}
}

func TestAngelosHeptadesTwoHolders(t *testing.T) {
	citlali := member{name: "citlali", weapon: "angelosheptades"}
	lanyan := member{name: "lanyan", weapon: "angelosheptades", stats: "atk=1000"}
	spare := member{name: "lanyan", weapon: "apprenticesnotes", stats: "atk=1000"}

	want := peakDmg(t, []member{citlali, spare}, "citlali skill; wait(60);")[0]
	if want == 0 {
		t.Fatal("no bonus with one holder")
	}
	// the last holder of the team has no shield, or shields second: the first light holds, no sum
	for _, script := range []string{"citlali skill; wait(60);", "citlali skill; wait(60); lanyan skill; wait(60);"} {
		for i, got := range peakDmg(t, []member{citlali, lanyan}, script) {
			if got != 0 && math.Abs(got-want) > 1e-9 || i == 0 && got == 0 {
				t.Errorf("%q: character %v gets %v, want %v", script, i, got, want)
			}
		}
	}
}
