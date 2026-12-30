package main

import (
	"strings"
	"testing"
)

func TestShrink(t *testing.T) {
	cfg := `options iteration=1 duration=90;
bennett char lvl=80/90 cons=6 talent=9,9,9;
bennett add stats atk%=0.466 cr=0.311;
fischl char lvl=80/90 cons=6 talent=9,9,9;
active bennett;
while 1 {
  if .fischl.skill.ready { fischl skill; }
  bennett skill; bennett attack:3;
}`
	got := shrink(cfg, func(s string) bool { // the fault: Bennett with cr, and his skill in a closed loop
		return strings.Contains(s, "bennett char") && strings.Contains(s, "cr=0.311") && strings.Contains(s, "bennett skill;") &&
			strings.Count(s, "{") == strings.Count(s, "}")
	})
	for _, gone := range []string{"fischl", "attack", "cons=6", "talent=9", "atk%", "duration"} {
		if strings.Contains(got, gone) {
			t.Errorf("%q is still there:\n%s", gone, got)
		}
	}
}
