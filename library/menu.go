package library

import (
	"bufio"
	"fmt"
	"sort"
	"strings"
)

func RunMenu(in *bufio.Reader) {
	lib := NewLibrary()
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		choice := prompt(in, "> ")

		switch choice {
		case "1":
			b := Book{
				ID:     prompt(in, "ID: "),
				Title:  prompt(in, "Title: "),
				Author: prompt(in, "Author: "),
			}
			if err := lib.AddBook(b); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Book added.")
		case "2":
			if err := lib.BorrowBook(prompt(in, "ID: ")); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Book borrowed.")
		case "3":
			if err := lib.ReturnBook(prompt(in, "ID: ")); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Book returned.")
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			sort.Slice(books, func(i, j int) bool { return books[i].ID < books[j].ID })
			for _, b := range books {
				fmt.Printf("%s: %q by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		case "":
			if _, err := in.Peek(1); err != nil {
				return
			}
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func prompt(in *bufio.Reader, msg string) string {
	fmt.Print(msg)
	line, _ := in.ReadString('\n')
	return strings.TrimSpace(line)
}
