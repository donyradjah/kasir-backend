-- ============================================
-- DATABASE POS SEMBAKO
-- Full DDL - Ready to Execute
-- ============================================

-- Drop database jika sudah ada (HATI-HATI!)
-- DROP DATABASE IF EXISTS pos_sembako;

-- Buat database baru
CREATE DATABASE IF NOT EXISTS pos_sembako
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

-- Gunakan database
USE pos_sembako;

-- ============================================
-- TABEL 1: PENGGUNA (User Management)
-- ============================================
CREATE TABLE pengguna (
                          id INT PRIMARY KEY AUTO_INCREMENT,
                          nama_pengguna VARCHAR(50) UNIQUE NOT NULL COMMENT 'Username untuk login',
                          kata_sandi VARCHAR(255) NOT NULL COMMENT 'Password (hashed dengan bcrypt)',
                          nama_lengkap VARCHAR(100) NOT NULL,
                          peran ENUM('admin', 'kasir') DEFAULT 'kasir',
                          dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                          diperbarui_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                          INDEX idx_nama_pengguna (nama_pengguna)
) COMMENT='Data pengguna sistem (kasir dan admin)';

-- ============================================
-- TABEL 2: SATUAN (Unit of Measure)
-- ============================================
CREATE TABLE satuan (
                        id INT PRIMARY KEY AUTO_INCREMENT,
                        nama VARCHAR(50) NOT NULL COMMENT 'Nama satuan: Karton, Bungkus, Pcs, Kg, Liter, dll',
                        singkatan VARCHAR(10) NOT NULL COMMENT 'Singkatan: Krt, Bks, Pcs, Kg, L',
                        dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) COMMENT='Master satuan untuk produk';

-- ============================================
-- TABEL 3: PRODUK (Products)
-- ============================================
CREATE TABLE produk (
                        id INT PRIMARY KEY AUTO_INCREMENT,
                        kode VARCHAR(50) UNIQUE NOT NULL COMMENT 'Kode/SKU produk',
                        nama VARCHAR(200) NOT NULL,
                        kategori VARCHAR(100) COMMENT 'Kategori: Sembako, Minuman, Snack, dll',
                        id_satuan_dasar INT NOT NULL COMMENT 'Satuan terkecil untuk perhitungan stok',
                        harga_jual DECIMAL(15,2) NOT NULL COMMENT 'Harga jual default',
                        stok DECIMAL(15,3) DEFAULT 0 COMMENT 'Stok dalam satuan dasar',
                        stok_minimum DECIMAL(15,3) DEFAULT 0 COMMENT 'Alert jika stok di bawah ini',
                        aktif BOOLEAN DEFAULT TRUE,
                        dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                        diperbarui_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                        FOREIGN KEY (id_satuan_dasar) REFERENCES satuan(id),
                        INDEX idx_kode_produk (kode),
                        INDEX idx_nama_produk (nama),
                        INDEX idx_kategori (kategori)
) COMMENT='Master produk';

-- ============================================
-- TABEL 4: KONVERSI SATUAN (Unit Conversion)
-- ============================================
CREATE TABLE konversi_satuan (
                                 id INT PRIMARY KEY AUTO_INCREMENT,
                                 id_produk INT NOT NULL,
                                 id_satuan_dari INT NOT NULL COMMENT 'Satuan yang lebih besar',
                                 id_satuan_ke INT NOT NULL COMMENT 'Satuan yang lebih kecil (biasanya satuan dasar)',
                                 faktor_konversi DECIMAL(15,4) NOT NULL COMMENT 'Jumlah satuan_ke dalam 1 satuan_dari',
                                 barcode VARCHAR(50) COMMENT 'Barcode untuk satuan ini',
                                 harga_jual DECIMAL(15,2) COMMENT 'Harga jual default untuk satuan ini',
                                 dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                 FOREIGN KEY (id_produk) REFERENCES produk(id) ON DELETE CASCADE,
                                 FOREIGN KEY (id_satuan_dari) REFERENCES satuan(id),
                                 FOREIGN KEY (id_satuan_ke) REFERENCES satuan(id),
                                 UNIQUE KEY unik_konversi (id_produk, id_satuan_dari, id_satuan_ke),
                                 INDEX idx_barcode (barcode)
) COMMENT='Konversi satuan per produk (contoh: 1 Karton = 40 Bungkus)';

