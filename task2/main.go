package main

import "fmt"

func ids(books []Book) []int {
	result := make([]int, 0, len(books))
	for _, b := range books {
		result = append(result, b.ID)
	}
	return result
}

func main() {
	books := []Book{
		{1, "The Gopher's Handbook", 2026, true},
		{2, "Concurrency in Practice", 2019, false},
		{3, "Web Apps with Gin", 2024, true},
		{4, "Databases for Gophers", 2021, true},
		{5, "Testing in Go", 2018, true},
		{6, "Clean Go Code", 2023, false},
		{7, "Go Patterns", 2025, true},
	}

	recent := Filter(books, func(b Book) bool {
		return b.Available && b.Year >= 2020
	})
	fmt.Println("available since 2020:", ids(recent))

	for page := 1; page <= 4; page++ {
		items, total, err := Paginate(books, page, 3)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("page %d/%d: %v\n", page, total, ids(items))
	}

	if _, _, err := Paginate(books, 1, 0); err != nil {
		fmt.Println("error:", err)
	}

	first, _, err := Paginate(books, 1, 3)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	first = append(first, Book{ID: 99})
	fmt.Printf("after append to page 1, books[3].ID = %d | page: %v\n", books[3].ID, ids(first))

	removed, found := RemoveByID(books, 4)
	fmt.Println("remove 4:", ids(removed), found, "| original:", ids(books))

	_, found = RemoveByID(books, 42)
	fmt.Println("remove 42 found:", found)

	inserted, err := InsertAt(books, 0, Book{ID: 8})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("insert at 0:", ids(inserted))

	if _, err := InsertAt(books, 9, Book{ID: 9}); err != nil {
		fmt.Println("error:", err)
	}
}
