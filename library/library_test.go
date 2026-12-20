package library

import "testing"

func TestAddBookDuplicateID(t *testing.T) {
	l := NewLibrary()
	b := Book{ID: "B1", Title: "The Go Programming Language", Author: "Donovan"}
	if err := l.AddBook(b); err != nil {
		t.Fatalf("first AddBook: %v", err)
	}
	if err := l.AddBook(b); err == nil {
		t.Error("expected error for duplicate ID")
	}
}

func TestBorrowAndReturn(t *testing.T) {
	l := NewLibrary()
	if err := l.AddBook(Book{ID: "B1"}); err != nil {
		t.Fatal(err)
	}
	if err := l.BorrowBook("B7"); err == nil {
		t.Error("expected error for missing book")
	}
	if err := l.BorrowBook("B1"); err != nil {
		t.Errorf("BorrowBook: %v", err)
	}
	if err := l.BorrowBook("B1"); err == nil {
		t.Error("expected error for already borrowed book")
	}
	if n := len(l.ListAvailableBooks()); n != 0 {
		t.Errorf("available = %d, want 0", n)
	}
	if err := l.ReturnBook("B1"); err != nil {
		t.Errorf("ReturnBook: %v", err)
	}
	if err := l.ReturnBook("B1"); err == nil {
		t.Error("expected error for book that is not borrowed")
	}
	if n := len(l.ListAvailableBooks()); n != 1 {
		t.Errorf("available = %d, want 1", n)
	}
}
