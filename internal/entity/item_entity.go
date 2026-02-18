package entity

// Item represents the structure of the data in items.csv
// ID,Name,Type,Description,Currency,Qty,Price,Status,Image
type Item struct {
	ID          string  `json:"id"`
	Name        string  `json:"name" validate:"required"`
	Type        string  `json:"type" validate:"required,oneof=stock nonstock"`
	Description string  `json:"description" validate:"required"`
	Currency    string  `json:"currency" validate:"required,eq=IDR"`
	Qty         int     `json:"qty" validate:"required,min=0"`
	Price       float64 `json:"price" validate:"required,min=0"`
	Status      string  `json:"status" validate:"required,oneof=Y N"` // Y: Active, N: Deactive
	Image       string  `json:"image"`                               // Filename
}
