package info

import "sync"

// attackChunk is how many events AttackPool allocates at a time
const attackChunk = 64

// AttackPool hands out AttackEvents for one sim. An attack is around 700 bytes, and every hit makes
// one or two, so they were most of what a sim allocated.
//
// An event is never handed out twice during the sim: anything may keep a pointer to it until the
// sim is over, like to any other object on the heap. The memory is used again only by the next
// sim, after Release. A nil pool allocates every event by itself.
type AttackPool struct {
	chunks [][]AttackEvent
	next   int // index of the next free event, over all chunks
}

var attackPools = sync.Pool{New: func() any { return &AttackPool{} }}

// NewAttackPool returns an empty pool, with the memory of a released one if there is any.
func NewAttackPool() *AttackPool {
	return attackPools.Get().(*AttackPool)
}

// Copy returns a new event equal to a.
func (p *AttackPool) Copy(a *AttackEvent) *AttackEvent {
	if p == nil {
		c := *a
		return &c
	}
	i := p.next / attackChunk
	if i == len(p.chunks) {
		p.chunks = append(p.chunks, make([]AttackEvent, attackChunk))
	}
	e := &p.chunks[i][p.next%attackChunk]
	p.next++
	*e = *a
	return e
}

// Release gives the memory to the next sim. Call it once, when the sim is over and nothing reads
// its events any more.
func (p *AttackPool) Release() {
	if p == nil {
		return
	}
	p.next = 0
	attackPools.Put(p)
}
