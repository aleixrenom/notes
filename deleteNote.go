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
	}
	
	result = append(notes[:toRemove-1], notes[toRemove:]...)
	return
}