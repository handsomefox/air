package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/handsomefox/air/internal/database"
	"github.com/handsomefox/air/internal/devemu"
	"github.com/handsomefox/air/internal/devemu/client"
	"github.com/handsomefox/air/internal/safemap"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/exp/slices"
	"golang.org/x/net/websocket"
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

const (
	DeviceTimeout            = time.Second * 30
	DeviceTimeoutCheckPeriod = time.Second * 15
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
	g.GET("/device/all", s.GetAllDevices)
	g.GET("/device/connected", s.GetConnectedDevices)
	g.GET("/device", s.GetDeviceByUUID)
	g.POST("/device", s.UpdateDeviceByUUID)
	g.DELETE("/device", s.DeleteDeviceByUUID)

	g.GET("/device/live", s.GetLiveStatus)

	// Devices ping this endpoint.
	e.POST("/api/discover", s.HandleDiscover)

	return e.Start(":3001")
}

type Server struct {
	db      *sql.DB
	queries *database.Queries

	deviceClients safemap.Map[string, DeviceClient]
	wsConns       safemap.Map[*websocket.Conn, struct{}]
}

type DeviceClient struct {
	lastPinged time.Time
	client     *client.Client
}

func NewServer(db *sql.DB) *Server {
	s := &Server{
		db:            db,
		queries:       database.New(db),
		deviceClients: safemap.NewSafemap[string, DeviceClient](),
	}

	ctx := context.Background()

	go func() {
		for {
			s.queryDevices(ctx)
			time.Sleep(2 * time.Second)
		}
	}()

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

type ResponseGetAllDevices struct {
	Device    database.Device `json:"device"`
	Connected bool            `json:"connected"`
}

func (s *Server) GetAllDevices(c echo.Context) error {
	devices, err := s.queries.GetAllDevices(c.Request().Context())
	if err != nil {
		return err
	}

	uuids := make([]string, 0, s.deviceClients.Len())
	clients := s.deviceClients.ValueSlice()

	for _, v := range clients {
		id, err := v.client.GetDeviceUUID(c.Request().Context())
		if err != nil {
			log.Err(err).Send()
			continue
		}

		uuids = append(uuids, id)
	}

	resp := make([]ResponseGetAllDevices, 0, len(devices))

	for i := 0; i < len(devices); i++ {
		resp = append(resp, ResponseGetAllDevices{
			Device:    devices[i],
			Connected: false,
		})
	}

	for i, r := range resp {
		if slices.Contains(uuids, r.Device.DeviceUuid) {
			resp[i].Connected = true
		}
	}

	return c.JSON(http.StatusOK, resp)
}

func (s *Server) GetConnectedDevices(c echo.Context) error {
	uuids := make([]string, 0, s.deviceClients.Len())
	clients := s.deviceClients.ValueSlice()

	for _, v := range clients {
		id, err := v.client.GetDeviceUUID(c.Request().Context())
		if err != nil {
			log.Err(err).Send()
			continue
		}

		uuids = append(uuids, id)
	}

	devices := make([]database.Device, 0, s.deviceClients.Len())

	for _, id := range uuids {
		dev, err := s.queries.GetDeviceByUUID(c.Request().Context(), id)
		if err != nil {
			log.Err(err).Send()
			continue
		}

		devices = append(devices, dev)
	}

	return c.JSON(http.StatusOK, devices)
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

func (s *Server) GetLiveStatus(c echo.Context) error {
	websocket.Handler(func(ws *websocket.Conn) {
		defer ws.Close()
		for {
			b, err := json.Marshal(s.getConnectedStatuses(ws.Request().Context()))
			if err != nil {
				log.Err(err).Msg("failed to marshal device statuses")
				return
			}

			if err := websocket.Message.Send(ws, b); err != nil {
				log.Err(err).Send()
				break
			}

			time.Sleep(2 * time.Second)
		}
	}).ServeHTTP(c.Response(), c.Request())

	return nil
}

func (s *Server) HandleDiscover(c echo.Context) error {
	var v map[string]string
	if err := c.Bind(&v); err != nil {
		return err
	}

	port := v["device_port"]

	log.Info().Str("port", v["device_port"]).Msg("adding device")

	if !s.deviceClients.Contains(port) {
		s.deviceClients.Set(port, DeviceClient{lastPinged: time.Now(), client: client.NewClient(port)})
	} else {
		s.deviceClients.Set(port, DeviceClient{lastPinged: time.Now(), client: s.deviceClients.GetUnchecked(port).client})
	}

	return nil
}

func (s *Server) queryDevices(ctx context.Context) {
	var (
		wg = new(sync.WaitGroup)
		dc = s.deviceClients.KVSlice()
	)

	for _, c := range dc {
		port, c := c.Key, c.Value

		wg.Add(1)

		go func() {
			defer wg.Done()
			s.queryDevice(ctx, c, port)
		}()
		wg.Wait()
	}
}

func (s *Server) queryDevice(ctx context.Context, c DeviceClient, port string) {
	msg, err := c.client.GetDeviceStatusMessage(ctx)
	if err != nil {
		log.Err(err).Msg("failed to get device status")
		s.deleteDevice(port)

		return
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

func (s *Server) getConnectedStatuses(ctx context.Context) []*devemu.AirStatusMessage {
	var (
		dc  = s.deviceClients.KVSlice()
		out = make(chan *devemu.AirStatusMessage, s.deviceClients.Len())
		wg  = new(sync.WaitGroup)
	)

	for _, c := range dc {
		c := c

		wg.Add(1)

		go func() {
			defer wg.Done()

			s, err := c.Value.client.GetDeviceStatusMessage(ctx)
			if err != nil {
				log.Err(err).Send()
				return
			}

			out <- s
		}()
	}

	wg.Wait()
	close(out)

	statuses := make([]*devemu.AirStatusMessage, 0, s.deviceClients.Len())

	for v := range out {
		statuses = append(statuses, v)
	}

	return statuses
}

func (s *Server) deleteDevice(port string) {
	log.Info().Str("port", port).Msg("removing device")
	s.deviceClients.Delete(port)
}
