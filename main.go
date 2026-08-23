package main

import (
	"fmt"
	"os"
	// "bufio"
)

func main() {
	args := os.Args // args[0] is path to executable, args[1] is the first argument given (collection)
	
	if len(args) != 2 || args[1] == "help" {
		fmt.Println("Usage: go run . [collection] (change this after executable is built) ")
		return
	}

	file, err := os.OpenFile("notes/" + args[1], os.O_RDWR | os.O_APPEND | os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("Error opening the file:", err)
		return
	}
	defer file.Close() // close the file when the program stops

	notes := GetNotes(file)
	choice := GetInput()

	for choice != "4" {
		switch choice {
		case "1":
			fmt.Println("")
			ShowNotes(notes)
			choice = GetInput()
		case "2":
			// fmt.Println("Add notes")
			AddNote(file)
			choice = GetInput()
		case "3":
			fmt.Println("Delete notes")
			// DeleteNote()
			choice = GetInput()
		default:
			fmt.Println("There has been a problem with the input, try again.")
			choice = GetInput()
		}
	}
}