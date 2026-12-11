package service

import "backend/internal/modules/nilai/dto"

func (s *nilaiService) HitungUlangJadwal(idJadwal string, terapkan bool) (*dto.HitungUlangJadwalResponse, error) {
	rows, jumlahJawaban, err := s.repo.HitungUlangJadwal(idJadwal, terapkan)
	if err != nil {
		return nil, err
	}
	perubahan := make([]dto.PerubahanNilai, 0, len(rows))
	ditutup := 0
	for _, row := range rows {
		perubahan = append(perubahan, dto.PerubahanNilai(row))
		if row.Ditutup {
			ditutup++
		}
	}
	return &dto.HitungUlangJadwalResponse{
		IDJadwal:            idJadwal,
		Diterapkan:          terapkan,
		JumlahPerubahan:     len(perubahan),
		JumlahDitutup:       ditutup,
		JumlahJawabanDiubah: jumlahJawaban,
		Perubahan:           perubahan,
	}, nil
}
