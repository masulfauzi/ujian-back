package routes

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"backend/internal/modules/jadwal/dto"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestJadwalSearchPostgres(t *testing.T) {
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
	for _, query := range []string{
		`CREATE TEMP TABLE bank_soal (id text PRIMARY KEY, nama_bank_soal text)`,
		`CREATE TEMP TABLE jadwal (id text PRIMARY KEY, id_bank_soal text, nama_ujian text, tingkat text, wkt_mulai timestamp, wkt_selesai timestamp, durasi int, acak_soal int, acak_opsi int, wajib_token int, created_at timestamp, updated_at timestamp, deleted_at timestamp)`,
		`INSERT INTO bank_soal VALUES ('a', 'Bank Matematika'), ('b', 'Bank Umum')`,
		`INSERT INTO jadwal (id, id_bank_soal, nama_ujian, wkt_mulai, deleted_at) VALUES ('1','a','Ujian Akhir','2026-01-01',NULL), ('2','b','Matematika 100%_','2026-01-01',NULL), ('3','a','Matematika Lama','2026-01-01',now()), ('4','b','Fisika','2026-01-01',NULL)`,
	} {
		if err := tx.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	app := fiber.New()
	SetupJadwalRoutes(app, tx)
	for _, tc := range []struct {
		path, first  string
		total        int64
		pages, count int
	}{
		{"/api/jadwal?search=%20MaT%20&page_size=1", "1", 2, 2, 1},
		{"/api/jadwal?search=mat&page_size=1&page=2", "2", 2, 2, 1},
		{"/api/jadwal/bank-soal/a?search=mat", "1", 1, 1, 1},
		{"/api/jadwal/bank-soal/b?search=bank%20mat", "", 0, 0, 0},
		{"/api/jadwal?search=%25_", "2", 1, 1, 1},
		{"/api/jadwal?search=%20", "1", 3, 1, 3},
		{"/api/jadwal", "1", 3, 1, 3},
	} {
		t.Run(tc.path, func(t *testing.T) {
			resp, err := app.Test(httptest.NewRequest("GET", tc.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				t.Fatalf("status = %d, want 200", resp.StatusCode)
			}
			var result struct {
				Data dto.JadwalListResponse `json:"data"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
			got := result.Data
			if got.Total != tc.total || got.TotalPage != tc.pages || got.Data == nil || len(got.Data) != tc.count {
				t.Fatalf("unexpected page: %+v", got)
			}
			if tc.count > 0 && got.Data[0].ID != tc.first {
				t.Errorf("first id = %s, want %s", got.Data[0].ID, tc.first)
			}
		})
	}
}
