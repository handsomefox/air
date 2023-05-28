package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/handsomefox/air/internal/database"
	"github.com/handsomefox/air/internal/devemu/client"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

//go:embed "schema.sql"
var ddl string

var (
	ErrNoDB                 = errors.New("server: no db provided")
	ErrEmptyName            = errors.New("server: empty name provided")
	ErrEmptyRoomName        = errors.New("server: empty room_name provided")
	ErrEmptyUUID            = errors.New("server: empty uuid provided")
	ErrUnknownHandshakeType = errors.New("server: unknown handshake type provided")
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr}).Level(zerolog.DebugLevel)

	if err := run(); err != nil {
		log.Err(err).Send()
		os.Exit(1)
	}
}

func run() error {
	db, err := sql.Open("sqlite3", "hub.db")
	if err != nil {
		return err
	}
	defer db.Close()

	ctx := context.Background()
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		log.Err(err).Send()
	}

	if err := db.Ping(); err != nil {
		return err
	}

	s := NewServer(db)

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Logger(), middleware.Recover())

	// Endpoints
	g := e.Group("/api/hub")

	// Data fetching endpoints.
	g.GET("/device/data", s.GetDeviceAirDataPoints)

	// Maybe a websocket endpoint to listen to latest updates.

	// Devices are created automatically.
	g.GET("/device", s.GetDeviceByUUID)
	g.POST("/device", s.UpdateDeviceByUUID)
	g.DELETE("/device", s.DeleteDeviceByUUID)

	// Devices ping this endpoint.
	e.POST("/api/discover", s.HandleDiscover)

	return e.Start(":3001")
}

type Server struct {
	db      *sql.DB
	queries *database.Queries

	mu            sync.RWMutex
	deviceClients map[string]*client.Client
}

func NewServer(db *sql.DB) *Server {
	s := &Server{
		db:            db,
		queries:       database.New(db),
		mu:            sync.RWMutex{},
		deviceClients: map[string]*client.Client{},
	}

	go s.queryDevicesLoop()

	return s
}

func (s *Server) CreateDevice(c echo.Context) error {
	id, err := uuid.NewRandom()
	if err != nil {
		return err
	}

	name := c.QueryParam("name")
	if name == "" {
		return ErrEmptyName
	}

	room := c.QueryParam("room_name")
	if room == "" {
		return ErrEmptyRoomName
	}

	guid, err := s.queries.CreateDevice(c.Request().Context(), database.CreateDeviceParams{
		DeviceUuid:     id.String(),
		DeviceName:     name,
		DeviceRoomName: room,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err)
	}

	return c.JSON(http.StatusOK, map[string]string{
		"uuid": guid,
	})
}

func (s *Server) CreateDeviceAirDataPoint(c echo.Context) error {
	id := c.QueryParam("uuid")
	if id == "" {
		return ErrEmptyUUID
	}

	dev, err := s.queries.GetDeviceByUUID(c.Request().Context(), id)
	if err != nil {
		return fmt.Errorf("device does not exist: %w", err)
	}

	var v database.CreateAirDataPointByUUIDParams
	if err := c.Bind(&v); err != nil {
		return err
	}

	v.AirDeviceUuid = dev.DeviceUuid

	return s.queries.CreateAirDataPointByUUID(c.Request().Context(), v)
}

func (s *Server) GetDeviceAirDataPoints(c echo.Context) error {
	id := c.QueryParam("uuid")
	if id == "" {
		return ErrEmptyUUID
	}

	_, err := s.queries.GetDeviceByUUID(c.Request().Context(), id)
	if err != nil {
		return fmt.Errorf("device does not exist: %w", err)
	}

	points, err := s.queries.GetAirDataPointsByUUID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, points)
}

func (s *Server) GetDeviceByUUID(c echo.Context) error {
	id := c.QueryParam("uuid")
	if id == "" {
		return ErrEmptyUUID
	}

	dev, err := s.queries.GetDeviceByUUID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, dev)
}

func (s *Server) UpdateDeviceByUUID(c echo.Context) error {
	id := c.QueryParam("uuid")
	if id == "" {
		return ErrEmptyUUID
	}

	name := c.QueryParam("name")
	room := c.QueryParam("room_name")

	device, err := s.queries.GetDeviceByUUID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	arg := database.UpdateDeviceByUUIDParams{
		DeviceName:     device.DeviceName,
		DeviceRoomName: device.DeviceRoomName,
		DeviceUuid:     device.DeviceUuid,
	}

	if name != "" {
		arg.DeviceName = name
	}

	if room != "" {
		arg.DeviceRoomName = room
	}

	return s.queries.UpdateDeviceByUUID(c.Request().Context(), arg)
}

func (s *Server) DeleteDeviceByUUID(c echo.Context) error {
	id := c.QueryParam("uuid")
	if id == "" {
		return ErrEmptyUUID
	}

	return s.queries.DeleteDeviceByUUID(c.Request().Context(), id)
}

func (s *Server) HandleDiscover(c echo.Context) error {
	var v map[string]string
	if err := c.Bind(&v); err != nil {
		return err
	}

	port := v["device_port"]

	log.Info().Str("port", v["device_port"]).Msg("adding device")

	_, ok := s.deviceClients[port]
	if !ok {
		s.mu.Lock()
		s.deviceClients[port] = client.NewClient(port)
		s.mu.Unlock()
	}

	return nil
}

func (s *Server) queryDevicesLoop() {
	ctx := context.Background()

	for {
		s.queryDevices(ctx)
		time.Sleep(1 * time.Second)
	}
}

func (s *Server) queryDevices(ctx context.Context) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, c := range s.deviceClients {
		msg, err := c.GetDeviceStatusMessage(ctx)
		if err != nil {
			log.Err(err).Msg("failed to get device status")
			continue
		}

		_, err = s.queries.GetDeviceByUUID(ctx, msg.DeviceUUID)
		if err != nil {
			log.Info().Msg("creating the device, since it doesn't exist")
			_, err = s.queries.CreateDevice(ctx, database.CreateDeviceParams{
				DeviceUuid:     msg.DeviceUUID,
				DeviceName:     "New Device",
				DeviceRoomName: "Unknown",
			})
			if err != nil {
				log.Err(err).Msg("failed to create device")
			}
		}

		log.Info().Any("device_data", msg).Send()

		err = s.queries.CreateAirDataPointByUUID(ctx, database.CreateAirDataPointByUUIDParams{
			AirDeviceUuid:        msg.DeviceUUID,
			AirParticulateMatter: msg.DeviceAirData.ParticulateMatter,
			AirNitrogenDioxide:   msg.DeviceAirData.NitrogenDioxide,
			AirOzone:             msg.DeviceAirData.Ozone,
			AirSulfurDioxide:     msg.DeviceAirData.SulfurDioxide,
			AirCarbonMonoxide:    msg.DeviceAirData.CarbonMonoxide,
		})

		if err != nil {
			log.Err(err).Msg("failed to save device data point")
		}
	}
}
