package main

import (
	"fmt"
	"os"
	// "bufio"
)

func main() {
	args := os.Args // args[0] is path to executable, args[1] is the first argument given (collection)
	
	if len(args) != 2 || args[1] == "help" {
		fmt.Println("Usage: go run . [collection] (change this after executable is built) ")
		return
	}
}