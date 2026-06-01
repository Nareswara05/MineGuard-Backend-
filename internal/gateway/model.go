package gateway

type GasData struct {
	Sensor           string  `json:"sensor"`
	Raw              float64 `json:"raw"`
	Voltage          float64 `json:"voltage"`
	Percent          float64 `json:"percent"`
	WarningThreshold float64 `json:"warningThreshold"`
	DangerThreshold  float64 `json:"dangerThreshold"`
	Danger           bool    `json:"danger"`
}

type EnvironmentData struct {
	Temperature    float64 `json:"temperature"`
	Humidity       float64 `json:"humidity"`
	DhtValid       bool    `json:"dhtValid"`
	TempDanger     bool    `json:"tempDanger"`
	HumidityDanger bool    `json:"humidityDanger"`
}

type SafetyData struct {
	Score       float64 `json:"score"`
	State       string  `json:"state"`
	Description string  `json:"description"`
	Color       string  `json:"color"`
}

type OutputsData struct {
	LedRemote bool    `json:"ledRemote"`
	LedPin    float64 `json:"ledPin"`
}

type WifiData struct {
	IP   string  `json:"ip"`
	Rssi float64 `json:"rssi"`
}

type GatewayPayload struct {
	Success     bool            `json:"success"`
	Device      string          `json:"device"`
	IPAddress   string          `json:"ipAddress"`
	Domain      string          `json:"domain"`
	APIKey      string          `json:"apiKey"`
	Gas         GasData         `json:"gas"`
	Environment EnvironmentData `json:"environment"`
	Safety      SafetyData      `json:"safety"`
	Outputs     OutputsData     `json:"outputs"`
	Wifi        WifiData        `json:"wifi"`
	Timestamp   float64         `json:"timestamp"`
}

type LedResponse struct {
	Success   bool    `json:"success"`
	LedRemote bool    `json:"ledRemote"`
	LedPin    float64 `json:"ledPin"`
}
