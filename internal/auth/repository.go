package auth

import (
	"errors"

	"mainguard-go/config"
)

func checkAdminCredentials(username, password string) error {
	var storedPassword string
	err := config.DB.QueryRow(
		"SELECT password FROM users WHERE username = ? LIMIT 1",
		username,
	).Scan(&storedPassword)

	if err != nil {
		return errors.New("username atau password salah")
	}

	if storedPassword != password {
		return errors.New("username atau password salah")
	}

	return nil
}