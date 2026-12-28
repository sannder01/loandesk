# loandesk

Concurrency exercises and the Loan Desk CLI service in Go.

## How to Run

Run each Part A exercise with the race detector:

```bash
go run -race ./exercises/a1
go run -race ./exercises/a2
go run -race ./exercises/a3
go run -race ./exercises/a4
go run -race ./exercises/a5
go run -race ./exercises/a6
```

Run the Loan Desk command:

```bash
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 8 -members 5
```

Run the full test suite and checks:

```bash
go test -race -count=10 ./...
gofmt -l .
go vet ./...
```

## Command Output

Output of `go run ./cmd/loandesk`:

```text
Loaded 12 books from books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
```

## Part A Answers

### A1

Each goroutine writes only to its own distinct element `fees[i]`, and the slice is allocated once before starting the goroutines and never resized. Because no two goroutines access the same memory address concurrently, and `main` reads `fees` only after `wg.Wait()` returns, there is no data race and no mutex is needed.

### A2

A single goroutine sends all six IDs one by one on an unbuffered channel, so each send must synchronize with `main` before the next send can happen, preserving the exact input order. In a worker pool with two workers, both workers process jobs and send results concurrently, and the Go scheduler decides which worker runs first, so result order is not guaranteed.

### A3

Moving `ids <- 0` above the receive causes a deadlock because the channel buffer capacity is 2 and already contains `42` and `7`, so the third send blocks `main` forever with no other goroutine left to receive.

First line of the message:

```text
fatal error: all goroutines are asleep - deadlock!
```

### A4

That version prints only `id 42` and `id 7`, then stops on the third book because its ID is `0`. In this catalog `0` is a valid book ID (`Data Structures Primer`), not a marker for a closed channel, so checking `id == 0` drops book `0` and all remaining books (`18`, `23`, `51`) while leaving the sender goroutine blocked forever.

### A5

After `close(done)`, both `case ch <- n:` and `case <-done:` can be ready at the same time while `main` is receiving, and Go chooses between ready `select` cases pseudo-randomly, so one more value may be sent before the producer exits. Draining `ch` until it closes ensures any final send unblocks and proves the producer reached `defer close(ch)` and exited before `main` prints `producer stopped`.

### A6

First three lines of the race report from running the unsafe counter with `go run -race`:

```text
WARNING: DATA RACE
Read at 0x00c00009e038 by goroutine 9:
  main.main.func1()
```

Even when an execution without `-race` happens to print `20000`, the code still contains a data race and its result depends on timing. Because `n++` is three steps (read, add 1, write), worker 1 can read `n = 10`, worker 2 also reads `n = 10`, then worker 1 writes `11` and worker 2 writes `11`, losing one increment.

## Part C Design Answers

### 1. Who closes `jobs`, `results` and the outcomes channel? Why can a worker not close `results`?

- `jobs` is closed by the producer (`feed`) with `defer close(jobs)` because it is the only sender on `jobs`.
- `results` is closed by the coordinator goroutine in `Run` after `wg.Wait()` confirms the producer and all workers have finished.
- The `outcomes` channel in `Simulate` is closed by its coordinator goroutine after `wg.Wait()` confirms all member goroutines have finished.
- A worker cannot close `results` because multiple workers share the channel: if one worker closed it early, another worker sending a result or closing it again would cause a runtime panic.

### 2. What would happen if only the producer checked `done` and the workers sent with a plain `results <- r`?

If the caller closes `done` and stops reading from `results`, any worker that has already taken a book from `jobs` will block forever on `results <- r`. Those blocked workers never exit, `wg.Wait()` in the coordinator never finishes, `results` is never closed, and the goroutines leak permanently.

### 3. Why does the command never print the count of the cancelled run?

The number of results produced before `close(done)` stops the pipeline depends on goroutine scheduling and timing, so it is partial and nondeterministic. Printing that partial count would give misleading numbers and break deterministic output across runs and worker counts.

### 4. What exactly does the mutex in `Registry` protect? Why must the check and the update happen under one lock?

The mutex `mu` protects the `loans` map (`map[int]string`), which stores all catalog book IDs and their current holder (or `""` if available). Checking whether a book is available and assigning it to a member must happen under one lock so no other goroutine can run between the check and the write; otherwise two members could both see the book as available and both borrow the same book.

### 5. Changing book ID 7 from 30 loan days to 0

Prediction: changing ID 7 (`Concurrency in Practice`) to `0` loan days increases available books from `7` to `8`. All three counts (`Sequential`, `Channel`, `Mutex`) and `Available after returns` should change from `7` to `8`, and with 3 members trying 12 books each (36 attempts), `Borrowed 7, rejected 29` should become `Borrowed 8, rejected 28`, while `Available after simulation` stays `0`.

Running the command with `-workers 1` and `-workers 8` produced identical output matching the prediction. The five lines that changed are:

- `Sequential 7` -> `Sequential 8`
- `Channel 7` -> `Channel 8`
- `Mutex 7` -> `Mutex 8`
- `Borrowed 7, rejected 29` -> `Borrowed 8, rejected 28`
- `Available after returns 7` -> `Available after returns 8`

Inside the program, switching from `-workers 1` to `-workers 8` starts 8 concurrent worker goroutines instead of 1 in both `Run` and `WithMutex`, so books are processed in parallel and `Result` values arrive on `results` in a nondeterministic order. The printed output does not change because `Collect` sums totals regardless of arrival order, `Verify` checks the set of seen IDs rather than their order, and the simulation prints only aggregate borrowed and rejected counts.
