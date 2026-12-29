package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
)

// Only Geo DMG of the active character doubles the bonuses: teammates on field do, own off-field hits do not.
func TestUrakuMisugiriActiveGeoOnly(t *testing.T) {
	const holder, amber = 1, 2
	expiry, fromTeammate, offField := 0, false, 0
	r := play(t, []member{
		{name: "ningguang", weapon: "apprenticesnotes"},
		{name: "albedo", weapon: "urakumisugiri"},
		{name: "amber", weapon: "huntersbow"},
	}, `ningguang attack:2; albedo skill; amber attack:15;`, opts{tick: func(c *core.Core) {
		e := c.Player.ByIndex(holder).StatusExpiry("urakumisugiri-increase-buff")
		if e > expiry {
			switch c.Player.Active() {
			case 0:
				fromTeammate = true
			case amber:
				offField++
			}
		}
		expiry = e
	}})
	if len(r.named("Abiogenesis: Solar Isotoma (Tick)")) < 2 {
		t.Errorf("no off-field Geo hits to check")
	}
	if !fromTeammate {
		t.Error("Geo DMG of the active teammate did not give the buff")
	}
	if offField > 0 {
		t.Errorf("off-field Geo DMG refreshed the buff %v times", offField)
	}
}
