package controller

import (
	"errors"

	"backend/internal/helpers"
	"backend/internal/modules/sinkron/dto"
	"backend/internal/modules/sinkron/service"

	"github.com/gofiber/fiber/v2"
)

type SinkronController struct {
	service service.SinkronService
}

func NewSinkronController(service service.SinkronService) *SinkronController {
	return &SinkronController{service: service}
}

// errorSinkron memetakan error sinkronisasi ke status HTTP.
func errorSinkron(ctx *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrKonfirmasi), errors.Is(err, service.ErrKonfirmasiBankSoal),
		errors.Is(err, service.ErrKonfirmasiSatuBank), errors.Is(err, service.ErrIDBankTidakValid),
		errors.Is(err, service.ErrBelumDikonfigurasi):
		return helpers.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	case errors.Is(err, service.ErrBankTidakDitemukan):
		return helpers.ErrorResponse(ctx, fiber.StatusNotFound, err.Error(), nil)
	case errors.Is(err, service.ErrUjianBerlangsung), errors.Is(err, service.ErrBankSudahDipakai):
		return helpers.ErrorResponse(ctx, fiber.StatusConflict, err.Error(), nil)
	case errors.Is(err, service.ErrSianida):
		return helpers.ErrorResponse(ctx, fiber.StatusBadGateway, err.Error(), nil)
	default:
		return helpers.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}
}

// SinkronSiswa godoc
// @Summary Sinkronisasi data siswa dari sianida (reset total)
// @Description Hanya admin. Menarik siswa aktif semester berjalan dari sianida (GET /api/ujian/siswa) lalu MENGGANTI seluruh data jurusan, kelas, dan peserta. Nilai, jawaban, dan jadwal_kelas ikut DIHAPUS PERMANEN, jadi jadwal harus ditugaskan ulang ke kelas setelahnya. Jalankan dulu dengan dry_run=true untuk melihat ringkasan tanpa mengubah data. Untuk menjalankan sungguhan kirim dry_run=false dan konfirmasi "HAPUS SEMUA DATA SISWA". Ditolak jika ada ujian yang aktif dalam 2 jam terakhir. Siswa yang belum punya akun sianida (belum aktivasi) TETAP disinkronkan dengan username sementara NISN (atau NIS) dan dilaporkan di field belum_punya_akun; mereka bisa login ujian setelah aktivasi akun sianida. Field dilewati hanya berisi siswa yang benar-benar tidak bisa dimasukkan (username dobel, kelas tidak dikenal, NISN/NIS kosong). ID jurusan/kelas/peserta memakai UUID dari sianida sehingga stabil di setiap sinkronisasi.
// @Tags Sinkron
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.SinkronRequest true "dry_run & konfirmasi"
// @Success 200 {object} helpers.Response{data=dto.SinkronResponse} "Ringkasan pratinjau / hasil sinkronisasi"
// @Failure 400 {object} helpers.Response "Format request salah, konfirmasi tidak sesuai, atau belum dikonfigurasi"
// @Failure 401 {object} helpers.Response "Token tidak ada/tidak valid"
// @Failure 403 {object} helpers.Response "Akses hanya untuk admin"
// @Failure 409 {object} helpers.Response "Masih ada ujian yang sedang berlangsung"
// @Failure 502 {object} helpers.Response "Sianida tidak bisa dihubungi atau membalas error"
// @Failure 500 {object} helpers.Response "Gagal menyimpan data (transaksi dibatalkan, data lama utuh)"
// @Router /sinkron/siswa [post]
func (c *SinkronController) SinkronSiswa(ctx *fiber.Ctx) error {
	var req dto.SinkronRequest
	if err := ctx.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request format", nil)
	}

	resp, err := c.service.SinkronSiswa(&req)
	if err != nil {
		return errorSinkron(ctx, err)
	}

	msg := "Sinkronisasi siswa berhasil"
	if resp.DryRun {
		msg = "Pratinjau sinkronisasi siswa (belum ada data yang diubah)"
	}
	return helpers.SuccessResponse(ctx, fiber.StatusOK, msg, resp)
}

// SinkronBankSoal godoc
// @Summary Sinkronisasi bank soal dari sianida (reset total)
// @Description Hanya admin. Menarik SEMUA bank soal semester aktif dari sianida (status draft maupun final) beserta soalnya (GET /api/ujian/bank-soal), lalu MENGGANTI seluruh bank soal & soal. JADWAL ikut DIHAPUS PERMANEN beserta section, jadwal_kelas, nilai, dan jawaban, sehingga jadwal harus dibuat ulang setelahnya. Mapel tidak dihapus: mapel sianida dicocokkan lewat nama, yang belum ada dibuat otomatis. Gambar soal diunduh dari sianida ke MinIO (bisa memakan waktu beberapa menit); gambar yang gagal dilaporkan di peringatan.gambar_gagal. Soal tidak valid (mis. kunci kosong di bank draft) dilewati dan dilaporkan di peringatan.soal_dilewati. Jalankan dulu dengan dry_run=true; untuk sungguhan kirim dry_run=false dan konfirmasi "HAPUS SEMUA BANK SOAL". Ditolak jika ada ujian yang aktif dalam 2 jam terakhir.
// @Tags Sinkron
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.SinkronBankSoalRequest true "dry_run & konfirmasi"
// @Success 200 {object} helpers.Response{data=dto.SinkronBankSoalResponse} "Ringkasan pratinjau / hasil sinkronisasi"
// @Failure 400 {object} helpers.Response "Format request salah, konfirmasi tidak sesuai, atau belum dikonfigurasi"
// @Failure 401 {object} helpers.Response "Token tidak ada/tidak valid"
// @Failure 403 {object} helpers.Response "Akses hanya untuk admin"
// @Failure 409 {object} helpers.Response "Masih ada ujian yang sedang berlangsung"
// @Failure 502 {object} helpers.Response "Sianida tidak bisa dihubungi, membalas error, atau tidak ada bank soal"
// @Failure 500 {object} helpers.Response "Gagal menyimpan data (transaksi dibatalkan, data lama utuh)"
// @Router /sinkron/bank-soal [post]
func (c *SinkronController) SinkronBankSoal(ctx *fiber.Ctx) error {
	var req dto.SinkronBankSoalRequest
	if err := ctx.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request format", nil)
	}

	resp, err := c.service.SinkronBankSoal(&req)
	if err != nil {
		return errorSinkron(ctx, err)
	}

	msg := "Sinkronisasi bank soal berhasil"
	if resp.DryRun {
		msg = "Pratinjau sinkronisasi bank soal (belum ada data yang diubah)"
	}
	return helpers.SuccessResponse(ctx, fiber.StatusOK, msg, resp)
}

