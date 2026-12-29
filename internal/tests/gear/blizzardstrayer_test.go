package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const stellarScript = "rosaria skill, attack:2; sandrone skill, attack:2; kazuha skill, high_plunge; sucrose skill; rosaria attack:3; sucrose attack:3;"

func stellarTeam(rosariaSet, sandroneSet string) []member {
	return []member{
		{name: "rosaria", weapon: "beginnersprotector", set: rosariaSet, count: 4},
		{name: "sandrone", weapon: "wastergreatsword", set: sandroneSet, count: 4},
		{name: "sucrose", weapon: "apprenticesnotes"},
		{name: "kazuha", weapon: "dullblade"},
	}
}

// stellarSwirlCR returns the CRIT Rate of every Stellar Swirl contribution, by character.
func stellarSwirlCR(t *testing.T, team []member, script string, tick func(*core.Core)) [info.MaxChars][]float64 {
	t.Helper()
	var contribs []*info.AttackEvent
	play(t, team, script, opts{seconds: 15, tick: tick, setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
			if ae := args[1].(*info.AttackEvent); ae.Info.AttackTag == attacks.AttackTagReactionStellarSwirl {
				contribs = append(contribs, ae)
			}
		}, "test-contribs")
	}})
	var out [info.MaxChars][]float64
	// read after the fight: every handler has changed the snapshot by then
	for _, ae := range contribs {
		out[ae.Info.ActorIndex] = append(out[ae.Info.ActorIndex], ae.Snapshot.Stats[attributes.CR])
	}
	return out
}

// CRIT Rate against Cryo targets is for the holder's share of the reaction only.
func TestBlizzardStrayerReactionShareIsHoldersOnly(t *testing.T) {
	base := stellarSwirlCR(t, stellarTeam("", ""), stellarScript, nil)
	for name, tc := range map[string]struct {
		team    []member
		holders [info.MaxChars]bool
	}{
		"one holder":  {stellarTeam("blizzardstrayer", ""), [info.MaxChars]bool{0: true}},
		"two holders": {stellarTeam("blizzardstrayer", "blizzardstrayer"), [info.MaxChars]bool{0: true, 1: true}},
	} {
		got := stellarSwirlCR(t, tc.team, stellarScript, nil)
		for i := range base {
			if len(base[i]) == 0 || len(got[i]) != len(base[i]) {
				t.Fatalf("%v: char %v: %v contributions, %v without the set", name, i, len(got[i]), len(base[i]))
			}
			buffed := 0
			for j := range got[i] {
				switch diff := got[i][j] - base[i][j]; {
				case math.Abs(diff) < 1e-9:
				case tc.holders[i] && (math.Abs(diff-0.2) < 1e-9 || math.Abs(diff-0.4) < 1e-9):
					buffed++
				default:
					t.Errorf("%v: char %v: CRIT Rate +%.2f", name, i, diff)
				}
			}
			if tc.holders[i] && buffed == 0 {
				t.Errorf("%v: holder %v has no bonus", name, i)
			}
		}
	}
}
