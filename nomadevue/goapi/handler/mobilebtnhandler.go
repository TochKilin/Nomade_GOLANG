package handler

import (
	"github.com/gofiber/fiber/v2"

	"goapi/data"
)

func MobilebtnHandler(c *fiber.Ctx) error {
	return c.JSON(data.GetMobileBtnData())
}
