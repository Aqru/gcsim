package modifier

import "unsafe"

// List is a set of mods in the order they were first added, with the keys next to it: most lookups
// are for a mod that isn't there, and walking the keys costs no interface call per mod.
type List struct {
	Mods []Mod
	keys []string
}

func NewList(capacity int) List {
	return List{Mods: make([]Mod, 0, capacity), keys: make([]string, 0, capacity)}
}

// Find returns the index of the mod with the given key, or -1. Keys are unique.
func (l *List) Find(key string) int {
	p := unsafe.StringData(key)
	for i, k := range l.keys {
		// keys are mostly constants, so equal ones mostly are the same memory
		if len(k) == len(key) && (unsafe.StringData(k) == p || k == key) {
			return i
		}
	}
	return -1
}

// FindCheckExpiry is Find, and whether the mod is still active at frame f.
func (l *List) FindCheckExpiry(key string, f int) (int, bool) {
	ind := l.Find(key)
	if ind == -1 {
		return -1, false
	}
	e := l.Mods[ind].Expiry()
	return ind, e >= f || e <= -1
}

// Append adds a mod whose key is not in the list.
func (l *List) Append(m Mod) {
	l.Mods = append(l.Mods, m)
	l.keys = append(l.keys, m.Key())
}

// Delete removes a modifier in place and returns it, or nil if there is none.
func (l *List) Delete(key string) Mod {
	ind := l.Find(key)
	if ind == -1 {
		return nil
	}
	m := l.Mods[ind]
	l.Mods = append(l.Mods[:ind], l.Mods[ind+1:]...)
	l.keys = append(l.keys[:ind], l.keys[ind+1:]...)
	return m
}

// DropFunc removes the mods for which drop is true. The mods left go to a new slice, so a loop over
// the old Mods can go on.
func (l *List) DropFunc(drop func(Mod) bool) {
	mods := make([]Mod, 0, cap(l.Mods))
	keys := l.keys[:0]
	for i, m := range l.Mods {
		if !drop(m) {
			mods = append(mods, m)
			keys = append(keys, l.keys[i])
		}
	}
	l.Mods, l.keys = mods, keys
}
