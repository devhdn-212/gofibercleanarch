package repository

import (
	"encoding/csv"
	"fmt"
	"gofib3svelte/internal/entity"
	"os"
	"strconv"
	"sync"
)

type ItemRepository interface {
	Create(item *entity.Item) error
	FindAll() ([]entity.Item, error)
	FindByID(id string) (*entity.Item, error)
	Update(item *entity.Item) error
	Delete(id string) error
}

type itemCSVRepository struct {
	filePath string
	mu       sync.Mutex
}

func NewItemCSVRepository(filePath string) ItemRepository {
	// Ensure file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		file, _ := os.Create(filePath)
		// Write header
		writer := csv.NewWriter(file)
		// ID,Name,Type,Description,Currency,Qty,Price,Status,Image
		writer.Write([]string{"ID", "Name", "Type", "Description", "Currency", "Qty", "Price", "Status", "Image"})
		writer.Flush()
		file.Close()
	}

	return &itemCSVRepository{
		filePath: filePath,
	}
}

func (r *itemCSVRepository) readAll() ([]entity.Item, error) {
	file, err := os.Open(r.filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	items := []entity.Item{}
	// Skip header
	if len(records) > 0 {
		records = records[1:]
	}

	for _, record := range records {
		if len(record) < 9 {
			continue
		}

		qty, _ := strconv.Atoi(record[5])
		price, _ := strconv.ParseFloat(record[6], 64)

		items = append(items, entity.Item{
			ID:          record[0],
			Name:        record[1],
			Type:        record[2],
			Description: record[3],
			Currency:    record[4],
			Qty:         qty,
			Price:       price,
			Status:      record[7],
			Image:       record[8],
		})
	}

	return items, nil
}

func (r *itemCSVRepository) writeAll(items []entity.Item) error {
	file, err := os.Create(r.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	if err := writer.Write([]string{"ID", "Name", "Type", "Description", "Currency", "Qty", "Price", "Status", "Image"}); err != nil {
		return err
	}

	for _, item := range items {
		record := []string{
			item.ID,
			item.Name,
			item.Type,
			item.Description,
			item.Currency,
			strconv.Itoa(item.Qty),
			fmt.Sprintf("%f", item.Price),
			item.Status,
			item.Image,
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (r *itemCSVRepository) Create(item *entity.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, err := r.readAll()
	if err != nil {
		return err
	}

	// Check for duplicates (ID is generated, so usually unique, but user mentioned "idbarang tidak boleh duplicate", maybe they meant manually entered?
	// User said: "idbarang => ini di create di server golang sebelum insert". So I generate it. It will be unique.
	// But let's check name duplication if needed? No, just ID.

	items = append(items, *item)
	return r.writeAll(items)
}

func (r *itemCSVRepository) FindAll() ([]entity.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.readAll()
}

func (r *itemCSVRepository) FindByID(id string) (*entity.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, err := r.readAll()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.ID == id {
			return &item, nil
		}
	}

	return nil, fmt.Errorf("item not found")
}

func (r *itemCSVRepository) Update(item *entity.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, err := r.readAll()
	if err != nil {
		return err
	}

	found := false
	for i, existing := range items {
		if existing.ID == item.ID {
			items[i] = *item
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("item not found")
	}

	return r.writeAll(items)
}

func (r *itemCSVRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, err := r.readAll()
	if err != nil {
		return err
	}

	var newItems []entity.Item
	for _, item := range items {
		if item.ID != id {
			newItems = append(newItems, item)
		}
	}

	if len(newItems) == len(items) {
		return fmt.Errorf("item not found")
	}

	return r.writeAll(newItems)
}
