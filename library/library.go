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
		return errors.New("Book with this ID already exists")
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
		return errors.New("This book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("this book doesn't exist")
	}
	if !book.IsBorrowed {
		return errors.New("this book is not borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() {
	if len(l.books) == 0 {
		fmt.Println("List is empty")
		return
	}
	hasAvailable := false
	for _, b := range l.books {
		if b.IsBorrowed {
			continue
		}
		fmt.Println("Title: ", b.Title, "Author: ", b.Author)
		hasAvailable = true
	}
	if !hasAvailable {
		fmt.Println("no available books right now")
	}
}
