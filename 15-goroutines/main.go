// Lesson 15: Goroutines
//
// Run:  go run ./15-goroutines
//
// KEY IDEAS
//   - A goroutine is a function running CONCURRENTLY with others, started with `go f()`.
//   - Goroutines are very cheap (a few KB of stack). Thousands or even millions is normal.
//   - The Go runtime schedules goroutines onto OS threads for you.
//   - When main() returns, the program exits, even if other goroutines are still running.
//     So you must WAIT for them: sync.WaitGroup (here) or channels (lesson 16).
//   - Order of execution between goroutines is NOT guaranteed.
//   - Concurrency (dealing with many things at once) is not the same as parallelism
//     (doing many things at the same instant on several CPU cores). Go gives you both.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func say(msg string, times int) {
	for i := 0; i < times; i++ {
		fmt.Println(msg, i)
		time.Sleep(10 * time.Millisecond)
	}
}

// Simulates a slow I/O task like an HTTP call
func fetch(id int) string {
	time.Sleep(100 * time.Millisecond)
	return fmt.Sprintf("result-%d", id)
}

func main() {
	fmt.Println("CPUs:", runtime.NumCPU(), "| goroutines at start:", runtime.NumGoroutine())

	// 1. The problem: main doesn't wait
	go say("lost?", 3)
	fmt.Println("main moves on immediately")
	time.Sleep(50 * time.Millisecond) // a hack to give it time; don't do this for real

	// 2. The fix: sync.WaitGroup
	fmt.Println("\n--- WaitGroup ---")
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1) // add BEFORE starting the goroutine
		go func() {
			defer wg.Done() // Done = Add(-1); defer so it always runs
			say(fmt.Sprintf("  worker %d", i), 2)
		}()
	}
	wg.Wait() // blocks until the counter is 0
	fmt.Println("all workers finished")
	// Note: since Go 1.22 each loop iteration has its OWN `i`, so the closure
	// above is safe. In older Go you had to pass i as an argument.

	// 3. Sequential vs concurrent timing
	fmt.Println("\n--- speed-up ---")
	start := time.Now()
	for i := 0; i < 5; i++ {
		fetch(i)
	}
	fmt.Println("sequential 5 fetches:", time.Since(start).Round(time.Millisecond))

	start = time.Now()
	results := make([]string, 5) // each goroutine writes its OWN index: no conflict
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func(id int) { // passing as an argument also works and is explicit
			defer wg2.Done()
			results[id] = fetch(id)
		}(i)
	}
	wg2.Wait()
	fmt.Println("concurrent 5 fetches:", time.Since(start).Round(time.Millisecond), results)

	// 4. Goroutines are cheap
	fmt.Println("\n--- 10,000 goroutines ---")
	start = time.Now()
	var wg3 sync.WaitGroup
	sums := make([]int, 10_000)
	for i := range 10_000 {
		wg3.Add(1)
		go func() {
			defer wg3.Done()
			sums[i] = i * 2
		}()
	}
	wg3.Wait()
	fmt.Println("done in", time.Since(start).Round(time.Millisecond), "| sums[9999] =", sums[9999])

	// 5. Order is not guaranteed
	fmt.Println("\n--- order ---")
	var wg4 sync.WaitGroup
	for i := range 5 {
		wg4.Add(1)
		go func() {
			defer wg4.Done()
			fmt.Print(i, " ")
		}()
	}
	wg4.Wait()
	fmt.Println("<- run it again, the order may differ")

	// WARNING: if several goroutines write the SAME variable you get a data race.
	// That's lesson 17. Sharing results safely is lesson 16 (channels).
}

/*
TRY THIS
 1. Remove the time.Sleep after `go say("lost?", 3)`. How many lines does it print?
 2. Remove wg.Wait(). What happens?
 3. Move wg.Add(1) inside the goroutine. Why is that a bug? (Wait may run before Add.)
 4. Raise 10_000 to 1_000_000. How long does it take?
 5. Write a program that "downloads" 20 URLs concurrently (use fetch) and prints the total time.
 6. Run with `GOMAXPROCS=1 go run ./15-goroutines`. Does the result change?
*/
