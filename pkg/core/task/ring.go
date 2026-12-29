package task

import "math/bits"

// ring is a calendar queue for the core tasks: one FIFO list per frame for the next ringWindow
// frames, so adding or taking a task costs the same however many are waiting. A heap pays a
// chain of unpredictable compares for each. Ids only grow, so the order within a frame's list
// is already the order by id. Tasks it can't hold (negative or very long delays) stay in the
// Handler's heap, and run merges the two by (executeBy, id).
type ring struct {
	head, tail [ringSize]int32 // index into nodes + 1; 0 = none
	used       [ringSize / 64]uint64
	nodes      []ringNode
	free       int32 // index + 1 of the first free node
	n          int
}

type ringNode struct {
	t    task
	next int32
}

const (
	ringSize = 256 // power of two, multiple of 64
	// ringWindow is the longest delay kept in the ring. It is below ringSize so that tasks
	// up to ringSize-ringWindow frames overdue can't share a list with later ones.
	ringWindow = 192
)

// add puts the task in the ring and reports false if the ring can't hold it. first is the
// executeBy of the earliest task in the ring.
func (r *ring) add(t task, now, first int) bool {
	if t.executeBy < now || t.executeBy > now+ringWindow || r.n > 0 && first < now-(ringSize-ringWindow-1) {
		return false
	}
	i := r.free
	if i == 0 {
		r.nodes = append(r.nodes, ringNode{})
		i = int32(len(r.nodes))
	} else {
		r.free = r.nodes[i-1].next
	}
	r.nodes[i-1] = ringNode{t: t}
	b := uint(t.executeBy) % ringSize
	if last := r.tail[b]; last != 0 {
		r.nodes[last-1].next = i
	} else {
		r.head[b] = i
		r.used[b/64] |= 1 << (b % 64)
	}
	r.tail[b] = i
	r.n++
	return true
}

// peek returns the earliest task, whose executeBy is first.
func (r *ring) peek(first int) *task {
	return &r.nodes[r.head[uint(first)%ringSize]-1].t
}

// pop removes the task returned by peek.
func (r *ring) pop(first int) task {
	b := uint(first) % ringSize
	i := r.head[b]
	nd := &r.nodes[i-1]
	t := nd.t
	r.head[b] = nd.next
	if nd.next == 0 {
		r.tail[b] = 0
		r.used[b/64] &^= 1 << (b % 64)
	}
	*nd = ringNode{next: r.free} // drop the closure so it can be collected
	r.free = i
	r.n--
	return t
}

// from returns the executeBy of the earliest task, given that none is earlier than f.
// The ring must not be empty.
func (r *ring) from(f int) int {
	b := uint(f) % ringSize
	w := b / 64
	if m := r.used[w] >> (b % 64); m != 0 {
		return f + bits.TrailingZeros64(m)
	}
	d := 64 - int(b%64)
	for {
		w = (w + 1) % (ringSize / 64)
		if m := r.used[w]; m != 0 {
			return f + d + bits.TrailingZeros64(m)
		}
		d += 64
	}
}
