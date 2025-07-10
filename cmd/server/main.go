package main

import (
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/server"
)

func main() {
	_ = godotenv.Load()

	s := server.NewServer(8000)
	if err := s.Start(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
