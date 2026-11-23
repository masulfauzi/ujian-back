package service

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"backend/configs"
	banksoalmodel "backend/internal/modules/bank_soal/model"
	"backend/internal/modules/sinkron/dto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	// ErrIDBankTidakValid: :id bukan UUID (controller -> 400).
	ErrIDBankTidakValid = errors.New("ID bank soal tidak valid")
	// ErrBankTidakDitemukan: sianida membalas 404 untuk bank tersebut (controller -> 404).
	ErrBankTidakDitemukan = errors.New("bank soal tidak ditemukan di sianida")
	// ErrBankSudahDipakai: jadwal yang memakai bank sudah ada siswa yang mulai ujian (controller -> 409).
	ErrBankSudahDipakai = errors.New("bank soal sudah dipakai ujian, sinkron ulang dibatalkan agar nilai siswa tidak rusak")
	// ErrKonfirmasiSatuBank: sinkron satu bank sungguhan tanpa teks konfirmasi yang benar (controller -> 400).
	ErrKonfirmasiSatuBank = fmt.Errorf("konfirmasi tidak sesuai: kirim konfirmasi \"%s\" untuk menjalankan sinkronisasi", dto.KonfirmasiSinkronBankSoal)
)

const (
	aksiTambah   = "tambah"
	aksiPerbarui = "perbarui"
)

// DaftarBankSoalSianida mengambil daftar ringkas bank soal semester aktif dari sianida (tanpa isi soal),
// lalu melengkapinya dengan keadaan bank tersebut di aplikasi ujian.
func (s *sinkronService) DaftarBankSoalSianida() (*dto.DaftarBankSoalSianidaResponse, error) {
	var data dto.SianidaBankSoalResponse
	if err := ambilDariSianida(configs.GetSyncConfig().BankSoalURL+"?tanpa_soal=1", &data); err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(data.BankSoal))
	for _, b := range data.BankSoal {
		if _, err := uuid.Parse(b.ID); err == nil {
			ids = append(ids, b.ID)
		}
	}

	// Keadaan di ujian dalam satu query: jumlah soal, jumlah jadwal, dan apakah sudah ada nilai.
	type keadaan struct {
		ID           string `gorm:"column:id"`
		JumlahSoal   int    `gorm:"column:jumlah_soal"`
		JumlahJadwal int    `gorm:"column:jumlah_jadwal"`
		AdaNilai     bool   `gorm:"column:ada_nilai"`
	}
	var rows []keadaan
	if len(ids) > 0 {
		if err := s.db.Raw(`
			SELECT b.id::text AS id,
				(SELECT COUNT(*) FROM soal q WHERE q.id_bank_soal = b.id AND q.deleted_at IS NULL) AS jumlah_soal,
				(SELECT COUNT(*) FROM jadwal j WHERE j.id_bank_soal = b.id AND j.deleted_at IS NULL) AS jumlah_jadwal,
				EXISTS (SELECT 1 FROM nilai n JOIN jadwal j ON j.id = n.id_jadwal
					WHERE j.id_bank_soal = b.id AND j.deleted_at IS NULL AND n.deleted_at IS NULL) AS ada_nilai
			FROM bank_soal b
			WHERE b.id::text IN ? AND b.deleted_at IS NULL`, ids).Scan(&rows).Error; err != nil {
			return nil, err
		}
	}
	diUjian := map[string]keadaan{}
	for _, r := range rows {
		diUjian[r.ID] = r
	}

	items := make([]dto.BankSoalSianidaItem, 0, len(data.BankSoal))
	for _, b := range data.BankSoal {
		k, ada := diUjian[strings.ToLower(b.ID)]
		items = append(items, dto.BankSoalSianidaItem{
			ID:                b.ID,
			NamaBankSoal:      b.NamaBankSoal,
			Status:            b.Status,
			NamaMapel:         strPtr(b.NamaMapel),
			Tingkat:           strPtr(b.Tingkat),
			NamaJurusan:       strPtr(b.NamaJurusan),
			NamaGuru:          strPtr(b.NamaGuru),
			JumlahSoal:        b.JumlahSoal,
			SudahAda:          ada,
			JumlahSoalUjian:   k.JumlahSoal,
			JumlahJadwal:      k.JumlahJadwal,
			SudahDipakaiUjian: k.AdaNilai,
		})
	}

	return &dto.DaftarBankSoalSianidaResponse{Semester: data.Semester, BankSoal: items}, nil
}

