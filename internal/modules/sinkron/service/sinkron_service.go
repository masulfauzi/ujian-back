package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"backend/configs"
	jurusanmodel "backend/internal/modules/jurusan/model"
	kelasmodel "backend/internal/modules/kelas/model"
	pesertamodel "backend/internal/modules/peserta/model"
	"backend/internal/modules/sinkron/dto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	// ErrBelumDikonfigurasi: SIANIDA_SYNC_SECRET kosong.
	ErrBelumDikonfigurasi = errors.New("Sinkronisasi belum dikonfigurasi (SIANIDA_SYNC_SECRET kosong)")
	// ErrSianida: sianida tidak bisa dihubungi atau membalas dengan data tidak valid (controller -> 502).
	ErrSianida = errors.New("gagal mengambil data dari sianida")
	// ErrKonfirmasi: sinkronisasi sungguhan tanpa teks konfirmasi yang benar (controller -> 400).
	ErrKonfirmasi = fmt.Errorf("konfirmasi tidak sesuai: kirim konfirmasi \"%s\" untuk menjalankan sinkronisasi", dto.KonfirmasiHapus)
	// ErrUjianBerlangsung: masih ada sesi ujian aktif (controller -> 409).
	ErrUjianBerlangsung = errors.New("masih ada ujian yang sedang berlangsung, sinkronisasi dibatalkan")
)

// Sesi dianggap masih berlangsung jika belum selesai dan ada aktivitas dalam rentang ini.
const batasAktivitasUjian = "2 hours"

// Tabel yang dikosongkan saat sinkronisasi (hapus permanen). Urutan: anak dulu.
var tabelDireset = []string{"jawaban", "nilai", "jadwal_kelas", "peserta", "kelas", "jurusan"}

type SinkronService interface {
	SinkronSiswa(req *dto.SinkronRequest) (*dto.SinkronResponse, error)
	SinkronBankSoal(req *dto.SinkronBankSoalRequest) (*dto.SinkronBankSoalResponse, error)
	DaftarBankSoalSianida() (*dto.DaftarBankSoalSianidaResponse, error)
	SinkronSatuBankSoal(idSianida string, req *dto.SinkronSatuBankSoalRequest) (*dto.SinkronSatuBankSoalResponse, error)
}

type sinkronService struct {
	db *gorm.DB
}

func NewSinkronService(db *gorm.DB) SinkronService {
	return &sinkronService{db: db}
}

