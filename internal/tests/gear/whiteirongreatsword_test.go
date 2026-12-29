package gear

import "testing"

func TestWhiteIronGreatswordHealsHolder(t *testing.T) {
	const name = "White Iron Greatsword (Proc)"
	wantHeals(t, selfHeals(t, "diluc", "whiteirongreatsword", name, killBy(1)), 16)
	wantHeals(t, selfHeals(t, "diluc", "whiteirongreatsword", name, killBy(0)))
}
