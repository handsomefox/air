package types

type Device struct {
	Name          string              `json:"name,omitempty"`
	Configuration DeviceConfiguration `json:"configuration,omitempty"`
	Status        DeviceAirStatus     `json:"status,omitempty"`
	ID            int                 `json:"id,omitempty"`
}

type UpdateDeviceInformation struct {
	Name *string `json:"name,omitempty"`
	ID   *int    `json:"id,omitempty"`
}

type DeviceAirStatus struct {
	ParticulateMatter float64 `json:"particulate_matter"` // PM
	NitrogenDioxide   float64 `json:"nitrogen_dioxide"`   // NO2
	Ozone             float64 `json:"ozone"`              // O3
	SulfurDioxide     float64 `json:"sulfur_dioxide"`     // SO2
	CarbonMonoxide    float64 `json:"carbon_monoxide"`    // CO
}

type DeviceConfiguration struct {
	RoomName                      string `json:"room_name"`
	IsEnabled                     bool   `json:"is_enabled"`
	IsMonitoringParticulateMatter bool   `json:"is_monitoring_particulate_matter"`
	IsMonitoringNitrogenDioxide   bool   `json:"is_monitoring_nitrogen_dioxide"`
	IsMonitoringOzone             bool   `json:"is_monitoring_ozone"`
	IsMonitoringSulfurDioxide     bool   `json:"is_monitoring_sulfur_dioxide"`
	IsMonitoringCarbonMonoxide    bool   `json:"is_monitoring_carbon_monoxide"`
}

func DefaultDeviceConfiguration() DeviceConfiguration {
	return DeviceConfiguration{
		RoomName:                      "Undefined",
		IsEnabled:                     true,
		IsMonitoringParticulateMatter: true,
		IsMonitoringNitrogenDioxide:   true,
		IsMonitoringOzone:             true,
		IsMonitoringSulfurDioxide:     true,
		IsMonitoringCarbonMonoxide:    true,
	}
}
