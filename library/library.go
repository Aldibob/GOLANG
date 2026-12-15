package library

import (
	"errors"
	"fmt"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books (map[string]Book)
}

func newLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return errors.New("Book with this id already exists")
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(b Book) error {
	if _, exists := l.books[b.ID]; !exists {
		return errors.New("Book doesn't exist")
	}
	if _, borrowed := l.books[b.ID]; borrowed {
		return errors.New("Book is already booked")
	}
	b.IsBorrowed = true
	l.books[b.ID] = b
	return nil
}

func (l *Library) ReturnBook(b Book) error {
	if _, borrowed := l.books[b.ID]; !borrowed {
		return errors.New("Book is not borrowed")
	}
	if _, exists := l.books[b.ID]; !exists {
		return errors.New("This book doesn't exists")
	}

	b.IsBorrowed = false
	l.books[b.ID] = b
	return nil
}

func (l *Library) ListAvaiableBooks() {
	if len(l.books) == 0 {
		fmt.Println("Library is empty")
	}
	hasAvaiable := false
	for _, b := range l.books {
		if b.IsBorrowed {
			continue
		}
		fmt.Printf("ID: %s | Title: %s | Author: %s\n", b.ID, b.Title, b.Author)
		hasAvaiable = true
	}
	if !hasAvaiable {
		fmt.Println("No available books right now")
	}
}
