package repository

import "gorm.io/gorm"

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

// HitungUlangJadwal menghitung ulang nilai sesi pada satu jadwal. Sesi yang
// wkt_selesai-nya masih NULL ikut ditutup (wkt_selesai = aktivitas_terakhir,
// fallback wkt_mulai) hanya jika jadwal sudah berakhir menurut waktu WIB.
func (r *nilaiRepository) HitungUlangJadwal(idJadwal string, terapkan bool) ([]PerubahanNilai, error) {
	var rows []PerubahanNilai
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var jadwal struct {
			ID       string
			Berakhir bool
		}
		if err := tx.Table("jadwal").
			Select("id, COALESCE(wkt_selesai < (now() AT TIME ZONE 'Asia/Jakarta'), false) AS berakhir").
			Where("id = ? AND deleted_at IS NULL", idJadwal).Take(&jadwal).Error; err != nil {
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
   WHERE n.id_jadwal = ? AND n.deleted_at IS NULL
     AND (n.wkt_selesai IS NOT NULL OR (? AND COALESCE(n.aktivitas_terakhir, n.wkt_mulai) IS NOT NULL))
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
		return tx.Raw(query, idJadwal, jadwal.Berakhir).Scan(&rows).Error
	})
	return rows, err
}
