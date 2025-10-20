-- ============================================
-- TABEL: BARKODE PRODUK
-- ============================================

CREATE TABLE IF NOT EXISTS produk_barkode
(
    id         SERIAL PRIMARY KEY,
    id_produk  INT          NOT NULL,
    barkode    VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (id_produk) REFERENCES produk (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS kategori
(
    id         SERIAL PRIMARY KEY,
    nama       VARCHAR(255) NOT NULL,
    deskripsi  TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE produk
    CHANGE COLUMN kategori_id id_kategori INT;

CREATE INDEX idx_produk_kategori_id ON produk (id_kategori);

