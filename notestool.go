package main

import (
    "fmt"
	"bufio"
	"os"
)

var notes = make(map[int]string)
var noteCount = 0

func showNotes() {
    fmt.Println("\nNotes:")
    for i := 1; i <= noteCount; i++ {
        fmt.Printf("%03d - %s", i, notes[i])
    }
}

func addNote(fileName string) {
	var text string
	fmt.Println("\nEnter the note text:")
	text = Loeridu1()

	file, err := os.OpenFile(fileName+".txt", os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("error opening file:", err)
		return
	}

	defer file.Close()
	_, err = file.WriteString(text + "\n")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("\nNote added successfully.")
}

func deleteNote() {
    var noteNum int
    fmt.Println("\nEnter the number of note to remove or 0 to cancel:")
    fmt.Scanln(&noteNum)
    if noteNum == 0 {
        return
    }
    if _, ok := notes[noteNum]; ok {
        delete(notes, noteNum)
        fmt.Println("\nNote deleted successfully.")
        noteCount--
    } else {
        fmt.Println("\nNote not found.")
    }
}



func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: ./notestool [TAG]")
		return
	}
	fileName := os.Args[1]

	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		file, err := os.Create(fileName+".txt")
		fmt.Println("\nCreated file: ", fileName+".txt")
		if err != nil {
			fmt.Println("Error creating database:", err)
			os.Exit(1)
		}
		defer file.Close()
	} else {
		fmt.Println("\nLoaded file:", fileName)
	}

	fmt.Println("Welcome to the notes tool!")
	for {
		fmt.Println("\nSelect operation:")
		fmt.Println("1. Show notes.")
		fmt.Println("2. Add a note.")
		fmt.Println("3. Delete a note.")
		fmt.Println("4. Exit.")
		var choice int
		fmt.Scanln(&choice)
		switch choice {
		case 1:
			showNotes(fileName)
		case 2:
			addNote(fileName)
		case 3:
			deleteNote(fileName)
		case 4:
			fmt.Println("\nExiting...")
			return
		default:
			fmt.Println("\nInvalid choice. Please choose again.")
		}
	}
}
