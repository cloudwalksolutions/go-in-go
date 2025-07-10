package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/game"
	serverclient "github.com/theboarderline/operators/src/golang/games/go-in-go/src/game/client"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func init() {
}

func main() {
	_ = godotenv.Load()

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	if os.Getenv("DEBUG") == "true" {
		if _, err := os.Stat("tmp/client.log"); err == nil {
			os.Remove("tmp/client.log")
		}

		logFile, err := os.OpenFile("tmp/client.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Panic().Err(err).Msg("Failed to open log file")
		}
		defer logFile.Close()

		fileWriter := zerolog.New(logFile).With().Timestamp().Logger()
		log.Logger = log.Output(fileWriter)
	}

	serverAddr := os.Getenv("SERVER_ADDR")
	serverClient := serverclient.NewServerClient(serverAddr)

	p := tea.NewProgram(game.NewModel(game.DefaultBoardSize, serverClient))

	if _, err := p.Run(); err != nil {
		log.Fatal().Err(err).Msg("Failed to run program")
	}
}
