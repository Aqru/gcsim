package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const seedConfig = `yelan char lvl=90/90 cons=0 talent=9,9,9;
yelan add weapon="favoniuswarbow" refine=1 lvl=90/90;
yelan add stats cr=0.5;
options iteration=2 duration=20;
target lvl=100 resist=0.1;
active yelan;
while 1 { yelan skill, attack:3; }
`

// TestMain lets the test binary be gcsim itself.
func TestMain(m *testing.M) {
	if os.Getenv("GCSIM_TEST_MAIN") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestSampleSeed(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.txt")
	if err := os.WriteFile(cfg, []byte(seedConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	gcsim := func(args ...string) (string, error) {
		cmd := exec.Command(os.Args[0], append([]string{"-c", cfg}, args...)...)
		cmd.Env = append(os.Environ(), "GCSIM_TEST_MAIN=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	sample := func(args ...string) []byte {
		t.Helper()
		f := filepath.Join(dir, "sample.json")
		if out, err := gcsim(append(args, "-sample", f)...); err != nil {
			t.Fatalf("%v: %v\n%v", args, err, out)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	first := sample("-nr", "-seed", "7")
	if !bytes.Equal(first, sample("-nr", "-seed", "7")) {
		t.Error("the same seed gave two different fights")
	}
	if !bytes.Equal(first, sample("-seed", "7")) {
		t.Error("the seed is not used when the simulation runs too")
	}
	if bytes.Equal(first, sample("-nr", "-seed", "8")) {
		t.Error("another seed gave the same fight")
	}
	if bytes.Equal(sample("-nr"), sample("-nr")) {
		t.Error("without a seed two samples are the same")
	}

	for _, args := range [][]string{{"-nr", "-seed", "7"}, {"-nr", "-seed", "x", "-sample", "s.json"}, {"-nr", "-seed", "-1", "-sample", "s.json"}} {
		if out, err := gcsim(args...); err == nil || !strings.Contains(out, "-seed") {
			t.Errorf("%v must fail and name the flag, got %v: %v", args, err, out)
		}
	}
}
