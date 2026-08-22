package main

import "fmt"
import "strings"

func ShowNotes(notes []string) {

	if len(notes) == 0 {
		return
	}

	var sb strings.Builder
	sb.WriteString("Notes\n")

	for i, note := range notes {
		sb.WriteString(fmt.Sprintf("%03d - %s\n", i+1, note))
	}

	fmt.Println(sb.String())
}