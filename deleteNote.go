package main 

import (
	"os"
	"bufio"
	"fmt"
	"strconv"
)

func DeleteNote(file *os.File, notes []string) {
	if len(notes) == 0 {
		fmt.Println("There is no notes to delete.")
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	toRemove := -1
	
	for {
		if scanner.Scan() {
			fmt.Print("Enter the number of note to remove or 0 to cancel: ")
			toRemove, err := strconv.Atoi(scanner.Text()) // turn their input into int
			if err != nil || toRemove < len(notes) || toRemove > len(notes) { // error handling
				fmt.Println("Invalid input.")
				continue // in this case meaning "restart", as there is no loop limit
			}
		}

		err := file.Truncate(0) // Remove contents of the file
		if err != nil {
			fmt.Println("Error on the note deletion process:", err)
			return
		}

		_, wErr := file.WriteString(newFileContents(notes, toRemove))
		if wErr != nil {
			fmt.Println("Error deleting the note:", wErr)
			return
		}
	}
}

// Helper function to turn the whole string of notes into a string with the deleted note omitted
func newFileContents(notes []string, noteToRemove int) (result string) {
	// noteToRemove is the actual note number, so we have to turn it onto an index
	removeIndex := noteToRemove - 1

	for i, note := range notes {
		if i != removeIndex {
			result += note
		}
		if i != len(notes)-1 { // only add neline if it's not the last one
			result += "\n"
		}
	}

	return
}