package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/event"
)

func TestSnareHookHyperbloom(t *testing.T) {
	checkCoreReaction(t, event.OnHyperbloom, member{name: "fischl", weapon: "snarehook"}, "snarehook-em")
}