// SinkronSatuBankSoal menarik satu bank soal dari sianida lalu menambahkannya (jika belum ada) atau
// memperbaruinya (soal diganti) tanpa menyentuh bank soal lain. Jadwal yang memakai bank ini tetap ada;
// ditolak jika jadwal tersebut sudah ada siswa yang mulai ujian. Jika jumlah soal berubah, section
// jadwal tersebut dihapus karena pembagiannya tidak lagi cocok.
func (s *sinkronService) SinkronSatuBankSoal(idSianida string, req *dto.SinkronSatuBankSoalRequest) (*dto.SinkronSatuBankSoalResponse, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(idSianida))
	if err != nil {
		return nil, ErrIDBankTidakValid
	}
	id := parsed.String()
	if !req.DryRun && req.Konfirmasi != dto.KonfirmasiSinkronBankSoal {
		return nil, ErrKonfirmasiSatuBank
	}

	// 1. Keadaan bank di ujian.
	var lama banksoalmodel.BankSoal
	ada := true
	if err := s.db.Where("id = ?", id).First(&lama).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		ada = false
	}

	var soalSebelum int64
	if err := s.db.Table("soal").Where("id_bank_soal = ? AND deleted_at IS NULL", id).Count(&soalSebelum).Error; err != nil {
		return nil, err
	}

	jadwal := []dto.JadwalTerdampak{}
	if err := s.db.Table("jadwal").Select("id::text AS id, nama_ujian").
		Where("id_bank_soal = ? AND deleted_at IS NULL", id).Order("nama_ujian").Scan(&jadwal).Error; err != nil {
		return nil, err
	}
	idJadwal := make([]string, len(jadwal))
	for i, j := range jadwal {
		idJadwal[i] = j.ID
	}

	// 2. Lindungi nilai siswa: tolak jika jadwal bank ini sudah dipakai ujian. Dicek sebelum menghubungi
	// sianida (juga saat pratinjau) agar admin langsung tahu.
	if len(idJadwal) > 0 {
		var namaDipakai []string
		if err := s.db.Table("jadwal").Select("DISTINCT jadwal.nama_ujian").
			Joins("JOIN nilai ON nilai.id_jadwal = jadwal.id AND nilai.deleted_at IS NULL").
			Where("jadwal.id IN ?", idJadwal).Pluck("jadwal.nama_ujian", &namaDipakai).Error; err != nil {
			return nil, err
		}
		if len(namaDipakai) > 0 {
			return nil, fmt.Errorf("%w (jadwal: %s)", ErrBankSudahDipakai, strings.Join(namaDipakai, ", "))
		}
	}

	// 3. Ambil bank dari sianida.
	var data dto.SianidaBankSoalDetailResponse
	if err := ambilDariSianida(configs.GetSyncConfig().BankSoalURL+"/"+id, &data); err != nil {
		if strings.Contains(err.Error(), "status 404") {
			return nil, ErrBankTidakDitemukan
		}
		return nil, err
	}
	if !strings.EqualFold(data.BankSoal.ID, id) {
		return nil, fmt.Errorf("%w: ID bank dari sianida tidak sesuai permintaan", ErrSianida)
	}

	// 4. Bangun data; nama bank harus unik terhadap bank lain di ujian.
	var namaLain []string
	if err := s.db.Table("bank_soal").Where("id <> ?", id).Pluck("LOWER(nama_bank_soal)", &namaLain).Error; err != nil {
		return nil, err
	}
	namaTerpakai := make(map[string]bool, len(namaLain))
	for _, n := range namaLain {
		namaTerpakai[n] = true
	}
	hasil, err := s.bangunDariSianida([]dto.SianidaBankSoal{data.BankSoal}, namaTerpakai)
	if err != nil {
		return nil, err
	}
	bank := hasil.bankSoal[0]

	// 5. Section jadwal terdampak hanya dihapus jika jumlah soal berubah.
	var sectionDihapus int64
	jumlahBerubah := int64(len(hasil.soal)) != soalSebelum
	if jumlahBerubah && len(idJadwal) > 0 {
		if err := s.db.Table("section").Where("id_jadwal IN ? AND deleted_at IS NULL", idJadwal).Count(&sectionDihapus).Error; err != nil {
			return nil, err
		}
	}

	aksi := aksiTambah
	if ada {
		aksi = aksiPerbarui
	}
	resp := &dto.SinkronSatuBankSoalResponse{
		DryRun: req.DryRun,
		Aksi:   aksi,
		BankSoal: dto.BankSoalRingkas{
			NamaBankSoal: data.BankSoal.NamaBankSoal,
			Status:       data.BankSoal.Status,
			NamaGuru:     strPtr(data.BankSoal.NamaGuru),
		},
		NamaDiUjian:     bank.NamaBankSoal,
		Soal:            dto.JumlahSoalSebelumSesudah{Sebelum: soalSebelum, Sesudah: len(hasil.soal)},
		Gambar:          len(hasil.gambar),
		JadwalTerdampak: jadwal,
		SectionDihapus:  sectionDihapus,
		Peringatan:      hasil.peringatan,
	}
	if req.DryRun {
		return resp, nil
	}

	// 6. Unduh gambar sebelum transaksi.
	resp.Peringatan.GambarGagal = unduhGambar(hasil.gambar)
	resp.Gambar = len(hasil.gambar) - len(resp.Peringatan.GambarGagal)

	// 7. Ganti soal bank ini dalam satu transaksi; bank & jadwal lain tidak disentuh.
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if len(hasil.mapelBaru) > 0 {
			if err := tx.CreateInBatches(hasil.mapelBaru, 500).Error; err != nil {
				return fmt.Errorf("gagal menyimpan mapel: %w", err)
			}
		}
		// Termasuk soal soft-deleted, agar ID soal dari sianida bisa dipakai lagi.
		if err := tx.Exec("DELETE FROM soal WHERE id_bank_soal = ?", id).Error; err != nil {
			return err
		}
		if sectionDihapus > 0 {
			if err := tx.Exec("DELETE FROM section WHERE id_jadwal IN ?", idJadwal).Error; err != nil {
				return err
			}
		}
		if ada {
			if err := tx.Model(&banksoalmodel.BankSoal{}).Where("id = ?", id).Updates(map[string]interface{}{
				"nama_bank_soal": bank.NamaBankSoal,
				"id_mapel":       bank.IdMapel,
				"jml_soal":       bank.JmlSoal,
				"deskripsi":      bank.Deskripsi,
				"deleted_at":     nil,
			}).Error; err != nil {
				return fmt.Errorf("gagal memperbarui bank soal: %w", err)
			}
		} else if err := tx.Create(&bank).Error; err != nil {
			return fmt.Errorf("gagal menyimpan bank soal: %w", err)
		}
		if len(hasil.soal) > 0 {
			if err := tx.CreateInBatches(hasil.soal, 500).Error; err != nil {
				return fmt.Errorf("gagal menyimpan soal: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	log.Printf("Sinkron 1 bank soal: %s %q, soal %d -> %d, gambar %d (gagal %d), section dihapus %d",
		aksi, bank.NamaBankSoal, soalSebelum, len(hasil.soal), resp.Gambar, len(resp.Peringatan.GambarGagal), sectionDihapus)
	return resp, nil
}
