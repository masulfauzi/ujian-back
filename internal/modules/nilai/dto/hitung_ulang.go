package dto

type PerubahanNilai struct {
	IDNilai    string  `json:"id_nilai"`
	IDPeserta  string  `json:"id_peserta"`
	NilaiLama  float64 `json:"nilai_lama"`
	NilaiBaru  float64 `json:"nilai_baru"`
	Ditutup    bool    `json:"ditutup"`
	WktSelesai *string `json:"wkt_selesai"`
}

type HitungUlangJadwalResponse struct {
	IDJadwal            string           `json:"id_jadwal"`
	Diterapkan          bool             `json:"diterapkan"`
	JumlahPerubahan     int              `json:"jumlah_perubahan"`
	JumlahDitutup       int              `json:"jumlah_ditutup"`
	JumlahJawabanDiubah int              `json:"jumlah_jawaban_diubah"`
	Perubahan           []PerubahanNilai `json:"perubahan"`
}
