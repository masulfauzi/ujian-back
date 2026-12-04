package service

import "backend/internal/modules/nilai/dto"

func (s *nilaiService) HitungUlangJadwal(idJadwal string, terapkan bool) (*dto.HitungUlangJadwalResponse, error) {
	rows, err := s.repo.HitungUlangJadwal(idJadwal, terapkan)
	if err != nil {
		return nil, err
	}
	perubahan := make([]dto.PerubahanNilai, 0, len(rows))
	for _, row := range rows {
		perubahan = append(perubahan, dto.PerubahanNilai(row))
	}
	return &dto.HitungUlangJadwalResponse{IDJadwal: idJadwal, Diterapkan: terapkan, JumlahPerubahan: len(perubahan), Perubahan: perubahan}, nil
}
