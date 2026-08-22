package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

scanner := bufio.NewScanner(os.Stdin) // create the scannner outside the function.
func getInput() string { //declarring the function named getInput and takes no parameters and return string when done 
for { //starting the loop but here we don't put condition
	fmt.Println ("1. Show notes.")
	fmt.Println ("2. Add a note.")
	fmt.Println ("3. Delete a note.")
	fmt.Println ("4. Exit.")
	if !scanner.Scan() //In Go, if !scanner.Scan() checks if the bufio.Scanner failed to advance. It runs the block when there are no more tokens to read or when a scan error happen* 
	{
		continue //the function in Go that doesnt break the loop but
	}
	choice := strings.TrimSpace(scanner.line())
	if choice =="1" || choice == "2" || choice == "3" || choice == "4" {
		return choice
	}
	fmt.Println ("Please enter a number ")
}
}