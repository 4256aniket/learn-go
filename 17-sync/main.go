// Lesson 17: Shared memory — races, Mutex, RWMutex, Once, atomics
//
// Run:          go run ./17-sync
// Detect races: go run -race ./17-sync
//
// KEY IDEAS
//   - A DATA RACE happens when goroutines access the same variable at the same time
//     and at least one access is a write. The result is unpredictable.
//   - `counter++` is NOT atomic: it is read, add, write. Two goroutines can interleave.
//   - sync.Mutex: Lock() / Unlock() so only one goroutine is inside the critical section.
//     Idiom:  mu.Lock(); defer mu.Unlock()
//   - sync.RWMutex: many readers at once (RLock) OR one writer (Lock). Good for read-heavy data.
//   - sync.Once: run something exactly once (lazy init), even from many goroutines.
//   - sync/atomic: lock-free operations on single numbers. Fast, but only for simple cases.
//   - Never copy a struct containing a Mutex after you start using it: pass a pointer.
//   - Channels vs mutexes: use channels to pass ownership of data or coordinate work,
//     mutexes to guard a piece of state. Both are idiomatic.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

const goroutines = 1000

func unsafeCounter() int {
	counter := 0
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				counter++ // RACE!
			}
		}()
	}
	wg.Wait()
	return counter
}

func mutexCounter() int {
	counter := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return counter
}

func atomicCounter() int64 {
	var counter atomic.Int64
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				counter.Add(1)
			}
		}()
	}
	wg.Wait()
	return counter.Load()
}

// ---------- A concurrency-safe type: put the mutex next to what it protects ----------
type SafeCache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewSafeCache() *SafeCache {
	return &SafeCache{data: make(map[string]string)}
}

func (c *SafeCache) Get(key string) (string, bool) {
	c.mu.RLock() // many readers can be here together
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *SafeCache) Set(key, val string) {
	c.mu.Lock() // exclusive
	defer c.mu.Unlock()
	c.data[key] = val
}

func (c *SafeCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// ---------- sync.Once ----------
var (
	configOnce sync.Once
	config     map[string]string
)

func getConfig() map[string]string {
	configOnce.Do(func() {
		fmt.Println("  loading config (this prints only once)")
		time.Sleep(10 * time.Millisecond)
		config = map[string]string{"env": "dev"}
	})
	return config
}

func main() {
	want := goroutines * 100
	fmt.Println("expected:        ", want)
	fmt.Println("unsafe counter:  ", unsafeCounter(), "<- usually wrong, and different each run")
	fmt.Println("mutex counter:   ", mutexCounter())
	fmt.Println("atomic counter:  ", atomicCounter())

	cache := NewSafeCache()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(2)
		go func() { defer wg.Done(); cache.Set(fmt.Sprintf("k%d", i), "v") }()
		go func() { defer wg.Done(); cache.Get(fmt.Sprintf("k%d", i)) }()
	}
	wg.Wait()
	fmt.Println("cache entries:   ", cache.Len())

	fmt.Println("sync.Once:")
	for range 5 {
		wg.Add(1)
		go func() { defer wg.Done(); _ = getConfig() }()
	}
	wg.Wait()
	fmt.Println("  config:", getConfig())
}

/*
TRY THIS
 1. Run `go run -race ./17-sync` and read the race report for unsafeCounter.
 2. Remove mu.Unlock() in mutexCounter. What happens? (Every goroutine blocks forever.)
 3. Rewrite the counter with a channel: one goroutine owns `counter` and others send
    increments to it.
 4. Add a Delete(key) method to SafeCache.
 5. Time mutexCounter vs atomicCounter with time.Now()/time.Since. Which is faster?
 6. Build a BankAccount with Deposit/Withdraw safe for 100 concurrent goroutines.
*/
