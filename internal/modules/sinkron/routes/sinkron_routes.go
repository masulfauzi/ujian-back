package routes

import (
	"backend/internal/middleware"
	"backend/internal/modules/sinkron/controller"
	"backend/internal/modules/sinkron/service"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupSinkronRoutes(app *fiber.App, db *gorm.DB) {
	svc := service.NewSinkronService(db)
	ctrl := controller.NewSinkronController(svc)

	sinkron := app.Group("/api/sinkron", middleware.JWTAuth(), middleware.AdminOnly())
	sinkron.Post("/siswa", ctrl.SinkronSiswa)
}
