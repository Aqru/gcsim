package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
)

// coverage counts the fights that were really played on both engines and were equal, by what was in them.
type coverage struct {
	mu      sync.Mutex
	Fights  int            `json:"fights"`
	Bad     int            `json:"bad"`
	Refused map[string]int `json:"refused"`
	// "char", "cons", "talent", "pair", "weapon", "set", "refine", "hit": thing -> fights
	Seen map[string]map[string]int `json:"seen"`
}

var cover *coverage // nil = not asked for

func readCoverage(path string) (*coverage, error) {
	c := &coverage{Refused: map[string]int{}, Seen: map[string]map[string]int{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	} else if err != nil {
		return nil, err
	}
	return c, json.Unmarshal(b, c)
}

func (c *coverage) write(path string) error {
	if c == nil {
		return nil
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func (c *coverage) see(kind, what string) {
	if c.Seen[kind] == nil {
		c.Seen[kind] = map[string]int{}
	}
	c.Seen[kind][what]++
}

func (c *coverage) add(v *verdict) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case v.refused != "":
		c.Refused[v.refused]++
		return
	case v.err != nil || !v.same:
		c.Bad++
		return
	}
	c.Fights++
	var who []string
	for i := range v.list.Characters {
		p := &v.list.Characters[i]
		n := p.Base.Key.String()
		who = append(who, n)
		c.see("char", n)
		c.see("cons", fmt.Sprint(n, " c", p.Base.Cons))
		for _, t := range []int{p.Talents.Attack, p.Talents.Skill, p.Talents.Burst} {
			c.see("talent", fmt.Sprint(n, " ", t))
		}
		c.see("weapon", n+" "+p.Weapon.Key.String())
		c.see("refine", fmt.Sprint(p.Weapon.Key, " r", p.Weapon.Refine))
		for k, x := range p.Sets {
			if x >= 4 {
				c.see("set", n+" "+k.String())
			} else if x >= 2 {
				c.see("halfset", n+" "+k.String())
			}
		}
	}
	for i := range who {
		for j := range i {
			c.see("pair", min(who[i], who[j])+" "+max(who[i], who[j]))
		}
	}
	for h := range v.b.hits {
		i, abil, _ := strings.Cut(h, " ")
		c.see("hit", who[i[0]-'0']+": "+abil)
	}
}

func (c *coverage) report(w io.Writer) {
	fmt.Fprintf(w, "%d fights equal, %d bad, refused %d\n", c.Fights, c.Bad, sum(c.Refused))
	for _, k := range slices.Sorted(maps.Keys(c.Seen)) {
		m := c.Seen[k]
		keys := slices.SortedFunc(maps.Keys(m), func(a, b string) int { return m[a] - m[b] })
		fmt.Fprintf(w, "%-8s %5d seen, least:", k, len(keys))
		for _, x := range keys[:min(6, len(keys))] {
			fmt.Fprintf(w, "  %s %d;", x, m[x])
		}
		fmt.Fprintln(w)
	}
	keys := slices.SortedFunc(maps.Keys(c.Refused), func(a, b string) int { return c.Refused[b] - c.Refused[a] })
	for _, x := range keys[:min(15, len(keys))] {
		fmt.Fprintf(w, "refused %d: %s\n", c.Refused[x], x)
	}
}

func sum(m map[string]int) (n int) { //nolint:nonamedreturns // short
	for _, x := range m {
		n += x
	}
	return n
}
