package database

import (
	"os"
	"testing"

	"backend/internal/modules/jawaban/model"
	"backend/internal/modules/jawaban/repository"
	"backend/internal/utils"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMigrateJawabanPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Connection(func(conn *gorm.DB) error {
		conn = conn.Session(&gorm.Session{NewDB: true})
		schema := "test_jawaban_" + uuid.NewString()[:8]
		exec := func(query string) {
			t.Helper()
			if err := conn.Exec(query).Error; err != nil {
				t.Fatal(err)
			}
		}
		exec("CREATE SCHEMA " + schema)
		defer func() {
			if err := conn.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
				t.Error(err)
			}
		}()
		exec("SET search_path TO " + schema)
		migrate := func() {
			t.Helper()
			if err := RunMigrations(conn); err != nil {
				t.Fatal(err)
			}
		}
		migrate() // Empty schema.
		exec("ALTER TABLE soal ALTER COLUMN kunci TYPE varchar(1)")
		exec("ALTER TABLE jawaban ALTER COLUMN jawaban TYPE varchar(1)")

		repo := repository.NewJawabanRepository(conn)
		row := model.Jawaban{IDNilai: uuid.NewString(), IDSoal: uuid.NewString(), IDPeserta: uuid.NewString()}
		old := "A"
		row.Jawaban = &old
		if err := repo.Create(&row); err != nil {
			t.Fatal(err)
		}
		migrate() // Legacy schema with existing data.
		migrate() // Already migrated.
		stored, err := repo.GetByID(row.ID)
		if err != nil || stored.Jawaban == nil || *stored.Jawaban != old {
			t.Fatalf("legacy answer not preserved: %v, %v", stored, err)
		}
		for _, tc := range []struct {
			jenis, answer, key string
			score              int
		}{
			{"pg", "A", "A", 1},
			{"pgk", "AC", "AC", 2},
			{"pgk", "ABCDE", "ABCDE", 2},
			{"bs", "BSB", "BSB", 2},
			{"bs", "BSS", "BSB", 1},
		} {
			answer, err := utils.NormalizeJawaban(tc.jenis, tc.answer)
			if err != nil {
				t.Fatal(err)
			}
			score, correct := utils.HitungSkor(tc.jenis, answer, tc.key)
			row.Jawaban, row.Skor, row.IsBenar = &answer, &score, &correct
			if err := repo.Update(&row); err != nil {
				t.Fatal(err)
			}
			stored, err := repo.GetByID(row.ID)
			if err != nil || stored.Jawaban == nil || *stored.Jawaban != tc.answer || stored.Skor == nil || *stored.Skor != tc.score {
				t.Fatalf("%s %s not stored with expected score %d: %v, %v", tc.jenis, tc.answer, tc.score, stored, err)
			}
		}
		if _, err := utils.NormalizeJawaban("bs", "BXB"); err == nil {
			t.Fatal("invalid answer was accepted")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
