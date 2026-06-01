package smartband

import (
	"database/sql"
	"fmt"

	"mainguard-go/config"
)

func GetAll() ([]SmartbandRecord, error) {
	rows, err := config.DB.Query("SELECT id, name, device_url FROM smartbands ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("query smartbands: %w", err)
	}
	defer rows.Close()

	var result []SmartbandRecord
	for rows.Next() {
		var r SmartbandRecord
		if err := rows.Scan(&r.ID, &r.Name, &r.DeviceURL); err != nil {
			return nil, fmt.Errorf("scan smartband row: %w", err)
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func GetByID(id string) (*SmartbandRecord, error) {
	row := config.DB.QueryRow(
		"SELECT id, name, device_url FROM smartbands WHERE id = ? LIMIT 1", id,
	)
	var r SmartbandRecord
	if err := row.Scan(&r.ID, &r.Name, &r.DeviceURL); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get smartband by id: %w", err)
	}
	return &r, nil
}

func UpdateName(id, name string) error {
	res, err := config.DB.Exec(
		"UPDATE smartbands SET name = ? WHERE id = ?", name, id,
	)
	if err != nil {
		return fmt.Errorf("update name: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("smartband tidak ditemukan")
	}
	return nil
}
