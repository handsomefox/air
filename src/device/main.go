package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/handsomefox/air/src/device/api"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/sethvargo/go-envconfig"
)

// @title Air Monitoring Device API
// @version 0.1
// @host localhost:3000
// @BasePath /api/device
func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr}).Level(zerolog.DebugLevel)
	ctx := context.Background()
	var c api.ServerConfiguration

	if err := godotenv.Load(".devenv"); err != nil {
		log.Err(err).Send()
	}

	if err := envconfig.Process(ctx, &c); err != nil {
		log.Fatal().Err(err).Send()
	}

	quitc := make(chan struct{})
	defer close(quitc)

	device, err := api.NewEmulatedDevice(c, quitc)
	if err != nil {
		log.Err(err).Send()
		return
	}

	server, err := api.NewServer(c, device)
	if err != nil {
		log.Err(err).Send()
		return
	}

	errc := make(chan error, 1)
	defer close(errc)

	go func() {
		errc <- server.Serve()
	}()

	sigs := make(chan os.Signal, 1)
	defer close(sigs)

	signal.Notify(sigs, os.Interrupt)
	select {
	case err := <-errc:
		log.Err(err).Msg("failed to serve")
		return
	case sig := <-sigs:
		if err := device.SaveConfiguration(); err != nil {
			log.Err(err).Send()
		}
		quitc <- struct{}{}
		log.Info().Str("signal", sig.String()).Msg("saved last configuration, terminating")
		return
	}
}
