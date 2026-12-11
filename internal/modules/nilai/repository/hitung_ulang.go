package repository

import (
	"errors"

	"backend/internal/utils"

	"gorm.io/gorm"
)

const rumusNilaiSQL = `COALESCE(
 SUM(CASE WHEN soal.jenis = 'pgk' AND COALESCE(jawaban.skor, jawaban.is_benar, 0) = 1
 THEN 2 ELSE COALESCE(jawaban.skor, jawaban.is_benar, 0) END) * 100.0
 / NULLIF(SUM(CASE WHEN soal.jenis IN ('pgk', 'bs') THEN 2 ELSE 1 END), 0), 0)`

type PerubahanNilai struct {
	IDNilai    string
	IDPeserta  string
	NilaiLama  float64
	NilaiBaru  float64
	Ditutup    bool
	WktSelesai *string
}

// errPratinjau membatalkan transaksi pratinjau setelah hasilnya dibaca.
var errPratinjau = errors.New("pratinjau hitung ulang")

// syaratSesiSQL: sesi selesai, atau sesi terbuka pada jadwal yang sudah berakhir.
// Parameter: id_jadwal, jadwal berakhir.
const syaratSesiSQL = `n.id_jadwal = ? AND n.deleted_at IS NULL
     AND (n.wkt_selesai IS NOT NULL OR (? AND COALESCE(n.aktivitas_terakhir, n.wkt_mulai) IS NOT NULL))`

const maksIDPerUpdate = 1000

// nilaiUlangJawaban menilai ulang jawaban terisi dengan kunci soal terbaru dan mengembalikan
// jumlah jawaban yang skornya berubah. Soal dengan kunci tidak valid dilewati.
func nilaiUlangJawaban(tx *gorm.DB, idJadwal string, berakhir, acakOpsi bool) (int, error) {
	var rows []struct {
		ID        string
		IDSoal    string
		IDPeserta string
		Jawaban   string
		Skor      *int
		IsBenar   *int
		Jenis     string
		Kunci     string
	}
	err := tx.Raw(`SELECT jawaban.id, jawaban.id_soal, n.id_peserta, jawaban.jawaban,
     jawaban.skor, jawaban.is_benar, COALESCE(soal.jenis, '') AS jenis, COALESCE(soal.kunci, '') AS kunci
   FROM nilai n
   JOIN jawaban ON jawaban.id_nilai = n.id AND jawaban.deleted_at IS NULL
   JOIN soal ON soal.id = jawaban.id_soal
   WHERE `+syaratSesiSQL+` AND TRIM(COALESCE(jawaban.jawaban, '')) <> ''
   FOR UPDATE OF jawaban`, idJadwal, berakhir).Scan(&rows).Error
	if err != nil {
		return 0, err
	}

	type hasil struct{ skor, isBenar int }
	berubah := map[hasil][]string{}
	jumlah := 0
	for _, r := range rows {
		jenis, err := utils.NormalizeJenis(r.Jenis)
		if err != nil {
			continue
		}
		kunci, err := utils.NormalizeKunci(jenis, r.Kunci)
		if err != nil {
			continue
		}
		var h hasil // jawaban yang tidak cocok dengan jenis soal terbaru bernilai 0
		if jawaban, err := utils.NormalizeJawaban(jenis, r.Jawaban); err == nil {
			h.skor, h.isBenar = utils.NilaiJawaban(jenis, kunci, jawaban, r.IDPeserta, r.IDSoal, acakOpsi)
		}
		if r.Skor != nil && *r.Skor == h.skor && r.IsBenar != nil && *r.IsBenar == h.isBenar {
			continue
		}
		berubah[h] = append(berubah[h], r.ID)
		jumlah++
	}
	for h, ids := range berubah {
		for len(ids) > 0 {
			n := min(len(ids), maksIDPerUpdate)
			if err := tx.Exec(`UPDATE jawaban SET skor = ?, is_benar = ?, updated_at = CURRENT_TIMESTAMP WHERE id IN ?`,
				h.skor, h.isBenar, ids[:n]).Error; err != nil {
				return 0, err
			}
			ids = ids[n:]
		}
	}
	return jumlah, nil
}

