// Lesson 18: context — cancellation, timeouts, deadlines
//
// Run:  go run ./18-context
//
// KEY IDEAS
//   - context.Context carries a cancellation signal (and deadlines, and a few
//     request-scoped values) across API boundaries and goroutines.
//   - Convention: it is the FIRST parameter, named ctx:  func Fetch(ctx context.Context, ...)
//   - Start from context.Background() in main or tests. Derive children:
//       context.WithCancel(parent)           -> you call cancel() yourself
//       context.WithTimeout(parent, 2*time.Second)
//       context.WithDeadline(parent, someTime)
//       context.WithValue(parent, key, val)  -> use sparingly (request IDs, auth info)
//   - ALWAYS call the cancel function you get back (usually `defer cancel()`),
//     otherwise resources leak until the parent is done.
//   - Cancelling a parent cancels all its children, never the other way.
//   - Long-running work should watch <-ctx.Done() and return ctx.Err().
//   - Almost every real Go server/client API (net/http, database/sql, gRPC) takes a ctx.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// A slow operation that respects cancellation
func slowQuery(ctx context.Context, name string, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return name + " done", nil
	case <-ctx.Done():
		return "", fmt.Errorf("%s aborted: %w", name, ctx.Err())
	}
}

// A worker loop that checks ctx each iteration
func worker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			fmt.Printf("  worker %d stopping after %d steps (%v)\n", id, i, ctx.Err())
			return
		case <-time.After(20 * time.Millisecond):
			// do one unit of work
		}
	}
}

// Typed key so values from different packages can't collide
type ctxKey string

const requestIDKey ctxKey = "requestID"

func handleRequest(ctx context.Context) {
	logf(ctx, "handling request")
	ctx, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	if _, err := slowQuery(ctx, "db", 100*time.Millisecond); err != nil {
		logf(ctx, "error: %v", err)
	}
}

func logf(ctx context.Context, format string, args ...any) {
	id, _ := ctx.Value(requestIDKey).(string)
	fmt.Printf("  [req %s] %s\n", id, fmt.Sprintf(format, args...))
}

// Run several queries; stop all of them as soon as one fails
func firstError(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, 3)
	tasks := []struct {
		name string
		d    time.Duration
		fail bool
	}{{"a", 200 * time.Millisecond, false}, {"b", 30 * time.Millisecond, true}, {"c", 300 * time.Millisecond, false}}

	for _, t := range tasks {
		go func() {
			if t.fail {
				time.Sleep(t.d)
				errs <- fmt.Errorf("%s failed", t.name)
				return
			}
			_, err := slowQuery(ctx, t.name, t.d)
			errs <- err
		}()
	}
	for range tasks {
		if err := <-errs; err != nil {
			cancel() // stop everyone else
			fmt.Println("  got:", err)
		}
	}
	return nil
}

func main() {
	root := context.Background()

	// 1. Timeout: query finishes in time
	fmt.Println("1. WithTimeout (enough time):")
	ctx, cancel := context.WithTimeout(root, 100*time.Millisecond)
	res, err := slowQuery(ctx, "fast query", 20*time.Millisecond)
	cancel()
	fmt.Println("  ", res, err)

	// 2. Timeout: query too slow
	fmt.Println("2. WithTimeout (too slow):")
	ctx, cancel = context.WithTimeout(root, 30*time.Millisecond)
	_, err = slowQuery(ctx, "slow query", 200*time.Millisecond)
	cancel()
	fmt.Println("  ", err)
	fmt.Println("   is DeadlineExceeded?", errors.Is(err, context.DeadlineExceeded))

	// 3. Manual cancel stops several workers at once
	fmt.Println("3. WithCancel stops all workers:")
	ctx, cancel = context.WithCancel(root)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(ctx, i, &wg)
	}
	time.Sleep(70 * time.Millisecond)
	cancel()
	wg.Wait()

	// 4. Parent cancel propagates to children
	fmt.Println("4. parent -> child cancellation:")
	parent, cancelParent := context.WithCancel(root)
	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()
	cancelParent()
	<-child.Done()
	fmt.Println("   child err:", child.Err())

	// 5. Values + a timeout inside a "request handler"
	fmt.Println("5. WithValue:")
	reqCtx := context.WithValue(root, requestIDKey, "abc-123")
	handleRequest(reqCtx)

	// 6. Cancel siblings on first error
	fmt.Println("6. cancel others on first error:")
	firstError(root)
}

/*
TRY THIS
 1. In step 1, set the timeout to 10ms. What changes?
 2. Remove `defer cancel()` in handleRequest and run `go vet ./18-context`. What does vet say?
 3. Write `fetchAll(ctx, urls []string)` that runs slowQuery for each URL concurrently,
    with an overall 50ms timeout, and reports which finished.
 4. Use context.WithDeadline with time.Now().Add(40*time.Millisecond).
 5. Use context.WithCancelCause (Go 1.20+) to report WHY you cancelled, and read it
    with context.Cause(ctx).
*/
