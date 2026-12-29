package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

func TestWanderingEvenstarFirstBuff(t *testing.T) {
	firstPleromaBuff(t, "sucrose", "wanderingevenstar", attributes.ATK, 0.48)
}