// HitungUlangJadwal menilai ulang jawaban dengan kunci terbaru lalu menghitung ulang nilai sesi pada satu jadwal. Sesi yang
// wkt_selesai-nya masih NULL ikut ditutup (wkt_selesai = aktivitas_terakhir,
// fallback wkt_mulai) hanya jika jadwal sudah berakhir menurut waktu WIB.
// Pratinjau (terapkan=false) menjalankan langkah yang sama lalu membatalkan transaksinya.
func (r *nilaiRepository) HitungUlangJadwal(idJadwal string, terapkan bool) ([]PerubahanNilai, int, error) {
	var rows []PerubahanNilai
	var jumlahJawaban int
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var jadwal struct {
			ID       string
			Berakhir bool
			AcakOpsi int
		}
		if err := tx.Table("jadwal").
			Select("id, COALESCE(wkt_selesai < (now() AT TIME ZONE 'Asia/Jakarta'), false) AS berakhir, acak_opsi::int AS acak_opsi").
			Where("id = ? AND deleted_at IS NULL", idJadwal).Take(&jadwal).Error; err != nil {
			return err
		}
		var err error
		if jumlahJawaban, err = nilaiUlangJawaban(tx, idJadwal, jadwal.Berakhir, jadwal.AcakOpsi == 1); err != nil {
			return err
		}
		query := `WITH hasil AS (
   SELECT n.id AS id_nilai, n.id_peserta, n.nilai AS nilai_lama,
     (` + rumusNilaiSQL + `)::double precision AS nilai_baru,
     n.wkt_selesai IS NULL AS ditutup,
     COALESCE(n.wkt_selesai, n.aktivitas_terakhir, n.wkt_mulai) AS wkt_selesai_baru
   FROM nilai n
   JOIN jawaban ON jawaban.id_nilai = n.id AND jawaban.deleted_at IS NULL
   JOIN soal ON soal.id = jawaban.id_soal
   WHERE ` + syaratSesiSQL + `
   GROUP BY n.id, n.id_peserta, n.nilai, n.wkt_selesai, n.aktivitas_terakhir, n.wkt_mulai
  )`
		const kolomHasil = `id_nilai, id_peserta, nilai_lama, nilai_baru, ditutup,
   TO_CHAR(wkt_selesai_baru, 'YYYY-MM-DD HH24:MI:SS') AS wkt_selesai`
		if terapkan {
			query += `, diperbarui AS (
    UPDATE nilai n SET nilai = h.nilai_baru,
      wkt_selesai = COALESCE(n.wkt_selesai, h.wkt_selesai_baru),
      updated_at = CURRENT_TIMESTAMP
    FROM hasil h WHERE n.id = h.id_nilai AND n.nilai = h.nilai_lama
      AND n.deleted_at IS NULL AND n.id_jadwal = ?
      AND (n.wkt_selesai IS NOT NULL) = NOT h.ditutup
      AND (h.nilai_lama IS DISTINCT FROM h.nilai_baru OR h.ditutup)
    RETURNING h.id_nilai, h.id_peserta, h.nilai_lama, h.nilai_baru, h.ditutup, h.wkt_selesai_baru
   ) SELECT ` + kolomHasil + ` FROM diperbarui ORDER BY id_nilai`
			return tx.Raw(query, idJadwal, jadwal.Berakhir, idJadwal).Scan(&rows).Error
		}
		query += ` SELECT ` + kolomHasil + ` FROM hasil
   WHERE nilai_lama IS DISTINCT FROM nilai_baru OR ditutup ORDER BY id_nilai`
		if err := tx.Raw(query, idJadwal, jadwal.Berakhir).Scan(&rows).Error; err != nil {
			return err
		}
		return errPratinjau
	})
	if errors.Is(err, errPratinjau) {
		err = nil
	}
	return rows, jumlahJawaban, err
}
