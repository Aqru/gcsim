package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The passive works on PlayStation only: off by default, on with passive=1.
func TestSwordOfDescensionPassiveIsOptIn(t *testing.T) {
	fight := func(params string) (int, float64) {
		r := play(t, []member{{name: "lumineanemo", weapon: "swordofdescension", params: params}}, "while 1 { lumineanemo attack; }", opts{})
		return len(r.named("Sword of Descension")), r.named("Normal")[0].Snapshot.Stats[attributes.ATK]
	}
	offProcs, offAtk := fight("")
	onProcs, onAtk := fight("passive=1")
	if offProcs != 0 || onProcs == 0 {
		t.Errorf("procs: %v by default, %v with passive=1, want none and some", offProcs, onProcs)
	}
	if d := onAtk - offAtk; d < 65.9 || d > 66.1 {
		t.Errorf("flat atk: %v by default, %v with passive=1, want 66 apart", offAtk, onAtk)
	}
}
