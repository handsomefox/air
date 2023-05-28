package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/handsomefox/air/internal/devemu"
)

var (
	ErrFailedDeviceAirData = errors.New("client: failed to get device air data")
	ErrFailedUUID          = errors.New("client: failed to get device UUID")
	ErrFailedStatusMessage = errors.New("client: failed to get device status message")
)

type Client struct {
	c    *http.Client
	port string
}

func NewClient(port string) *Client {
	return &Client{port: port, c: &http.Client{}}
}

func (c *Client) GetDeviceAirData(ctx context.Context) (*devemu.AirData, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:"+c.port+"/api/dev/status", http.NoBody)
	if err != nil {
		return nil, wrapErr(ErrFailedDeviceAirData, err)
	}

	resp, err := c.c.Do(req)
	if err != nil {
		return nil, wrapErr(ErrFailedDeviceAirData, err)
	}
	defer resp.Body.Close()

	var v devemu.AirData
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return nil, wrapErr(ErrFailedDeviceAirData, err)
	}

	return &v, nil
}

func (c *Client) GetDeviceUUID(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:"+c.port+"/api/dev/uuid", http.NoBody)
	if err != nil {
		return "", wrapErr(ErrFailedUUID, err)
	}

	resp, err := c.c.Do(req)
	if err != nil {
		return "", wrapErr(ErrFailedUUID, err)
	}
	defer resp.Body.Close()

	var v map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return "", wrapErr(ErrFailedUUID, err)
	}

	return v["uuid"], nil
}

func (c *Client) GetDeviceStatusMessage(ctx context.Context) (*devemu.AirStatusMessage, error) {
	data, err := c.GetDeviceAirData(ctx)
	if err != nil {
		return nil, wrapErr(ErrFailedStatusMessage, err)
	}

	uuid, err := c.GetDeviceUUID(ctx)
	if err != nil {
		return nil, wrapErr(ErrFailedStatusMessage, err)
	}

	return &devemu.AirStatusMessage{DeviceUUID: uuid, DeviceAirData: data}, nil
}

func wrapErr(err1, err2 error) error {
	return fmt.Errorf("%w: %w", err1, err2)
}
