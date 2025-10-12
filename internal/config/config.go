// internal/config/config.go
package config

import (
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

// Config struct untuk menyimpan semua konfigurasi
type Config struct {
	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT
	JWTSecret string

	// Server
	ServerPort string
	AppEnv     string

	// Optional: Tambahan config lain
	LogLevel string
}

var (
	config      *Config      // Singleton instance
	configOnce  sync.Once    // Untuk memastikan hanya load sekali
	configMutex sync.RWMutex // Untuk thread-safe read
)

// LoadConfig - Dipanggil SEKALI saja di main.go saat aplikasi start
// Fungsi ini akan load environment variables dan create Config instance
func LoadConfig() {
	configOnce.Do(func() {
		// Load .env file (ignore error jika file tidak ada)
		if err := godotenv.Load(); err != nil {
			log.Println("Warning: .env file not found, using system environment variables")
		}

		// Create config instance
		cfg := &Config{
			// Database config
			DBHost:     getEnv("DB_HOST", "localhost"),
			DBPort:     getEnv("DB_PORT", "3306"),
			DBUser:     getEnv("DB_USER", "root"),
			DBPassword: getEnv("DB_PASSWORD", ""),
			DBName:     getEnv("DB_NAME", "pos_sembako"),

			// JWT config
			JWTSecret: getEnv("JWT_SECRET", "your-secret-key-change-this-in-production"),

			// Server config
			ServerPort: getEnv("SERVER_PORT", ":8080"),
			AppEnv:     getEnv("APP_ENV", "development"),

			// Optional config
			LogLevel: getEnv("LOG_LEVEL", "info"),
		}

		// Validasi config yang wajib ada
		if cfg.JWTSecret == "your-secret-key-change-this-in-production" && cfg.AppEnv == "production" {
			log.Fatal("JWT_SECRET must be set in production environment!")
		}

		// Set ke global variable
		configMutex.Lock()
		config = cfg
		configMutex.Unlock()

		log.Println("✅ Configuration loaded successfully")
		log.Printf("📊 Environment: %s", cfg.AppEnv)
		log.Printf("🗄️  Database: %s@%s:%s/%s", cfg.DBUser, cfg.DBHost, cfg.DBPort, cfg.DBName)
		log.Printf("🚀 Server will run on port: %s", cfg.ServerPort)
	})
}

// GetConfig - Bisa dipanggil berkali-kali dari mana saja
// Thread-safe dan tidak akan load ulang config
func GetConfig() *Config {
	configMutex.RLock()
	defer configMutex.RUnlock()

	if config == nil {
		log.Fatal("❌ Config has not been loaded! Call LoadConfig() first in main.go")
	}

	return config
}

// getEnv - Helper function untuk get environment variable dengan default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// Validation methods (Optional - untuk validasi config)

// Validate - Validasi semua config
func (c *Config) Validate() error {
	if c.DBHost == "" {
		return ErrConfigMissing("DB_HOST")
	}
	if c.DBName == "" {
		return ErrConfigMissing("DB_NAME")
	}
	if c.JWTSecret == "" {
		return ErrConfigMissing("JWT_SECRET")
	}
	return nil
}

// IsProduction - Check apakah environment production
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

// IsDevelopment - Check apakah environment development
func (c *Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

// Custom error untuk config
type ConfigError struct {
	Key string
}

func (e *ConfigError) Error() string {
	return "missing required config: " + e.Key
}

func ErrConfigMissing(key string) error {
	return &ConfigError{Key: key}
}
