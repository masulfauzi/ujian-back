package routes

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"backend/internal/modules/bank_soal/dto"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBankSoalSearchPostgres(t *testing.T) {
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
		`CREATE TEMP TABLE mapel (id text PRIMARY KEY, nama_mapel text)`,
		`CREATE TEMP TABLE bank_soal (id text PRIMARY KEY, id_mapel text, nama_bank_soal text, jml_soal int, deskripsi text, created_at timestamp, updated_at timestamp, deleted_at timestamp)`,
		`INSERT INTO mapel VALUES ('a', 'Mapel Matematika'), ('b', 'Mapel Umum')`,
		`INSERT INTO bank_soal (id, id_mapel, nama_bank_soal, deleted_at) VALUES ('1','a','Akhir',NULL), ('2','b','Matematika 100%_',NULL), ('3','a','Matematika Lama',now()), ('4','b','Zoologi',NULL)`,
	} {
		if err := tx.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	app := fiber.New()
	SetupBankSoalRoutes(app, tx)
	for _, tc := range []struct {
		path, first  string
		total        int64
		pages, count int
	}{
		{"/api/bank-soal?search=%20MaT%20&page_size=1", "1", 2, 2, 1},
		{"/api/bank-soal?search=mat&page_size=1&page=2", "2", 2, 2, 1},
		{"/api/bank-soal/mapel/a?search=mat", "1", 1, 1, 1},
		{"/api/bank-soal/mapel/b?search=mapel%20mat", "", 0, 0, 0},
		{"/api/bank-soal?search=%25_", "2", 1, 1, 1},
		{"/api/bank-soal?search=%20", "1", 3, 1, 3},
		{"/api/bank-soal", "1", 3, 1, 3},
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
				Data dto.BankSoalListResponse `json:"data"`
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
