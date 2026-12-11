package repository

import (
	"os"
	"testing"

	"backend/internal/utils"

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
		`CREATE TEMP TABLE jadwal (id text PRIMARY KEY, wkt_selesai timestamp, deleted_at timestamp, acak_opsi smallint)`,
		`CREATE TEMP TABLE nilai (id text PRIMARY KEY, id_jadwal text, id_peserta text, nilai double precision, deleted_at timestamp, wkt_mulai timestamp, aktivitas_terakhir timestamp, wkt_selesai timestamp, updated_at timestamp)`,
		`CREATE TEMP TABLE soal (id text PRIMARY KEY, jenis text, kunci text)`,
		`CREATE TEMP TABLE jawaban (id_nilai text, id_soal text, skor smallint, is_benar smallint, deleted_at timestamp, id text DEFAULT gen_random_uuid()::text, jawaban text, updated_at timestamp)`,
		// j sudah berakhir, berjalan belum berakhir
		`INSERT INTO jadwal VALUES ('j','2000-01-01',NULL,0),('lain','2000-01-01',NULL,0),('berjalan','2999-01-01',NULL,0),('kunci','2000-01-01',NULL,0),('acak','2000-01-01',NULL,1)`,
		`INSERT INTO nilai VALUES
		 ('selesai','j','p',10,NULL,'2026-01-01 07:00','2026-01-01 08:00','2026-01-01 09:00',NULL),
		 ('aktif','j','p',10,NULL,'2026-01-01 07:00','2026-01-01 08:30',NULL,NULL),
		 ('tanpa_waktu','j','p',10,NULL,NULL,NULL,NULL,NULL),
		 ('hapus','j','p',10,now(),NULL,NULL,now(),NULL),
		 ('kosong','j','p',10,NULL,NULL,NULL,now(),NULL),
		 ('luar','lain','p',10,NULL,NULL,NULL,now(),NULL),
		 ('masih_ujian','berjalan','p',10,NULL,'2026-01-01 07:00','2026-01-01 08:30',NULL,NULL)`,
		`INSERT INTO soal VALUES ('a','pgk','AC'),('b','bs','BSB'),('c','pg','B'),('d','pg','')`,
		`INSERT INTO jawaban VALUES ('selesai','a',1,1,NULL),('selesai','b',1,0,NULL),('selesai','c',NULL,NULL,NULL),
		 ('aktif','a',2,1,NULL),('tanpa_waktu','a',2,1,NULL),('hapus','a',2,1,NULL),('luar','a',2,1,NULL),('kosong','a',2,1,now()),
		 ('masih_ujian','a',2,1,NULL)`,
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
	check := func(idJadwal string, apply bool, want int) []PerubahanNilai {
		t.Helper()
		rows, _, err := repo.HitungUlangJadwal(idJadwal, apply)
		if err != nil || len(rows) != want {
			t.Fatalf("jadwal=%s apply=%v rows=%+v err=%v", idJadwal, apply, rows, err)
		}
		return rows
	}
	verify := func(rows []PerubahanNilai) {
		t.Helper()
		// urut id_nilai: aktif, selesai
		a, s := rows[0], rows[1]
		if a.IDNilai != "aktif" || !a.Ditutup || a.NilaiBaru != 100 || a.WktSelesai == nil || *a.WktSelesai != "2026-01-01 08:30:00" {
			t.Fatalf("incorrect closed session: %+v", a)
		}
		if s.IDNilai != "selesai" || s.Ditutup || s.NilaiLama != 10 || s.NilaiBaru != expected {
			t.Fatalf("incorrect change: %+v", s)
		}
	}
	verify(check("j", false, 2))
	var changed int64
	if err := tx.Table("nilai").Where("nilai <> 10 OR (id = 'aktif' AND wkt_selesai IS NOT NULL)").Count(&changed).Error; err != nil || changed != 0 {
		t.Fatalf("preview modified data: %d, %v", changed, err)
	}
	verify(check("j", true, 2))
	check("j", true, 0)
	if err := tx.Table("nilai").Where("nilai <> 10").Count(&changed).Error; err != nil || changed != 2 {
		t.Fatalf("updated count: %d, %v", changed, err)
	}
	if err := tx.Table("nilai").Where("id = 'tanpa_waktu' AND wkt_selesai IS NULL AND nilai = 10").Count(&changed).Error; err != nil || changed != 1 {
		t.Fatalf("session without time should be skipped: %d, %v", changed, err)
	}
	check("berjalan", true, 0)
	if err := tx.Table("nilai").Where("id = 'masih_ujian' AND wkt_selesai IS NULL AND nilai = 10").Count(&changed).Error; err != nil || changed != 1 {
		t.Fatalf("running schedule session should be untouched: %d, %v", changed, err)
	}

	// Kunci berubah: jawaban tersimpan (skor lama 0) kini benar. Huruf pada jadwal 'acak'
	// adalah posisi tampilan; soal 'd' berkunci kosong sehingga skor lamanya dipertahankan.
	tampilan := utils.MapHurufOpsi("B", utils.OpsiOrder("p", "c"), false)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO nilai VALUES ('k','kunci','p',50,NULL,NULL,NULL,now(),NULL),('x','acak','p',0,NULL,NULL,NULL,now(),NULL)`, nil},
		{`INSERT INTO jawaban (id_nilai,id_soal,skor,is_benar,jawaban) VALUES ('k','c',0,0,'B'),('k','d',1,1,'A'),('x','c',0,0,?)`, []any{tampilan}},
	} {
		if err := tx.Exec(q.sql, q.args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"kunci", "acak"} {
		for _, langkah := range []struct {
			apply                 bool
			wantRows, wantJawaban int
			tersimpan             int64
		}{{false, 1, 1, 0}, {true, 1, 1, 1}, {true, 0, 0, 1}} {
			rows, jumlah, err := repo.HitungUlangJadwal(id, langkah.apply)
			if err != nil || len(rows) != langkah.wantRows || jumlah != langkah.wantJawaban {
				t.Fatalf("%s %+v: rows=%+v jumlah=%d err=%v", id, langkah, rows, jumlah, err)
			}
			if len(rows) == 1 && rows[0].NilaiBaru != 100 {
				t.Fatalf("%s: nilai baru %v, ingin 100", id, rows[0].NilaiBaru)
			}
			var tersimpan int64
			if err := tx.Table("nilai n").Joins("JOIN jawaban j ON j.id_nilai = n.id AND j.id_soal = 'c'").
				Where("n.id_jadwal = ? AND n.nilai = 100 AND j.skor = 1 AND j.is_benar = 1", id).Count(&tersimpan).Error; err != nil || tersimpan != langkah.tersimpan {
				t.Fatalf("%s %+v: tersimpan=%d err=%v", id, langkah, tersimpan, err)
			}
		}
	}
}
