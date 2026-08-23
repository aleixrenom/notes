package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func GetInput() string { //declarring the function named getInput and takes no parameters and return string when done 
	scanner := bufio.NewScanner(os.Stdin) // create the scannner outside the function.
	for { //starting the loop but here we don't put condition
		fmt.Println ("")
		fmt.Println ("Select operation:")	
		fmt.Println ("1. Show notes.") // the next 4 lines print new lines
		fmt.Println ("2. Add a note.")
		fmt.Println ("3. Delete a note.")
		fmt.Println ("4. Exit.")
		if !scanner.Scan(){ //In Go, if !scanner.Scan() checks if the bufio.Scanner failed to advance. It runs the block when there are no more tokens to read or when a scan error happen* 
			continue //the function in Go that doesnt break the loop but goes straight to the top
		}
		choice := strings.TrimSpace(scanner.Text()) //
		if choice =="1" || choice == "2" || choice == "3" || choice == "4" {
			return choice
		}
		fmt.Println ("Please enter a number between 1 and 4")
	}
}