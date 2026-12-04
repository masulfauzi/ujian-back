package utils

import "testing"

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
