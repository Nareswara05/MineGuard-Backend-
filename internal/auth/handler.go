package auth

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"mainguard-go/internal/middleware"
)

func Login(c *fiber.Ctx) error {
	req := new(LoginRequest)
	
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format request tidak valid"})
	}

	if err := checkAdminCredentials(req.Username, req.Password); err != nil {
		return c.Status(422).JSON(fiber.Map{"error": err.Error()})
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": req.Username,
		"role":     "admin",
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(middleware.JwtSecret)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal membuat token akses"})
	}

	return c.JSON(AuthResponse{
		Token:   tokenString,
		Message: "Login berhasil, selamat datang di Dashboard MainGuard!",
	})
}