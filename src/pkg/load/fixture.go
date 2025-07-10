package load

import (
	"io"
	"os"
	"sync"
	"time"

	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/pkg/printer"
)

// Config contains the configuration for a load test.
type Config struct {
	Writer      io.Writer
	Amount      int
	Concurrent  int
	MaxDuration time.Duration
}

// Tester configures and runs WebSocket load tests.
type Tester struct {
	printer.Printer
	Config       Config
	NumLatencies int
	NumDone      int
	TotalLatency time.Duration
	MaxLatency   time.Duration
	start        time.Time
	end          time.Time
	messages     map[string][]string
	taskQueue    chan int
	wg           sync.WaitGroup
	lock         sync.Mutex
}

// NewLoadTester creates a new instance of Tester with the specified configuration.
func NewLoadTester(config Config) *Tester {
	t := &Tester{
		Config:   config,
		wg:       sync.WaitGroup{},
		messages: make(map[string][]string),
	}

	if t.Config.Writer == nil {
		t.Config.Writer = os.Stdout
	}
	t.Printer = printer.NewEmojiPrinter(t.Config.Writer)

	t.Config.Concurrent = min(t.Config.Concurrent, t.Config.Amount)
	t.taskQueue = make(chan int, t.Config.Concurrent)

	t.Config.MaxDuration = 30 * time.Second

	return t
}

// Run starts the load testing process.
func (t *Tester) Run(performFunc func(id int)) {
	t.Println()
	t.Printf(":rocket: Starting load test with %d requests and %d concurrent workers\n\n", t.Config.Amount, t.Config.Concurrent)

	t.startWorkers(performFunc)

	t.start = time.Now()
	for i := 0; i < t.Config.Amount; i++ {
		t.taskQueue <- i + 1
	}
	close(t.taskQueue)
	t.wg.Wait()
	t.end = time.Now()

	t.DisplaySummary()
}

func (t *Tester) startWorkers(performFunc func(id int)) {
	for i := 0; i < t.Config.Concurrent; i++ {
		t.startWorker(performFunc)
	}
}

func (t *Tester) startWorker(performFunc func(id int)) {
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		for i := range t.taskQueue {
			start := time.Now()
			performFunc(i)
			t.recordLatencySince(start)
		}
	}()
}
