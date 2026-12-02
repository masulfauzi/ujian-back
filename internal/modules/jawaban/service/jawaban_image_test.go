package service

import (
	"testing"

	"backend/internal/modules/jawaban/repository"
)

func TestDetailToResponseImageURLs(t *testing.T) {
	t.Setenv("MINIO_ENDPOINT", "images.example.test")
	t.Setenv("MINIO_USE_SSL", "true")
	t.Setenv("MINIO_BUCKET", "gambar-soal")

	const base = "https://images.example.test/gambar-soal/"
	const existing = "https://cdn.example.test/b.jpg"
	detail := repository.JawabanWithDetail{
		IDPeserta: "peserta", IDSoal: "soal", Jenis: "pgk",
		GambarSoal: "soal #1.png",
		OpsiA:      "A", OpsiB: "B", OpsiC: "C", OpsiD: "D", OpsiE: "E",
		GambarA: "a.png", GambarB: existing, GambarD: "d.png", GambarE: "e.png",
	}
	want := map[string]string{"A": base + "opsi/a.png", "B": existing, "C": "", "D": base + "opsi/d.png", "E": base + "opsi/e.png"}
	for _, acak := range []int{0, 1} {
		detail.AcakOpsi = acak
		got := detailToResponse(&detail, true)
		if got.GambarSoal != base+"soal/soal%20%231.png" {
			t.Fatalf("gambar_soal: %q", got.GambarSoal)
		}
		options := []string{got.OpsiA, got.OpsiB, got.OpsiC, got.OpsiD, got.OpsiE}
		images := []string{got.GambarA, got.GambarB, got.GambarC, got.GambarD, got.GambarE}
		for i, option := range options {
			if expected, ok := want[option]; !ok || images[i] != expected {
				t.Errorf("acak=%d opsi=%s: gambar = %q, ingin %q", acak, option, images[i], expected)
			}
		}
	}
	if got := detailToResponse(&repository.JawabanWithDetail{}, true); got.GambarSoal != "" {
		t.Errorf("gambar_soal kosong: %q", got.GambarSoal)
	}
}
