package main

import (
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	serverclient "github.com/theboarderline/operators/src/golang/games/go-in-go/src/game/client"
	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/pkg/load"
)

var (
	amount      int
	concurrent  int
	maxDuration int
	lifecycle   string
)

func init() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	viper.SetDefault("amount", 30)
	viper.SetDefault("concurrent", 10)
	viper.SetDefault("max_duration", 5)

	pflag.IntVarP(&amount, "amount", "a", viper.GetInt("amount"), "The number of requests to make")
	pflag.IntVarP(&concurrent, "concurrent", "c", viper.GetInt("concurrent"), "The number of concurrent requests to make")
	pflag.IntVarP(&maxDuration, "duration", "d", viper.GetInt("max_duration"), "The maximum duration of the test")
	pflag.StringVarP(&lifecycle, "lifecycle", "l", "local", "The lifecycle to run the tests against (local or prod)")

	pflag.Parse()

	if lifecycle == "prod" {
		log.Info().Msg("Running against prod")
		viper.Set("server_addr", "ws://dads-mini-2.local:8000")
	}

}

func main() {
	loadTester := NewLoadTester()
	loadTester.Run()
}

type Tester struct {
	*load.Tester
	client serverclient.ServerClient
}

func NewLoadTester() *Tester {
	return &Tester{
		Tester: load.NewLoadTester(load.Config{
			Amount:      amount,
			Concurrent:  concurrent,
			MaxDuration: time.Duration(maxDuration) * time.Second,
		}),
	}
}

func (t *Tester) Run() {
	t.Tester.Run(t.performTest)
	t.displayStats()
}

func (t *Tester) performTest(id int) {
	serverClient := serverclient.NewServerClient(viper.GetString("server_addr"))
	if err := serverClient.Connect(); err != nil {
		t.RecordError(id, "connect", "Failed to connect to server", err)
		return
	}
	t.RecordSuccess(id, "connect", "Connected to server")

	code, err := serverClient.CreateGame()
	if err != nil {
		t.RecordError(id, "createGame", "Failed to create game", err)
		return
	}
	t.RecordSuccess(id, "createGame", fmt.Sprintf("Created game with code %s", code))

	if err := serverClient.JoinGame(code); err != nil {
		t.RecordError(id, "joinGame", "Failed to join game", err)
		return
	}

	t.RecordSuccess(id, "joinGame", fmt.Sprintf("Joined game with code %s", code))
}

func (t *Tester) displayStats() {
	t.Println(load.ErrorColor.Sprintf("Connection Errors:         %d", len(t.Messages("connectError"))))
	t.Println(load.ErrorColor.Sprintf("Create Game Errors:        %d", len(t.Messages("createGameError"))))
	t.Println(load.ErrorColor.Sprintf("Join Game Errors:          %d", len(t.Messages("joinGameError"))))
	t.Println(load.SuccessColor.Sprintf("Successful Connections:    %d", len(t.Messages("connectSuccess"))))
	t.Println(load.SuccessColor.Sprintf("Games Created:             %d", len(t.Messages("createGameSuccess"))))
	t.Println(load.SuccessColor.Sprintf("Games Joined:              %d", len(t.Messages("joinGameSuccess"))))
}
