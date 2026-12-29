package modifier

import (
	"slices"
	"strings"
	"testing"
)

type testMod struct{ Base }

func keysOf(l *List) []string {
	var s []string
	for _, m := range l.Mods {
		s = append(s, m.Key())
	}
	return s
}

func TestList(t *testing.T) {
	l := NewList(2)
	for i, k := range []string{"a", "bb", "cc", "d"} {
		l.Append(&testMod{Base: Base{ModKey: k, ModExpiry: 10 * i}})
	}
	check := func(want ...string) {
		t.Helper()
		if !slices.Equal(keysOf(&l), want) || !slices.Equal(l.keys, want) {
			t.Fatalf("mods %v, keys %v, want %v", keysOf(&l), l.keys, want)
		}
	}
	check("a", "bb", "cc", "d")

	// the same text in other memory
	if i := l.Find(strings.Repeat("c", 2)); i != 2 {
		t.Fatalf("cc found at %v", i)
	}
	if i := l.Find("x"); i != -1 {
		t.Fatalf("x found at %v", i)
	}
	if i, active := l.FindCheckExpiry("bb", 10); i != 1 || !active {
		t.Fatal("bb is active on its last frame", i, active)
	}
	if i, active := l.FindCheckExpiry("bb", 11); i != 1 || active {
		t.Fatal("bb has expired", i, active)
	}

	if m := l.Delete("bb"); m == nil || m.Key() != "bb" {
		t.Fatal("bb not returned", m)
	}
	if m := l.Delete("bb"); m != nil {
		t.Fatal("bb deleted twice")
	}
	check("a", "cc", "d")

	old := l.Mods
	l.DropFunc(func(m Mod) bool { return m.Key() == "a" })
	check("cc", "d")
	if len(old) != 3 || old[0].Key() != "a" {
		t.Fatal("DropFunc changed the slice a caller may be ranging over")
	}
}