-- ============================================
-- TABEL 5: HARGA BERTINGKAT (Tiered Pricing)
-- ============================================
CREATE TABLE harga_bertingkat (
                                  id INT PRIMARY KEY AUTO_INCREMENT,
                                  id_produk INT NOT NULL,
                                  id_satuan INT NOT NULL COMMENT 'Satuan yang digunakan untuk hitung quantity',
                                  jumlah_minimal DECIMAL(15,3) NOT NULL COMMENT 'Qty minimum untuk dapat harga ini',
                                  jumlah_maksimal DECIMAL(15,3) COMMENT 'Qty maksimal (NULL = unlimited)',
                                  harga_satuan DECIMAL(15,2) NOT NULL COMMENT 'Harga per satuan di tier ini',
                                  persentase_diskon DECIMAL(5,2) COMMENT 'Alternatif: diskon dalam persen',
                                  nama_tier VARCHAR(50) COMMENT 'Nama tier: Eceran, Grosir, Partai Besar',
                                  aktif BOOLEAN DEFAULT TRUE,
                                  dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                  diperbarui_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                  FOREIGN KEY (id_produk) REFERENCES produk(id) ON DELETE CASCADE,
                                  FOREIGN KEY (id_satuan) REFERENCES satuan(id),
                                  INDEX idx_produk_tier (id_produk),
                                  INDEX idx_aktif (aktif)
) COMMENT='Harga bertingkat berdasarkan jumlah pembelian';

-- ============================================
-- TABEL 6: PEMBELIAN (Purchase Header)
-- ============================================
CREATE TABLE pembelian (
                           id INT PRIMARY KEY AUTO_INCREMENT,
                           nomor_pembelian VARCHAR(50) UNIQUE NOT NULL,
                           tanggal_pembelian DATETIME NOT NULL,
                           nama_supplier VARCHAR(200) COMMENT 'Nama pemasok/supplier',
                           total_pembelian DECIMAL(15,2) NOT NULL,
                           catatan TEXT,
                           id_pengguna INT NOT NULL COMMENT 'User yang input',
                           dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                           FOREIGN KEY (id_pengguna) REFERENCES pengguna(id),
                           INDEX idx_tanggal_pembelian (tanggal_pembelian),
                           INDEX idx_nomor_pembelian (nomor_pembelian)
) COMMENT='Header transaksi pembelian/stok masuk';

-- ============================================
-- TABEL 7: ITEM PEMBELIAN (Purchase Items)
-- ============================================
CREATE TABLE item_pembelian (
                                id INT PRIMARY KEY AUTO_INCREMENT,
                                id_pembelian INT NOT NULL,
                                id_produk INT NOT NULL,
                                nama_produk VARCHAR(200) NOT NULL,
                                jumlah DECIMAL(15,3) NOT NULL COMMENT 'Jumlah dalam satuan yang dibeli',
                                id_satuan INT NOT NULL COMMENT 'Satuan yang dibeli (bisa Karton, Bungkus, dll)',
                                nama_satuan VARCHAR(50) NOT NULL,
                                jumlah_dasar DECIMAL(15,3) NOT NULL COMMENT 'Jumlah setelah konversi ke satuan dasar',
                                harga_beli DECIMAL(15,2) NOT NULL COMMENT 'Harga beli per satuan yang dibeli',
                                harga_beli_dasar DECIMAL(15,6) NOT NULL COMMENT 'Harga beli per satuan dasar (untuk HPP)',
                                subtotal DECIMAL(15,2) NOT NULL,
                                dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                FOREIGN KEY (id_pembelian) REFERENCES pembelian(id) ON DELETE CASCADE,
                                FOREIGN KEY (id_produk) REFERENCES produk(id),
                                FOREIGN KEY (id_satuan) REFERENCES satuan(id),
                                INDEX idx_produk_pembelian (id_produk)
) COMMENT='Detail item pembelian';

