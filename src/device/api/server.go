package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/handsomefox/air/src/device/types"
	"github.com/rs/zerolog/log"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

type ErrorSuccessMessage struct {
	Error   string `json:"error,omitempty"`
	Success bool   `json:"success"`
}

var (
	ErrNoHubDetected    = errors.New("device: failed to detect any hubs on requested ports")
	ErrUpdateDeviceName = errors.New("device: error updating device name")
	ErrNoDevice         = errors.New("server: nil device provided")
)

type ServerConfiguration struct {
	Addr         string `env:"ADDR"`
	Port         string `env:"PORT"`
	DeviceName   string `env:"DEVICE_NAME"`
	DeviceID     int    `env:"DEVICE_ID"`
	HubDetection bool   `env:"HUB_DETECTION"`
}

type Server struct {
	dev *EmulatedDevice
	c   ServerConfiguration
}

func NewServer(c ServerConfiguration, dev *EmulatedDevice) (*Server, error) {
	if dev == nil {
		return nil, ErrNoDevice
	}
	return &Server{dev: dev, c: c}, nil
}

func (s *Server) Serve() error {
	r := chi.NewRouter()

	r.Use(
		middleware.RequestID,
		middleware.RealIP,
		middleware.Logger,
		middleware.Recoverer,
		middleware.Heartbeat("/api/ping"),
	)

	r.Route("/api", func(r chi.Router) {
		r.Get("/status", s.handleGetDeviceStatus)
		r.Get("/configuration", s.handleGetDeviceConfiguration)
		r.Get("/devinfo", s.getDeviceInformationHandler)
		r.Get("/ws", s.webSocketHandler)
		r.Post("/configuration", s.postDeviceConfigurationHandler)
		r.Post("/devinfo", s.postDeviceInformationHandler)
	})

	// routes := docgen.MarkdownRoutesDoc(r, docgen.MarkdownOpts{})

	// routes = strings.ReplaceAll(routes, "- [RequestID]()", "")
	// routes = strings.ReplaceAll(routes, "- [RealIP]()", "")
	// routes = strings.ReplaceAll(routes, "- [Logger]()", "")
	// routes = strings.ReplaceAll(routes, "- [Recoverer]()", "")
	// routes = strings.ReplaceAll(routes, "- [Heartbeat.func1]()", "")
	// routes = strings.ReplaceAll(routes, "andsomefox/air/src/device/api.(*Server)", "github.com/handsomefox/air/src/device/api.(*Server)")
	// routes = strings.ReplaceAll(routes, "-fm", "")

	// f, err := os.Create("DEVICE_ROUTES.md")
	// if err != nil {
	// 	return err
	// }
	// n, err := f.WriteString(routes)
	// if err != nil {
	// 	return err
	// }
	// log.Info().Int("written_bytes", n).Msg("written routing")

	if s.c.HubDetection {
		hubAddr, err := detectHub()
		if err != nil {
			log.Err(err).Msg("failed to detect hub in the network") // retry later, maybe?
		} else {
			if err := hubHandshake(hubAddr); err != nil {
				log.Err(err).Msg("failed to do hub handshake")
			}
		}
	}
	log.Info().Str("port", s.c.Port).Str("addr", s.c.Addr).Msg("starting server")

	server := http.Server{
		Addr:              s.c.Addr + ":" + s.c.Port,
		Handler:           r,
		ReadTimeout:       15,
		ReadHeaderTimeout: 15,
		WriteTimeout:      15,
		IdleTimeout:       0,
	}

	return fmt.Errorf("error starting the server: %w", server.ListenAndServe())
}

func (s *Server) handleGetDeviceStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s.dev.mu.RLock()
	defer s.dev.mu.RUnlock()

	if err := json.NewEncoder(w).Encode(s.dev.data.Status); err != nil {
		logAndWriteError(w, http.StatusInternalServerError, fmt.Errorf("error sending device status: %w", err))
	}
}

func (s *Server) handleGetDeviceConfiguration(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s.dev.mu.RLock()
	defer s.dev.mu.RUnlock()

	if err := json.NewEncoder(w).Encode(s.dev.data.Configuration); err != nil {
		logAndWriteError(w, http.StatusInternalServerError, fmt.Errorf("error sending device configuration: %w", err))
	}
}

