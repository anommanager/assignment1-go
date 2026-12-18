package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/student/assignment1/library"
	"github.com/student/assignment1/shapes"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1 Library, 2 Shapes, 0 Exit")
		fmt.Print("> ")
		line, _ := in.ReadString('\n')
		switch strings.TrimSpace(line) {
		case "1":
			library.RunMenu(in)
		case "2":
			shapes.Demo()
		case "0":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