-- ============================================
-- TABEL 8: BATCH STOK (Stock Batches - KUNCI HPP!)
-- ============================================
CREATE TABLE batch_stok (
                            id INT PRIMARY KEY AUTO_INCREMENT,
                            id_produk INT NOT NULL,
                            id_item_pembelian INT COMMENT 'Referensi ke item_pembelian',
                            nomor_batch VARCHAR(50) COMMENT 'Nomor batch/lot (optional)',
                            jumlah_masuk DECIMAL(15,3) NOT NULL COMMENT 'Qty masuk (dalam satuan dasar)',
                            jumlah_tersisa DECIMAL(15,3) NOT NULL COMMENT 'Qty tersisa (dalam satuan dasar)',
                            harga_beli_dasar DECIMAL(15,6) NOT NULL COMMENT 'HPP per satuan dasar',
                            tanggal_batch DATETIME NOT NULL COMMENT 'Tanggal pembelian batch ini',
                            tanggal_kadaluarsa DATE COMMENT 'Tanggal expired (optional)',
                            dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                            FOREIGN KEY (id_produk) REFERENCES produk(id),
                            FOREIGN KEY (id_item_pembelian) REFERENCES item_pembelian(id),
                            INDEX idx_produk_batch (id_produk),
                            INDEX idx_tersisa (jumlah_tersisa),
                            INDEX idx_tanggal_batch (tanggal_batch)
) COMMENT='Batch stok untuk tracking HPP dengan metode FIFO';

-- ============================================
-- TABEL 9: MUTASI STOK (Stock Mutations)
-- ============================================
CREATE TABLE mutasi_stok (
                             id INT PRIMARY KEY AUTO_INCREMENT,
                             id_produk INT NOT NULL,
                             jenis_mutasi ENUM('masuk', 'keluar', 'penyesuaian') NOT NULL,
                             jumlah DECIMAL(15,3) NOT NULL COMMENT 'Dalam satuan dasar',
                             id_satuan INT NOT NULL,
                             jenis_referensi VARCHAR(50) COMMENT 'pembelian, penjualan, penyesuaian',
                             id_referensi INT COMMENT 'ID dari tabel referensi',
                             stok_sebelum DECIMAL(15,3) NOT NULL,
                             stok_sesudah DECIMAL(15,3) NOT NULL,
                             catatan TEXT,
                             id_pengguna INT NOT NULL,
                             dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                             FOREIGN KEY (id_produk) REFERENCES produk(id),
                             FOREIGN KEY (id_satuan) REFERENCES satuan(id),
                             FOREIGN KEY (id_pengguna) REFERENCES pengguna(id),
                             INDEX idx_produk_mutasi (id_produk),
                             INDEX idx_tanggal_mutasi (dibuat_pada)
) COMMENT='History semua pergerakan stok';

