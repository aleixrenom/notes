package main

import (
	"fmt"
	"os"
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

	notes := GetNotes(file)
	choice := GetInput()

	for choice != "4" {
		switch choice {
		case "1":
			// fmt.Println("")
			fmt.Print("\033[H\033[2J")
			ShowNotes(notes)
			choice = GetInput()
		case "2":
			fmt.Println("")
			notes = AddNote(notes)
			save(file, notes)
			fmt.Print("\033[H\033[2J")
			// ShowNotes(notes)
			choice = GetInput()
		case "3":
			fmt.Println("")
			notes = DeleteNote(notes)
			save(file, notes)
			fmt.Print("\033[H\033[2J")
			// ShowNotes(notes)
			choice = GetInput()
		default:
			fmt.Println("There has been a problem with the input, try again.")
			choice = GetInput()
		}
	}
}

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

// Helper function to turn the whole string of notes into a string
func newFileContents(notes []string) (result string) {

	for i, note := range notes {
		result += note
		if i != len(notes)-1 { // only add neline if it's not the last one
			result += "\n"
		}
	}

	return
}