// SinkronSiswa menarik data siswa aktif dari sianida lalu MENGGANTI seluruh data jurusan, kelas, dan
// peserta. Nilai, jawaban, dan jadwal_kelas ikut dihapus permanen (reset awal tahun ajaran).
// Dengan dry_run hanya mengembalikan ringkasan tanpa mengubah data.
func (s *sinkronService) SinkronSiswa(req *dto.SinkronRequest) (*dto.SinkronResponse, error) {
	if !req.DryRun && req.Konfirmasi != dto.KonfirmasiHapus {
		return nil, ErrKonfirmasi
	}

	// 1. Ambil & susun data baru lebih dulu. Jika gagal, tidak ada data yang dihapus.
	data, err := s.fetchSianida()
	if err != nil {
		return nil, err
	}
	jurusan, kelas, peserta, belumPunyaAkun, dilewati := bangunData(data)

	// 2. Hitung data yang akan dihapus.
	jumlah, err := s.hitungData()
	if err != nil {
		return nil, err
	}

	resp := &dto.SinkronResponse{
		DryRun:   req.DryRun,
		Semester: data.Semester,
		Dihapus:  *jumlah,
		Ditambahkan: dto.JumlahTambah{
			Jurusan: len(jurusan),
			Kelas:   len(kelas),
			Peserta: len(peserta),
		},
		BelumPunyaAkun: belumPunyaAkun,
		Dilewati:       dilewati,
	}
	if req.DryRun {
		return resp, nil
	}

	// 3. Jangan reset saat ada ujian berjalan.
	if err := s.cekUjianBerlangsung(); err != nil {
		return nil, err
	}

	// 4. Hapus permanen lalu isi ulang dalam satu transaksi; gagal = rollback, data lama utuh.
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("TRUNCATE TABLE " + strings.Join(tabelDireset, ", ")).Error; err != nil {
			return err
		}
		if len(jurusan) > 0 {
			if err := tx.CreateInBatches(jurusan, 500).Error; err != nil {
				return fmt.Errorf("gagal menyimpan jurusan: %w", err)
			}
		}
		if len(kelas) > 0 {
			if err := tx.CreateInBatches(kelas, 500).Error; err != nil {
				return fmt.Errorf("gagal menyimpan kelas: %w", err)
			}
		}
		if len(peserta) > 0 {
			if err := tx.CreateInBatches(peserta, 500).Error; err != nil {
				return fmt.Errorf("gagal menyimpan peserta: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	log.Printf("Sinkron siswa: semester %s, dihapus %+v, ditambahkan %+v, belum punya akun %d, dilewati %d",
		data.Semester.Semester, *jumlah, resp.Ditambahkan, len(belumPunyaAkun), len(dilewati))
	return resp, nil
}

// cekUjianBerlangsung menolak reset data saat masih ada sesi ujian aktif
// (aktivitas_terakhir disimpan sebagai wall-clock WIB).
func (s *sinkronService) cekUjianBerlangsung() error {
	var aktif int64
	if err := s.db.Table("nilai").
		Where("wkt_selesai IS NULL AND aktivitas_terakhir >= (now() AT TIME ZONE 'Asia/Jakarta') - interval '" + batasAktivitasUjian + "'").
		Count(&aktif).Error; err != nil {
		return err
	}
	if aktif > 0 {
		return fmt.Errorf("%w (%d sesi aktif dalam 2 jam terakhir)", ErrUjianBerlangsung, aktif)
	}
	return nil
}

func (s *sinkronService) fetchSianida() (*dto.SianidaSiswaResponse, error) {
	var data dto.SianidaSiswaResponse
	if err := ambilDariSianida(configs.GetSyncConfig().URL, &data); err != nil {
		return nil, err
	}
	if len(data.Siswa) == 0 {
		// Jangan mengosongkan seluruh data ujian karena response kosong.
		return nil, fmt.Errorf("%w: sianida tidak mengembalikan data siswa", ErrSianida)
	}
	return &data, nil
}

// ambilDariSianida memanggil endpoint sinkron sianida (header X-Ujian-Secret) dan men-decode JSON ke out.
func ambilDariSianida(url string, out interface{}) error {
	cfg := configs.GetSyncConfig()
	if cfg.Secret == "" {
		return ErrBelumDikonfigurasi
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Ujian-Secret", cfg.Secret)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Sinkron: gagal menghubungi sianida (%s): %v", url, err)
		return fmt.Errorf("%w: sianida tidak dapat dihubungi", ErrSianida)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Sinkron: sianida (%s) membalas status %d", url, resp.StatusCode)
		pesan := fmt.Sprintf("sianida membalas status %d", resp.StatusCode)
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			pesan += " (secret tidak cocok)"
		case http.StatusNotFound:
			pesan += " (semester aktif tidak ditemukan atau endpoint belum tersedia)"
		case http.StatusTooManyRequests:
			pesan += " (terlalu sering, coba lagi 1 menit)"
		}
		return fmt.Errorf("%w: %s", ErrSianida, pesan)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%w: format data tidak valid", ErrSianida)
	}
	return nil
}

func (s *sinkronService) hitungData() (*dto.JumlahData, error) {
	var j dto.JumlahData
	targets := []struct {
		tabel string
		dest  *int64
	}{
		{"peserta", &j.Peserta}, {"kelas", &j.Kelas}, {"jurusan", &j.Jurusan},
		{"nilai", &j.Nilai}, {"jawaban", &j.Jawaban}, {"jadwal_kelas", &j.JadwalKelas},
	}
	for _, t := range targets {
		// Termasuk baris soft-deleted, karena TRUNCATE ikut menghapusnya.
		if err := s.db.Table(t.tabel).Count(t.dest).Error; err != nil {
			return nil, err
		}
	}
	return &j, nil
}

// idStabil memakai UUID dari sianida agar ID sama di setiap sinkronisasi; jika tidak valid, buat baru.
func idStabil(id string) string {
	if parsed, err := uuid.Parse(strings.TrimSpace(id)); err == nil {
		return parsed.String()
	}
	return uuid.NewString()
}

