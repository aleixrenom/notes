package main

import (
	"fmt"
	"os"
	"bufio"
)

func main() {
	// --------------------------------------
	// INITIALISATION
	// --------------------------------------

	args := os.Args // args[0] is path to executable, args[1] is the first argument given (collection)
	
	if len(args) != 2 || args[1] == "help" {
		fmt.Println("Usage: ./notestool [collection]")
		return
	}

	// OpenFile( path, flags, weird number )
	file, err := os.OpenFile("notes/" + args[1] + ".txt", os.O_RDWR | os.O_APPEND | os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("Error opening the file:", err)
		return
	}
	defer file.Close() // Close the file when the program ends

	fmt.Print("\033[H\033[2J")
	fmt.Println("Welcome to the notes tool!")

	// --------------------------------------
	// PROGRAM LOOP
	// --------------------------------------

	notes := []string{} // store the notes in a string slice
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		notes = append(notes, scanner.Text()) // go through every line in the text and add it to the notes slice
	}

	choice := GetInput() // first input after the welcome message

	for choice != "4" {
		switch choice {
		case "1":
			fmt.Print("\033[H\033[2J") // clear the console
			ShowNotes(notes) // execute the chosen fuunction
			choice = GetInput() // show the menu again (changing the variable to the new input)
		case "2":
			fmt.Println("") // a bit of space for aesthetics
			notes = AddNote(notes)
			save(file, notes)
			fmt.Print("\033[H\033[2J")
			choice = GetInput()
		case "3":
			fmt.Println("")
			notes = DeleteNote(notes)
			save(file, notes)
			fmt.Print("\033[H\033[2J")
			choice = GetInput()
		default: // this will never execute, but better safe than sorry
			fmt.Println("There has been a problem with the input, try again.")
			choice = GetInput()
		}
	}

	fmt.Print("\033[H\033[2J") // clear the console at the very end to give a feeling of finality
}

// When called, the save function deletes everything in the current file and replaces it with the updated version of the notes slice
func save(file *os.File, notes []string) {
	// Remove contents of the file
	tErr := file.Truncate(0) 
	if tErr != nil {
		fmt.Println("Error on the note exit update process:", tErr)
		return
	}

	// Write the new notes in
	_, wErr := file.WriteString(newFileContents(notes))
	if wErr != nil {
		fmt.Println("Error on the note exit update process:", wErr)
		return
	}
}

// newFileContents converts the notes slice into a single string that will replace the current file's contents
func newFileContents(notes []string) (result string) {
	for i, note := range notes {
		result += note
		if i != len(notes)-1 { // only add neline if it's not the last one
			result += "\n"
		}
	}
	return
}