-- ============================================
-- TABEL 10: TRANSAKSI (Sales Transaction Header)
-- ============================================
CREATE TABLE transaksi (
                           id INT PRIMARY KEY AUTO_INCREMENT,
                           nomor_transaksi VARCHAR(50) UNIQUE NOT NULL,
                           tanggal_transaksi DATETIME NOT NULL,
                           subtotal DECIMAL(15,2) NOT NULL COMMENT 'Total sebelum diskon',
                           diskon DECIMAL(15,2) DEFAULT 0,
                           total_hpp DECIMAL(15,2) NOT NULL COMMENT 'Total HPP (modal)',
                           total_bayar DECIMAL(15,2) NOT NULL COMMENT 'Total yang harus dibayar',
                           laba_kotor DECIMAL(15,2) NOT NULL COMMENT 'Total bayar - Total HPP',
                           jumlah_dibayar DECIMAL(15,2) NOT NULL COMMENT 'Uang yang diterima',
                           kembalian DECIMAL(15,2) DEFAULT 0,
                           metode_bayar ENUM('tunai', 'debit', 'qris', 'transfer') DEFAULT 'tunai',
                           id_pengguna INT NOT NULL COMMENT 'Kasir yang melayani',
                           nama_pelanggan VARCHAR(100) COMMENT 'Nama pelanggan (optional)',
                           catatan TEXT,
                           dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                           FOREIGN KEY (id_pengguna) REFERENCES pengguna(id),
                           INDEX idx_tanggal_transaksi (tanggal_transaksi),
                           INDEX idx_nomor_transaksi (nomor_transaksi)
) COMMENT='Header transaksi penjualan';

-- ============================================
-- TABEL 11: ITEM TRANSAKSI (Sales Items)
-- ============================================
CREATE TABLE item_transaksi (
                                id INT PRIMARY KEY AUTO_INCREMENT,
                                id_transaksi INT NOT NULL,
                                id_produk INT NOT NULL,
                                nama_produk VARCHAR(200) NOT NULL,
                                jumlah DECIMAL(15,3) NOT NULL COMMENT 'Qty yang dijual (dalam satuan yang dipilih)',
                                id_satuan INT NOT NULL,
                                nama_satuan VARCHAR(50) NOT NULL,
                                jumlah_dasar DECIMAL(15,3) NOT NULL COMMENT 'Qty dalam satuan dasar',
                                harga_satuan DECIMAL(15,2) NOT NULL COMMENT 'Harga jual per satuan',
                                hpp_satuan DECIMAL(15,6) NOT NULL COMMENT 'HPP per satuan dasar (dari FIFO)',
                                total_hpp DECIMAL(15,2) NOT NULL COMMENT 'Total HPP item ini',
                                subtotal DECIMAL(15,2) NOT NULL COMMENT 'Total penjualan item ini',
                                laba DECIMAL(15,2) NOT NULL COMMENT 'Subtotal - Total HPP',
                                dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                FOREIGN KEY (id_transaksi) REFERENCES transaksi(id) ON DELETE CASCADE,
                                FOREIGN KEY (id_produk) REFERENCES produk(id),
                                FOREIGN KEY (id_satuan) REFERENCES satuan(id),
                                INDEX idx_produk_transaksi (id_produk)
) COMMENT='Detail item transaksi penjualan';

-- ============================================
-- TABEL 12: PENGGUNAAN BATCH (Batch Usage - FIFO Tracking)
-- ============================================
CREATE TABLE penggunaan_batch (
                                  id INT PRIMARY KEY AUTO_INCREMENT,
                                  id_item_transaksi INT NOT NULL,
                                  id_batch_stok INT NOT NULL,
                                  jumlah_dipakai DECIMAL(15,3) NOT NULL COMMENT 'Qty yang diambil dari batch ini',
                                  hpp DECIMAL(15,6) NOT NULL COMMENT 'HPP dari batch ini',
                                  dibuat_pada TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                  FOREIGN KEY (id_item_transaksi) REFERENCES item_transaksi(id) ON DELETE CASCADE,
                                  FOREIGN KEY (id_batch_stok) REFERENCES batch_stok(id),
                                  INDEX idx_item_transaksi (id_item_transaksi),
                                  INDEX idx_batch_stok (id_batch_stok)
) COMMENT='Detail penggunaan batch saat penjualan (FIFO tracking)';

-- ============================================
-- INSERT DATA MASTER
-- ============================================