// bangunData mengubah response sianida menjadi model jurusan, kelas, dan peserta ujian.
func bangunData(data *dto.SianidaSiswaResponse) ([]jurusanmodel.Jurusan, []kelasmodel.Kelas, []pesertamodel.Peserta, []dto.SiswaBelumPunyaAkun, []dto.SiswaDilewati) {
	jurusanID := map[string]string{} // id sianida -> id ujian
	namaJurusan := map[string]bool{} // nama_jurusan unik (unique index, case-insensitive dicek di sini)
	var jurusan []jurusanmodel.Jurusan
	for _, j := range data.Jurusan {
		nama := strings.TrimSpace(j.NamaJurusan)
		if nama == "" || namaJurusan[strings.ToLower(nama)] {
			continue
		}
		namaJurusan[strings.ToLower(nama)] = true
		id := idStabil(j.ID)
		jurusanID[j.ID] = id
		jurusan = append(jurusan, jurusanmodel.Jurusan{ID: id, NamaJurusan: nama})
	}

	kelasID := map[string]string{}
	var kelas []kelasmodel.Kelas
	for _, k := range data.Kelas {
		idJurusan, ok := jurusanID[k.IDJurusan]
		if !ok || strings.TrimSpace(k.NamaKelas) == "" {
			continue
		}
		id := idStabil(k.ID)
		kelasID[k.ID] = id
		kelas = append(kelas, kelasmodel.Kelas{
			ID:        id,
			IDJurusan: idJurusan,
			NamaKelas: strings.TrimSpace(k.NamaKelas),
			Tingkat:   strings.TrimSpace(k.Tingkat),
		})
	}

	kelasNama := map[string]string{} // id sianida -> nama kelas (untuk laporan)
	for _, k := range data.Kelas {
		kelasNama[k.ID] = strings.TrimSpace(k.NamaKelas)
	}

	usernameDipakai := map[string]bool{}
	var peserta []pesertamodel.Peserta
	belumPunyaAkun := []dto.SiswaBelumPunyaAkun{}
	dilewati := []dto.SiswaDilewati{}

	tambah := func(sw dto.SianidaSiswa, username string) bool {
		lewati := func(alasan string) {
			dilewati = append(dilewati, dto.SiswaDilewati{NISN: sw.NISN, Nama: sw.Nama, Alasan: alasan})
		}
		if usernameDipakai[username] {
			lewati("username dipakai siswa lain: " + username)
			return false
		}
		idKelas, ok := kelasID[sw.IDKelas]
		if !ok {
			lewati("kelas tidak ditemukan di data sianida")
			return false
		}
		usernameDipakai[username] = true
		peserta = append(peserta, pesertamodel.Peserta{
			ID:       idStabil(sw.ID),
			Nama:     strings.TrimSpace(sw.Nama),
			IDKelas:  idKelas,
			Username: username,
			Password: "", // login peserta selalu divalidasi ke sianida
		})
		return true
	}

	// Putaran 1: siswa yang sudah punya akun sianida, agar username asli selalu diprioritaskan.
	var tanpaAkun []dto.SianidaSiswa
	for _, sw := range data.Siswa {
		if sw.Username == nil || strings.TrimSpace(*sw.Username) == "" {
			tanpaAkun = append(tanpaAkun, sw)
			continue
		}
		tambah(sw, strings.TrimSpace(*sw.Username))
	}

	// Putaran 2: siswa yang belum aktivasi akun tetap dimasukkan (wajib ikut ujian) dengan username
	// sementara NISN (atau NIS). Hampir semua siswa memakai NISN sebagai username sianida, sehingga
	// setelah aktivasi dengan NISN siswa langsung bisa login tanpa sinkron ulang.
	for _, sw := range tanpaAkun {
		username := strings.TrimSpace(sw.NISN)
		if username == "" {
			username = strings.TrimSpace(sw.NIS)
		}
		if username == "" {
			dilewati = append(dilewati, dto.SiswaDilewati{NISN: sw.NISN, Nama: sw.Nama,
				Alasan: "belum punya akun sianida dan NISN/NIS kosong"})
			continue
		}
		if tambah(sw, username) {
			belumPunyaAkun = append(belumPunyaAkun, dto.SiswaBelumPunyaAkun{
				NISN:      sw.NISN,
				Nama:      sw.Nama,
				NamaKelas: kelasNama[sw.IDKelas],
				Username:  username,
			})
		}
	}

	return jurusan, kelas, peserta, belumPunyaAkun, dilewati
}
