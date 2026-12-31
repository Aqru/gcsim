package flat

import (
	"cmp"
	_ "embed"
	"maps"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// coreSource is the hash of the gcsim code that this package repeats, see cmd/flathash.
const coreSource = "a039fde62c22f09e"

type port struct {
	setup Setup
	stale bool // gcsim has changed since the port was made
	home  string
}

var (
	chars   = map[keys.Char]port{}
	weapons = map[keys.Weapon]port{}
	sets    = map[keys.Set]port{}
)

// The source of a port is the hash of the gcsim code it was made from; cmd/flathash writes it.
func RegisterChar(k keys.Char, f Setup, source string)     { chars[k] = made(f, source) }
func RegisterWeapon(k keys.Weapon, f Setup, source string) { weapons[k] = made(f, source) }
func RegisterSet(k keys.Set, f Setup, source string)       { sets[k] = made(f, source) }

func made(f Setup, source string) port {
	_, file, _, _ := runtime.Caller(2)
	_, home, _ := strings.Cut(path.Dir(file), "/internal/")
	return port{f, !live[source], home}
}

// names.txt has the strings of gcsim that can be names of statuses, and where they are; see cmd/flathash.
//
//go:embed names.txt
var names string

var homesOf sync.Map // name -> []string, what foreign has found in names

// foreign tells that gcsim has the status only in code that nobody on the team runs.
func (s *Sim) foreign(name string) bool {
	v, ok := homesOf.Load(name)
	if !ok {
		var hs []string
		for line := range strings.Lines(names) {
			pattern, homes, _ := strings.Cut(strings.TrimSpace(line), " ")
			if ok, _ := path.Match(pattern, name); ok {
				hs = append(hs, strings.Fields(homes)...)
			}
		}
		v = hs
		homesOf.Store(name, v)
	}
	for _, h := range v.([]string) {
		if h == "pkg" || s.homes[h] {
			return false
		}
	}
	return true
}

func (s *Sim) setup(p port, kind string, k interface{ String() string }) Setup {
	f := p.get(kind, k)
	if p.home == "" {
		Refuse("%v %v: unknown place", kind, k)
	}
	s.homes[p.home] = true
	return f
}

func (p port) get(kind string, k interface{ String() string }) Setup {
	if p.setup == nil {
		Refuse("%v %v", kind, k)
	}
	if p.stale && !PlayStale {
		Refuse("%v %v: gcsim has changed since the port", kind, k)
	}
	return p.setup
}

// NoEffect is a weapon without an effect.
func NoEffect(*Sim, *Char, int) func() { return nil }

// PlayStale lets ports play whose gcsim code has changed, for the check that comes before a new stamp.
var PlayStale bool

// Port is what has a port and the directory under internal where it is.
type Port[K any] struct {
	Key  K
	Home string
}

func Ported() ([]Port[keys.Char], []Port[keys.Weapon], []Port[keys.Set]) {
	return list(chars), list(weapons), list(sets)
}

func list[K cmp.Ordered](m map[K]port) []Port[K] {
	r := make([]Port[K], 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		r = append(r, Port[K]{k, m[k].home})
	}
	return r
}
