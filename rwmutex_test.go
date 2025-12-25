package syncext

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestRWMutex_ZeroValue(t *testing.T) {
	var m RWMutex[string]
	unlock := m.Lock("a")
	unlock()
	runlock := m.RLock("a")
	runlock()
}

func TestRWMutex_Lock_SameKeyBlocks(t *testing.T) {
	var m RWMutex[string]

	unlock1 := m.Lock("a")
	defer unlock1()

	acquired2 := make(chan struct{})
	go func() {
		unlock2 := m.Lock("a")
		close(acquired2)
		unlock2()
	}()

	yieldUntil(50 * time.Millisecond)
	select {
	case <-acquired2:
		t.Fatalf("second Lock(a) acquired while first held")
	default:
	}
}

func TestRWMutex_Lock_DifferentKeysDoNotBlock(t *testing.T) {
	var m RWMutex[string]

	unlock1 := m.Lock("a")
	defer unlock1()

	acquiredB := make(chan struct{})
	go func() {
		unlockB := m.Lock("b")
		close(acquiredB)
		unlockB()
	}()

	select {
	case <-acquiredB:
		// ok
	case <-time.After(1 * time.Second):
		t.Fatalf("Lock(b) should not block on Lock(a)")
	}
}

func TestRWMutex_RLock_AllowsMultipleReaders(t *testing.T) {
	var m RWMutex[string]

	runlock1 := m.RLock("a")
	defer runlock1()

	acquired2 := make(chan struct{})
	go func() {
		runlock2 := m.RLock("a")
		close(acquired2)
		runlock2()
	}()

	select {
	case <-acquired2:
		// ok
	case <-time.After(1 * time.Second):
		t.Fatalf("RLock(a) should allow multiple readers")
	}
}

func TestRWMutex_Lock_BlocksReaders(t *testing.T) {
	var m RWMutex[string]

	unlock1 := m.Lock("a")

	acquiredR := make(chan struct{})
	go func() {
		runlock := m.RLock("a")
		close(acquiredR)
		runlock()
	}()

	yieldUntil(50 * time.Millisecond)
	select {
	case <-acquiredR:
		unlock1()
		t.Fatalf("RLock(a) acquired while Lock(a) held")
	default:
	}

	unlock1()

	select {
	case <-acquiredR:
		// ok
	case <-time.After(1 * time.Second):
		t.Fatalf("RLock(a) did not acquire after unlock")
	}
}

func TestRWMutex_RLock_BlocksWriters(t *testing.T) {
	var m RWMutex[string]

	runlock1 := m.RLock("a")

	acquiredW := make(chan struct{})
	go func() {
		unlock := m.Lock("a")
		close(acquiredW)
		unlock()
	}()

	yieldUntil(50 * time.Millisecond)
	select {
	case <-acquiredW:
		runlock1()
		t.Fatalf("Lock(a) acquired while RLock(a) held")
	default:
	}

	runlock1()

	select {
	case <-acquiredW:
		// ok
	case <-time.After(1 * time.Second):
		t.Fatalf("Lock(a) did not acquire after RUnlock")
	}
}

func TestRWMutex_ConcurrentSmoke(t *testing.T) {
	var m RWMutex[int]
	var wg sync.WaitGroup

	workers := 32
	iters := 2000
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				key := (id + i) % 64
				if (i % 8) == 0 {
					unlock := m.Lock(key)
					unlock()
				} else {
					runlock := m.RLock(key)
					runlock()
				}
			}
		}(w)
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
		// ok
	case <-time.After(5 * time.Second):
		t.Fatalf("concurrent smoke test timed out")
	}
}

func yieldUntil(d time.Duration) {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		runtime.Gosched()
	}
}

func BenchmarkRWMutex_Lock_SameKey(b *testing.B) {
	var m RWMutex[int]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		unlock := m.Lock(1)
		unlock()
	}
}

func BenchmarkRWMutex_RLock_SameKey(b *testing.B) {
	var m RWMutex[int]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		unlock := m.RLock(1)
		unlock()
	}
}

func BenchmarkRWMutex_Lock_ManyKeys(b *testing.B) {
	var m RWMutex[int]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		unlock := m.Lock(i & 1023)
		unlock()
	}
}

func BenchmarkRWMutex_RLock_ManyKeys(b *testing.B) {
	var m RWMutex[int]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		unlock := m.RLock(i & 1023)
		unlock()
	}
}

func BenchmarkRWMutex_Lock_ParallelSameKey(b *testing.B) {
	var m RWMutex[int]
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			unlock := m.Lock(1)
			unlock()
		}
	})
}

func BenchmarkRWMutex_RLock_ParallelSameKey(b *testing.B) {
	var m RWMutex[int]
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			unlock := m.RLock(1)
			unlock()
		}
	})
}
