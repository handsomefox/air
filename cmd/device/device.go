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
	"golang.org/x/exp/slog"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelDebug,
	}))

	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("Failed to run the application", "err", err)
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

	slog.Info("Created a device",
		"device_configuration", device.LoadConfiguration(),
		"device_air_data", device.AirData(),
		"device_uuid", device.UUID(),
	)

	errc := make(chan error, 1)
	defer close(errc)

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Recover())

	// Endpoints
	g := e.Group("/api/dev")
	g.GET("/status", GetDeviceAirStatus(device))
	g.GET("/uuid", GetDeviceUUID(device))

	go func() { errc <- e.Start(":") }()

	time.Sleep(1 * time.Second)

	tcpAddr, ok := e.Listener.Addr().(*net.TCPAddr)
	if !ok {
		panic("failed to get the *net.TCPAddr")
	}

	port := fmt.Sprint(tcpAddr.Port)

	slog.Info("Starting the server",
		"port", port,
	)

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

		slog.Info("Saved the last configuration, terminating...",
			"signal", sig.String(),
		)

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
		slog.Error("Failed to endecode the device port",
			"err", err,
			"device_port", devicePort,
		)

		return
	}

	resp, err := http.Post("http://localhost:"+hubPort+"/api/discover",
		"application/json; charset=utf-8", bytes.NewBuffer(b))
	if err != nil {
		slog.Error("Failed to send the device port",
			"err", err,
		)

		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("Unexpected response status code",
			"want", http.StatusOK,
			"got", resp.StatusCode,
		)
	}
}
