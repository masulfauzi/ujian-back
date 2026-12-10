package service

import (
	"testing"

	"backend/internal/utils"
)

func TestPetakanJawabanAsli(t *testing.T) {
	str := func(s string) *string { return &s }
	no := 1
	// Dua peserta memilih opsi asli yang sama, tetapi posisi tampilannya bisa berbeda.
	buat := func() []analisisJawabanRow {
		var rows []analisisJawabanRow
		for _, p := range []string{"p1", "p2", "p3", "p4", "p5"} {
			order := utils.OpsiOrder(p, "s1")
			rows = append(rows,
				analisisJawabanRow{IDPeserta: p, IDSoal: str("s1"), Jenis: str("pg"), NoSoal: &no, Jawaban: str(utils.MapHurufOpsi("C", order, false))},
				analisisJawabanRow{IDPeserta: p, IDSoal: str("s1"), Jenis: str("pgk"), NoSoal: &no, Jawaban: str(utils.MapHurufOpsi("AC", order, false))},
				analisisJawabanRow{IDPeserta: p, IDSoal: str("s1"), Jenis: str("bs"), NoSoal: &no, Jawaban: str("BSB")},
				analisisJawabanRow{IDPeserta: p, IDSoal: str("s1"), Jenis: str("pg"), NoSoal: &no},
				analisisJawabanRow{IDPeserta: p},
			)
		}
		return rows
	}

	ingin := map[string]string{"pg": "C", "pgk": "AC", "bs": "BSB"}
	rows := buat()
	petakanJawabanAsli(rows, 1)
	for _, r := range rows {
		if r.Jawaban != nil && *r.Jawaban != ingin[*r.Jenis] {
			t.Errorf("peserta=%s jenis=%s: %s, ingin %s", r.IDPeserta, *r.Jenis, *r.Jawaban, ingin[*r.Jenis])
		}
	}

	asal, tanpaAcak := buat(), buat()
	petakanJawabanAsli(tanpaAcak, 0)
	for i := range asal {
		if asal[i].Jawaban != nil && *asal[i].Jawaban != *tanpaAcak[i].Jawaban {
			t.Errorf("acak_opsi=0 tidak boleh mengubah jawaban: %s -> %s", *asal[i].Jawaban, *tanpaAcak[i].Jawaban)
		}
	}
}
