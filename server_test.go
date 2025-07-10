package main_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog/colors"
	"github.com/joho/godotenv"

	"github.com/cucumber/godog"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/server"
)

var opts = godog.Options{
	Paths:     []string{"features"},
	Output:    colors.Colored(os.Stdout),
	Randomize: time.Now().UTC().UnixNano(),
	Format:    "pretty",
}

func init() {
	godog.BindCommandLineFlags("godog.", &opts)
	_ = godotenv.Load(".env")

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	viper.SetConfigName("config")
	viper.AddConfigPath(".")

	viper.SetDefault("lifecycle", "local")
	viper.SetDefault("http_protocol", "http")
	viper.SetDefault("ws_protocol", "ws")

	if err := viper.ReadInConfig(); err != nil {
		if errors.As(err, &viper.ConfigFileNotFoundError{}) {
			log.Warn().Msg("Config file not found; ignore error if desired")
		} else {
			log.Warn().Err(err).Msg("Config file was found but another error was produced")
		}
	}

	pflag.BoolP("debug", "v", viper.GetBool("debug"), "debug logs enabled")
	pflag.StringP("lifecycle", "l", viper.GetString("lifecycle"), "lifecycle to run tests against")
	pflag.Parse()
	if err := viper.BindPFlags(pflag.CommandLine); err != nil {
		log.Fatal().Err(err).Msg("failed to bind flags")
	}

	if viper.GetBool("debug") {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	} else {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}

func TestFeatures(t *testing.T) {
	fixture := NewServerFixture()
	status := godog.TestSuite{
		ScenarioInitializer: fixture.InitializeScenario,
		Options:             &opts,
	}.Run()

	if status != 0 {
		t.Fail()
	}
}

type serverFixture struct {
	code       server.GameCode
	conns      map[string]*websocket.Conn
	activeConn *websocket.Conn
}

func NewServerFixture() *serverFixture {
	return &serverFixture{
		conns: make(map[string]*websocket.Conn),
	}
}

func (s *serverFixture) reset() {
	for _, game := range s.conns {
		if err := game.Close(); err != nil {
			log.Error().Err(err).Msg("Failed to close connection")
		}
	}

	s.conns = make(map[string]*websocket.Conn)
	s.activeConn = nil
}

func (s *serverFixture) connectAs(player string) (err error) {
	conn, ok := s.conns[player]
	if ok {
		s.activeConn = conn
		return nil
	}

	conn, _, err = websocket.DefaultDialer.Dial(formatURL("/game"), nil)
	if err != nil {
		return err
	}
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	s.conns[player] = conn
	s.activeConn = conn
	return nil
}

func (s *serverFixture) sendMessage(message *godog.DocString) error {
	replacedMessage := strings.ReplaceAll(message.Content, "${gameCode}", fmt.Sprint(s.code.Code))
	log.Info().
		Str("replacedMsg", replacedMessage).
		Msg("Sending message to server")

	if err := s.activeConn.WriteMessage(websocket.TextMessage, []byte(replacedMessage)); err != nil {
		return fmt.Errorf("failed to write message: %v", err)
	}

	return nil
}

func (s *serverFixture) iShouldReceiveAGameCode() error {
	_, res, err := s.activeConn.ReadMessage()
	if err != nil {
		return fmt.Errorf("failed to read message: %v", err)
	}
	wsResponse := string(res)

	log.Info().
		Str("response", wsResponse).
		Msg("Received response from server")
	if wsResponse == "" {
		return fmt.Errorf("expected a game code, got empty response")
	}

	var gameCode server.GameCode
	if err := json.Unmarshal([]byte(wsResponse), &gameCode); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if gameCode.Code == 0 {
		return fmt.Errorf("expected a valid game code, got 0")
	}

	s.code = gameCode
	return nil
}

func (s *serverFixture) iShouldReceiveASuccessfulResponse() error {
	_, res, err := s.activeConn.ReadMessage()
	if err != nil {
		return fmt.Errorf("failed to read message: %v", err)
	}
	wsResponse := string(res)

	var response server.Response
	if err := json.Unmarshal([]byte(wsResponse), &response); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if response.Error != "" {
		return fmt.Errorf("expected a success response, got error: %s", response.Error)
	} else if response.Message == "" {
		return fmt.Errorf("expected a success response, got empty message")
	} else if response.Message != "game joined" {
		return fmt.Errorf("expected message to be 'game joined', got %s", response.Message)
	}

	return nil
}

func (s *serverFixture) isShouldReceiveAnErrorResponse(error string) error {
	_, res, err := s.activeConn.ReadMessage()
	if err != nil {
		return fmt.Errorf("failed to read message: %v", err)
	}
	var wsResponse server.Response
	if err := json.Unmarshal(res, &wsResponse); err != nil {
		return fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if wsResponse.Error == "" {
		return fmt.Errorf("expected an error response, got empty")
	} else if wsResponse.Error != error {
		return fmt.Errorf("expected error to be %s, got %s", error, wsResponse.Error)
	}

	return nil
}

// InitializeScenario initializes the scenario
func (s *serverFixture) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.BeforeScenario(func(*godog.Scenario) {
		s.reset()
	})

	ctx.Step(`^I connect to the server as "(.*)"$`, s.connectAs)
	ctx.Step(`^I send the following message:$`, s.sendMessage)
	ctx.Step(`^I should receive a game code$`, s.iShouldReceiveAGameCode)
	ctx.Step(`^I should receive a successful match response$`, s.iShouldReceiveASuccessfulResponse)
	ctx.Step(`^I should receive the error message "(.*)"`, s.isShouldReceiveAnErrorResponse)
}

func formatURL(path string) (serviceUrl string) {
	domain := viper.GetString("domain")

	scheme := "ws"
	serviceDomain := "localhost:8000"

	lifecycle := viper.GetString("lifecycle")

	if lifecycle != "local" {
		// scheme = "wss"
		if lifecycle != "prod" {
			serviceDomain = fmt.Sprintf("%s.%s", lifecycle, domain)
		} else {
			serviceDomain = domain
		}
	}

	u := url.URL{Scheme: scheme, Host: serviceDomain, Path: path}
	log.Info().Str("url", u.String()).Msg("Connecting to server")
	return u.String()
}
