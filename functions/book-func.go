package functions

import (
	"Book-Catalog/models"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func AddBook(list []models.Book, b models.Book) ([]models.Book, bool) {
	for _, model := range list {
		if model.Title == b.Title && model.Author == b.Author {
			fmt.Println("Book already added")
			return list, false
		}
	}
	b.ID = len(list) + 1
	list = append(list, b)
	return list, true
}

func DeleteBook(list []models.Book, id int) []models.Book {
	index := -1
	for i, b := range list {
		if b.ID == id {
			index = i
			break
		}

	}
	if index == -1 {
		return list
	}
	list = append(list[:index], list[index+1:]...)

	for i := range list {
		list[i].ID = i + 1
	}
	return list
}

func EditBook(list []models.Book, edited models.Book, id int) []models.Book {
	for i, book := range list {
		if book.ID == id {
			edited.ID = id
			list[i] = edited
			break
		}
	}
	return list
}

func ReadingByStatus(list []models.Book, status string) []models.Book {
	var filterby []models.Book
	for _, b := range list {
		if strings.EqualFold(b.ReadingStatus, status) {
			filterby = append(filterby, b)
		}
	}
	return filterby
}

func FilterByPages(list []models.Book, min, max int) []models.Book {
	var filterby []models.Book
	for _, b := range list {
		if min > 0 && max > 0 {

			if b.Pages >= min && b.Pages <= max {
				filterby = append(filterby, b)
			}
		} else if min > 0 {

			if b.Pages >= min {
				filterby = append(filterby, b)
			}
		} else if max > 0 {

			if b.Pages <= max {
				filterby = append(filterby, b)
			}
		} else {

			filterby = append(filterby, b)
		}
	}
	return filterby
}

func FilterByDate(list []models.Book, startDate, endDate string) []models.Book {
	var filterby []models.Book
	start, err1 := time.Parse("2006-01-02", startDate)
	end, err2 := time.Parse("2006-01-02", endDate)
	if err1 != nil || err2 != nil {
		fmt.Println("Invalid Date ; Use valid date format")
		return filterby
	}
	for _, b := range list {
		bookDate, err := time.Parse("2006-01-02", b.Date)
		if err != nil {
			continue
		}
		if bookDate.After(start) || bookDate.After(start) && bookDate.Before(end) || bookDate.Before(end) {
			filterby = append(filterby, b)
		}

	}
	return filterby
}

func TotalCount(list []models.Book) int {
	return len(list)
}

func GenreByCount(list []models.Book) map[string]int {
	genrebyCount := make(map[string]int)
	for _, b := range list {
		genrebyCount[b.Genre]++
	}
	return genrebyCount
}

// func ViewByBooks(list []models.Book) {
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

// 	fmt.Println("----------------------------------------------------------------------------------------------------------------------------")
// }

func FilterBy(list []models.Book, field, value string) []models.Book {

	var filterby []models.Book

	for _, e := range list {
		switch strings.ToLower(field) {
		case "author":
			if strings.EqualFold(e.Author, value) {
				filterby = append(filterby, e)
			}
		case "title":
			if strings.EqualFold(e.Title, value) {
				filterby = append(filterby, e)
			}
		case "rating":
			ratingValue, err := strconv.ParseFloat(value, 64)
			if err == nil && e.Rating == float64(ratingValue) {
				filterby = append(filterby, e)
			}
		default:
			continue

		}
	}
	return filterby

}
