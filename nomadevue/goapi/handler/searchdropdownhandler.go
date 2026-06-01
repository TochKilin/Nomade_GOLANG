package handler

import (
	"github.com/gofiber/fiber/v2"

	"goapi/data"
)

func SearchDropdownHandler(c *fiber.Ctx) error {
	return c.JSON(data.GetSearchDropdownData())
}
