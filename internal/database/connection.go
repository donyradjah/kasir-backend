package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/CezarGarrido/sqllogs"
	"github.com/donyradjah/kasir-backend/internal/config"
	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() {
	cfg := config.GetConfig()

	// Build DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	var err error

	if cfg.IsDevelopment() {
		log.Println("🔧 Running in development mode, enabling SQL logging")
		log.Println("🚀 Connecting to database...")
		sqllogs.SetDebug(true)
		DB, err = sql.Open("sqllog:mysql", dsn)
	} else {
		log.Println("🚀 Running in production mode")
		log.Println("🚀 Connecting to database...")
		DB, err = sql.Open("mysql", dsn)
	}

	if err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}

	// Test connection
	if err := DB.Ping(); err != nil {
		log.Fatal("❌ Failed to ping database:", err)
	}

	// Configure connection pool
	DB.SetMaxIdleConns(10)
	DB.SetMaxOpenConns(100)
	DB.SetConnMaxLifetime(time.Hour)

	log.Println("✅ Database connected successfully")
	log.Printf("📊 Database: %s@%s:%s/%s", cfg.DBUser, cfg.DBHost, cfg.DBPort, cfg.DBName)
}

// GetDB - Ambil database instance
func GetDB() *sql.DB {
	if DB == nil {
		log.Fatal("❌ Database not initialized! Call Connect() first")
	}
	return DB
}

// Close - Close database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// Helper functions untuk transaction

// BeginTx - Start transaction
func BeginTx() (*sql.Tx, error) {
	return DB.Begin()
}

// CommitTx - Commit transaction
func CommitTx(tx *sql.Tx) error {
	return tx.Commit()
}

// RollbackTx - Rollback transaction
func RollbackTx(tx *sql.Tx) error {
	return tx.Rollback()
}
