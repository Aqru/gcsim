package flat

import (
	"math"
	"math/rand"
	"testing"
)

func TestRngIsMathRand(t *testing.T) {
	seeds := []int64{0, 1, -1, 89482311, rngMod - 1, rngMod, rngMod + 1, math.MaxInt64, math.MinInt64}
	for i := range int64(2000) {
		seeds = append(seeds, i*7919*104729)
	}
	a := &rng{}
	for _, seed := range seeds {
		a.Seed(seed)
		b := rand.NewSource(seed).(rand.Source64)
		for i := range 1500 {
			if x, y := a.Uint64(), b.Uint64(); x != y {
				t.Fatalf("seed %v, number %v: %v, math/rand has %v", seed, i, x, y)
			}
		}
	}
}

func BenchmarkSeed(b *testing.B) {
	for b.Loop() {
		(&rng{}).Seed(12345)
	}
}

func BenchmarkSeedMathRand(b *testing.B) {
	r := rand.NewSource(1)
	for b.Loop() {
		r.Seed(12345)
	}
}
