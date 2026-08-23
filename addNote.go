package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func AddNote(notes []string) (result []string) {
	scanner := bufio.NewScanner(os.Stdin) 
	fmt.Println ("Enter the note text:") 

	// Throw an error if we're not actually scanning or if there is a probllem on the scan.
	if !scanner.Scan() {
		fmt.Println ("There has been an error adding the note.") 
		return notes
	}

	// Ask input from the user, trim the whitespaces, and store it within the variable
	text := strings.TrimSpace(scanner.Text())

	// Validate that the user has entered some text
	if text == "" {
		fmt.Println("Note cannot be empty.")
		return notes
	}

	// Append the new note to the notes slice, storing the result in the named return value before returning it
	result = append(notes, text)
	return
}