-- Insert Satuan
INSERT INTO satuan (nama, singkatan) VALUES
                                         ('Karton', 'Krt'),
                                         ('Bungkus', 'Bks'),
                                         ('Pieces', 'Pcs'),
                                         ('Kilogram', 'Kg'),
                                         ('Gram', 'Gr'),
                                         ('Liter', 'L'),
                                         ('Mililiter', 'ml'),
                                         ('Dus', 'Dus'),
                                         ('Pack', 'Pack'),
                                         ('Botol', 'Btl');

-- Insert User Default (Password: admin123 dan kasir123 - harus di-hash dengan bcrypt di aplikasi)
-- Ini hanya contoh, gunakan bcrypt di aplikasi untuk hash password
INSERT INTO pengguna (nama_pengguna, kata_sandi, nama_lengkap, peran) VALUES
                                                                          ('admin', '$2a$10$rJVGqKXzyZXOOogRq7pXb.N8fH1pZQXGwYLJhJZqK5tYi0FYJQvZe', 'Administrator', 'admin'),
                                                                          ('kasir1', '$2a$10$rJVGqKXzyZXOOogRq7pXb.N8fH1pZQXGwYLJhJZqK5tYi0FYJQvZe', 'Kasir Satu', 'kasir');

-- ============================================
-- TRIGGERS
-- ============================================

-- Trigger: Auto-generate nomor_pembelian
DELIMITER //
CREATE TRIGGER trg_before_insert_pembelian
    BEFORE INSERT ON pembelian
    FOR EACH ROW
BEGIN
    DECLARE next_id INT;

    IF NEW.nomor_pembelian IS NULL OR NEW.nomor_pembelian = '' THEN
        -- Get next ID
        SELECT COALESCE(MAX(id), 0) + 1 INTO next_id FROM pembelian;

        SET NEW.nomor_pembelian = CONCAT(
                'PBL-',
                DATE_FORMAT(NEW.tanggal_pembelian, '%Y%m%d'),
                '-',
                LPAD(next_id, 4, '0')
                                  );
    END IF;
END//
DELIMITER ;

-- Trigger: Auto-generate nomor_transaksi
DELIMITER //
CREATE TRIGGER trg_before_insert_transaksi
    BEFORE INSERT ON transaksi
    FOR EACH ROW
BEGIN
    DECLARE next_id INT;

    IF NEW.nomor_transaksi IS NULL OR NEW.nomor_transaksi = '' THEN
        -- Get next ID
        SELECT COALESCE(MAX(id), 0) + 1 INTO next_id FROM transaksi;

        SET NEW.nomor_transaksi = CONCAT(
                'TRX-',
                DATE_FORMAT(NEW.tanggal_transaksi, '%Y%m%d'),
                '-',
                LPAD(next_id, 4, '0')
                                  );
    END IF;
END//
DELIMITER ;

-- ============================================
-- VIEWS UNTUK LAPORAN
-- ============================================

-- View 1: Stok Produk dengan Nilai
CREATE VIEW v_stok_produk AS
SELECT
    p.id,
    p.kode,
    p.nama,
    p.kategori,
    p.stok,
    s.nama as satuan_dasar,
    p.harga_jual,
    COALESCE(SUM(b.jumlah_tersisa * b.harga_beli_dasar), 0) as nilai_stok,
    CASE
        WHEN p.stok > 0 THEN COALESCE(SUM(b.jumlah_tersisa * b.harga_beli_dasar) / p.stok, 0)
        ELSE 0
        END as hpp_rata_rata,
    p.stok_minimum,
    CASE
        WHEN p.stok <= p.stok_minimum THEN 'Rendah'
        WHEN p.stok <= (p.stok_minimum * 2) THEN 'Sedang'
        ELSE 'Aman'
        END as status_stok,
    p.aktif
FROM produk p
         LEFT JOIN satuan s ON s.id = p.id_satuan_dasar
         LEFT JOIN batch_stok b ON b.id_produk = p.id AND b.jumlah_tersisa > 0
