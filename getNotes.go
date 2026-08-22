package main

import (
	"os"
	"bufio"
)

func GetNotes(file *os.File) (notesSlice []string) {
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		notesSlice = append(notesSlice, scanner.Text())
	}
	return
}