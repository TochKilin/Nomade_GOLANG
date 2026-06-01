package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"goapi/handler"
)

func main() {
	app := fiber.New()
	app.Use(cors.New())
	app.Static("/", "./images")
	app.Static("/", "./videos")
	app.Get("/api/carddes", handler.CarddesHandler)
	app.Get("/api/curve", handler.CurveHandler)
	app.Get("/api/footer", handler.FooterBarHandler)
	app.Get("/api/header", handler.HeaderHandler)
	app.Get("/api/filterbtn", handler.FilterbtnHandler)
	app.Get("/api/logodropdown", handler.LogoDropdownHandler)
	app.Get("/api/searchdropdown", handler.SearchDropdownHandler)
	app.Get("/api/mobilebtn", handler.MobilebtnHandler)
	app.Get("/api/popup", handler.PopupHandler)
	app.Get("/api/sidebarlef", handler.SidebarleftHandler)
	app.Get("/api/selectdropdown", handler.SelectdropdownHandler)
	app.Get("/api/cardcity", handler.CardcityHandler)
	app.Listen(":8080")
}
