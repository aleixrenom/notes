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
			// Store the input as a rune slice for validation purposes
			inp := []rune(scanner.Text())

			// Check if all characters are numbers
			isNumber := true
			if len(inp) == 0 { isNumber = false }
			for _, ch := range inp {
				if ch < '0' || ch > '9' {
					isNumber = false
					break
				}
			}

			// If they are, turn it into an integer and store it
			if isNumber {
				toInt, aErr := strconv.Atoi(string(inp))
				if aErr != nil {
					fmt.Println("There was an error in note deletion:", aErr)
					return notes
				}
				toRemove = toInt
			}

			// Handle invalid input
			if toRemove < 0 || toRemove > len(notes) || !isNumber  {
				fmt.Println("Please, input a note number.")
				continue // in this case meaning "restart", as there is no loop limit
			}

			// Exit if they ask
			if toRemove == 0 { return notes }

			// Break out of the loop if everything passes so the deletion can happen
			break
		}
	}
	
	// This will add to the named return value every item in the notes except the one that the user chose.
	// Knowing that toRemove is the ordinal number corresponding to the note the user wants to remove:
	// - We append from the start of the notes to a specified (exclusive) index, so we need to turn the ordinal number (toRemove) into an index (toRemove-1)
	// - We append from the (inclusive) index corresponding to the next item (toRemove-1+1 = toRemove) to the end of the slice
	result = append(notes[:toRemove-1], notes[toRemove:]...)
	return
}