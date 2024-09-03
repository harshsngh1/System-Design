package main

import (
	"fmt"
	"sync"
	"time"
)

type ContactInfo struct {
	PhoneNumber string // Changed to string to handle various formats
	Email       string
}

type BorrowHistory struct {
	BookISBN   string
	BookTitle  string
	BorrowDate time.Time
	ReturnDate time.Time
}

type Member struct {
	Name          string
	Id            string
	ContactInfo   ContactInfo
	BorrowHistory []BorrowHistory // Changed to slice to maintain order and history
}

type Book struct {
	Title           string
	Author          string
	ISBN            string // Use ISBN as the unique identifier
	PublicationYear time.Time
	Availability    bool
}

type BorrowTransaction struct {
	BookISBN   string
	MemberID   string
	BorrowDate time.Time
	Duration   int // Duration in days
}

type LibraryManagementSystem struct {
	Books        map[string]*Book
	Members      map[string]*Member
	Transactions map[string]*BorrowTransaction // Using transaction ID as key
	Mutex        sync.Mutex
}

func NewLibraryManagementSytem() *LibraryManagementSystem {
	return &LibraryManagementSystem{
		Books:        make(map[string]*Book),
		Members:      make(map[string]*Member),
		Transactions: make(map[string]*BorrowTransaction),
	}
}

func (lb *LibraryManagementSystem) AddBook(book *Book) {
	lb.Mutex.Lock()
	defer lb.Mutex.Unlock()
	lb.Books[book.ISBN] = book
}
func (lb *LibraryManagementSystem) ShowBooks() {
	for _, book := range lb.Books {
		fmt.Printf("%s by %s\n", book.Title, book.Author)
	}
}
func main() {
	// Create a new library management system
	lb := NewLibraryManagementSytem()
	book := Book{
		Title:           "Book Title",
		Author:          "Author Name",
		ISBN:            "1234567890",
		PublicationYear: time.Now(),
		Availability:    true,
	}
	lb.AddBook(&book)
	lb.ShowBooks()
}
