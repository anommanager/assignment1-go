package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("0 Exit")
		fmt.Print("> ")
		line, err := in.ReadString('\n')
		if err != nil {
			return
		}
		if strings.TrimSpace(line) == "0" {
			fmt.Println("Bye.")
			return
		}
		fmt.Println("Unknown option.")
	}
}
