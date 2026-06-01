package smartband

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func ListHandler(c *fiber.Ctx) error {
	bands, err := GetAll()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data smartband"})
	}

	allCache := GetAllCache()
	summaries := make([]SmartbandSummary, 0, len(bands))

	for _, b := range bands {
		summary := SmartbandSummary{
			ID:        b.ID,
			Name:      b.Name,
			DeviceURL: b.DeviceURL,
			Online:    false,
		}

		if entry, ok := allCache[b.ID]; ok && entry != nil {
			summary.Online = entry.Online
			if entry.Online && entry.Data != nil {
				t := entry.LastUpdated
				summary.LastUpdated = &t
				summary.StatusState = entry.Data.Status.State
				summary.StatusColor = entry.Data.Status.Color
				summary.HeartRate = entry.Data.HeartRate
				summary.Temperature = entry.Data.Temperature
			}
		}

		summaries = append(summaries, summary)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"total":   len(summaries),
		"data":    summaries,
	})
}

func DetailHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	record, err := GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}
	if record == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Smartband tidak ditemukan"})
	}

	detail := SmartbandDetail{
		ID:   record.ID,
		Name: record.Name,
	}

	deviceURL := strings.TrimSpace(record.DeviceURL)

	var fetchErrMsg string
	payload, fetchErr := fetchDevice(deviceURL)
	if fetchErr == nil && payload != nil {
		now := time.Now()
		detail.LastUpdated = now
		detail.Data = payload

		updateCache(id, payload)
	} else {
		if fetchErr != nil {
			fetchErrMsg = fetchErr.Error()
		}
		if entry, ok := GetCacheEntry(id); ok && entry != nil && entry.Data != nil {
			detail.LastUpdated = entry.LastUpdated
			detail.Data = entry.Data
		}
	}

	online := detail.Data != nil
	resp := fiber.Map{
		"success":   true,
		"online":    online,
		"deviceURL": deviceURL,
		"data":      detail,
	}
	if fetchErrMsg != "" {
		resp["fetchError"] = fetchErrMsg
	}
	return c.JSON(resp)
}


func EditNameHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	var body struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&body); err != nil || body.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Field 'name' wajib diisi"})
	}

	if err := UpdateName(id, body.Name); err != nil {
		if err.Error() == "smartband tidak ditemukan" {
			return c.Status(404).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Gagal memperbarui nama"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Nama smartband berhasil diperbarui",
		"id":      id,
		"name":    body.Name,
	})
}

func SetLEDHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	var body struct {
		State string `json:"state"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Body request tidak valid"})
	}

	if body.State != "on" && body.State != "off" {
		return c.Status(400).JSON(fiber.Map{"error": "Field 'state' harus 'on' atau 'off'"})
	}

	record, err := GetByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data smartband"})
	}
	if record == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Smartband tidak ditemukan"})
	}

	baseURL := strings.Replace(record.DeviceURL, "/api/data", "/api/led", 1)
	url := fmt.Sprintf("%s&state=%s", baseURL, body.State)

	resp, err := httpClient.Get(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengirim perintah ke smartband: " + err.Error(),
		})
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return c.Status(resp.StatusCode).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Smartband mengembalikan status: %d", resp.StatusCode),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": fmt.Sprintf("LED smartband %s berhasil diubah ke %s", id, body.State),
		"state":   body.State,
	})
}

func GetSOSHandler(c *fiber.Ctx) error {
	url := "http://robotika-band.local/api/sos/person1?key=SMARTBAND_TECHNOCORNER_UMK"

	resp, err := httpClient.Get(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghubungi smartband: " + err.Error(),
		})
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return c.Status(resp.StatusCode).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Smartband mengembalikan status: %d", resp.StatusCode),
		})
	}

	var payload struct {
		Success   bool `json:"success"`
		SosActive bool `json:"sosActive"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal parse response dari smartband",
		})
	}

	return c.JSON(payload)
}