WHERE p.aktif = TRUE
GROUP BY p.id, p.kode, p.nama, p.kategori, p.stok, s.nama, p.harga_jual, p.stok_minimum, p.aktif;

-- View 2: Laporan Penjualan Harian
CREATE VIEW v_laporan_penjualan_harian AS
SELECT
    DATE(tanggal_transaksi) as tanggal,
    COUNT(id) as jumlah_transaksi,
    SUM(total_bayar) as total_penjualan,
    SUM(total_hpp) as total_modal,
    SUM(laba_kotor) as laba_kotor,
    ROUND((SUM(laba_kotor) / NULLIF(SUM(total_bayar), 0) * 100), 2) as margin_persen
FROM transaksi
GROUP BY DATE(tanggal_transaksi)
ORDER BY tanggal DESC;

-- View 3: Laporan Laba Rugi Bulanan
CREATE VIEW v_laba_rugi_bulanan AS
SELECT
    YEAR(tanggal_transaksi) as tahun,
    MONTH(tanggal_transaksi) as bulan,
    DATE_FORMAT(tanggal_transaksi, '%Y-%m') as periode,
    SUM(total_bayar) as total_pendapatan,
    SUM(total_hpp) as beban_pokok_penjualan,
    SUM(laba_kotor) as laba_kotor,
    ROUND((SUM(laba_kotor) / NULLIF(SUM(total_bayar), 0) * 100), 2) as margin_laba_persen
FROM transaksi
GROUP BY YEAR(tanggal_transaksi), MONTH(tanggal_transaksi)
ORDER BY tahun DESC, bulan DESC;

-- View 4: Produk Terlaris
CREATE VIEW v_produk_terlaris AS
SELECT
    p.id,
    p.kode,
    p.nama,
    p.kategori,
    COUNT(DISTINCT it.id_transaksi) as jumlah_transaksi,
    SUM(it.jumlah_dasar) as total_terjual,
    s.nama as satuan,
    SUM(it.subtotal) as total_pendapatan,
    SUM(it.laba) as total_laba,
    ROUND((SUM(it.laba) / NULLIF(SUM(it.subtotal), 0) * 100), 2) as margin_persen
FROM produk p
         INNER JOIN item_transaksi it ON it.id_produk = p.id
         INNER JOIN satuan s ON s.id = p.id_satuan_dasar
GROUP BY p.id, p.kode, p.nama, p.kategori, s.nama
ORDER BY total_terjual DESC;

-- View 5: Arus Kas
CREATE VIEW v_arus_kas AS
SELECT
    'Kas Masuk' as jenis,
    DATE(tanggal_transaksi) as tanggal,
    nomor_transaksi as nomor_referensi,
    'Penjualan' as keterangan,
    jumlah_dibayar as jumlah,
    metode_bayar
FROM transaksi
WHERE metode_bayar IN ('tunai', 'transfer')

UNION ALL

SELECT
    'Kas Keluar' as jenis,
    DATE(tanggal_pembelian) as tanggal,
    nomor_pembelian as nomor_referensi,
    CONCAT('Pembelian dari ', COALESCE(nama_supplier, 'Supplier')) as keterangan,
    total_pembelian as jumlah,
    'tunai' as metode_bayar
FROM pembelian

ORDER BY tanggal DESC, jenis;

-- View 6: Ringkasan Keuangan (Dashboard)
CREATE VIEW v_ringkasan_keuangan AS
SELECT
    DATE(t.tanggal_transaksi) as tanggal,
    COUNT(t.id) as jumlah_transaksi,
    SUM(t.total_bayar) as penjualan_kotor,
    SUM(t.diskon) as total_diskon,
    SUM(t.total_bayar) as penjualan_bersih,
    SUM(t.total_hpp) as modal,
    SUM(t.laba_kotor) as laba,
    ROUND((SUM(t.laba_kotor) / NULLIF(SUM(t.total_bayar), 0) * 100), 2) as margin_persen,
    SUM(CASE WHEN t.metode_bayar = 'tunai' THEN t.jumlah_dibayar ELSE 0 END) as kas_masuk_tunai,
    SUM(CASE WHEN t.metode_bayar = 'qris' THEN t.total_bayar ELSE 0 END) as kas_masuk_qris,
    SUM(CASE WHEN t.metode_bayar = 'debit' THEN t.total_bayar ELSE 0 END) as kas_masuk_debit,
    SUM(CASE WHEN t.metode_bayar = 'transfer' THEN t.total_bayar ELSE 0 END) as kas_masuk_transfer
