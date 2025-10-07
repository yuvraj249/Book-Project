package main

import (
	// "Book-Catalog/functions"
	// "Book-Catalog/models"
	// "Book-Catalog/storage"
	// "Book-Catalog/utils"
	"fmt"
	// "os"
)

// const filename = "books.json"

func main() {
	fmt.Println("hello world")
	// 	books, err := storage.LoadFromFile(filename)
	// 	if err != nil {
	// 		fmt.Println("Error loading books:", err)
	// 		return
	// 	}

	// 	for {

	// 		fmt.Println("\n--- Book Catalog ---")
	// 		fmt.Println("1. Add Book")
	// 		fmt.Println("2. Delete Book")
	// 		fmt.Println("3. Edit Book")
	// 		fmt.Println("4. View All Books")
	// 		fmt.Println("5. Filter by Author/Title/Rating")
	// 		fmt.Println("6. Filter by Pages")
	// 		fmt.Println("7. Filter by Date")
	// 		fmt.Println("8. Filter by Reading Status")
	// 		fmt.Println("9. Genre Statistics")
	// 		fmt.Println("0. Exit")

	// 		choice := utils.ReadInt("Enter your choice: ")

	// 		switch choice {
	// 		case 1:
	// 			book := utils.ReadBook(len(books) + 1)
	// 			var added bool
	// 			books, added = functions.AddBook(books, book)
	// 			if added {
	// 				fmt.Println("Book added successfully!")
	// 			}

	// 		case 2:
	// 			id := utils.ReadInt("Enter Book ID to delete: ")
	// 			books = functions.DeleteBook(books, id)
	// 			fmt.Println(" Book deleted successfully!")

	// 		case 3:
	// 			id := utils.ReadInt("Enter Book ID to edit: ")
	// 			editedBook := utils.ReadBook(id)
	// 			books = functions.EditBook(books, editedBook, id)
	// 			fmt.Println("Book updated successfully!")

	// 		case 4:

	// 			DisplayBooks(books)

	// 		case 5:

	// 			field := utils.ReadString("Enter field to filter (author/title/rating): ")
	// 			value := utils.ReadString("Enter value to search: ")
	// 			filterby := functions.FilterBy(books, field, value)
	// 			DisplayBooks(filterby)

	// 		case 6:

	// 			min := utils.ReadInt("Enter minimum pages (0 if not needed): ")
	// 			max := utils.ReadInt("Enter maximum pages (0 if not needed): ")
	// 			filterby := functions.FilterByPages(books, min, max)
	// 			DisplayBooks(filterby)

	// 		case 7:

	// 			start := utils.ReadDate("Enter start date (YYYY-MM-DD): ")
	// 			end := utils.ReadDate("Enter end date (YYYY-MM-DD): ")
	// 			filterby := functions.FilterByDate(books, start, end)
	// 			DisplayBooks(filterby)

	// 		case 8:

	// 			status := utils.ReadString("Enter Reading Status (Completed/In Progress/Not Started): ")
	// 			filterby := functions.ReadingByStatus(books, status)
	// 			DisplayBooks(filterby)

	// 		case 9:
	// 			stats := functions.GenreByCount(books)
	// 			fmt.Println("\n--- Genre Statistics ---")
	// 			for genre, count := range stats {
	// 				fmt.Printf("%-20s : %d\n", genre, count)
	// 			}

	// 		case 0:
	// 			err := storage.SaveToFile(filename, books)
	// 			if err != nil {
	// 				fmt.Println("Error saving books:", err)
	// 			} else {
	// 				fmt.Println("Data saved successfully. Exiting...")
	// 			}
	// 			os.Exit(0)

	// 		default:
	// 			fmt.Println("Invalid choice. Try again.")
	// 		}

	// 		err := storage.SaveToFile(filename, books)
	// 		if err != nil {
	// 			fmt.Println("Error saving books:", err)
	// 		}
	// 	}
	// }

	// func DisplayBooks(list []models.Book) {
	// 	if len(list) == 0 {
	// 		fmt.Println("No books found.")
	// 		return
	// 	}

	// 	fmt.Printf("\n%-5s %-20s %-20s %-15s %-10s %-12s %-15s %-6s %-6s\n",
	// 		"ID", "Title", "Author", "Genre", "Stats", "Date", "Reading Status", "Rating", "Pages")
	// 	fmt.Println("----------------------------------------------------------------------------------------------------------------------------")

	// 	for _, b := range list {
	// 		fmt.Printf("%-5d %-20s %-20s %-15s %-10d %-12s %-15s %-6.1f %-6d\n",
	// 			b.ID, b.Title, b.Author, b.Genre, b.Statistics, b.Date, b.ReadingStatus, b.Rating, b.Pages)
	// 	}

	// fmt.Println("----------------------------------------------------------------------------------------------------------------------------")
}
