package main

import "fmt"

type Book struct {
	ID        int
	Title     string
	Year      int
	Available bool
}

func Filter(books []Book, keep func(Book) bool) []Book {
	var result []Book
	for _, b := range books {
		if keep(b) {
			result = append(result, b)
		}
	}
	return result
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 0, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	total := len(books) / size
	if len(books)%size != 0 {
		total++
	}
	if total == 0 {
		total = 1
	}

	if page > total {
		return nil, total, fmt.Errorf("page %d out of range 1-%d", page, total)
	}

	lo := (page - 1) * size
	hi := min(lo+size, len(books))
	return books[lo:hi:hi], total, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	result := make([]Book, 0, len(books))
	found := false
	for _, b := range books {
		if b.ID == id {
			found = true
			continue
		}
		result = append(result, b)
	}
	return result, found
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}

	result := make([]Book, 0, len(books)+1)
	result = append(result, books[:i]...)
	result = append(result, b)
	result = append(result, books[i:]...)
	return result, nil
}
