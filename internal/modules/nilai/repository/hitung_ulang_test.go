package repository

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestHitungUlangJadwalPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	for _, sql := range []string{
		`CREATE TEMP TABLE jadwal (id text PRIMARY KEY, deleted_at timestamp)`,
		`CREATE TEMP TABLE nilai (id text PRIMARY KEY, id_jadwal text, id_peserta text, nilai double precision, deleted_at timestamp, wkt_selesai timestamp, updated_at timestamp)`,
		`CREATE TEMP TABLE soal (id text PRIMARY KEY, jenis text)`,
		`CREATE TEMP TABLE jawaban (id_nilai text, id_soal text, skor smallint, is_benar smallint, deleted_at timestamp)`,
		`INSERT INTO jadwal VALUES ('j',NULL),('lain',NULL)`,
		`INSERT INTO nilai VALUES ('selesai','j','p',10,NULL,'2026-01-01',NULL),('aktif','j','p',10,NULL,NULL,NULL),('hapus','j','p',10,now(),now(),NULL),('kosong','j','p',10,NULL,now(),NULL),('luar','lain','p',10,NULL,now(),NULL)`,
		`INSERT INTO soal VALUES ('a','pgk'),('b','bs'),('c','pg')`,
		`INSERT INTO jawaban VALUES ('selesai','a',1,1,NULL),('selesai','b',1,0,NULL),('selesai','c',NULL,NULL,NULL),('aktif','a',2,1,NULL),('hapus','a',2,1,NULL),('luar','a',2,1,NULL),('kosong','a',2,1,now())`,
	} {
		if err := tx.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	repo := NewNilaiRepository(tx)
	expected, err := repo.HitungNilai("selesai")
	if err != nil || expected != 60 {
		t.Fatalf("single score = %v, err = %v", expected, err)
	}
	check := func(apply bool, want int) {
		t.Helper()
		rows, err := repo.HitungUlangJadwal("j", apply)
		if err != nil || len(rows) != want {
			t.Fatalf("apply=%v rows=%+v err=%v", apply, rows, err)
		}
		if want == 1 && (rows[0].IDNilai != "selesai" || rows[0].NilaiLama != 10 || rows[0].NilaiBaru != expected) {
			t.Fatalf("incorrect change: %+v", rows[0])
		}
	}
	check(false, 1)
	var changed int64
	if err := tx.Table("nilai").Where("nilai <> 10").Count(&changed).Error; err != nil || changed != 0 {
		t.Fatalf("preview modified scores: %d, %v", changed, err)
	}
	check(true, 1)
	check(true, 0)
	if err := tx.Table("nilai").Where("nilai <> 10").Count(&changed).Error; err != nil || changed != 1 {
		t.Fatalf("updated count: %d, %v", changed, err)
	}
}
