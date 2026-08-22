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
			toRemove, err := strconv.Atoi(scanner.Text())
			if err != nil || toRemove < len(notes) || toRemove > len(notes) {
				fmt.Println("Invalid input.")
				continue
			}
		}
		_, err = file.WriteString("Hello, world!\nThis is a simple text file.")
		if err != nil {
			fmt.Println("Error deleting the note:", err)
			return
		}
	}
}