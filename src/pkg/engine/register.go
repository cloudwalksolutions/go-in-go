package engine

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

// Upgrader to upgrade HTTP connection to WebSocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins, change this in production
	},
}

// RegisterWebsocketEndpoint Registers endpoints for the server
func RegisterWebsocketEndpoint(pattern string, handler func(*websocket.Conn)) {
	log.Info().Str("pattern", pattern).Msg("Registering WS endpoint")

	upgradedHandler := func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Error().Err(err).Msg("Failed to upgrade connection")
			return
		}
		defer func() {
			closeMsg := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_ = conn.WriteMessage(websocket.CloseMessage, closeMsg)
			conn.Close()
		}()

		conn.SetReadDeadline(time.Now().Add(30 * time.Minute))

		handler(conn)
	}

	http.HandleFunc(pattern, upgradedHandler)
}

// RegisterEndpoint Registers websocket endpoint for the server
func RegisterEndpoint(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	log.Info().Str("pattern", pattern).Msg("Registering HTTP endpoint")
	http.HandleFunc(pattern, handler)
}
