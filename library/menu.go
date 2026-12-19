package library

import (
	"bufio"
	"fmt"
	"strings"
)

func RunMenu(sc *bufio.Scanner) {
	lib := NewLibrary()
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			addBook(sc, lib)
		case "2":
			if err := lib.BorrowBook(prompt(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(prompt(sc, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			listAvailable(lib)
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func addBook(sc *bufio.Scanner, lib *Library) {
	b := Book{
		ID:     prompt(sc, "ID: "),
		Title:  prompt(sc, "Title: "),
		Author: prompt(sc, "Author: "),
	}
	if err := lib.AddBook(b); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Book added.")
}

func listAvailable(lib *Library) {
	books := lib.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No available books.")
		return
	}
	for _, b := range books {
		fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
	}
}

func prompt(sc *bufio.Scanner, label string) string {
	fmt.Print(label)
	sc.Scan()
	return strings.TrimSpace(sc.Text())
}
