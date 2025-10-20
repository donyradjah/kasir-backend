package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// PenggunaRepository - Interface untuk pengguna repository
type PenggunaRepository interface {
	FindAll(ctx context.Context, limit int, offset int) ([]models.Pengguna, error)
	FindByUsername(ctx context.Context, username string) (*models.Pengguna, error)
	FindByID(ctx context.Context, id uint) (*models.Pengguna, error)
	Create(ctx context.Context, pengguna *models.Pengguna, hashedPassword string) (*models.Pengguna, error)
	Update(ctx context.Context, id uint, pengguna *models.Pengguna) error
	Delete(ctx context.Context, id uint) error
	GetAll(ctx context.Context) ([]models.Pengguna, error)

	UpdatePassword(ctx context.Context, id uint, password string) error
}

// penggunaRepository - Implementasi dari PenggunaRepository
type penggunaRepository struct {
	db *sql.DB
}

// NewPenggunaRepository - Constructor untuk repository
func NewPenggunaRepository(db *sql.DB) PenggunaRepository {
	return &penggunaRepository{db: db}
}

// FindAll - Ambil semua pengguna dengan pagination
func (r *penggunaRepository) FindAll(ctx context.Context, limit int, offset int) ([]models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna, nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		ORDER BY dibuat_pada DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("table-pengguna FindAll query: %w", err)
	}
	defer rows.Close()

	var penggunaList []models.Pengguna
	for rows.Next() {
		var p models.PenggunaSql
		err := rows.Scan(
			&p.ID,
			&p.NamaPengguna,
			&p.NamaLengkap,
			&p.Peran,
			&p.DibuatPada,
			&p.DiperbaruiPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-pengguna FindAll scan: %w", err)
		}

		pengguna := p.ToPengguna()
		penggunaList = append(penggunaList, pengguna)
	}

	return penggunaList, nil
}

// FindByUsername - Cari pengguna berdasarkan username
func (r *penggunaRepository) FindByUsername(ctx context.Context, username string) (*models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna, kata_sandi,  nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		WHERE nama_pengguna = ?
		LIMIT 1
	`

	var p models.PenggunaSql
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&p.ID,
		&p.NamaPengguna,
		&p.KataSandi,
		&p.NamaLengkap,
		&p.Peran,
		&p.DibuatPada,
		&p.DiperbaruiPada,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // Pengguna tidak ditemukan
	}

	if err != nil {
		return nil, fmt.Errorf("table-pengguna FindByUsername: %w", err)
	}

	pengguna := p.ToPengguna()
	return &pengguna, nil
}

// FindByID - Cari pengguna berdasarkan ID
func (r *penggunaRepository) FindByID(ctx context.Context, id uint) (*models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna,  kata_sandi, nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		WHERE id = ?
		LIMIT 1
	`

	var p models.PenggunaSql
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.NamaPengguna,
		&p.KataSandi,
		&p.NamaLengkap,
		&p.Peran,
		&p.DibuatPada,
		&p.DiperbaruiPada,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // Pengguna tidak ditemukan
	}

	if err != nil {
		return nil, fmt.Errorf("table-pengguna FindByID: %w", err)
	}

	pengguna := p.ToPengguna()
	return &pengguna, nil
}

// Create - Buat pengguna baru
func (r *penggunaRepository) Create(ctx context.Context, pengguna *models.Pengguna, hashedPassword string) (*models.Pengguna, error) {
	query := `
		INSERT INTO pengguna (nama_pengguna, kata_sandi, nama_lengkap, peran, dibuat_pada, diperbarui_pada)
		VALUES (?, ?, ?, ?, NOW(), NOW())
	`

	result, err := r.db.ExecContext(ctx, query, pengguna.NamaPengguna, hashedPassword, pengguna.NamaLengkap, pengguna.Peran)
	if err != nil {
		return nil, fmt.Errorf("table-pengguna Create exec: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("table-pengguna Create last insert id: %w", err)
	}

	return r.FindByID(ctx, uint(id))
}

// Update - Update pengguna
func (r *penggunaRepository) Update(ctx context.Context, id uint, pengguna *models.Pengguna) error {
	query := `
		UPDATE pengguna
		SET nama_lengkap = ?, peran = ?, diperbarui_pada = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, pengguna.NamaLengkap, pengguna.Peran, id)

	if err != nil {
		return fmt.Errorf("table-pengguna Update exec: %w", err)
	}

	return nil
}

// Delete - Hapus pengguna
func (r *penggunaRepository) Delete(ctx context.Context, id uint) error {
	query := `DELETE FROM pengguna WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("table-pengguna Delete exec: %w", err)
	}

	return nil
}

// GetAll - Ambil semua pengguna
func (r *penggunaRepository) GetAll(ctx context.Context) ([]models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna, kata_sandi, nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		ORDER BY dibuat_pada DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("table-pengguna GetAll query: %w", err)
	}
	defer rows.Close()

	var penggunaList []models.Pengguna
	for rows.Next() {
		var p models.PenggunaSql
		err := rows.Scan(
			&p.ID,
			&p.NamaPengguna,
			&p.KataSandi,
			&p.NamaLengkap,
			&p.Peran,
			&p.DibuatPada,
			&p.DiperbaruiPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-pengguna GetAll scan: %w", err)
		}

		pengguna := p.ToPengguna()
		pengguna.KataSandi = "" // Jangan return password
		penggunaList = append(penggunaList, pengguna)
	}

	return penggunaList, nil
}

// UpdatePassword - Update kata sandi pengguna
func (r *penggunaRepository) UpdatePassword(ctx context.Context, id uint, password string) error {
	query := `
		UPDATE pengguna
		SET kata_sandi = ?, diperbarui_pada = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, password, id)
	if err != nil {
		return fmt.Errorf("table-pengguna UpdatePassword exec: %w", err)
	}

	return nil
}
