package worker

import (
	"sync"

	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/stats"
)

type Pool struct {
	respCh  chan stats.Result
	errCh   chan error
	QueueCh chan Job
	StopCh  chan bool
	working sync.WaitGroup
}

type Job struct {
	File    *ast.File
	Cfg     *info.ActionList
	Actions ast.Node
	Seed    int64
}

// New creates a new Pool. Jobs can be sent to new pool by sending to p.QueueCh
// Closing p.StopCh will cause the pool to stop executing any queued jobs and currently working
// workers will no longer send back responses
func New(maxWorker int, respCh chan stats.Result, errCh chan error) *Pool {
	p := &Pool{
		respCh:  respCh,
		errCh:   errCh,
		QueueCh: make(chan Job),
		StopCh:  make(chan bool),
	}
	// create workers
	for range maxWorker {
		p.working.Go(p.worker)
	}
	return p
}

// Wait returns when no worker is left. Close p.StopCh first. A worker does not stop in the middle of an iteration.
func (p *Pool) Wait() { p.working.Wait() }

func (p *Pool) worker() {
	for {
		select {
		case job := <-p.QueueCh:
			// with both channels ready select picks any of them
			select {
			case <-p.StopCh:
				return
			default:
			}
			// fmt.Printf("got job: %s\n", job.Cfg.PrettyPrint())
			c, err := simulation.NewCore(job.Seed, false, job.Cfg)
			if err != nil {
				p.sendErr(err)
				break
			}
			eval, err := eval.NewEvaluator(job.File, job.Actions, c)
			if err != nil {
				p.sendErr(err)
				break
			}
			s, err := simulation.New(job.Cfg, eval, c)
			if err != nil {
				p.sendErr(err)
				break
			}
			res, err := s.Run()
			c.Release()
			if err != nil {
				p.sendErr(err)
				break
			}
			select {
			case p.respCh <- res:
			case <-p.StopCh:
			}

		case _, ok := <-p.StopCh:
			if !ok {
				// stopping
				return
			}
		}
	}
}

func (p *Pool) sendErr(err error) {
	select {
	case p.errCh <- err:
	case <-p.StopCh:
	}
}
