package bank

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func RunMenu(sc *bufio.Scanner) {
	acc := &BankAccount{AccountNumber: "KZ-0001", HolderName: "Temirlan Kudaibergen"}
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			if amount, ok := readAmount(sc); ok {
				if err := acc.Deposit(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Printf("Deposited %.2f\n", amount)
				}
			}
		case "2":
			if amount, ok := readAmount(sc); ok {
				if err := acc.Withdraw(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Printf("Withdrew %.2f\n", amount)
				}
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			printHistory(acc)
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func readAmount(sc *bufio.Scanner) (float64, bool) {
	fmt.Print("Amount: ")
	sc.Scan()
	amount, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
		fmt.Println("Error: invalid amount")
		return 0, false
	}
	return amount, true
}

func printHistory(acc *BankAccount) {
	if len(acc.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	for i, t := range acc.Transactions {
		fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
	}
}
