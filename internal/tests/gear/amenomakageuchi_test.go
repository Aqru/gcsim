package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

func TestAmenomaKageuchi(t *testing.T) {
	for name, x := range map[string]struct {
		script string
		want   float64
	}{
		// a new seed restarts the 30s of the older ones
		"seeds share one timer": {"kaeya skill; wait(900); kaeya skill; wait(1000); kaeya burst; wait(200);", 12},
		"seeds expire":          {"kaeya skill; wait(1850); kaeya burst; wait(200);", 0},
		"three seeds at most":   {"kaeya skill; wait(400); kaeya skill; wait(400); kaeya skill; wait(400); kaeya skill; wait(400); kaeya burst; wait(200);", 18},
		"burst takes all seeds": {"kaeya skill, burst; wait(1000); kaeya burst; wait(200);", 6},
	} {
		burst, back, sum := 0, 0, 0.0
		play(t, []member{{name: "kaeya", weapon: "amenomakageuchi"}}, x.script, opts{seconds: 45, setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnBurst, func(...any) {
				if burst == 0 {
					burst = c.F
				}
			}, "test-burst")
			c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
				if args[3].(string) == "amenoma" {
					back = c.F
					sum += args[2].(float64)
				}
			}, "test-energy")
		}})
		if burst == 0 {
			t.Fatalf("%v: no burst", name)
		}
		if sum != x.want {
			t.Errorf("%v: %v energy, want %v", name, sum, x.want)
		}
		if sum > 0 && back-burst != 120 {
			t.Errorf("%v: energy comes %v frames after the burst, want 120", name, back-burst)
		}
	}
}
