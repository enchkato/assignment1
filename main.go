package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/enchkato/assignment1/bank"
	"github.com/enchkato/assignment1/company"
	"github.com/enchkato/assignment1/library"
	"github.com/enchkato/assignment1/shapes"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1. Library 2. Shapes 3. Company 4. Bank 0. Exit")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			library.RunMenu(sc)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.RunMenu(sc)
		case "0":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
