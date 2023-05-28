package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/handsomefox/air/internal/devemu"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr}).Level(zerolog.DebugLevel)

	if err := run(); err != nil {
		log.Err(err).Send()
		os.Exit(1)
	}
}

func run() error {
	quitc := make(chan struct{})
	defer close(quitc)

	device, err := devemu.NewDevice(quitc)
	if err != nil {
		return err
	}

	log.Info().Msg("created device")

	errc := make(chan error, 1)
	defer close(errc)

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Logger(), middleware.Recover())

	// Endpoints
	g := e.Group("/api/dev")
	g.GET("/status", GetDeviceAirStatus(device))
	g.GET("/uuid", GetDeviceUUID(device))

	log.Info().Msg("starting server")

	go func() { errc <- e.Start(":") }()

	time.Sleep(1 * time.Second)

	port := fmt.Sprint(e.Listener.Addr().(*net.TCPAddr).Port)

	go notifyPorts(port)

	sigs := make(chan os.Signal, 1)
	defer close(sigs)

	signal.Notify(sigs, os.Interrupt)

	select {
	case err := <-errc:
		return err

	case sig := <-sigs:
		defer func() { quitc <- struct{}{} }()

		if err := device.SaveConfiguration(); err != nil {
			return err
		}

		log.Info().Str("signal", sig.String()).Msg("saved last configuration, terminating")

		return nil
	}
}

func GetDeviceAirStatus(device *devemu.Device) echo.HandlerFunc {
	return func(c echo.Context) error {
		return c.JSON(http.StatusOK, device.AirData())
	}
}

func GetDeviceUUID(device *devemu.Device) echo.HandlerFunc {
	return func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"uuid": device.UUID()})
	}
}

func notifyPorts(devicePort string) {
	for {
		ping(devicePort, "3001")
		time.Sleep(300 * time.Millisecond)
		time.Sleep(5 * time.Second)
	}
}

func ping(devicePort, hubPort string) {
	b, err := json.Marshal(map[string]string{"device_port": devicePort})
	if err != nil {
		log.Err(err).Send()
		return
	}

	resp, err := http.Post("http://localhost:"+hubPort+"/api/discover",
		"application/json; charset=utf-8", bytes.NewBuffer(b))
	if err != nil {
		log.Err(err).Send()
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Error().
			Int("status_code", resp.StatusCode).
			Msg("unexpected response status code")
	}
}
