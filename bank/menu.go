package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func RunMenu(in *bufio.Reader) {
	acc := NewBankAccount("KZ-0001", "Student")
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		choice := prompt(in, "> ")

		switch choice {
		case "1":
			amount, ok := readAmount(in)
			if !ok {
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Printf("Deposited %.2f.\n", amount)
		case "2":
			amount, ok := readAmount(in)
			if !ok {
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Printf("Withdrew %.2f.\n", amount)
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			history := acc.History()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, t := range history {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		case "":
			if _, err := in.Peek(1); err != nil { // input ended
				return
			}
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func readAmount(in *bufio.Reader) (float64, bool) {
	text := prompt(in, "Amount: ")
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		fmt.Println("Error: amount must be a number")
		return 0, false
	}
	return amount, true
}

func prompt(in *bufio.Reader, msg string) string {
	fmt.Print(msg)
	line, _ := in.ReadString('\n')
	return strings.TrimSpace(line)
}
