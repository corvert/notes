package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: ./notestool [TAG]")
		return
	}
	fileName := os.Args[1]

	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		file, err := os.Create(fileName)
		fmt.Println("\nCreated file: ", fileName)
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

func GetNotes(fileName string) []string {

	content, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	notesid := strings.Split(string(content), "\n")
	return notesid
}

func showNotes(fileName string) {

	notesid := GetNotes(fileName)

	fmt.Println("\nNotes:")
	if len(notesid) <= 1 && notesid[len(notesid)-1] == "" {
		fmt.Println("Please use add a note option to create your first note")
		return
	}

	for i := 0; i < len(notesid)-1; i++ {
		fmt.Printf("%03d - %v \n", i+1, notesid[i])

	}

}

func addNote(fileName string) {
	var text string
	fmt.Println("\nEnter the note text:")
	text = Loeridu1()

	if text == "" {
		fmt.Println("You did not enter any note")
		return
	}

	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY, 0644)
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
func deleteNote(fileName string) {
	notesid := GetNotes(fileName)

	if len(notesid) <= 1 && notesid[len(notesid)-1] == "" {
		fmt.Println("\nNothing to delete")
		fmt.Println("Use 'add a note' operation")
		return
	}

	fmt.Println("\nEnter the number of note to remove or 0 to cancel:")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	noteStr := strings.TrimSpace(input)

	if noteStr == "" {
		fmt.Println("Error: Enter the notes number you wish to delete.")
		return
	}
	noteNum, err := strconv.Atoi(noteStr)
	if err != nil {
		fmt.Println("Error: Only numbers can be used to delete desired your desired note.")
		return
	}
	if noteNum == 0 {
		return
	}
	if noteNum < 0 || noteNum > len(notesid)-1 {
		fmt.Println("\nError: Note doesn't exist.")
		return
	}
	newNotesid := append(notesid[:noteNum-1], notesid[noteNum:]...)

	noteStr = strings.Join(notesid, "\n")
	err = os.WriteFile(fileName, []byte(strings.Join(newNotesid, "\n")), 0644)

	if err != nil {
		fmt.Errorf("error writing to file: %v", err)
	}
	fmt.Printf("\nNote %d deleted successfully.\n", noteNum)

}

func Loeridu1() string {

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	return input
}