// Lesson 16: Channels and select
//
// Run:  go run ./16-channels-select
//
// KEY IDEAS
//   - "Don't communicate by sharing memory; share memory by communicating."
//   - A channel is a typed pipe between goroutines:  ch := make(chan int)
//       ch <- v     send
//       v := <-ch   receive
//   - UNBUFFERED channel: a send waits until a receiver takes the value (a handoff).
//     BUFFERED channel make(chan int, 3): sends only wait when the buffer is full.
//   - close(ch) means "no more values". Receivers can `for v := range ch` until closed.
//     Only the SENDER should close. Sending on a closed channel panics.
//   - v, ok := <-ch  -> ok is false when the channel is closed and empty.
//   - Directional types: chan<- int (send-only), <-chan int (receive-only).
//   - select waits on several channel operations and runs whichever is ready first.
//   - If every goroutine is blocked, the runtime stops with "all goroutines are asleep - deadlock!"
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// producer only sends: chan<- int
func producer(n int, out chan<- int) {
	for i := 1; i <= n; i++ {
		out <- i
	}
	close(out) // tell the consumer we're done
}

// ---------- Pipeline: generate -> square -> print ----------
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// ---------- Worker pool ----------
type Job struct{ ID, Input int }
type Result struct{ JobID, Output, Worker int }

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		time.Sleep(time.Duration(rand.Intn(30)) * time.Millisecond) // pretend work
		results <- Result{JobID: j.ID, Output: j.Input * 10, Worker: id}
	}
}

func main() {
	// 1. Basic unbuffered channel
	ch := make(chan string)
	go func() { ch <- "ping" }()
	msg := <-ch // waits for the goroutine to send
	fmt.Println("1. received:", msg)

	// 2. Range over a channel until it's closed
	nums := make(chan int)
	go producer(5, nums)
	fmt.Print("2. ")
	for n := range nums {
		fmt.Print(n, " ")
	}
	fmt.Println()

	// 3. Buffered channel
	buf := make(chan int, 3)
	buf <- 1
	buf <- 2
	buf <- 3 // no receiver needed yet: the buffer has room
	fmt.Println("3. buffered len/cap:", len(buf), cap(buf))
	close(buf)
	for v := range buf {
		fmt.Print("   got ", v)
	}
	fmt.Println()

	// 4. comma-ok on a closed channel
	v, ok := <-buf
	fmt.Println("4. from closed channel:", v, ok)

	// 5. Pipeline
	fmt.Print("5. pipeline: ")
	for sq := range square(square(generate(1, 2, 3))) { // x^4
		fmt.Print(sq, " ")
	}
	fmt.Println()

	// 6. Worker pool: 3 workers share 9 jobs
	jobs := make(chan Job, 9)
	results := make(chan Result, 9)
	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}
	for i := 1; i <= 9; i++ {
		jobs <- Job{ID: i, Input: i}
	}
	close(jobs) // workers' range loops end once jobs are drained
	go func() {
		wg.Wait()      // when all workers are done...
		close(results) // ...close results so the loop below ends
	}()
	fmt.Println("6. worker pool:")
	for r := range results {
		fmt.Printf("   job %d -> %d (worker %d)\n", r.JobID, r.Output, r.Worker)
	}

	// 7. select: whichever is ready first
	fast := make(chan string)
	slow := make(chan string)
	go func() { time.Sleep(20 * time.Millisecond); fast <- "fast" }()
	go func() { time.Sleep(60 * time.Millisecond); slow <- "slow" }()
	for i := 0; i < 2; i++ {
		select {
		case m := <-fast:
			fmt.Println("7. select got", m)
		case m := <-slow:
			fmt.Println("7. select got", m)
		}
	}

	// 8. Timeout with select + time.After
	never := make(chan int)
	select {
	case v := <-never:
		fmt.Println("8. got", v)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("8. timed out after 50ms")
	}

	// 9. Non-blocking operations with default
	mailbox := make(chan string, 1)
	select {
	case m := <-mailbox:
		fmt.Println("9. mail:", m)
	default:
		fmt.Println("9. no mail, not waiting")
	}

	// 10. Done channel to stop a goroutine + a ticker
	done := make(chan struct{})
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	go func() {
		time.Sleep(70 * time.Millisecond)
		close(done) // closing wakes up EVERY receiver: great for broadcast "stop"
	}()
	ticks := 0
loop:
	for {
		select {
		case <-ticker.C:
			ticks++
		case <-done:
			break loop
		}
	}
	fmt.Println("10. ticks before done:", ticks)

	// 11. Deadlock demo (uncomment): no other goroutine will ever receive
	// dead := make(chan int)
	// dead <- 1
}

/*
TRY THIS
 1. Uncomment the deadlock demo and read the message.
 2. Remove close(out) in producer. What happens in step 2?
 3. Change the worker pool to 1 worker, then 9 workers. Watch the order of results.
 4. Add a `filter` stage to the pipeline that keeps only even numbers.
 5. Write a fan-in function `merge(chs ...<-chan int) <-chan int`.
 6. Build a rate limiter: process 10 jobs but at most one every 100ms using time.Tick.
 7. Make buf size 2 and send 3 values without a receiver. What happens?
*/
