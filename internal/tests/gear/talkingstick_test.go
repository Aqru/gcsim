package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// stickProc is one trigger of a Talking Stick buff.
type stickProc struct{ start, expiry int }

// stickProcs plays the script and returns the triggers of both buffs on the char at index idx.
// It checks the stats of every frame against the uptime of the buffs.
func stickProcs(t *testing.T, team []member, idx int, script string) (atk, ele []stickProc) {
	t.Helper()
	r := float64(team[idx].refine)
	base := make([]float64, attributes.EndStatType)
	first := true
	bad := false
	track := func(c *core.Core, key string, procs *[]stickProc) bool {
		char := c.Player.ByIndex(idx)
		// StatModIsActive counts the expiry frame too, stats do not
		exp := char.StatusExpiry(key)
		if exp <= c.F {
			return false
		}
		// hitlag moves the expiry by a few frames, a new trigger by about 12s
		if n := len(*procs); n == 0 || exp > (*procs)[n-1].expiry+300 {
			*procs = append(*procs, stickProc{c.F, exp})
		} else {
			(*procs)[n-1].expiry = exp
		}
		return true
	}
	play(t, team, script, opts{tick: func(c *core.Core) {
		char := c.Player.ByIndex(idx)
		stats := []attributes.Stat{attributes.ATKP, attributes.PhyP}
		for s := attributes.PyroP; s <= attributes.DendroP; s++ {
			stats = append(stats, s)
		}
		if first {
			first = false
			for _, s := range stats {
				base[s] = char.Stat(s)
			}
		}
		atkUp := track(c, "talkingstick-atk", &atk)
		eleUp := track(c, "talkingstick-ele", &ele)
		for _, s := range stats {
			want := base[s]
			if s == attributes.ATKP && atkUp {
				want += 0.12 + 0.04*r
			}
			if s >= attributes.PyroP && s <= attributes.DendroP && eleUp {
				want += 0.09 + 0.03*r
			}
			if got := char.Stat(s); math.Abs(got-want) > 1e-9 && !bad {
				bad = true
				t.Errorf("frame %v: %v = %v, want %v", c.F, s, got, want)
			}
		}
	}})
	return atk, ele
}

func TestTalkingStick(t *testing.T) {
	stick := func(name string, refine int) member {
		return member{name: name, weapon: "talkingstick", refine: refine}
	}
	bennett := member{name: "bennett", weapon: "dullblade"}

	t.Run("bennett field gives atk and again after the cooldown", func(t *testing.T) {
		atk, ele := stickProcs(t, []member{bennett, stick("razor", 5)}, 1, "bennett burst; razor attack; wait(1500);")
		if len(ele) != 0 {
			t.Errorf("pyro triggered the elemental bonus: %v", ele)
		}
		if len(atk) != 2 {
			t.Fatalf("atk triggers: %v, want 2", atk)
		}
		// razor's hitlag stretches the cooldown a little
		if gap := atk[1].start - atk[0].start; gap < 720 || gap > 740 {
			t.Errorf("second trigger %v frames after the first, want 720 and hitlag", gap)
		}
		if d := atk[1].expiry - atk[1].start; d < 890 || d > 900 {
			t.Errorf("buff lasts %v frames, want 900", d)
		}
	})
	t.Run("no buff while the holder is off field", func(t *testing.T) {
		atk, ele := stickProcs(t, []member{bennett, stick("razor", 1)}, 1, "bennett burst; wait(1200);")
		if len(atk)+len(ele) != 0 {
			t.Errorf("triggers: %v %v, want none", atk, ele)
		}
	})
	t.Run("dori electro gives the elemental bonus", func(t *testing.T) {
		atk, ele := stickProcs(t, []member{stick("dori", 1)}, 0, "dori burst; wait(600);")
		if len(atk) != 0 || len(ele) == 0 {
			t.Errorf("atk %v ele %v, want only the elemental bonus", atk, ele)
		}
	})
	t.Run("barbara hydro every 5s waits for the cooldown", func(t *testing.T) {
		barbara := member{name: "barbara", weapon: "apprenticesnotes"}
		atk, ele := stickProcs(t, []member{barbara, stick("razor", 1)}, 1, "barbara skill; razor attack; wait(600);")
		if len(atk) != 0 || len(ele) != 2 {
			t.Fatalf("atk %v ele %v, want two elemental triggers", atk, ele)
		}
		if gap := ele[1].start - ele[0].start; gap != 900 {
			t.Errorf("second trigger %v frames after the first, want 900: the first tick after 12s", gap)
		}
	})
}
