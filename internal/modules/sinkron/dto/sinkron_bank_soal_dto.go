package dto

// ===== Response dari sianida: GET /api/ujian/bank-soal =====

type SianidaSoal struct {
	ID         string `json:"id"`
	NoSoal     int    `json:"no_soal"`
	Jenis      string `json:"jenis"`
	Soal       string `json:"soal"`
	OpsiA      string `json:"opsi_a"`
	OpsiB      string `json:"opsi_b"`
	OpsiC      string `json:"opsi_c"`
	OpsiD      string `json:"opsi_d"`
	OpsiE      string `json:"opsi_e"`
	Kunci      string `json:"kunci"`
	GambarSoal string `json:"gambar_soal"`
	GambarA    string `json:"gambar_a"`
	GambarB    string `json:"gambar_b"`
	GambarC    string `json:"gambar_c"`
	GambarD    string `json:"gambar_d"`
	GambarE    string `json:"gambar_e"`
}

type SianidaBankSoal struct {
	ID           string        `json:"id"`
	NamaBankSoal string        `json:"nama_bank_soal"`
	Status       string        `json:"status"`
	Deskripsi    string        `json:"deskripsi"`
	IDMapel      *string       `json:"id_mapel"`
	NamaMapel    *string       `json:"nama_mapel"`
	Tingkat      *string       `json:"tingkat"`
	NamaJurusan  *string       `json:"nama_jurusan"`
	NamaGuru     *string       `json:"nama_guru"`
	JumlahSoal   int           `json:"jumlah_soal"`
	Soal         []SianidaSoal `json:"soal"`
}

type SianidaBankSoalResponse struct {
	Semester    SianidaSemester   `json:"semester"`
	GeneratedAt string            `json:"generated_at"`
	TotalBank   int               `json:"total_bank"`
	TotalSoal   int               `json:"total_soal"`
	BankSoal    []SianidaBankSoal `json:"bank_soal"`
}

// ===== Request & response endpoint ujian-back =====

// KonfirmasiHapusBankSoal harus dikirim persis di field konfirmasi untuk menjalankan sinkron bank soal.
const KonfirmasiHapusBankSoal = "HAPUS SEMUA BANK SOAL"

// SinkronBankSoalRequest: sama seperti sinkron siswa, dengan teks konfirmasi berbeda.
type SinkronBankSoalRequest struct {
	// true = pratinjau saja (tidak ada data yang diubah, gambar belum diunduh). false = jalankan sungguhan.
	DryRun bool `json:"dry_run" example:"true"`
	// Wajib persis "HAPUS SEMUA BANK SOAL" jika dry_run false. Diabaikan saat dry_run true.
	Konfirmasi string `json:"konfirmasi" example:"HAPUS SEMUA BANK SOAL"`
}

// JumlahHapusBankSoal: jumlah baris per tabel yang dihapus permanen (pada pratinjau: yang AKAN dihapus).
type JumlahHapusBankSoal struct {
	BankSoal    int64 `json:"bank_soal" example:"42"`
	Soal        int64 `json:"soal" example:"2011"`
	Jadwal      int64 `json:"jadwal" example:"55"`
	Section     int64 `json:"section" example:"36"`
	JadwalKelas int64 `json:"jadwal_kelas" example:"0"`
	Nilai       int64 `json:"nilai" example:"0"`
	Jawaban     int64 `json:"jawaban" example:"0"`
}

// JumlahTambahBankSoal: jumlah data dari sianida yang dimasukkan (pada pratinjau: yang AKAN dimasukkan).
type JumlahTambahBankSoal struct {
	BankSoal int `json:"bank_soal" example:"40"`
	Soal     int `json:"soal" example:"1650"`
	// Mapel yang belum ada di aplikasi ujian dan dibuat otomatis
	MapelBaru int `json:"mapel_baru" example:"1"`
	// Jumlah file gambar yang diunduh ke MinIO (pratinjau: yang akan diunduh)
	Gambar int `json:"gambar" example:"120"`
}

