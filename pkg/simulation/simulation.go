// Package simulation provide the functionality required to run one simulation
package simulation

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/stats"
)

type Simulation struct {
	// f    int
	preActionDelay int
	C              *core.Core
	// action list stuff
	cfg   *info.ActionList
	queue []*action.Eval
	eval  action.Evaluator
	// set when eval writes the decision trace
	tracer        decisionTracer
	noMoreActions bool
	collectors    []stats.Collector
	// set when eval is a syncEvaluator: it runs on the sim's goroutine, and queuePhase returns to
	// it with awaitingAction set instead of waiting on Continue/NextAction
	syncEval       bool
	awaitingAction bool
	// queueOpenedAt is the frame the queue window opened with late_decision,
	// -1 once an action is queued
	queueOpenedAt int

	// track previous action, when it was used at, and the earliest
	// useable frame for all other chained actions
}

/**

Simulation should maintain the following:
- queue (apl vs sl)
- frame count? pass it down to core instead of core maintaining
- random damage events
- energy events
- team: this should be a separate package which handles loading the characters, weapons, artifact sets, resonance etc..

**/

func New(cfg *info.ActionList, eval action.Evaluator, c *core.Core) (*Simulation, error) {
	var err error
	s := &Simulation{}
	s.cfg = cfg
	s.queueOpenedAt = -1
	// fmt.Printf("cfg: %+v\n", cfg)
	s.C = c

	err = SetupTargetsInCore(c, info.Point{X: cfg.InitialPlayerPos.X, Y: cfg.InitialPlayerPos.Y}, cfg.InitialPlayerPos.R, cfg.Targets)
	if err != nil {
		return nil, err
	}

	err = SetupCharactersInCore(c, cfg.Characters, cfg.InitialChar)
	if err != nil {
		return nil, err
	}

	SetupResonance(c)

	SetupMisc(c)

	err = s.C.Init()
	if err != nil {
		return nil, err
	}

	// nightsoul and ascendant gleam require char stats to be initialized
	setupNightsoulBurst(c)
	setupAscendantGleam(c)
	setupReactBonusParams(c, cfg.Characters)
	setupAbyssShockwave(c, cfg.Characters)
	setupAbyssSwirl(c, cfg.Characters)
	setupAbyssCards(c, cfg.Characters)
	setupTheaterBlessings(c, cfg.Characters)
	if err := setupEffects(c, cfg.Characters); err != nil {
		return nil, err
	}

	for _, collector := range stats.Collectors() {
		enabled := cfg.Settings.CollectStats
		if len(enabled) > 0 && !slices.Contains(enabled, collector.Name) {
			continue
		}
		stat, err := collector.New(s.C)
		if err != nil {
			return nil, err
		}
		s.collectors = append(s.collectors, stat)
	}

	// calling just for the debug logging
	if s.C.Combat.Debug {
		s.CharacterDetails()
	}

	s.eval = eval
	if t, ok := eval.(decisionTracer); ok && t.Tracing() {
		s.tracer = t
	}

	return s, nil
}
