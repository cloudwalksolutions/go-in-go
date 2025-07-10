package engine

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// init logger with console output and unix time format
func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
}

// Engine struct to handle HTTP connections
type Engine struct {
	port               int
	endpoints          map[string]func(http.ResponseWriter, *http.Request)
	websocketEndpoints map[string]func(*websocket.Conn)
}

// NewEngine creates a new Engine instance
func NewEngine(port int) *Engine {
	return &Engine{
		port:               port,
		endpoints:          make(map[string]func(http.ResponseWriter, *http.Request)),
		websocketEndpoints: make(map[string]func(*websocket.Conn)),
	}
}

// Start starts the engine
func (e *Engine) Start() error {
	RegisterEndpoint("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	for pattern, handler := range e.endpoints {
		RegisterEndpoint(pattern, handler)
	}

	for pattern, handler := range e.websocketEndpoints {
		RegisterWebsocketEndpoint(pattern, handler)
	}

	log.Info().
		Int("port", e.port).
		Msg("Starting gameserver")

	if strings.ToLower(os.Getenv("PROFILER_ENABLED")) == "true" {
		go func() {
			log.Info().
				Int("port", 6060).
				Msg("Starting profiler")
			if err := http.ListenAndServe("localhost:6060", nil); err != nil {
				log.Fatal().Err(err).Msg("Failed to start profiler")
			}
		}()
	}

	return http.ListenAndServe(fmt.Sprintf(":%d", e.port), nil)
}

// SetEndpoint sets the handler for the given pattern
func (e *Engine) SetEndpoint(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	e.endpoints[pattern] = handler
}

// SetWebsocketEndpoint sets the handler for the given pattern
func (e *Engine) SetWebsocketEndpoint(pattern string, handler func(*websocket.Conn)) {
	e.websocketEndpoints[pattern] = handler
}