FROM transaksi t
GROUP BY DATE(t.tanggal_transaksi);

-- ============================================
-- STORED PROCEDURES (Optional)
-- ============================================

-- Procedure: Hitung Total Stok per Produk
DELIMITER //
CREATE PROCEDURE sp_hitung_total_stok(IN p_id_produk INT)
BEGIN
    SELECT
        p.nama as nama_produk,
        p.stok as stok_sistem,
        COALESCE(SUM(b.jumlah_tersisa), 0) as stok_batch,
        s.nama as satuan,
        p.stok - COALESCE(SUM(b.jumlah_tersisa), 0) as selisih
    FROM produk p
             LEFT JOIN batch_stok b ON b.id_produk = p.id
             LEFT JOIN satuan s ON s.id = p.id_satuan_dasar
    WHERE p.id = p_id_produk
    GROUP BY p.id, p.nama, p.stok, s.nama;
END//
DELIMITER ;

-- Procedure: Laporan Laba per Periode
DELIMITER //
CREATE PROCEDURE sp_laporan_laba(
    IN p_tanggal_mulai DATE,
    IN p_tanggal_selesai DATE
)
BEGIN
    SELECT
        DATE(tanggal_transaksi) as tanggal,
        COUNT(id) as jumlah_transaksi,
        SUM(total_bayar) as penjualan,
        SUM(total_hpp) as modal,
        SUM(laba_kotor) as laba,
        ROUND(AVG(laba_kotor), 2) as rata_rata_laba,
        ROUND((SUM(laba_kotor) / NULLIF(SUM(total_bayar), 0) * 100), 2) as margin
    FROM transaksi
    WHERE DATE(tanggal_transaksi) BETWEEN p_tanggal_mulai AND p_tanggal_selesai
    GROUP BY DATE(tanggal_transaksi)
    ORDER BY tanggal;
END//
DELIMITER ;

-- ============================================
-- VERIFICATION QUERIES
-- ============================================

-- Cek semua tabel
SELECT
    TABLE_NAME as nama_tabel,
    TABLE_ROWS as jumlah_baris,
    ROUND((DATA_LENGTH + INDEX_LENGTH) / 1024 / 1024, 2) as ukuran_mb
FROM information_schema.TABLES
WHERE TABLE_SCHEMA = 'pos_sembako'
ORDER BY TABLE_NAME;

-- Cek semua view
SELECT
    TABLE_NAME as nama_view
FROM information_schema.VIEWS
WHERE TABLE_SCHEMA = 'pos_sembako'
ORDER BY TABLE_NAME;

-- Cek semua trigger
SELECT
    TRIGGER_NAME as nama_trigger,
    EVENT_MANIPULATION as event,
    EVENT_OBJECT_TABLE as tabel
FROM information_schema.TRIGGERS
WHERE TRIGGER_SCHEMA = 'pos_sembako'
ORDER BY TRIGGER_NAME;

-- Cek data master
SELECT 'Satuan' as tabel, COUNT(*) as jumlah FROM satuan
UNION ALL
SELECT 'Pengguna' as tabel, COUNT(*) as jumlah FROM pengguna;

-- ============================================
-- SELESAI!
-- ============================================
-- Database siap digunakan
-- Login default:
--   Username: admin, Password: admin123
--   Username: kasir1, Password: kasir123
-- ============================================