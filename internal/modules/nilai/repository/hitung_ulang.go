package repository

import "gorm.io/gorm"

const rumusNilaiSQL = `COALESCE(
 SUM(CASE WHEN soal.jenis = 'pgk' AND COALESCE(jawaban.skor, jawaban.is_benar, 0) = 1
 THEN 2 ELSE COALESCE(jawaban.skor, jawaban.is_benar, 0) END) * 100.0
 / NULLIF(SUM(CASE WHEN soal.jenis IN ('pgk', 'bs') THEN 2 ELSE 1 END), 0), 0)`

type PerubahanNilai struct {
	IDNilai   string
	IDPeserta string
	NilaiLama float64
	NilaiBaru float64
}

func (r *nilaiRepository) HitungUlangJadwal(idJadwal string, terapkan bool) ([]PerubahanNilai, error) {
	var rows []PerubahanNilai
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var jadwal struct{ ID string }
		if err := tx.Table("jadwal").Select("id").Where("id = ? AND deleted_at IS NULL", idJadwal).Take(&jadwal).Error; err != nil {
			return err
		}
		query := `WITH hasil AS (
   SELECT n.id AS id_nilai, n.id_peserta, n.nilai AS nilai_lama,
     (` + rumusNilaiSQL + `)::double precision AS nilai_baru
   FROM nilai n
   JOIN jawaban ON jawaban.id_nilai = n.id AND jawaban.deleted_at IS NULL
   JOIN soal ON soal.id = jawaban.id_soal
   WHERE n.id_jadwal = ? AND n.deleted_at IS NULL AND n.wkt_selesai IS NOT NULL
   GROUP BY n.id, n.id_peserta, n.nilai
  )`
		if terapkan {
			query += `, diperbarui AS (
    UPDATE nilai n SET nilai = h.nilai_baru, updated_at = CURRENT_TIMESTAMP
    FROM hasil h WHERE n.id = h.id_nilai AND n.nilai = h.nilai_lama
      AND n.deleted_at IS NULL AND n.wkt_selesai IS NOT NULL AND n.id_jadwal = ?
      AND h.nilai_lama IS DISTINCT FROM h.nilai_baru
    RETURNING h.id_nilai, h.id_peserta, h.nilai_lama, h.nilai_baru
   ) SELECT * FROM diperbarui ORDER BY id_nilai`
			return tx.Raw(query, idJadwal, idJadwal).Scan(&rows).Error
		}
		query += ` SELECT * FROM hasil WHERE nilai_lama IS DISTINCT FROM nilai_baru ORDER BY id_nilai`
		return tx.Raw(query, idJadwal).Scan(&rows).Error
	})
	return rows, err
}
