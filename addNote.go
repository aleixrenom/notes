package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func NewAddNote(notes []string) (result []string) {
	scanner := bufio.NewScanner(os.Stdin) 
	fmt.Println ("Enter the note text:")  //asking for input from user

	if !scanner.Scan() {
		fmt.Println ("There has been an error adding the note.") 
		return notes
	}

	text := strings.TrimSpace(scanner.Text())

	if text == "" {
		fmt.Println("Note cannot be empty.")
		return notes
	}

	result = append(notes, text)

	return
}