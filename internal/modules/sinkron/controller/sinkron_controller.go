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
		switch {
		case errors.Is(err, service.ErrKonfirmasi), errors.Is(err, service.ErrBelumDikonfigurasi):
			return helpers.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
		case errors.Is(err, service.ErrUjianBerlangsung):
			return helpers.ErrorResponse(ctx, fiber.StatusConflict, err.Error(), nil)
		case errors.Is(err, service.ErrSianida):
			return helpers.ErrorResponse(ctx, fiber.StatusBadGateway, err.Error(), nil)
		default:
			return helpers.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
		}
	}

	msg := "Sinkronisasi siswa berhasil"
	if resp.DryRun {
		msg = "Pratinjau sinkronisasi siswa (belum ada data yang diubah)"
	}
	return helpers.SuccessResponse(ctx, fiber.StatusOK, msg, resp)
}
