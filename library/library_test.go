package library

import "testing"

func TestLibraryErrors(t *testing.T) {
	l := NewLibrary()
	if err := l.AddBook(Book{ID: "   ", Title: "T", Author: "A"}); err == nil {
		t.Error("empty ID should fail")
	}
	if err := l.AddBook(Book{ID: "B1", Title: "T", Author: "A"}); err != nil {
		t.Fatal(err)
	}
	if err := l.AddBook(Book{ID: "B1"}); err == nil {
		t.Error("duplicate ID should fail")
	}
	if err := l.BorrowBook("B7"); err == nil {
		t.Error("borrowing a missing book should fail")
	}
	if err := l.ReturnBook("B1"); err == nil {
		t.Error("returning a book that is not borrowed should fail")
	}
	if err := l.BorrowBook("B1"); err != nil {
		t.Fatal(err)
	}
	if err := l.BorrowBook("B1"); err == nil {
		t.Error("borrowing twice should fail")
	}
	if n := len(l.ListAvailableBooks()); n != 0 {
		t.Errorf("available = %d, want 0", n)
	}
	if err := l.ReturnBook("B1"); err != nil {
		t.Fatal(err)
	}
	if n := len(l.ListAvailableBooks()); n != 1 {
		t.Errorf("available = %d, want 1", n)
	}
}
