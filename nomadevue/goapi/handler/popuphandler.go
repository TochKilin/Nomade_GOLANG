package handler

import (
	"github.com/gofiber/fiber/v2"

	"goapi/data"
)

func PopupHandler(c *fiber.Ctx) error {
	return c.JSON(data.GetPopupData())
}
