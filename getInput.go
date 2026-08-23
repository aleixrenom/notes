package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// GetInput displays the menu and asks the user to choose one of the available options, returning the result as a string ("1", "2", "3", or "4")
func GetInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	for { // Starting the loop but here we don't put condition
		fmt.Println ("")
		fmt.Println ("Select operation:")
		fmt.Println ("\033[33m1.\033[0m Show notes.")	// The strange codes (like \033[33m) are color codes,
		fmt.Println ("\033[32m2.\033[0m Add a note.")	// the \033[0m is for resetting any formatting
		fmt.Println ("\033[36m3.\033[0m Delete a note.")// these codes are called ANSI escape codes
		fmt.Println ("\033[31m4.\033[0m Exit.")
		if !scanner.Scan(){ //In Go, if !scanner.Scan() checks if the bufio.Scanner failed to advance. It runs the block when there are no more tokens to read or when a scan error happen* 
			continue //the function in Go that doesnt break the loop but goes to the next loop instead
		}
		choice := strings.TrimSpace(scanner.Text()) //
		if choice =="1" || choice == "2" || choice == "3" || choice == "4" {
			return choice
		}
		fmt.Println ("Please enter a number between 1 and 4")
	}
}