package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"

	"backend/configs"
	"backend/internal/config"
	banksoalmodel "backend/internal/modules/bank_soal/model"
	mapelmodel "backend/internal/modules/mapel/model"
	"backend/internal/modules/sinkron/dto"
	soalmodel "backend/internal/modules/soal/model"
	"backend/internal/storage"
	"backend/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ErrKonfirmasiBankSoal: sinkron bank soal sungguhan tanpa teks konfirmasi yang benar (controller -> 400).
var ErrKonfirmasiBankSoal = fmt.Errorf("konfirmasi tidak sesuai: kirim konfirmasi \"%s\" untuk menjalankan sinkronisasi bank soal", dto.KonfirmasiHapusBankSoal)

// Tabel yang dikosongkan saat sinkron bank soal (hapus permanen). Mapel tidak dihapus.
var tabelDiresetBankSoal = []string{"jawaban", "nilai", "jadwal_kelas", "section", "jadwal", "soal", "bank_soal"}

const (
	namaMapelKosong    = "Tanpa Mapel"
	jumlahWorkerGambar = 8
	folderGambarSoal   = "soal"
	folderGambarOpsi   = "opsi"
)

// gambarTugas: satu file gambar yang perlu diunduh ke MinIO; hasilnya ditulis ke *target.
type gambarTugas struct {
	path     string
	folder   string
	target   *string
	namaBank string
	noSoal   int
}

// hasilBangunBankSoal: data siap simpan hasil konversi response sianida.
type hasilBangunBankSoal struct {
	mapelBaru  []mapelmodel.Mapel
	bankSoal   []banksoalmodel.BankSoal
	soal       []soalmodel.Soal
	gambar     []gambarTugas
	peringatan dto.PeringatanBankSoal
}

