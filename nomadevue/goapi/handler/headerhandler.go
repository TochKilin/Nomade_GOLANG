package handler

import (
	"github.com/gofiber/fiber/v2"

	"goapi/data"
)

func HeaderHandler(c *fiber.Ctx) error {
	return c.JSON(data.GetHeaderData())
}
