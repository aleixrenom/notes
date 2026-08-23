package main 

import (
	"os"
	"bufio"
	"fmt"
	"strconv"
)

func DeleteNote(notes []string) (result []string) {
	if len(notes) == 0 {
		fmt.Println("There is no notes to delete.")
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	toRemove := -1
	
	for {
		fmt.Print("Enter the number of note to remove or 0 to cancel: ")
		if scanner.Scan() {
			toInt, err := strconv.Atoi(scanner.Text()) // turn their input into int
			if toInt == 0 { break }
			if err != nil || toInt < 1 || toInt > len(notes) { // error handling
				fmt.Println("Invalid input:", err)
				continue // in this case meaning "restart", as there is no loop limit
			}
			toRemove = toInt
			break
		}

		// err := file.Truncate(0) // Remove contents of the file
		// if err != nil {
		// 	fmt.Println("Error on the note deletion process:", err)
		// 	return
		// }

		// _, wErr := file.WriteString(newFileContents(notes, toRemove))
		// if wErr != nil {
		// 	fmt.Println("Error deleting the note:", wErr)
		// 	return
		// }
	}

	result = append(notes[:toRemove-1], notes[toRemove:]...)
	return
}

// Helper function to turn the whole string of notes into a string with the deleted note omitted
// func newFileContents(notes []string, noteToRemove int) (result string) {
// 	// noteToRemove is the actual note number, so we have to turn it onto an index
// 	removeIndex := noteToRemove - 1
// 	fmt.Println("Number to remove:", noteToRemove)
// 	fmt.Println("Index to remove:", removeIndex)
// 	for i, note := range notes {
// 		if i != removeIndex {
// 			result += note
// 		}
// 		if i != len(notes)-1 || i != removeIndex - 1 { // only add neline if it's not the last one
// 			result += "\n"
// 		}
// 	}
// 	fmt.Println("New file contents:", result)
// 	return
// }