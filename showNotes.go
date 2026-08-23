package main

import "fmt"
import "strings"

func ShowNotes(notes []string) {

	if len(notes) == 0 {
		fmt.Println("There is no notes to display.")
		return
	}

	var sb strings.Builder
	// result := "Notes\n"
	sb.WriteString("Notes\n")

	for i, note := range notes {
		if i != len(notes)-1 { // if it's not the last one
			sb.WriteString(fmt.Sprintf("%03d - %s\n", i+1, note))
			// result += fmt.Sprintf("%03d - %s\n", i+1, note)
		} else {
			sb.WriteString(fmt.Sprintf("%03d - %s", i+1, note))
			// result += fmt.Sprintf("%03d - %s", i+1, note)
		}
		
	}

	fmt.Println(sb.String())
	// fmt.Println(result)
}