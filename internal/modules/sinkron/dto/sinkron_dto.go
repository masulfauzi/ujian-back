package dto

// ===== Response dari sianida: GET /api/ujian/siswa =====

// SianidaSemester: semester aktif di sianida yang datanya ditarik.
type SianidaSemester struct {
	ID         string `json:"id" example:"078fe3b8-a0ac-4a44-9759-3fc48d4cd62b"`
	Semester   string `json:"semester" example:"Ganjil 2026/2027"`
	TglMulai   string `json:"tgl_mulai" example:"2026-06-01"`
	TglSelesai string `json:"tgl_selesai" example:"2026-12-31"`
}

type SianidaJurusan struct {
	ID          string `json:"id"`
	NamaJurusan string `json:"nama_jurusan"`
	Singkatan   string `json:"singkatan"`
}

type SianidaKelas struct {
	ID         string `json:"id"`
	NamaKelas  string `json:"nama_kelas"`
	NamaPendek string `json:"nama_pendek"`
	Tingkat    string `json:"tingkat"`
	IDJurusan  string `json:"id_jurusan"`
}

type SianidaSiswa struct {
	ID            string  `json:"id"`
	NISN          string  `json:"nisn"`
	NIS           string  `json:"nis"`
	Nama          string  `json:"nama"`
	Username      *string `json:"username"`
	SudahAktivasi bool    `json:"sudah_aktivasi"`
	IDKelas       string  `json:"id_kelas"`
	IsMagang      bool    `json:"is_magang"`
}

type SianidaSiswaResponse struct {
	Semester    SianidaSemester  `json:"semester"`
	GeneratedAt string           `json:"generated_at"`
	Total       int              `json:"total"`
	Jurusan     []SianidaJurusan `json:"jurusan"`
	Kelas       []SianidaKelas   `json:"kelas"`
	Siswa       []SianidaSiswa   `json:"siswa"`
}

// ===== Request & response endpoint ujian-back =====

// KonfirmasiHapus harus dikirim persis di field konfirmasi untuk menjalankan sinkronisasi sungguhan.
const KonfirmasiHapus = "HAPUS SEMUA DATA SISWA"

type SinkronRequest struct {
	// true = pratinjau saja (tidak ada data yang diubah). false = jalankan sinkronisasi sungguhan.
	DryRun bool `json:"dry_run" example:"true"`
	// Wajib persis "HAPUS SEMUA DATA SISWA" jika dry_run false. Diabaikan saat dry_run true.
	Konfirmasi string `json:"konfirmasi" example:"HAPUS SEMUA DATA SISWA"`
}

// JumlahData: jumlah baris per tabel yang dihapus permanen (pada pratinjau: yang AKAN dihapus).
type JumlahData struct {
	Peserta     int64 `json:"peserta" example:"857"`
	Kelas       int64 `json:"kelas" example:"25"`
	Jurusan     int64 `json:"jurusan" example:"5"`
	Nilai       int64 `json:"nilai" example:"3673"`
	Jawaban     int64 `json:"jawaban" example:"199150"`
	JadwalKelas int64 `json:"jadwal_kelas" example:"242"`
}

// JumlahTambah: jumlah data dari sianida yang dimasukkan (pada pratinjau: yang AKAN dimasukkan).
type JumlahTambah struct {
	Jurusan int `json:"jurusan" example:"5"`
	Kelas   int `json:"kelas" example:"36"`
	Peserta int `json:"peserta" example:"1276"`
}

// SiswaBelumPunyaAkun: siswa yang belum aktivasi akun sianida. Tetap disinkronkan sebagai peserta
// dengan username sementara (NISN, atau NIS jika NISN kosong). Siswa baru bisa login ujian setelah
// aktivasi akun sianida; jika username sianida-nya berbeda dari username sementara, perlu sinkron ulang.
type SiswaBelumPunyaAkun struct {
	NISN      string `json:"nisn" example:"0104361114"`
	Nama      string `json:"nama" example:"ALISYA NOVENA PUTRI MARGIONO"`
	NamaKelas string `json:"nama_kelas" example:"X AKL 1"`
	// Username sementara yang dipakai di aplikasi ujian
	Username string `json:"username" example:"0104361114"`
}

// SiswaDilewati: siswa sianida yang tidak dimasukkan sebagai peserta, beserta alasannya.
type SiswaDilewati struct {
	NISN   string `json:"nisn" example:"0104361114"`
	Nama   string `json:"nama" example:"ALISYA NOVENA PUTRI MARGIONO"`
	Alasan string `json:"alasan" example:"belum aktivasi akun sianida (tidak punya username)"`
}

type SinkronResponse struct {
	// true jika ini hasil pratinjau (tidak ada data yang diubah)
	DryRun bool `json:"dry_run" example:"true"`
	// Semester aktif di sianida yang datanya dipakai
	Semester SianidaSemester `json:"semester"`
	// Jumlah data yang dihapus permanen (pratinjau: yang akan dihapus)
	Dihapus JumlahData `json:"dihapus"`
	// Jumlah data yang dimasukkan dari sianida (pratinjau: yang akan dimasukkan)
	Ditambahkan JumlahTambah `json:"ditambahkan"`
	// Siswa yang belum punya akun sianida tetapi TETAP disinkronkan (username sementara). Selalu array, bisa kosong.
	BelumPunyaAkun []SiswaBelumPunyaAkun `json:"belum_punya_akun"`
	// Siswa yang tidak bisa dimasukkan (username dobel, kelas tidak dikenal, NISN/NIS kosong). Selalu array, bisa kosong.
	Dilewati []SiswaDilewati `json:"dilewati"`
}
