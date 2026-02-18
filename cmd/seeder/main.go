package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"

	"github.com/google/uuid"
)

func main() {
	file, err := os.Create("items.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	if err := writer.Write([]string{"ID", "Name", "Type", "Description", "Currency", "Qty", "Price", "Status", "Image"}); err != nil {
		panic(err)
	}

	types := []string{"stock", "nonstock"}
	statuses := []string{"Y", "N"}

	for i := 1; i <= 300; i++ {
		id := uuid.New().String()
		name := fmt.Sprintf("Barang %d", i)
		type_ := types[rand.Intn(len(types))]
		description := fmt.Sprintf("Description for barang %d. This is a dummy item for testing layout and PDF export.", i)
		currency := "IDR"
		qty := rand.Intn(100)
		price := float64(rand.Intn(1000000) + 10000)
		status := statuses[rand.Intn(len(statuses))]
		image := "" // No image for dummy data

		record := []string{
			id,
			name,
			type_,
			description,
			currency,
			strconv.Itoa(qty),
			fmt.Sprintf("%.2f", price),
			status,
			image,
		}

		if err := writer.Write(record); err != nil {
			panic(err)
		}
	}

	fmt.Println("Successfully generated 300 items in items.csv")
}