func (s *Server) postDeviceConfigurationHandler(w http.ResponseWriter, r *http.Request) {
	var c types.DeviceConfiguration
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		logAndWriteError(w, http.StatusInternalServerError, fmt.Errorf("error updating device configuration: %w", err))
		return
	}
	s.dev.mu.Lock()
	s.dev.data.Configuration = c
	s.dev.mu.Unlock()

	writeErrorSuccessMessage(w, nil, true)

	if err := s.dev.SaveCurrentConfiguration(); err != nil {
		log.Err(err).Send()
	}
}

func (s *Server) getDeviceInformationHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s.dev.mu.RLock()
	defer s.dev.mu.RUnlock()

	var devinfo types.UpdateDeviceInformation
	devinfo.Name = &s.dev.data.Name
	devinfo.ID = &s.dev.data.ID

	if err := json.NewEncoder(w).Encode(devinfo); err != nil {
		logAndWriteError(w, http.StatusInternalServerError, fmt.Errorf("error sending device name: %w", err))
		return
	}
}

func (s *Server) postDeviceInformationHandler(w http.ResponseWriter, r *http.Request) {
	var devinfo types.UpdateDeviceInformation
	if err := json.NewDecoder(r.Body).Decode(&devinfo); err != nil {
		logAndWriteError(w, http.StatusInternalServerError, fmt.Errorf("error updating device name: %w", err))
		return
	}
	if devinfo.Name != nil {
		s.dev.mu.Lock()
		s.dev.data.Name = *devinfo.Name
		s.dev.mu.Unlock()
	}

	if devinfo.ID != nil {
		s.dev.mu.Lock()
		s.dev.data.ID = *devinfo.ID
		s.dev.mu.Unlock()
	}

	writeErrorSuccessMessage(w, nil, true)

	if err := s.dev.SaveCurrentConfiguration(); err != nil {
		log.Err(err).Send()
	}
}

func (s *Server) webSocketHandler(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		logAndWriteError(w, int(websocket.StatusInternalError), err)
		return
	}
	defer c.Close(websocket.StatusInternalError, "what's wrong? snake? snake???")

	for {
		lastUpdate := s.dev.LastUpdateTime()
		if time.Since(lastUpdate) < 1*time.Second {
			time.Sleep(1 * time.Second)
		}

		s.dev.mu.RLock()
		status := s.dev.data.Status
		s.dev.mu.RUnlock()

		v, err := json.Marshal(status)
		if err != nil {
			logAndWriteError(w, int(websocket.StatusInternalError), err)
			return
		}

		if err := wsjson.Write(r.Context(), c, v); err != nil {
			logAndWriteError(w, int(websocket.StatusInternalError), err)
			return
		}
	}
}

func detectHub() (addr string, err error) {
	portsEnv := os.Getenv("EXPECTED_HUB_PORTS")
	ports := strings.Split(portsEnv, ",")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	hubAddr := ""

	for _, port := range ports {
		valid, err := isValidHubPort(ctx, "", port)
		if err != nil {
			log.Err(err).Send()
		} else if valid {
			hubAddr = ":" + port
		}
	}

	if hubAddr == "" {
		return "", ErrNoHubDetected
	}

	return hubAddr, nil
}

func hubHandshake(_ string) error {
	return nil
}

func isValidHubPort(ctx context.Context, addr, port string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr+":"+port, http.NoBody)
	if err != nil {
		return false, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}

	return false, nil
}

func logAndWriteError(w http.ResponseWriter, code int, err error) {
	log.Err(err).Send()
	http.Error(w, http.StatusText(code), code)

	writeErrorSuccessMessage(w, err, false)
}

func writeErrorSuccessMessage(w http.ResponseWriter, err error, success bool) {
	data, err := json.Marshal(ErrorSuccessMessage{
		Error:   err.Error(),
		Success: success,
	})
	if err != nil {
		log.Err(err).Msg("failed to marshal error message")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if _, err := w.Write(data); err != nil {
		log.Err(err).Send()
	}
}
