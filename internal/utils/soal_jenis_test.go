package utils

import (
	"strings"
	"testing"
)

func TestHitungSkor(t *testing.T) {
	for _, tc := range []struct {
		jenis, jawaban, kunci string
		skor, benar           int
	}{
		{"pg", "A", "A", 1, 1},
		{"pgk", "CA", "AC", 2, 1},
		{"pgk", "A", "AC", 0, 0},
		{"pgk", "ACD", "AC", 0, 0},
		{"bs", "BSB", "BSB", 2, 1},
		{"bs", "BSS", "BSB", 1, 0},
	} {
		jawaban, err := NormalizeJawaban(tc.jenis, tc.jawaban)
		if err != nil {
			t.Fatal(err)
		}
		if skor, benar := HitungSkor(tc.jenis, jawaban, tc.kunci); skor != tc.skor || benar != tc.benar {
			t.Errorf("%s %s: got (%d, %d), want (%d, %d)", tc.jenis, tc.jawaban, skor, benar, tc.skor, tc.benar)
		}
	}
}

func TestOpsiOrderBolakBalik(t *testing.T) {
	for _, peserta := range []string{"p1", "p2", "p3", "p4"} {
		order := OpsiOrder(peserta, "s1")
		if a, b := strings.Join(order, ""), strings.Join(OpsiOrder(peserta, "s1"), ""); a != b {
			t.Fatalf("urutan tidak deterministik: %s != %s", a, b)
		}
		for _, huruf := range []string{"A", "B", "C", "D", "E", "AC", "BDE"} {
			tampilan := MapHurufOpsi(huruf, order, false)
			if got := MapHurufOpsi(tampilan, order, true); got != huruf {
				t.Errorf("peserta=%s %s -> %s -> %s", peserta, huruf, tampilan, got)
			}
		}
	}
}

func TestNilaiJawaban(t *testing.T) {
	tampil := func(huruf string) string { return MapHurufOpsi(huruf, OpsiOrder("p", "s"), false) }
	for _, tc := range []struct {
		jenis, kunci, jawaban string
		acak                  bool
		skor, benar           int
	}{
		{"pg", "B", "B", false, 1, 1},
		{"pg", "C", "B", false, 0, 0},
		{"pg", "B", tampil("B"), true, 1, 1},
		{"pg", "C", tampil("B"), true, 0, 0},
		{"pgk", "AC", tampil("AC"), true, 2, 1},
		{"bs", "BSB", "BSB", true, 2, 1},
		{"bs", "BSS", "BSB", true, 1, 0},
	} {
		skor, benar := NilaiJawaban(tc.jenis, tc.kunci, tc.jawaban, "p", "s", tc.acak)
		if skor != tc.skor || benar != tc.benar {
			t.Errorf("%+v: skor=%d benar=%d", tc, skor, benar)
		}
	}
}
