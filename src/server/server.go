package server

import (
	"sync"

	"github.com/gorilla/websocket"

	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/pkg/engine"
)

// Server struct to handle game connections
type Server struct {
	engine *engine.Engine

	codes     map[GameCode]map[string]*websocket.Conn
	codesLock sync.RWMutex
}

// NewServer creates a new Server instance
func NewServer(port int) *Server {
	return &Server{
		engine: engine.NewEngine(port),
		codes:  make(map[GameCode]map[string]*websocket.Conn),
	}
}

// Start starts the server
func (s *Server) Start() error {
	s.engine.SetWebsocketEndpoint("/game", s.HandleGameConnection)
	return s.engine.Start()
}

// HandleGameConnection handles websocket connections for players
func (s *Server) HandleGameConnection(conn *websocket.Conn) {
	for {
		messageType, m, err := s.readMessage(conn)
		if err != nil {
			break
		}

		s.writeMessage(conn, messageType, s.handleMessage(conn, m))
	}
}
