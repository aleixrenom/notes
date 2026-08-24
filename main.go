package main

import (
	"fmt"
	"os"
	"bufio"
)

func main() {
	// You can declare ANSI codes as a constant if you use them often.
	// This one clears the console viewport (\033[2J) and moves the cursor to the top left of it (\033[H)
	const ClearScreen = "\033[2J\033[H"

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

	fmt.Print(ClearScreen)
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
			fmt.Print(ClearScreen) // clear the console
			ShowNotes(notes) // execute the chosen fuunction
			choice = GetInput() // show the menu again (changing the variable to the new input)
		case "2":
			fmt.Println("") // a bit of space for aesthetics
			notes = AddNote(notes)
			save(file, notes)
			fmt.Print(ClearScreen)
			choice = GetInput()
		case "3":
			fmt.Println("")
			notes = DeleteNote(notes)
			save(file, notes)
			fmt.Print(ClearScreen)
			choice = GetInput()
		default: // this will never execute, but better safe than sorry
			fmt.Println("There has been a problem with the input, try again.")
			choice = GetInput()
		}
	}

	fmt.Print(ClearScreen) // clear the console at the very end to give a feeling of finality
}

// When called, the save function deletes everything in the current file and replaces it with the updated version of the notes slice
func save(file *os.File, notes []string) {
	/*
	If the collection file is deleted while the program is running, the program will continue and use only the notes 
	slice. To avoid that, we could create the file here again if it's not found, then fill it with the notes.
	*/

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