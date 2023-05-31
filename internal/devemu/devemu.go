package devemu

import (
	"encoding/json"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type AirData struct {
	ParticulateMatter float64 `json:"particulate_matter"` // PM
	NitrogenDioxide   float64 `json:"nitrogen_dioxide"`   // NO2
	Ozone             float64 `json:"ozone"`              // O3
	SulfurDioxide     float64 `json:"sulfur_dioxide"`     // SO2
	CarbonMonoxide    float64 `json:"carbon_monoxide"`    // CO
}

type Device struct {
	mu   sync.RWMutex
	src  rand.Source
	rng  *rand.Rand
	uuid string
	data AirData
}

type AirStatusMessage struct {
	DeviceAirData *AirData `json:"device_air_data,omitempty"`
	DeviceUUID    string   `json:"device_uuid,omitempty"`
}

func NewDevice(quitc <-chan struct{}) (*Device, error) {
	src := rand.NewSource(time.Now().Unix())
	dev := &Device{
		src: src,
		rng: rand.New(src),
	}

	if err := dev.loadUUID(); err != nil {
		return nil, err
	}

	go dev.emulate(quitc)

	return dev, nil
}

func (device *Device) UUID() string {
	device.mu.RLock()
	defer device.mu.RUnlock()

	return device.uuid
}

func (device *Device) AirData() AirData {
	device.mu.RLock()
	defer device.mu.RUnlock()

	return device.data
}

func (device *Device) SaveConfiguration() error {
	device.mu.RLock()
	defer device.mu.RUnlock()

	data, err := json.Marshal(map[string]string{"uuid": device.uuid})
	if err != nil {
		return err
	}

	f, err := os.Create(device.configFilename())
	if err != nil {
		return err
	}

	_, err = f.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func (device *Device) LoadConfiguration() error {
	device.mu.Lock()
	defer device.mu.Unlock()

	b, err := os.ReadFile(device.configFilename())
	if err != nil {
		return err
	}

	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}

	device.uuid = m["uuid"]

	return nil
}

func (device *Device) loadUUID() error {
	if err := device.LoadConfiguration(); err == nil {
		return nil
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return err
	}

	device.mu.Lock()
	device.uuid = id.String()
	device.mu.Unlock()

	return device.SaveConfiguration()
}

func (device *Device) emulate(quitc <-chan struct{}) {
	for {
		select {
		case <-quitc:
			log.Info().Msg("stopping device emulation")
			return
		default:
			time.Sleep(1 * time.Second)

			device.mu.RLock()
			data := device.data
			device.mu.RUnlock()

			// 1 min = 0.5mg/m3 AGQ (normal, higher = bad)
			if data.CarbonMonoxide <= 0 {
				data.CarbonMonoxide = 0.25
			}

			min, max := -0.09, 0.09
			data.CarbonMonoxide += min + device.rng.Float64()*(max-min)

			// 1 min = 3.4ug/m3 AGQ
			if data.NitrogenDioxide <= 0 {
				data.NitrogenDioxide = 1.3
			}

			min, max = -0.1, 0.1
			data.NitrogenDioxide += min + device.rng.Float64()*(max-min)

			// 1 min = 1.7ug/m3 / 24 AGQ
			if data.Ozone <= 0 {
				data.Ozone = 0.9
			}

			min, max = -0.07, 0.07
			data.Ozone += min + device.rng.Float64()*(max-min)

			// 1 min = 0,75ug/m3 AGQ
			if data.ParticulateMatter <= 0 {
				data.ParticulateMatter = 0.030
			}

			min, max = -0.01, 0.01
			data.ParticulateMatter += min + device.rng.Float64()*(max-min)

			// 1 min = 0.3ug/m3
			if data.SulfurDioxide <= 0 {
				data.SulfurDioxide = 0.03
			}

			min, max = -0.01, 0.01
			data.SulfurDioxide += min + device.rng.Float64()*(max-min)

			device.mu.Lock()
			device.data = data
			device.mu.Unlock()
		}
	}
}

func (device *Device) configFilename() string {
	return "device_configuration.json"
}
