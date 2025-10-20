package middleware

import (
	"errors"
	"strings"
	"time"

	"github.com/donyradjah/kasir-backend/internal/config"
	"github.com/donyradjah/kasir-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims - Custom claims untuk JWT
type JWTClaims struct {
	UserID       uint   `json:"user_id"`
	NamaPengguna string `json:"nama_pengguna"`
	Peran        string `json:"peran"`
	jwt.RegisteredClaims
}

const (
	AdminRole = "admin"
	KasirRole = "kasir"
)

// GenerateJWT - Generate JWT token (business logic)
func GenerateJWT(pengguna *models.Pengguna) (string, time.Time, error) {
	cfg := config.GetConfig()

	expiresAt := time.Now().Add(24 * time.Hour)

	claims := JWTClaims{
		UserID:       pengguna.ID,
		NamaPengguna: pengguna.NamaPengguna,
		Peran:        pengguna.Peran,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "kasir-backend",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
	}

	return tokenString, expiresAt, nil
}

// ValidateToken - Validasi JWT token
func ValidateToken(tokenString string) (*JWTClaims, error) {
	cfg := config.GetConfig()

	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// JWTMiddleware - Middleware untuk validasi JWT token
func JWTMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Get token dari header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Token tidak ditemukan",
			})
		}

		// 2. Extract token (format: "Bearer <token>")
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Format token tidak valid",
			})
		}

		tokenString := tokenParts[1]

		// 3. Validate token
		claims, err := ValidateToken(tokenString)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Token tidak valid atau sudah expired",
				"error":   err.Error(),
			})
		}

		// 4. Set user info ke context
		c.Locals("user_id", claims.UserID)
		c.Locals("nama_pengguna", claims.NamaPengguna)
		c.Locals("peran", claims.Peran)

		// 5. Continue ke handler berikutnya
		return c.Next()
	}
}

// RoleMiddleware - Middleware untuk validasi role/peran
func RoleMiddleware(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get role dari context (sudah di-set oleh JWTMiddleware)
		userRole, ok := c.Locals("peran").(string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"message": "Akses ditolak: role tidak ditemukan",
			})
		}

		// Check apakah user role ada di allowed roles
		for _, role := range allowedRoles {
			if userRole == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"message": "Akses ditolak: Anda tidak memiliki izin untuk mengakses resource ini",
		})
	}
}
