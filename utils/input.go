package utils

import (
	"Book-Catalog/models"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func ReadString(message string) string {
	fmt.Println(message)
	reading := bufio.NewReader(os.Stdin)
	input, _ := reading.ReadString('\n')
	return strings.TrimSpace(input)
}

func ReadInt(message string) int {
	for {
		input := ReadString(message)
		value, err := strconv.Atoi(input)
		if err == nil {
			return value
		}
		fmt.Println("Invalid Input")
	}
}

func ReadFloat(message string) float64 {
	for {
		input := ReadString(message)
		value, err := strconv.ParseFloat(input, 64)
		if err == nil {
			return value
		}
		fmt.Println("Invalid input")

	}
}

func ReadDate(message string) string {
	for {
		input := ReadString(message)
		_, err := time.Parse("2006-01-02", input)
		if err == nil {
			return input
		}
		fmt.Println("Invalid Date ")
	}
}

func ReadBook(nextID int) models.Book {
	title := ReadString("Enter Title : ")
	author := ReadString("Enter author name : ")
	genre := ReadString("Enter Genre : ")
	stats := ReadInt("Enter Statistics : ")
	rating := ReadFloat("Enter Rating (1-10) : ")
	date := ReadDate("Enter Date (YYYY-MM-DD): ")
	status := ReadString("Enter Reading Status (Completed/In Progress/Not Started): ")
	pages := ReadInt("Enter number of Pages: ")
	return models.Book{
		ID:            nextID,
		Title:         title,
		Author:        author,
		Genre:         genre,
		Statistics:    stats,
		Rating:        rating,
		Date:          date,
		ReadingStatus: status,
		Pages:         pages,
	}

}

func ReadChoice(message string) bool {
	for {
		input := strings.ToLower(ReadString(message + "(y/n) : "))
		switch input {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
		fmt.Println("Invalid Choice")
	}
}
