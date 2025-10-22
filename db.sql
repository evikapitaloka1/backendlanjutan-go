CREATE TABLE alumni (
    id SERIAL PRIMARY KEY,
    nim VARCHAR(20) UNIQUE NOT NULL,
    nama VARCHAR(100) NOT NULL,
    jurusan VARCHAR(50) NOT NULL,
    angkatan INTEGER NOT NULL,
    tahun_lulus INTEGER NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    no_telepon VARCHAR(15),
    alamat TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE pekerjaan_alumni (
    id SERIAL PRIMARY KEY,
    alumni_id INTEGER NOT NULL,
    nama_perusahaan VARCHAR(100) NOT NULL,
    posisi_jabatan VARCHAR(100) NOT NULL,
    bidang_industri VARCHAR(50) NOT NULL,
    lokasi_kerja VARCHAR(100) NOT NULL,
    gaji_range VARCHAR(50),
    tanggal_mulai_kerja DATE NOT NULL,
    tanggal_selesai_kerja DATE,
    status_pekerjaan VARCHAR(20) DEFAULT 'aktif' 
        CHECK (status_pekerjaan IN ('aktif', 'selesai', 'resigned')),
    deskripsi_pekerjaan TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (alumni_id) REFERENCES alumni(id) ON DELETE CASCADE
);

INSERT INTO alumni (nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat)
VALUES
('2020001', 'Evika Pitaloka', 'Teknik Informatika', 2020, 2024, 'evika.pitaloka@example.com', '081234567890', 'Surabaya'),
('2020002', 'Ahmad Fauzi', 'Sistem Informasi', 2020, 2024, 'ahmad.fauzi@example.com', '081234567891', 'Malang'),
('2020003', 'Dewi Anggraini', 'Teknik Komputer', 2020, 2024, 'dewi.anggraini@example.com', '081234567892', 'Gresik'),
('2020004', 'Anugrah Pratama', 'Teknik Informatika', 2020, 2024, 'anugrah.pratama@example.com', '081234567893', 'Sidoarjo'),
('2020005', 'Christian Dimas', 'Teknik Informatika', 2020, 2024, 'christian.dimas@example.com', '081234567894', 'Bojonegoro'),
('2020006', 'Nurul Aini', 'Sistem Informasi', 2020, 2024, 'nurul.aini@example.com', '081234567895', 'Madiun'),
('2020007', 'Bagas Pamungkas', 'Teknik Komputer', 2020, 2024, 'bagas.pamungkas@example.com', '081234567896', 'Blitar'),
('2020008', 'Rizky Saputra', 'Teknik Informatika', 2020, 2024, 'rizky.saputra@example.com', '081234567897', 'Jember'),
('2020009', 'Siti Rahmawati', 'Sistem Informasi', 2020, 2024, 'siti.rahmawati@example.com', '081234567898', 'Kediri'),
('2020010', 'Andi Pratama', 'Teknik Informatika', 2020, 2024, 'andi.pratama@example.com', '081234567899', 'Lamongan'),
('2020011', 'Maya Lestari', 'Teknik Komputer', 2020, 2024, 'maya.lestari@example.com', '081234567800', 'Surabaya'),
('2020012', 'Fadhil Ramadhan', 'Sistem Informasi', 2020, 2024, 'fadhil.ramadhan@example.com', '081234567801', 'Malang'),
('2020013', 'Lukman Hakim', 'Teknik Informatika', 2020, 2024, 'lukman.hakim@example.com', '081234567802', 'Batu'),
('2020014', 'Ayu Kartika', 'Sistem Informasi', 2020, 2024, 'ayu.kartika@example.com', '081234567803', 'Probolinggo'),
('2020015', 'Rafi Ahmad', 'Teknik Informatika', 2020, 2024, 'rafi.ahmad@example.com', '081234567804', 'Pasuruan'),
('2020016', 'Dinda Amelia', 'Sistem Informasi', 2020, 2024, 'dinda.amelia@example.com', '081234567805', 'Tuban'),
('2020017', 'Teguh Santoso', 'Teknik Komputer', 2020, 2024, 'teguh.santoso@example.com', '081234567806', 'Situbondo'),
('2020018', 'Fauzan Pradana', 'Teknik Informatika', 2020, 2024, 'fauzan.pradana@example.com', '081234567807', 'Bondowoso'),
('2020019', 'Intan Permata', 'Sistem Informasi', 2020, 2024, 'intan.permata@example.com', '081234567808', 'Ponorogo'),
('2020020', 'Wahyu Adi', 'Teknik Komputer', 2020, 2024, 'wahyu.adi@example.com', '081234567809', 'Ngawi');

INSERT INTO pekerjaan_alumni (alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan)
VALUES
(1, 'PT Telkom Indonesia', 'Software Engineer', 'Telekomunikasi', 'Jakarta', '8-12 juta', '2024-07-01', NULL, 'aktif', 'Mengembangkan aplikasi backend menggunakan Go dan PostgreSQL'),
(2, 'PT Astra International', 'Data Analyst', 'Otomotif', 'Jakarta', '7-10 juta', '2024-06-01', NULL, 'aktif', 'Menganalisis data bisnis perusahaan'),
(3, 'PT Bank Mandiri', 'IT Support', 'Perbankan', 'Surabaya', '6-8 juta', '2024-05-10', NULL, 'aktif', 'Menangani permasalahan jaringan dan perangkat IT'),
(4, 'Shopee Indonesia', 'Frontend Developer', 'E-commerce', 'Jakarta', '10-14 juta', '2024-07-20', NULL, 'aktif', 'Membangun UI website dan aplikasi Shopee'),
(5, 'Tokopedia', 'Backend Developer', 'E-commerce', 'Jakarta', '9-13 juta', '2024-06-15', NULL, 'aktif', 'Mengembangkan API menggunakan Go dan PostgreSQL'),
(6, 'PT PLN Persero', 'Network Engineer', 'Energi', 'Surabaya', '7-9 juta', '2024-05-01', NULL, 'aktif', 'Mengelola jaringan perusahaan'),
(7, 'Gojek', 'Mobile Developer', 'Teknologi', 'Jakarta', '10-15 juta', '2024-04-01', NULL, 'aktif', 'Mengembangkan aplikasi Android dan iOS'),
(8, 'Bukalapak', 'DevOps Engineer', 'E-commerce', 'Bandung', '9-12 juta', '2024-07-01', NULL, 'aktif', 'Mengelola CI/CD pipeline dan deployment aplikasi'),
(9, 'Traveloka', 'QA Engineer', 'Teknologi', 'Jakarta', '8-10 juta', '2024-05-05', NULL, 'aktif', 'Menulis test automation dan manual testing'),
(10, 'PT Indosat Ooredoo', 'System Administrator', 'Telekomunikasi', 'Surabaya', '7-10 juta', '2024-06-10', NULL, 'aktif', 'Mengatur konfigurasi dan keamanan server'),
(11, 'Bank BCA', 'Database Administrator', 'Perbankan', 'Jakarta', '8-12 juta', '2024-07-01', NULL, 'aktif', 'Mengelola sistem database PostgreSQL'),
(12, 'Grab Indonesia', 'Data Scientist', 'Transportasi', 'Jakarta', '12-18 juta', '2024-07-10', NULL, 'aktif', 'Menganalisis data perilaku pengguna'),
(13, 'Unilever Indonesia', 'IT Project Manager', 'Konsumsi', 'Surabaya', '15-20 juta', '2024-06-01', NULL, 'aktif', 'Memimpin proyek transformasi digital'),
(14, 'Pertamina', 'Network Engineer', 'Energi', 'Jakarta', '10-14 juta', '2024-05-12', NULL, 'aktif', 'Meningkatkan infrastruktur jaringan'),
(15, 'PT Kimia Farma', 'Software Tester', 'Farmasi', 'Bandung', '7-9 juta', '2024-04-18', NULL, 'aktif', 'Melakukan testing pada aplikasi ERP'),
(16, 'Bank BNI', 'Cybersecurity Specialist', 'Perbankan', 'Jakarta', '11-16 juta', '2024-07-22', NULL, 'aktif', 'Menangani keamanan siber dan analisis ancaman'),
(17, 'Indomie (PT Indofood)', 'Web Developer', 'Makanan & Minuman', 'Surabaya', '7-10 juta', '2024-05-15', NULL, 'aktif', 'Membangun website company profile'),
(18, 'DANA Indonesia', 'Software Engineer', 'Fintech', 'Jakarta', '10-14 juta', '2024-06-01', NULL, 'aktif', 'Mengembangkan sistem pembayaran digital'),
(19, 'Blibli', 'Cloud Engineer', 'E-commerce', 'Jakarta', '9-13 juta', '2024-07-01', NULL, 'aktif', 'Mengelola layanan cloud AWS'),
(20, 'ShopeePay', 'IT Auditor', 'Fintech', 'Jakarta', '8-11 juta', '2024-07-05', NULL, 'aktif', 'Melakukan audit keamanan sistem IT');

select * from alumni
select * from pekerjaan_alumni
select * from roles
select * from users

CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    nama_role VARCHAR(50) NOT NULL
);

INSERT INTO roles (nama_role) VALUES
('admin'),
('user');

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role_id INT REFERENCES roles(id),
    alumni_id INT REFERENCES alumni(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

alter table users
add column username varchar(100)

INSERT INTO users (username, email, password_hash, role_id, alumni_id)
VALUES
('admin', 'admin@example.com', '$2a$10$6JdKu16RJqaAtNris/.NrOuBg6xJ1xv1Y0zge/Z2jtpDz2gxeqjHm', 1, 1),
('user1', 'user1@example.com', '$2a$10$6JdKu16RJqaAtNris/.NrOuBg6xJ1xv1Y0zge/Z2jtpDz2gxeqjHm', 2, 2);

ALTER TABLE pekerjaan_alumni ADD COLUMN is_deleted BOOLEAN DEFAULT FALSE;
