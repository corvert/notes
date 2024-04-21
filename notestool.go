package main

import (
	"fmt"
	"os"
	"strings"
)

func GetNotes(fileName string) []string {

	content, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	notesid := strings.Split(string(content), "\n")
	return notesid
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: ./notestool [TAG]")
		return
	}
	fileName := os.Args[1]

	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		file, err := os.Create(fileName + ".txt")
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
//dadadada
// lalalala
//blala