package server

import (
	"encoding/json"
	"math/rand"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

// handleMessage handles incoming messages from clients and returns the raw response
func (s *Server) handleMessage(conn *websocket.Conn, m Message) []byte {
	switch m.Action {

	case "createGame":
		return s.createGame(conn)

	case "joinGame":
		return s.joinGame(conn, m.Payload)

	default:
		res := Response{Error: "unknown action"}
		log.Warn().Str("action", m.Action).Msg(res.Error)
		return res.Bytes()
	}
}

// joinGame joins a game with the given code from the payload and returns the raw response
func (s *Server) joinGame(conn *websocket.Conn, payload json.RawMessage) []byte {
	var res Response

	var code GameCode
	if err := json.Unmarshal(payload, &code); err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal game code")
		res = Response{Error: "failed to unmarshal game code"}
		return res.Bytes()
	}

	s.codesLock.RLock()
	defer s.codesLock.RUnlock()

	gameMap, ok := s.codes[code]
	if !ok {
		res = Response{Error: "game not found"}
		log.Warn().Int("code", code.Code).Msg(res.Error)
		return res.Bytes()
	}

	gameMap["player2"] = conn
	player1Conn := gameMap["player1"]

	res = Response{Message: "game joined"}
	resBytes := res.Bytes()

	_ = s.writeMessage(player1Conn, websocket.TextMessage, resBytes)

	return resBytes
}

// createGame creates a new game code
func (s *Server) createGame(conn *websocket.Conn) []byte {
	gameCode := GameCode{Code: rand.Intn(1000000)}

	gameMap := make(map[string]*websocket.Conn, 2)
	gameMap["player1"] = conn

	s.codesLock.Lock()
	s.codes[gameCode] = gameMap
	s.codesLock.Unlock()

	return gameCode.Bytes()
}