// DaftarBankSoalSianida godoc
// @Summary Daftar bank soal di sianida (untuk sinkron per bank)
// @Description Hanya admin. Daftar ringkas semua bank soal semester aktif di sianida (draft & final, tanpa isi soal), beserta keadaannya di aplikasi ujian: sudah_ada (pernah disinkron), jumlah_soal_ujian, jumlah_jadwal yang memakai, dan sudah_dipakai_ujian (sinkron ulang akan ditolak). Pakai id dari daftar ini untuk POST /sinkron/bank-soal/{id}.
// @Tags Sinkron
// @Produce json
// @Security BearerAuth
// @Success 200 {object} helpers.Response{data=dto.DaftarBankSoalSianidaResponse} "Daftar bank soal sianida"
// @Failure 401 {object} helpers.Response "Token tidak ada/tidak valid"
// @Failure 403 {object} helpers.Response "Akses hanya untuk admin"
// @Failure 502 {object} helpers.Response "Sianida tidak bisa dihubungi atau membalas error"
// @Router /sinkron/bank-soal/sianida [get]
func (c *SinkronController) DaftarBankSoalSianida(ctx *fiber.Ctx) error {
	resp, err := c.service.DaftarBankSoalSianida()
	if err != nil {
		return errorSinkron(ctx, err)
	}
	return helpers.SuccessResponse(ctx, fiber.StatusOK, "Daftar bank soal sianida", resp)
}

// SinkronSatuBankSoal godoc
// @Summary Sinkronisasi satu bank soal dari sianida
// @Description Hanya admin. Menarik satu bank soal (draft maupun final) dari sianida beserta soalnya. Bank yang belum ada di aplikasi ujian DITAMBAHKAN; bank yang sudah ada (ID sama, hasil sinkron sebelumnya) DIPERBARUI: semua soalnya diganti versi terbaru. Bank soal lain tidak disentuh. Jadwal yang memakai bank ini TETAP ADA; jika jumlah soal berubah, section jadwal tersebut dihapus (lihat section_dihapus) dan harus diatur ulang. Ditolak 409 jika jadwal yang memakai bank ini sudah ada siswa yang mulai ujian (dicek juga saat pratinjau). Gambar diunduh ke MinIO. Jalankan dulu dengan dry_run=true; untuk sungguhan kirim dry_run=false dan konfirmasi "SINKRON BANK SOAL".
// @Tags Sinkron
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID bank soal di sianida (uuid), dari GET /sinkron/bank-soal/sianida"
// @Param request body dto.SinkronSatuBankSoalRequest true "dry_run & konfirmasi"
// @Success 200 {object} helpers.Response{data=dto.SinkronSatuBankSoalResponse} "Ringkasan pratinjau / hasil sinkronisasi"
// @Failure 400 {object} helpers.Response "ID tidak valid, format request salah, atau konfirmasi tidak sesuai"
// @Failure 401 {object} helpers.Response "Token tidak ada/tidak valid"
// @Failure 403 {object} helpers.Response "Akses hanya untuk admin"
// @Failure 404 {object} helpers.Response "Bank soal tidak ditemukan di sianida"
// @Failure 409 {object} helpers.Response "Bank soal sudah dipakai ujian (ada nilai siswa)"
// @Failure 502 {object} helpers.Response "Sianida tidak bisa dihubungi atau membalas error"
// @Failure 500 {object} helpers.Response "Gagal menyimpan data (transaksi dibatalkan, data lama utuh)"
// @Router /sinkron/bank-soal/{id} [post]
func (c *SinkronController) SinkronSatuBankSoal(ctx *fiber.Ctx) error {
	var req dto.SinkronSatuBankSoalRequest
	if err := ctx.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request format", nil)
	}

	resp, err := c.service.SinkronSatuBankSoal(ctx.Params("id"), &req)
	if err != nil {
		return errorSinkron(ctx, err)
	}

	msg := "Sinkronisasi bank soal berhasil"
	if resp.DryRun {
		msg = "Pratinjau sinkronisasi bank soal (belum ada data yang diubah)"
	}
	return helpers.SuccessResponse(ctx, fiber.StatusOK, msg, resp)
}
