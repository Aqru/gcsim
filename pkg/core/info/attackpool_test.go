package info

import "testing"

func TestAttackPool(t *testing.T) {
	const n = 3*attackChunk + 1
	p := &AttackPool{}
	for sim := range 2 {
		seen := make(map[*AttackEvent]bool)
		var all []*AttackEvent
		for i := range n {
			e := p.Copy(&AttackEvent{SourceFrame: i})
			if seen[e] {
				t.Fatalf("sim %v: event %v handed out twice", sim, i)
			}
			if len(e.Callbacks) > 0 || e.Reacted {
				t.Fatalf("sim %v: event %v kept data of the previous sim", sim, i)
			}
			seen[e] = true
			all = append(all, e)
			e.Callbacks = append(e.Callbacks, nil)
			e.Reacted = true
		}
		for i, e := range all {
			if e.SourceFrame != i {
				t.Fatalf("sim %v: event %v was overwritten by %v", sim, i, e.SourceFrame)
			}
		}
		p.next = 0 // what Release does before the pool goes to the next sim
	}

	var none *AttackPool
	if e := none.Copy(&AttackEvent{SourceFrame: 7}); e.SourceFrame != 7 {
		t.Fatal("nil pool must copy too")
	}
	none.Release()
}
