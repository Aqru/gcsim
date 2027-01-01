package flat

import "math/bits"

// Fn is a task or a timer body. It is made once when the team is built, never during a fight;
// what differs from call to call travels in the argument.
type Fn func(arg int)

type task struct {
	fn   Fn
	arg  int
	at   int32
	seq  int32
	next int32 // index+1 of the next task of the slot
}

const (
	ringSize = 2048
	never    = 1 << 30
	idle     = 1 << 30 // seq while no core task runs
)

// ring keeps the tasks of the core queue by frame, those of one frame in the order they were added.
type ring struct {
	head, tail [ringSize]int32
	busy       [ringSize / 64]uint64 // slots with tasks
	pool       []task
	free       int32
	late       []task // added for a frame that is over, they open the next one
	seq        int32  // of the next task or timer
	cur        int32  // of the running task, -1 for a late one
	done       int32  // last frame whose tasks have run
}

// After runs fn(arg) among the core tasks of the frame delay frames ahead.
func (s *Sim) After(fn Fn, arg, delay int) {
	r := &s.ring
	at := s.F + delay
	t := task{fn: fn, arg: arg, at: int32(at), seq: r.seq}
	r.seq++
	if at <= int(r.done) {
		r.late = append(r.late, t)
		return
	}
	i := r.free
	if i != 0 {
		p := &r.pool[i-1]
		r.free = p.next
		*p = t
	} else {
		r.pool = append(r.pool, t)
		i = int32(len(r.pool))
	}
	slot := at & (ringSize - 1)
	if r.head[slot] == 0 {
		r.head[slot] = i
		r.busy[slot>>6] |= 1 << (slot & 63)
	} else {
		r.pool[r.tail[slot]-1].next = i
	}
	r.tail[slot] = i
}

// Seq is the place of the next core task in the order of adding, for AfterAs.
func (s *Sim) Seq() int32 { return s.ring.seq }

// AfterAs is After for a task that gcsim has added long before: it takes the place that Seq gave then.
// Only for frames to come.
func (s *Sim) AfterAs(seq int32, fn Fn, arg, delay int) {
	s.After(fn, arg, delay)
	r := &s.ring
	slot := (s.F + delay) & (ringSize - 1)
	last := &r.pool[r.tail[slot]-1]
	x := *last
	x.seq = seq
	for i := r.head[slot]; i != 0; i = r.pool[i-1].next {
		if t := &r.pool[i-1]; t.at == x.at && (t.seq > x.seq || t == last) {
			t.fn, x.fn = x.fn, t.fn
			t.arg, x.arg = x.arg, t.arg
			t.seq, x.seq = x.seq, t.seq
		}
	}
}

func (s *Sim) runTasks() {
	r := &s.ring
	if len(r.late) > 0 {
		r.cur = -1
		for i := 0; i < len(r.late); i++ {
			t := r.late[i]
			t.fn(t.arg)
		}
		r.late = r.late[:0]
		r.cur = idle
	}
	slot := s.F & (ringSize - 1)
	if r.head[slot] == 0 {
		r.done = int32(s.F)
		return
	}
	var prev int32
	for i := r.head[slot]; i != 0; {
		t := &r.pool[i-1]
		if int(t.at) != s.F { // a later lap
			prev, i = i, t.next
			continue
		}
		r.cur = t.seq
		t.fn(t.arg)
		t = &r.pool[i-1] // the pool may have grown
		n := t.next
		if prev == 0 {
			r.head[slot] = n
		} else {
			r.pool[prev-1].next = n
		}
		if n == 0 {
			r.tail[slot] = prev
		}
		t.next = r.free
		r.free = i
		i = n
	}
	if r.head[slot] == 0 {
		r.busy[slot>>6] &^= 1 << (slot & 63)
	}
	r.cur = idle
	r.done = int32(s.F)
}

// empty is the number of frames after f with an empty slot, at most n.
func (r *ring) empty(f, n int) int {
	for k := 0; k < n; {
		slot := (f + 1 + k) & (ringSize - 1)
		if w := r.busy[slot>>6] >> (slot & 63); w != 0 {
			return min(n, k+bits.TrailingZeros64(w))
		}
		k += 64 - slot&63
	}
	return n
}

// timer is a moment in the order of the core tasks that costs nothing until it is asked.
type timer struct{ at, seq int32 }

func (s *Sim) timer(delay int) timer {
	s.ring.seq++
	return timer{int32(s.F + delay), s.ring.seq - 1}
}

func (s *Sim) due(t timer) bool {
	if int(t.at) != s.F {
		return int(t.at) < s.F
	}
	return s.ring.cur != idle && t.seq < s.ring.cur || s.ring.done == t.at
}

// queue holds the tasks of one character or of the enemy, which hitlag moves together.
type queue struct {
	t    []task // by frame, equal frames by order of adding
	next int32
	cur  int32 // seq of the running task
}

func (q *queue) add(f int, fn Fn, arg, delay int) { q.addAs(0, f, fn, arg, delay) }

// addAs puts the task before those of the same frame with a greater seq.
func (q *queue) addAs(seq int32, f int, fn Fn, arg, delay int) {
	at := int32(f + delay)
	i := len(q.t)
	q.t = append(q.t, task{})
	for i > 0 && (q.t[i-1].at > at || q.t[i-1].at == at && q.t[i-1].seq > seq) {
		q.t[i] = q.t[i-1]
		i--
	}
	q.t[i] = task{fn: fn, arg: arg, at: at, seq: seq}
	q.next = q.t[0].at
}

func (q *queue) run(f int) {
	for q.next <= int32(f) {
		q.step()
	}
	q.cur = 0
}

func (q *queue) step() {
	t := q.t[0]
	copy(q.t, q.t[1:])
	q.t = q.t[:len(q.t)-1]
	q.sync()
	q.cur = t.seq
	t.fn(t.arg)
}

func (q *queue) sync() {
	q.next = never
	if len(q.t) > 0 {
		q.next = q.t[0].at
	}
}

func (q *queue) extend(n int) {
	for i := range q.t {
		q.t[i].at += int32(n)
	}
	q.sync()
}
