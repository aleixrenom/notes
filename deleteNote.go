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
			// store the input
			inp := []rune(scanner.Text())

			// check if all characters are numbers
			isNumber := true
			if len(inp) == 0 { isNumber = false }
			for _, ch := range inp {
				if ch < '0' || ch > '9' {
					isNumber = false
					break
				}
			}

			// if they are, turn it into an integer and store it
			if isNumber {
				toInt, aErr := strconv.Atoi(string(inp))
				if aErr != nil {
					fmt.Println("There was an error in note deletion:", aErr)
					return notes
				}
				toRemove = toInt
			}

			// handle invalid input
			if toRemove < 0 || toRemove > len(notes) || !isNumber  {
				fmt.Println("Please, input a note number.")
				continue // in this case meaning "restart", as there is no loop limit
			}

			// exit if they ask
			if toRemove == 0 { return notes }

			// break out of the loop if everything passes so the deletion can happen
			break
		}
	}
	
	result = append(notes[:toRemove-1], notes[toRemove:]...)
	return
}