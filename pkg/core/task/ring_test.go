package task

import (
	"math/rand"
	"slices"
	"testing"
)

// TestCalendarOrder runs the same random schedule, in which tasks add further tasks, through
// both queues and expects the same order.
func TestCalendarOrder(t *testing.T) {
	delays := []func(*rand.Rand) int{
		func(r *rand.Rand) int { return r.Intn(20) },
		func(r *rand.Rand) int { return r.Intn(ringWindow + 3) },
		func(r *rand.Rand) int { return ringWindow - 2 + r.Intn(100) },
		func(r *rand.Rand) int { return r.Intn(2000) },
		func(r *rand.Rand) int { return -r.Intn(5) },
		func(*rand.Rand) int { return 0 },
	}
	trace := func(newHandler func(*int) *Handler, seed int64, jump, extend bool) []int {
		r := rand.New(rand.NewSource(seed))
		f, id := 0, 0
		h := newHandler(&f)
		var out []int
		var add func()
		add = func() {
			me := id
			id++
			h.Add(func() {
				out = append(out, me, f)
				for range r.Intn(3) {
					if len(out) < 20000 && r.Intn(2) == 0 {
						add()
					}
				}
			}, delays[r.Intn(len(delays))](r))
		}
		for range 3000 {
			f++
			if jump && r.Intn(50) == 0 {
				f += r.Intn(600)
			}
			if extend && r.Intn(40) == 0 {
				h.Extend(r.Intn(15))
			}
			for range r.Intn(4) {
				add()
			}
			h.Run()
			if r.Intn(3) == 0 {
				add() // after Run, as actions do
			}
		}
		return out
	}
	for seed := range int64(40) {
		jump, extend := seed%2 == 1, seed%4 > 1
		want, got := trace(New, seed, jump, extend), trace(NewCalendar, seed, jump, extend)
		if len(want) < 5000 {
			t.Fatalf("seed %v: only %v entries", seed, len(want))
		}
		if !slices.Equal(want, got) {
			t.Fatalf("seed %v: order differs", seed)
		}
	}
}
