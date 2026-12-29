package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
)

func TestToukabouShigureTriggersOnField(t *testing.T) {
	starts, offField := 0, 0
	prev := false
	r := play(t, []member{
		{name: "furina", weapon: "toukaboushigure"},
		{name: "bennett", weapon: "dullblade"},
	}, "furina attack:2, skill; bennett attack:40; furina attack:2;", opts{seconds: 40, tick: func(c *core.Core) {
		cur := c.Player.ByIndex(0).StatusIsActive("toukaboushigure-icd")
		if cur && !prev {
			starts++
			if c.Player.Active() != 0 {
				offField++
			}
		}
		prev = cur
	}})
	late := false
	for _, h := range r.hits {
		late = late || h.Info.ActorIndex == 0 && h.SourceFrame > 1000
	}
	if !late {
		t.Fatal("no hits of Furina after the cooldown")
	}
	if starts != 2 || offField != 0 {
		t.Errorf("Cursed Parasol: %v times, %v off field, want 2 and 0", starts, offField)
	}
}
