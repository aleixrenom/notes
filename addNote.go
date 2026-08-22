package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func AddNote(file *os.File) {
	scanner := bufio.NewScanner(os.Stdin) 
	fmt.Println ("Enter the note text:")  //asking for input from user

	if !scanner.Scan() { // In Go, if !scanner.Scan() checks if the bufio.Scanner failed to advance. It runs the block when there are no more to read or when a scan error happen* 
		return // exits the function if nothing/invalid input is added
	} 
	text := strings.TrimSpace(scanner.Text())
	_, err := file.WriteString("\n" + text) // Write the text that the user entered into the file separated by a new line
	if err != nil {  //checks if there is an issue after adding the note
		fmt.Println("Error adding new note:", err) //prints error message
		return //basically stops the function
	}

}