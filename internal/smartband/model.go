package smartband

import "time"


type DeviceAccel struct {
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
	Magnitude float64 `json:"magnitude"`
}

type DeviceGyro struct {
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
	Magnitude float64 `json:"magnitude"`
}

type DeviceStatus struct {
	State       string `json:"state"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

type DeviceOutputs struct {
	LedRemote bool    `json:"ledRemote"`
	LedPin    float64 `json:"ledPin"`
}

type DeviceWifi struct {
	IP   string  `json:"ip"`
	Rssi float64 `json:"rssi"`
}

type DevicePayload struct {
	Success        bool          `json:"success"`
	HeartRate      float64       `json:"heartRate"`
	BpmRaw         float64       `json:"bpmRaw"`
	FingerDetected bool          `json:"fingerDetected"`
	IrValue        float64       `json:"irValue"`
	RedValue       float64       `json:"redValue"`
	Accel          DeviceAccel   `json:"accel"`
	Gyro           DeviceGyro    `json:"gyro"`
	Temperature    float64       `json:"temperature"`
	HealthScore    float64       `json:"healthScore"`
	Status         DeviceStatus  `json:"status"`
	Outputs        DeviceOutputs `json:"outputs"`
	Wifi           DeviceWifi    `json:"wifi"`
	Timestamp      float64       `json:"timestamp"`
}



type SmartbandRecord struct {
	ID        string `db:"id"`
	Name      string `db:"name"`
	DeviceURL string `db:"device_url"`
}



type SmartbandDetail struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	LastUpdated time.Time      `json:"lastUpdated"`
	Data        *DevicePayload `json:"data"`
}

type SmartbandSummary struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	DeviceURL   string     `json:"deviceURL"`
	LastUpdated *time.Time `json:"lastUpdated"`
	StatusState string     `json:"statusState"`
	StatusColor string     `json:"statusColor"`
	HeartRate   float64    `json:"heartRate"`
	Temperature float64    `json:"temperature"`
	Online      bool       `json:"online"`
}
