package http

import (
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"gofib3svelte/internal/entity"
	"gofib3svelte/internal/middleware"
	"gofib3svelte/internal/usecase"

	"github.com/gofiber/fiber/v3"
)

type ItemHandler struct {
	usecase usecase.ItemUsecase
}

func NewItemHandler(app *fiber.App, u usecase.ItemUsecase, jwtSecret string) {
	handler := &ItemHandler{
		usecase: u,
	}

	api := app.Group("/api", middleware.Protected(jwtSecret))

	api.Get("/items/export/pdf", handler.ExportPDF)
	api.Get("/items", handler.FindAll)
	api.Get("/items/:id", handler.FindByID)
	api.Post("/items", handler.Create)
	api.Put("/items/:id", handler.Update)
	api.Delete("/items/:id", handler.Delete)
}

func (h *ItemHandler) ExportPDF(c fiber.Ctx) error {
	pdfBytes, err := h.usecase.ExportPDF()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename=items.pdf")
	return c.Send(pdfBytes)
}

func (h *ItemHandler) FindAll(c fiber.Ctx) error {
	items, err := h.usecase.FindAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(items)
}

func (h *ItemHandler) FindByID(c fiber.Ctx) error {
	id := c.Params("id")
	item, err := h.usecase.FindByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(item)
}

func (h *ItemHandler) Create(c fiber.Ctx) error {
	// Parse multipart form
	// We need to manually extract fields because bodyparser usually handles json
	// But fiber's Bind().Body should handle multipart too if struct tags form are present?
	// The entity has json tags. Let's try to get form values directly or use body parser if it supports form.
	// Fiber v3 Bind().Body() supports cleaning and validation, but for multipart it handles files separately usually.

	// Let's do manual extraction for simplicity with multipart/form-data

	name := c.FormValue("name")
	type_ := c.FormValue("type")
	description := c.FormValue("description")
	currency := c.FormValue("currency")
	qtyStr := c.FormValue("qty")
	priceStr := c.FormValue("price")
	status := c.FormValue("status")

	qty, _ := strconv.Atoi(qtyStr)
	price, _ := strconv.ParseFloat(priceStr, 64)

	// Image Upload
	file, err := c.FormFile("image")
	var imagePath string
	if err == nil {
		// Save file
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(file.Filename))
		imagePath = filepath.Join("uploads", filename)
		if err := c.SaveFile(file, imagePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save image"})
		}
		imagePath = filename // Store relative/filename
	}

	item := &entity.Item{
		Name:        name,
		Type:        type_,
		Description: description,
		Currency:    currency,
		Qty:         qty,
		Price:       price,
		Status:      status,
		Image:       imagePath,
	}

	// Validate required fields (Basic check, normally use validator library)
	if item.Name == "" || item.Type == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing required fields"})
	}

	// Log the input data
	fmt.Printf("Create Item Input: %+v\n", item)

	if err := h.usecase.Create(item); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *ItemHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")

	name := c.FormValue("name")
	type_ := c.FormValue("type")
	description := c.FormValue("description")
	currency := c.FormValue("currency")
	qtyStr := c.FormValue("qty")
	priceStr := c.FormValue("price")
	status := c.FormValue("status")

	qty, _ := strconv.Atoi(qtyStr)
	price, _ := strconv.ParseFloat(priceStr, 64)

	item := &entity.Item{
		ID:          id,
		Name:        name,
		Type:        type_,
		Description: description,
		Currency:    currency,
		Qty:         qty,
		Price:       price,
		Status:      status,
	}

	// Log the input data
	fmt.Printf("Update Item Input (ID: %s): %+v\n", id, item)

	// Image Upload (Optional on update)
	file, err := c.FormFile("image")
	if err == nil {
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(file.Filename))
		imagePath := filepath.Join("uploads", filename)
		if err := c.SaveFile(file, imagePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save image"})
		}
		item.Image = filename
	}

	if err := h.usecase.Update(item); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(item)
}

func (h *ItemHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.usecase.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