// BankSoalRingkas: identitas bank soal untuk daftar peringatan.
type BankSoalRingkas struct {
	NamaBankSoal string `json:"nama_bank_soal" example:"PAS Bahasa Indonesia X"`
	Status       string `json:"status" example:"draft"`
	NamaGuru     string `json:"nama_guru" example:"Budi Santoso, S.Pd."`
}

// NamaBankDiubah: nama bank soal dobel diberi akhiran agar unik.
type NamaBankDiubah struct {
	NamaAsli string `json:"nama_asli" example:"PAS Bahasa Indonesia X"`
	NamaBaru string `json:"nama_baru" example:"PAS Bahasa Indonesia X - Budi Santoso, S.Pd."`
}

// SoalDilewati: soal yang tidak dimasukkan karena datanya tidak valid (umumnya di bank draft).
type SoalDilewati struct {
	NamaBankSoal string `json:"nama_bank_soal" example:"PAS Bahasa Indonesia X"`
	NoSoal       int    `json:"no_soal" example:"12"`
	Alasan       string `json:"alasan" example:"kunci soal pg harus 1 huruf A-E"`
}

// GambarGagal: gambar yang gagal diunduh dari sianida; soal tetap dimasukkan tanpa gambar tersebut.
type GambarGagal struct {
	NamaBankSoal string `json:"nama_bank_soal" example:"PAS Bahasa Indonesia X"`
	NoSoal       int    `json:"no_soal" example:"3"`
	File         string `json:"file" example:"2026/11/soal_1732345678_Ab12Cd.png"`
}

// PeringatanBankSoal: hal yang perlu diperhatikan admin. Semua field selalu array (bisa kosong).
type PeringatanBankSoal struct {
	// Nama mapel dari sianida yang belum ada di aplikasi ujian, dibuat otomatis
	MapelBaru []string `json:"mapel_baru"`
	// Nama bank soal yang diubah karena dobel
	NamaBankDiubah []NamaBankDiubah `json:"nama_bank_diubah"`
	// Bank soal tanpa soal valid (tetap dimasukkan)
	BankKosong []BankSoalRingkas `json:"bank_kosong"`
	// Soal yang tidak dimasukkan karena tidak valid
	SoalDilewati []SoalDilewati `json:"soal_dilewati"`
	// Gambar yang gagal diunduh (hanya terisi saat sinkron sungguhan)
	GambarGagal []GambarGagal `json:"gambar_gagal"`
}

type SinkronBankSoalResponse struct {
	// true jika ini hasil pratinjau (tidak ada data yang diubah)
	DryRun bool `json:"dry_run" example:"true"`
	// Semester aktif di sianida yang datanya dipakai
	Semester SianidaSemester `json:"semester"`
	// Jumlah data yang dihapus permanen (pratinjau: yang akan dihapus)
	Dihapus JumlahHapusBankSoal `json:"dihapus"`
	// Jumlah data yang dimasukkan dari sianida (pratinjau: yang akan dimasukkan)
	Ditambahkan JumlahTambahBankSoal `json:"ditambahkan"`
	Peringatan  PeringatanBankSoal   `json:"peringatan"`
}

// ===== Sinkron per bank soal =====

// SianidaBankSoalDetailResponse: response sianida GET /api/ujian/bank-soal/{id}.
type SianidaBankSoalDetailResponse struct {
	Semester    SianidaSemester `json:"semester"`
	GeneratedAt string          `json:"generated_at"`
	BankSoal    SianidaBankSoal `json:"bank_soal"`
}

// KonfirmasiSinkronBankSoal harus dikirim persis di field konfirmasi untuk menjalankan sinkron satu bank soal.
const KonfirmasiSinkronBankSoal = "SINKRON BANK SOAL"

// SinkronSatuBankSoalRequest: pratinjau / jalankan sinkron satu bank soal.
type SinkronSatuBankSoalRequest struct {
	// true = pratinjau saja (tidak ada data yang diubah, gambar belum diunduh). false = jalankan sungguhan.
	DryRun bool `json:"dry_run" example:"true"`
	// Wajib persis "SINKRON BANK SOAL" jika dry_run false. Diabaikan saat dry_run true.
	Konfirmasi string `json:"konfirmasi" example:"SINKRON BANK SOAL"`
}

