package api

import (
	"encoding/json"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/handsomefox/air/src/device/types"
	"github.com/rs/zerolog/log"
)

const (
	UpdateInterval = time.Second * 1
)

type EmulatedDevice struct {
	src        rand.Source
	rng        *rand.Rand
	lastUpdate time.Time

	mu   sync.RWMutex
	data types.Device
}

func NewEmulatedDevice(c ServerConfiguration, quitc <-chan struct{}) (*EmulatedDevice, error) {
	src := rand.NewSource(time.Now().Unix())
	dev := &EmulatedDevice{
		src:        src,
		rng:        rand.New(src),
		lastUpdate: time.Now(),
		mu:         sync.RWMutex{},
		data:       types.Device{},
	}
	if err := dev.LoadConfiguration(c); err != nil {
		return nil, err
	}
	go dev.emulate(quitc)

	return dev, nil
}

// emulate updates device status.
func (device *EmulatedDevice) emulate(quitc <-chan struct{}) {
	for {
		select {
		case <-quitc:
			log.Info().Msg("stopping device emulation")
			return
		default:
			time.Sleep(1 * time.Second)

			device.mu.RLock()
			config := device.data.Configuration
			status := device.data.Status
			device.mu.RUnlock()

			if !config.IsEnabled {
				continue
			}
			if config.IsMonitoringCarbonMonoxide {
				// 1 min = 0.5mg/m3 AGQ (normal, higher = bad)
				if status.CarbonMonoxide == 0 {
					status.CarbonMonoxide = 0.5
				}
				min, max := -0.05, 0.05
				status.CarbonMonoxide += min + device.rng.Float64()*(max-min)
			}
			if config.IsMonitoringNitrogenDioxide {
				// 1 min = 3.4ug/m3 AGQ
				if status.NitrogenDioxide == 0 {
					status.NitrogenDioxide = 3.4
				}
				min, max := -0.2, 0.2
				status.NitrogenDioxide += min + device.rng.Float64()*(max-min)
			}
			if config.IsMonitoringOzone {
				// 1 min = 1.7ug/m3 / 24 AGQ
				if status.Ozone == 0 {
					status.Ozone = 1.7
				}
				min, max := -0.1, 0.1
				status.Ozone += min + device.rng.Float64()*(max-min)
			}
			if config.IsMonitoringParticulateMatter {
				// 1 min = 0,75ug/m3 AGQ
				if status.ParticulateMatter == 0 {
					status.ParticulateMatter = 0.75
				}
				min, max := -0.05, 0.05
				status.ParticulateMatter += min + device.rng.Float64()*(max-min)
			}
			if config.IsMonitoringSulfurDioxide {
				// 1 min = 0.3ug/m3
				if status.SulfurDioxide == 0 {
					status.SulfurDioxide = 0.4
				}
				min, max := -0.05, 0.05
				status.SulfurDioxide += min + device.rng.Float64()*(max-min)
			}

			device.mu.Lock()
			device.data.Status = status
			device.lastUpdate = time.Now()
			device.mu.Unlock()
		}
	}
}

func (device *EmulatedDevice) ConfigurationFilename() string {
	return "device_configuration.json"
}

func (device *EmulatedDevice) LoadConfiguration(c ServerConfiguration) error {
	config, err := os.ReadFile(device.ConfigurationFilename())
	device.mu.Lock()
	defer device.mu.Unlock()
	if err != nil {
		device.data.Name = c.DeviceName
		device.data.ID = c.DeviceID
		device.data.Configuration = types.DefaultDeviceConfiguration()
		log.Info().Msg("using default device configuration")
	} else {
		if err := json.Unmarshal(config, &device.data); err != nil {
			return err
		}
		log.Info().Str("filename", device.ConfigurationFilename()).Msg("loaded configuration from the file")
	}
	return nil
}

func (device *EmulatedDevice) SaveConfiguration() error {
	device.mu.RLock()
	data, err := json.Marshal(device.data)
	device.mu.RUnlock()
	if err != nil {
		return err
	}

	f, err := os.Create(device.ConfigurationFilename())
	if err != nil {
		return err
	}

	_, err = f.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func (device *EmulatedDevice) LastUpdateTime() time.Time {
	device.mu.RLock()
	defer device.mu.RUnlock()
	return device.lastUpdate
}

func (device *EmulatedDevice) UpdateInterval() time.Duration {
	return UpdateInterval
}
