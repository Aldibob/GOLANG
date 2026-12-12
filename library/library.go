package library

import "errors"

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

func (l *Library) BorrowBook(b Book) error {

	book, exists := l.books[b.ID]
	if !exists {
		return errors.New("This book doesn't exist")
	}
	if book.IsBorrowed {
		return errors.New("This book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[b.ID] = book
	return nil
}
