package storage

import (
	"Book-Catalog/models"
	"encoding/json"
	"fmt"
	"os"
)

func LoadFromFile(filename string) ([]models.Book, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Book{}, nil
		}
		return nil, fmt.Errorf("error while reading file : %w", err)
	}
	var book []models.Book
	if err := json.Unmarshal(data, &book); err != nil {
		return nil, fmt.Errorf("json unmarshal error : %w", err)
	}
	return book, nil

}

func SaveToFile(filename string, book []models.Book) error {
	data, err := json.Marshal(book)
	if err != nil {
		return fmt.Errorf("json marshal error : %w", err)
	}
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("error writing to file : %w", err)
	}

	fmt.Println("Books saved successfully to", filename)
	return nil
}
