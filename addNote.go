package main

import (
	"os"
)

func AddNote(file *os.File) {
	// Ask user to enter text


	// Write the text that the user entered into the file
	// separated by a new line
	_, err = file.WriteString("\n" + "new note goes here")
	if err != nil {
		fmt.Println("Error adding new note:", err)
		return
	}
}