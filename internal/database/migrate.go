package database

import (
	"fmt"

	banksoalmodel "backend/internal/modules/bank_soal/model"
	jadwalmodel "backend/internal/modules/jadwal/model"
	jadwalkelasmodel "backend/internal/modules/jadwal_kelas/model"
	jawabanmodel "backend/internal/modules/jawaban/model"
	jurusanmodel "backend/internal/modules/jurusan/model"
	kelasmodel "backend/internal/modules/kelas/model"
	mapelmodel "backend/internal/modules/mapel/model"
	nilaimodel "backend/internal/modules/nilai/model"
	pesertamodel "backend/internal/modules/peserta/model"
	sectionmodel "backend/internal/modules/section/model"
	soalmodel "backend/internal/modules/soal/model"
	usermodel "backend/internal/modules/user/model"

	"gorm.io/gorm"
)

const tipeJawabanMultiKarakter = "character varying(5)"

type kolomJawaban struct {
	table, name, alterSQL string
}

var kolomJawabanMultiKarakter = []kolomJawaban{
	{"soal", "kunci", "ALTER TABLE soal ALTER COLUMN kunci TYPE varchar(5)"},
	{"jawaban", "jawaban", "ALTER TABLE jawaban ALTER COLUMN jawaban TYPE varchar(5)"},
}

func tipeKolomJawaban(db *gorm.DB, column kolomJawaban) (string, error) {
	var tipe string
	// Resolve the same table as an unqualified application query (search_path).
	err := db.Raw(`SELECT COALESCE((
		SELECT format_type(atttypid, atttypmod) FROM pg_attribute
		WHERE attrelid = to_regclass(?) AND attname = ? AND attnum > 0 AND NOT attisdropped
	), '')`, column.table, column.name).Scan(&tipe).Error
	if err != nil {
		return "", fmt.Errorf("memeriksa tipe %s.%s: %w", column.table, column.name, err)
	}
	return tipe, nil
}

func RunMigrations(db *gorm.DB) error {
	// Drop old non-partial unique index on jurusan.nama_jurusan before migrating
	// so AutoMigrate can create the correct partial index (where:deleted_at IS NULL)
	db.Exec("DROP INDEX IF EXISTS idx_jurusans_nama_jurusan")
	db.Exec("DROP INDEX IF EXISTS uni_jurusan_nama_jurusan")
	db.Exec("DROP INDEX IF EXISTS idx_jurusan_nama_jurusan")

	// Drop NOT NULL & DEFAULT dari kolom jawaban supaya bisa di-set NULL saat bulk-insert
	db.Exec("ALTER TABLE jawaban ALTER COLUMN jawaban DROP NOT NULL")
	db.Exec("ALTER TABLE jawaban ALTER COLUMN is_benar DROP NOT NULL")
	db.Exec("ALTER TABLE jawaban ALTER COLUMN is_benar DROP DEFAULT")

	// Alter is_benar column type dari boolean ke smallint (0 atau 1)
	db.Exec("ALTER TABLE jawaban ALTER COLUMN is_benar TYPE smallint USING CASE WHEN is_benar THEN 1 ELSE 0 END")

	// Alter acak_soal dan acak_opsi dari boolean ke smallint (0 atau 1).
	// acak_opsi::int::smallint: works for boolean (true→1, false→0) and int/smallint inputs.
	db.Exec("ALTER TABLE jadwal ALTER COLUMN acak_soal TYPE smallint USING acak_soal::int::smallint")
	db.Exec("ALTER TABLE jadwal ALTER COLUMN acak_opsi TYPE smallint USING acak_opsi::int::smallint")

	// Perlebar kolom lama sebelum AutoMigrate; database baru dibuat oleh model.
	for _, column := range kolomJawabanMultiKarakter {
		tipe, err := tipeKolomJawaban(db, column)
		if err != nil {
			return err
		}
		if tipe == "" || tipe == tipeJawabanMultiKarakter {
			continue
		}
		if err := db.Exec(column.alterSQL).Error; err != nil {
			return fmt.Errorf("memperlebar %s.%s ke varchar(5): %w", column.table, column.name, err)
		}
	}

	if err := db.AutoMigrate(
		&usermodel.User{},
		&mapelmodel.Mapel{},
		&banksoalmodel.BankSoal{},
		&soalmodel.Soal{},
		&jurusanmodel.Jurusan{},
		&kelasmodel.Kelas{},
		&jadwalmodel.Jadwal{},
		&jadwalkelasmodel.JadwalKelas{},
		&pesertamodel.Peserta{},
		&nilaimodel.Nilai{},
		&jawabanmodel.Jawaban{},
		&sectionmodel.Section{},
	); err != nil {
		return err
	}

	for _, column := range kolomJawabanMultiKarakter {
		tipe, err := tipeKolomJawaban(db, column)
		if err != nil {
			return err
		}
		if tipe != tipeJawabanMultiKarakter {
			return fmt.Errorf("tipe %s.%s setelah migrasi: %q, seharusnya %s", column.table, column.name, tipe, tipeJawabanMultiKarakter)
		}
	}

	// Soal lama (sebelum ada kolom jenis) dianggap pilihan ganda biasa
	db.Exec("UPDATE soal SET jenis = 'pg' WHERE jenis IS NULL OR jenis = ''")

	// Buat unique constraint untuk mencegah duplikasi assignment kelas ke jadwal
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_jadwal_kelas_unique ON jadwal_kelas(id_jadwal, id_kelas)")
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_nilai_peserta_jadwal_unique ON nilai(id_peserta, id_jadwal) WHERE deleted_at IS NULL")
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_jawaban_nilai_soal_unique ON jawaban(id_nilai, id_soal) WHERE deleted_at IS NULL")
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_soal_bank_no_unique ON soal(id_bank_soal, no_soal) WHERE deleted_at IS NULL")
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_section_jadwal_urutan_unique ON section(id_jadwal, urutan) WHERE deleted_at IS NULL")

	return nil
}
