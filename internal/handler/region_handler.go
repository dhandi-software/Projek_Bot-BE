package handler

import (
	"bot_be/internal/service"

	"github.com/gofiber/fiber/v2"
)

type RegionHandler struct {
	regionService service.RegionService
}

func NewRegionHandler(regionService service.RegionService) *RegionHandler {
	return &RegionHandler{
		regionService: regionService,
	}
}

func (h *RegionHandler) GetCountries(c *fiber.Ctx) error {
	search := c.Query("search", c.Query("q", ""))
	countries := h.regionService.GetCountries(search)

	return c.JSON(fiber.Map{
		"status": "success",
		"total":  len(countries),
		"data":   countries,
	})
}

func (h *RegionHandler) GetStates(c *fiber.Ctx) error {
	country := c.Query("country", "")
	search := c.Query("search", c.Query("q", ""))

	states := h.regionService.GetStates(country, search)

	return c.JSON(fiber.Map{
		"status":  "success",
		"country": country,
		"total":   len(states),
		"data":    states,
	})
}