// BankSoalSianidaItem: satu baris daftar bank soal sianida, beserta keadaannya di aplikasi ujian.
type BankSoalSianidaItem struct {
	// ID bank soal di sianida (dipakai sebagai :id di POST /sinkron/bank-soal/{id})
	ID           string `json:"id" example:"9a3c1e2f-4b5d-4e6f-8a9b-0c1d2e3f4a5b"`
	NamaBankSoal string `json:"nama_bank_soal" example:"PAS Bahasa Indonesia Kelas X Semester Ganjil_2026/2027"`
	// Status di sianida: draft / final
	Status    string `json:"status" example:"final" enums:"draft,final"`
	NamaMapel string `json:"nama_mapel" example:"Bahasa Indonesia"`
	Tingkat   string `json:"tingkat" example:"X"`
	// Kosong jika bank berlaku untuk semua jurusan
	NamaJurusan string `json:"nama_jurusan" example:""`
	NamaGuru    string `json:"nama_guru" example:"ANA MATHOFANI"`
	// Jumlah soal di sianida
	JumlahSoal int `json:"jumlah_soal" example:"40"`
	// true jika bank ini sudah pernah disinkron ke aplikasi ujian (ID sama)
	SudahAda bool `json:"sudah_ada" example:"true"`
	// Jumlah soal bank ini di aplikasi ujian saat ini (0 jika belum ada)
	JumlahSoalUjian int `json:"jumlah_soal_ujian" example:"38"`
	// Jumlah jadwal di aplikasi ujian yang memakai bank ini
	JumlahJadwal int `json:"jumlah_jadwal" example:"1"`
	// true jika jadwal yang memakai bank ini sudah ada siswa yang mulai ujian (sinkron ulang akan ditolak)
	SudahDipakaiUjian bool `json:"sudah_dipakai_ujian" example:"false"`
}

type DaftarBankSoalSianidaResponse struct {
	Semester SianidaSemester       `json:"semester"`
	BankSoal []BankSoalSianidaItem `json:"bank_soal"`
}

type JadwalTerdampak struct {
	ID        string `json:"id" example:"5f2c7a1e-8b3d-4c6a-9e21-0d4b7f9a1c33"`
	NamaUjian string `json:"nama_ujian" example:"PAS Bahasa Indonesia X"`
}

// JumlahSoalSebelumSesudah: jumlah soal bank di aplikasi ujian sebelum dan sesudah sinkron.
type JumlahSoalSebelumSesudah struct {
	Sebelum int64 `json:"sebelum" example:"38"`
	Sesudah int   `json:"sesudah" example:"40"`
}

type SinkronSatuBankSoalResponse struct {
	DryRun bool `json:"dry_run" example:"true"`
	// "tambah" jika bank belum ada di ujian, "perbarui" jika sudah ada (soalnya diganti)
	Aksi     string          `json:"aksi" example:"perbarui" enums:"tambah,perbarui"`
	BankSoal BankSoalRingkas `json:"bank_soal"`
	// Nama bank di aplikasi ujian (bisa diberi akhiran jika namanya dobel dengan bank lain)
	NamaDiUjian string                   `json:"nama_di_ujian" example:"PAS Bahasa Indonesia Kelas X Semester Ganjil_2026/2027"`
	Soal        JumlahSoalSebelumSesudah `json:"soal"`
	// Jumlah gambar yang diunduh ke MinIO (pratinjau: yang akan diunduh)
	Gambar int `json:"gambar" example:"12"`
	// Jadwal yang memakai bank ini; tetap ada setelah sinkron
	JadwalTerdampak []JadwalTerdampak `json:"jadwal_terdampak"`
	// Jumlah section jadwal terdampak yang dihapus karena jumlah soal berubah (harus diatur ulang)
	SectionDihapus int64              `json:"section_dihapus" example:"0"`
	Peringatan     PeringatanBankSoal `json:"peringatan"`
}
