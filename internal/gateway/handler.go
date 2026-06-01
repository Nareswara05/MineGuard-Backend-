package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

var (
	httpClient = &http.Client{Timeout: 5 * time.Second}
	DeviceURL  = "http://robotika.local"
	APIKey     = "GATEWAY_TECHNOCORNER_UMK"
)

func GetDataHandler(c *fiber.Ctx) error {
	url := fmt.Sprintf("%s/api/data?key=%s", DeviceURL, APIKey)
	resp, err := httpClient.Get(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghubungi gateway: " + err.Error(),
		})
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.Status(resp.StatusCode).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Gateway mengembalikan status: %d", resp.StatusCode),
		})
	}

	var payload GatewayPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal parse response dari gateway",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    payload,
	})
}

func TurnOnLEDHandler(c *fiber.Ctx) error {
	return setLEDState(c, "on")
}

func TurnOffLEDHandler(c *fiber.Ctx) error {
	return setLEDState(c, "off")
}

func setLEDState(c *fiber.Ctx, state string) error {
	url := fmt.Sprintf("%s/api/led?key=%s&state=%s", DeviceURL, APIKey, state)
	resp, err := httpClient.Get(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengirim perintah ke gateway: " + err.Error(),
		})
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.Status(resp.StatusCode).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Gateway mengembalikan status: %d", resp.StatusCode),
		})
	}

	var payload LedResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal parse response dari gateway",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    payload,
	})
}
