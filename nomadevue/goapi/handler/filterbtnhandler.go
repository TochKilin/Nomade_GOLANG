package handler

import (
	"github.com/gofiber/fiber/v2"

	"goapi/data"
)

func FilterbtnHandler(c *fiber.Ctx) error {
	return c.JSON(data.GetFilterBtnData())
}
