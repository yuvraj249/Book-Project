package models

type Book struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	Genre         string  `json:"genre"`
	Statistics    int     `json:"stats"`
	Rating        float64 `json:"rating"`
	Date          string  `json:"date"`
	ReadingStatus string  `json:"status"`
	Pages         int     `json:"pages"`
}
