package dto

type PerubahanNilai struct {
	IDNilai   string  `json:"id_nilai"`
	IDPeserta string  `json:"id_peserta"`
	NilaiLama float64 `json:"nilai_lama"`
	NilaiBaru float64 `json:"nilai_baru"`
}

type HitungUlangJadwalResponse struct {
	IDJadwal        string           `json:"id_jadwal"`
	Diterapkan      bool             `json:"diterapkan"`
	JumlahPerubahan int              `json:"jumlah_perubahan"`
	Perubahan       []PerubahanNilai `json:"perubahan"`
}
