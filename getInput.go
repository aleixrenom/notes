package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getInput() string {
return ""
}







	scanner := bufio.NewScanner(os.Stdin)
	// we are creating variable scanner and calling the package bufio for reading the input and then calling the NewScanner from inside bufio. os goes to operation system and can read input typed from the keyboard
	var operation string
	var toEncrypt bool
	for {
		fmt.Println("Choose an operation:\ntype 1 for encrypt\ntype 2 for decrypt")
		scanner.Scan()
		operation = strings.TrimSpace(scanner.Text())
		if operation == "1" {
			toEncrypt = true
			break
		}
		if operation == "2" {
			toEncrypt = false
			break
		}
		fmt.Println("Invalid choice.Try again.")
	for {
	fmt.Println("You picked:", toEncrypt)
	fmt.Println ("Choose a cypher:\nType 1 for Rot13\nType 2 for Reverse cypher\nType 3 for Length+2 cypher")
	scanner.Scan()
	encoding = string.TrimSpace(scanner.Text())
	if encoding == "1" ||encoding == "2" || encoding == "3" {
		break
	}
		fmt.Println ("Invalid choice. Try again.")		
for {
	fmt.Println ("Enter the text:")
	scanner.Scan()
	message = strings.TrimSpace(scanner.Text())
	if message != "" {
		break
	}
	fmt.Println ("Text field cannot be empty. Try again")
} return toEncrypt, encoding, message

	}
}