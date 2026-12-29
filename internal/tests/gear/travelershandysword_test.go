package gear

import "testing"

func TestTravelersHandySwordHealsHolderPerParticle(t *testing.T) {
	const name = "Traveler's Handy Sword (Proc)"
	wantHeals(t, selfHeals(t, "xingqiu", "travelershandysword", name, batch(3)), 2, 2, 2)
	wantHeals(t, selfHeals(t, "xingqiu", "travelershandysword", name, batch(1.5)), 2, 1)
}