// SinkronBankSoal menarik semua bank soal semester aktif (semua status) dari sianida lalu MENGGANTI seluruh
// bank soal & soal. Jadwal beserta section, jadwal_kelas, nilai, dan jawaban ikut dihapus permanen.
// Dengan dry_run hanya mengembalikan ringkasan tanpa mengubah data dan tanpa mengunduh gambar.
func (s *sinkronService) SinkronBankSoal(req *dto.SinkronBankSoalRequest) (*dto.SinkronBankSoalResponse, error) {
	if !req.DryRun && req.Konfirmasi != dto.KonfirmasiHapusBankSoal {
		return nil, ErrKonfirmasiBankSoal
	}

	// 1. Ambil & susun data baru lebih dulu. Jika gagal, tidak ada data yang dihapus.
	var data dto.SianidaBankSoalResponse
	if err := ambilDariSianida(configs.GetSyncConfig().BankSoalURL, &data); err != nil {
		return nil, err
	}
	if len(data.BankSoal) == 0 {
		return nil, fmt.Errorf("%w: sianida tidak mengembalikan bank soal untuk semester aktif", ErrSianida)
	}

	hasil, err := s.bangunDariSianida(data.BankSoal, nil)
	if err != nil {
		return nil, err
	}

	// 2. Hitung data yang akan dihapus.
	dihapus, err := s.hitungDataBankSoal()
	if err != nil {
		return nil, err
	}

	resp := &dto.SinkronBankSoalResponse{
		DryRun:   req.DryRun,
		Semester: data.Semester,
		Dihapus:  *dihapus,
		Ditambahkan: dto.JumlahTambahBankSoal{
			BankSoal:  len(hasil.bankSoal),
			Soal:      len(hasil.soal),
			MapelBaru: len(hasil.mapelBaru),
			Gambar:    len(hasil.gambar),
		},
		Peringatan: hasil.peringatan,
	}
	if req.DryRun {
		return resp, nil
	}

	// 3. Jangan reset saat ada ujian berjalan.
	if err := s.cekUjianBerlangsung(); err != nil {
		return nil, err
	}

	// 4. Unduh gambar ke MinIO SEBELUM transaksi (lama; tidak menahan lock tabel).
	resp.Peringatan.GambarGagal = unduhGambar(hasil.gambar)
	resp.Ditambahkan.Gambar = len(hasil.gambar) - len(resp.Peringatan.GambarGagal)

	// 5. Hapus permanen lalu isi ulang dalam satu transaksi; gagal = rollback, data lama utuh.
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("TRUNCATE TABLE " + strings.Join(tabelDiresetBankSoal, ", ")).Error; err != nil {
			return err
		}
		if len(hasil.mapelBaru) > 0 {
			if err := tx.CreateInBatches(hasil.mapelBaru, 500).Error; err != nil {
				return fmt.Errorf("gagal menyimpan mapel: %w", err)
			}
		}
		if err := tx.CreateInBatches(hasil.bankSoal, 500).Error; err != nil {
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

	log.Printf("Sinkron bank soal: semester %s, dihapus %+v, ditambahkan %+v, soal dilewati %d, gambar gagal %d",
		data.Semester.Semester, *dihapus, resp.Ditambahkan, len(hasil.peringatan.SoalDilewati), len(resp.Peringatan.GambarGagal))
	return resp, nil
}

func (s *sinkronService) hitungDataBankSoal() (*dto.JumlahHapusBankSoal, error) {
	var j dto.JumlahHapusBankSoal
	targets := []struct {
		tabel string
		dest  *int64
	}{
		{"bank_soal", &j.BankSoal}, {"soal", &j.Soal}, {"jadwal", &j.Jadwal}, {"section", &j.Section},
		{"jadwal_kelas", &j.JadwalKelas}, {"nilai", &j.Nilai}, {"jawaban", &j.Jawaban},
	}
	for _, t := range targets {
		// Termasuk baris soft-deleted, karena TRUNCATE ikut menghapusnya.
		if err := s.db.Table(t.tabel).Count(t.dest).Error; err != nil {
			return nil, err
		}
	}
	return &j, nil
}

func strPtr(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

// bangunDariSianida mengubah bank soal sianida menjadi model mapel (baru), bank_soal, dan soal.
// namaTerpakai berisi nama bank (lowercase) yang sudah dipakai bank lain di ujian dan harus dihindari;
// nil untuk sinkron total (semua bank lama dihapus).
func (s *sinkronService) bangunDariSianida(banks []dto.SianidaBankSoal, namaTerpakai map[string]bool) (*hasilBangunBankSoal, error) {
	h := &hasilBangunBankSoal{
		peringatan: dto.PeringatanBankSoal{
			MapelBaru:      []string{},
			NamaBankDiubah: []dto.NamaBankDiubah{},
			BankKosong:     []dto.BankSoalRingkas{},
			SoalDilewati:   []dto.SoalDilewati{},
			GambarGagal:    []dto.GambarGagal{},
		},
	}

	// Mapel yang sudah ada (tidak dihapus): cocokkan berdasarkan nama tanpa peka huruf besar/kecil.
	var mapelAda []mapelmodel.Mapel
	if err := s.db.Where("deleted_at IS NULL").Find(&mapelAda).Error; err != nil {
		return nil, err
	}
	mapelID := map[string]string{} // nama lower -> id
	kodeDipakai := map[string]bool{}
	for _, m := range mapelAda {
		mapelID[strings.ToLower(strings.TrimSpace(m.NamaMapel))] = m.ID
		kodeDipakai[m.KodeMapel] = true
	}
	// Kode untuk mapel baru: "SND-" + 8 hex dari UUID sianida (atau UUID baru); unik terhadap yang ada.
	kodeBaru := func(seed string) string {
		hex := strings.ReplaceAll(seed, "-", "")
		if len(hex) < 8 {
			hex = strings.ReplaceAll(uuid.NewString(), "-", "")
		}
		for i := 0; ; i++ {
			kode := "SND-" + hex[:8]
			if i > 0 {
				kode = fmt.Sprintf("SND-%s-%d", hex[:6], i)
			}
			if !kodeDipakai[kode] {
				kodeDipakai[kode] = true
				return kode
			}
		}
	}
	cariAtauBuatMapel := func(idSianida *string, nama string) string {
		if nama == "" {
			nama = namaMapelKosong
		}
		key := strings.ToLower(nama)
		if id, ok := mapelID[key]; ok {
			return id
		}
		seed := strPtr(idSianida)
		m := mapelmodel.Mapel{
			ID:        idStabil(seed),
			NamaMapel: nama,
			KodeMapel: kodeBaru(seed),
			Deskripsi: "Dibuat otomatis dari sinkron bank soal sianida",
		}
		mapelID[key] = m.ID
		h.mapelBaru = append(h.mapelBaru, m)
		h.peringatan.MapelBaru = append(h.peringatan.MapelBaru, nama)
		return m.ID
	}

	sourceBase := config.GetSoalImageSourceURL()
	namaDipakai := map[string]bool{} // nama_bank_soal unik (lower)
	for nama := range namaTerpakai {
		namaDipakai[nama] = true
	}
	soalIDDipakai := map[string]bool{}

	for _, b := range banks {
		namaAsli := strings.TrimSpace(b.NamaBankSoal)
		if namaAsli == "" {
			namaAsli = "Bank Soal Tanpa Nama"
		}
		namaGuru := strPtr(b.NamaGuru)

		// Nama bank soal unik: tambah nama guru, lalu nomor urut bila masih dobel.
		nama := namaAsli
		if namaDipakai[strings.ToLower(nama)] && namaGuru != "" {
			nama = namaAsli + " - " + namaGuru
		}
		for i := 2; namaDipakai[strings.ToLower(nama)]; i++ {
			base := namaAsli
			if namaGuru != "" {
				base = namaAsli + " - " + namaGuru
			}
			nama = fmt.Sprintf("%s (%d)", base, i)
		}
		namaDipakai[strings.ToLower(nama)] = true
		if nama != namaAsli {
			h.peringatan.NamaBankDiubah = append(h.peringatan.NamaBankDiubah, dto.NamaBankDiubah{NamaAsli: namaAsli, NamaBaru: nama})
		}

		bankID := idStabil(b.ID)
		jmlSoal := 0
		for _, q := range b.Soal {
			lewati := func(alasan string) {
				h.peringatan.SoalDilewati = append(h.peringatan.SoalDilewati,
					dto.SoalDilewati{NamaBankSoal: nama, NoSoal: q.NoSoal, Alasan: alasan})
			}

			opsi := []string{q.OpsiA, q.OpsiB, q.OpsiC, q.OpsiD, q.OpsiE}
			gambarOpsi := []string{q.GambarA, q.GambarB, q.GambarC, q.GambarD, q.GambarE}
			adaGambar := make([]bool, 5)
			for i, g := range gambarOpsi {
				adaGambar[i] = strings.TrimSpace(g) != ""
			}
			if strings.TrimSpace(q.Soal) == "" && strings.TrimSpace(q.GambarSoal) == "" {
				lewati("teks dan gambar soal kosong")
				continue
			}
			jenis, err := utils.NormalizeJenis(q.Jenis)
			if err != nil {
				lewati(err.Error())
				continue
			}
			kunci, err := utils.NormalizeKunci(jenis, q.Kunci)
			if err != nil {
				lewati(err.Error())
				continue
			}
			if err := utils.ValidateOpsiSoal(jenis, kunci, opsi, adaGambar); err != nil {
				lewati(err.Error())
				continue
			}

			id := idStabil(q.ID)
			if soalIDDipakai[id] {
				id = uuid.NewString()
			}
			soalIDDipakai[id] = true

			h.soal = append(h.soal, soalmodel.Soal{
				ID:         id,
				IdBankSoal: bankID,
				NoSoal:     q.NoSoal,
				Jenis:      jenis,
				Soal:       q.Soal,
				OpsiA:      q.OpsiA,
				OpsiB:      q.OpsiB,
				OpsiC:      q.OpsiC,
				OpsiD:      q.OpsiD,
				OpsiE:      q.OpsiE,
				Kunci:      kunci,
				// Path gambar sianida disimpan sementara; diganti nama file MinIO saat diunduh.
				GambarSoal: strings.TrimSpace(q.GambarSoal),
				GambarA:    strings.TrimSpace(q.GambarA),
				GambarB:    strings.TrimSpace(q.GambarB),
				GambarC:    strings.TrimSpace(q.GambarC),
				GambarD:    strings.TrimSpace(q.GambarD),
				GambarE:    strings.TrimSpace(q.GambarE),
			})
			jmlSoal++
		}

		if jmlSoal == 0 {
			h.peringatan.BankKosong = append(h.peringatan.BankKosong,
				dto.BankSoalRingkas{NamaBankSoal: nama, Status: b.Status, NamaGuru: namaGuru})
		}

		deskripsi := strings.TrimSpace(b.Deskripsi)
		if b.Status != "" {
			info := "Status sianida: " + b.Status
			if t := strPtr(b.Tingkat); t != "" {
				info += ", tingkat " + t
			}
			if j := strPtr(b.NamaJurusan); j != "" {
				info += ", " + j
			}
			if namaGuru != "" {
				info += ", guru " + namaGuru
			}
			if deskripsi != "" {
				deskripsi += "\n"
			}
			deskripsi += info
		}

		h.bankSoal = append(h.bankSoal, banksoalmodel.BankSoal{
			ID:           bankID,
			NamaBankSoal: nama,
			IdMapel:      cariAtauBuatMapel(b.IDMapel, strPtr(b.NamaMapel)),
			JmlSoal:      jmlSoal,
			Deskripsi:    deskripsi,
		})
	}

	// Daftar gambar yang perlu diunduh. Pointer menunjuk ke field di slice h.soal (tidak di-append lagi).
	for i := range h.soal {
		q := &h.soal[i]
		namaBank := ""
		for _, b := range h.bankSoal {
			if b.ID == q.IdBankSoal {
				namaBank = b.NamaBankSoal
				break
			}
		}
		for _, g := range []struct {
			target *string
			folder string
		}{
			{&q.GambarSoal, folderGambarSoal},
			{&q.GambarA, folderGambarOpsi}, {&q.GambarB, folderGambarOpsi}, {&q.GambarC, folderGambarOpsi},
			{&q.GambarD, folderGambarOpsi}, {&q.GambarE, folderGambarOpsi},
		} {
			if *g.target == "" {
				continue
			}
			h.gambar = append(h.gambar, gambarTugas{
				path:     sourceBase + strings.TrimLeft(*g.target, "/"),
				folder:   g.folder,
				target:   g.target,
				namaBank: namaBank,
				noSoal:   q.NoSoal,
			})
		}
	}

	if len(h.bankSoal) == 0 {
		return nil, errors.New("tidak ada bank soal yang bisa dimasukkan")
	}
	return h, nil
}

// unduhGambar menyalin gambar dari sianida ke MinIO secara paralel. Field target diisi nama file MinIO;
// jika gagal dikosongkan dan dilaporkan.
func unduhGambar(tugas []gambarTugas) []dto.GambarGagal {
	gagal := []dto.GambarGagal{}
	if len(tugas) == 0 {
		return gagal
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	antrian := make(chan *gambarTugas)

	for w := 0; w < jumlahWorkerGambar; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range antrian {
				nama, err := storage.DownloadAndUploadFromURL(context.Background(), t.path, t.folder)
				if err != nil {
					log.Printf("Sinkron bank soal: gambar gagal diunduh: %v", err)
					mu.Lock()
					gagal = append(gagal, dto.GambarGagal{NamaBankSoal: t.namaBank, NoSoal: t.noSoal, File: *t.target})
					mu.Unlock()
					*t.target = ""
					continue
				}
				*t.target = nama
			}
		}()
	}
	for i := range tugas {
		antrian <- &tugas[i]
	}
	close(antrian)
	wg.Wait()
	return gagal
}
