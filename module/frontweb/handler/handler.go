package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"license-api/module/frontweb/dto"
	"license-api/module/frontweb/ports"
	"license-api/module/frontweb/services"
)

type Handler struct {
	svc ports.Service
}

func NewHandler(svc *services.Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h Handler) GetAccount(ctx *fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(dto.ApiResponse{
		Status:     "success",
		Data:       "Hello",
		Message:    "OK",
		StatusCode: http.StatusOK,
	})
}
