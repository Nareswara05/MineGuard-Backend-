package smartband

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

const (
	pollInterval = 1 * time.Second
	fetchTimeout = 3 * time.Second
)

type cacheEntry struct {
	Data        *DevicePayload
	LastUpdated time.Time
	Online      bool
}

var (
	cache   = make(map[string]*cacheEntry)
	cacheMu sync.RWMutex

	httpClient = &http.Client{Timeout: fetchTimeout}
)

func StartPoller() {
	bands, err := GetAll()
	if err != nil {
		log.Fatalf("[Poller] Gagal load smartbands dari DB: %v", err)
	}
	if len(bands) == 0 {
		log.Println("[Poller] Tidak ada smartband terdaftar di database.")
		return
	}

	cacheMu.Lock()
	for _, b := range bands {
		cache[b.ID] = &cacheEntry{Online: false}
	}
	cacheMu.Unlock()

	for _, b := range bands {
		go pollDevice(b.ID, b.DeviceURL)
	}

	log.Printf("[Poller] Mulai polling %d smartband(s) setiap %v", len(bands), pollInterval)
}

func pollDevice(id, url string) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for range ticker.C {
		payload, err := fetchDevice(url)

		cacheMu.Lock()
		if err != nil {
			if cache[id] != nil {
				cache[id].Online = false
			}
		} else {
			cache[id] = &cacheEntry{
				Data:        payload,
				LastUpdated: time.Now(),
				Online:      true,
			}
		}
		cacheMu.Unlock()

		if err != nil {
			log.Printf("[Poller] %s: %v", id, err)
		}
	}
}

func fetchDevice(url string) (*DevicePayload, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch gagal: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status tidak OK: %d", resp.StatusCode)
	}

	var payload DevicePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode JSON gagal: %w", err)
	}
	return &payload, nil
}

func GetCacheEntry(id string) (*cacheEntry, bool) {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	e, ok := cache[id]
	return e, ok
}

func GetAllCache() map[string]*cacheEntry {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	cp := make(map[string]*cacheEntry, len(cache))
	for k, v := range cache {
		cp[k] = v
	}
	return cp
}

func updateCache(id string, payload *DevicePayload) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cache[id] = &cacheEntry{
		Data:        payload,
		LastUpdated: time.Now(),
		Online:      true,
	}
}
