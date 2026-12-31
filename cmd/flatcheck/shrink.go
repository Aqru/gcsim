package main

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// differs: both engines play the config and part ways. A panic of one of them counts too.
func differs(cfg string, seed int64) bool {
	v := play(cfg, seed, false)
	if v.err != nil {
		return strings.HasPrefix(v.err.Error(), "panic")
	}
	return v.refused == "" && !v.same
}

// differsApart asks another process: a config that has lost its actions may be an endless loop, which nothing in here could stop.
func differsApart(cfg string, seed int64) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, os.Args[0], "-differs", "-seed", strconv.FormatInt(seed, 10))
	c.Stdin = strings.NewReader(cfg)
	out, err := c.Output()
	return err == nil && string(out) == "true"
}

// plainer are the simple values worth trying, each on one place at a time.
var plainer = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile(`cons=[1-9]`), "cons=0"},
	{regexp.MustCompile(`refine=[2-5]`), "refine=1"},
	{regexp.MustCompile(`talent=\d+,\d+,\d+`), "talent=1,1,1"},
	{regexp.MustCompile(`duration=\d+`), "duration=10"},
	{regexp.MustCompile(`duration=\d+`), "duration=30"},
	{regexp.MustCompile(` \w+%?=0\.\d+`), ""},
	{regexp.MustCompile(`delay\([^;]*\);`), ""},
	{regexp.MustCompile(`if [^{}]*\{([^{}]*)\}`), "$1"},
	{regexp.MustCompile(`\b\w+ (attack|charge|skill|burst|dash|jump|walk|aim)[^;{}]*;`), ""},
}

// shrink cuts a config down while bad says that it still shows the fault: lines first, in pieces from half of the config to
// one line, then the values. What does not parse is not bad, so nothing here has to know the language.
func shrink(cfg string, bad func(string) bool) string {
	if !bad(cfg) {
		return cfg
	}
	for {
		before := cfg
		lines := strings.Split(cfg, "\n")
		for n := max(1, len(lines)/2); ; n /= 2 {
			for i := 0; i < len(lines); {
				if less := slices.Delete(slices.Clone(lines), i, min(i+n, len(lines))); bad(strings.Join(less, "\n")) {
					lines = less
				} else {
					i += n
				}
			}
			if n == 1 {
				break
			}
		}
		cfg = strings.Join(lines, "\n")
		for _, m := range charRe.FindAllStringSubmatch(cfg, -1) { // a whole character
			word := regexp.MustCompile(`\b` + m[1] + `\b`)
			less := slices.DeleteFunc(strings.Split(cfg, "\n"), word.MatchString)
			if x := strings.Join(less, "\n"); bad(x) {
				cfg = x
			}
		}
		for _, p := range plainer {
			for at := 0; at < len(cfg); {
				m := p.re.FindStringSubmatchIndex(cfg[at:])
				if m == nil {
					break
				}
				x := cfg[:at+m[0]] + string(p.re.ExpandString(nil, p.to, cfg[at:], m)) + cfg[at+m[1]:]
				if x != cfg && bad(x) {
					cfg = x
					at += m[0]
				} else {
					at += m[0] + 1
				}
			}
		}
		if cfg == before {
			return cfg
		}
	}
}
