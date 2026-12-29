package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/event"
)

func TestSerenitysCallHyperbloom(t *testing.T) {
	checkCoreReaction(t, event.OnHyperbloom, member{name: "kuki", weapon: "serenityscall"}, "serenityscall-hp")
}
