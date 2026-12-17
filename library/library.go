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

func NewLibrary() *Library {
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

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("This book doesn't exist")
	}
	if book.IsBorrowed {
		return errors.New("This book is borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("This book doesn't exist")
	}
	if !book.IsBorrowed {
		return errors.New("This book not borrowed")
	}

	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() {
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
