package usecase

import (
	"bytes"
	"fmt"
	"strconv"

	"gofib3svelte/internal/entity"
	"gofib3svelte/internal/repository"

	"github.com/go-pdf/fpdf"
	"github.com/google/uuid"
)

type ItemUsecase interface {
	Create(item *entity.Item) error
	FindAll() ([]entity.Item, error)
	FindByID(id string) (*entity.Item, error)
	Update(item *entity.Item) error
	Delete(id string) error
	ExportPDF() ([]byte, error)
}

type itemUsecase struct {
	repo repository.ItemRepository
}

func NewItemUsecase(repo repository.ItemRepository) ItemUsecase {
	return &itemUsecase{
		repo: repo,
	}
}

func (u *itemUsecase) Create(item *entity.Item) error {
	// Generate UUID
	item.ID = uuid.New().String()
	return u.repo.Create(item)
}

func (u *itemUsecase) FindAll() ([]entity.Item, error) {
	return u.repo.FindAll()
}

func (u *itemUsecase) FindByID(id string) (*entity.Item, error) {
	return u.repo.FindByID(id)
}

func (u *itemUsecase) Update(item *entity.Item) error {
	// Check if exists
	existing, err := u.repo.FindByID(item.ID)
	if err != nil {
		return err
	}

	// Update fields (keep existing ID)
	existing.Name = item.Name
	existing.Type = item.Type
	existing.Description = item.Description
	existing.Currency = item.Currency
	existing.Qty = item.Qty
	existing.Price = item.Price
	existing.Status = item.Status
	// Only update image if new one provided? Usually yes.
	if item.Image != "" {
		existing.Image = item.Image
	}

	return u.repo.Update(existing)
}

func (u *itemUsecase) Delete(id string) error {
	return u.repo.Delete(id)
}

func (u *itemUsecase) ExportPDF() ([]byte, error) {
	items, err := u.repo.FindAll()
	if err != nil {
		return nil, err
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Master Barang Report")
	pdf.Ln(12)

	pdf.SetFont("Arial", "B", 12)
	// Header
	pdf.Cell(40, 10, "Name")
	pdf.Cell(30, 10, "Type")
	pdf.Cell(30, 10, "Price")
	pdf.Cell(20, 10, "Qty")
	pdf.Cell(20, 10, "Status")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 12)
	for _, item := range items {
		pdf.Cell(40, 10, item.Name)
		pdf.Cell(30, 10, item.Type)
		pdf.Cell(30, 10, fmt.Sprintf("%.2f", item.Price))
		pdf.Cell(20, 10, strconv.Itoa(item.Qty))
		status := "Active"
		if item.Status == "N" {
			status = "Deactive"
		}
		pdf.Cell(20, 10, status)
		pdf.Ln(10)
	}

	var buf bytes.Buffer
	err = pdf.Output(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
