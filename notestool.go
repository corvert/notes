package main

import (
    "fmt"
	"bufio"
	"os"
)
//TesttestTEST
var notes = make(map[int]string)
var noteCount = 0

func showNotes() {
    fmt.Println("\nNotes:")
    for i := 1; i <= noteCount; i++ {
        fmt.Printf("%03d - %s\n", i, notes[i])
    }
}

func addNote() {
    var text string
    fmt.Println("\nEnter the note text:")
    text = Loeridu1()
    noteCount++
    notes[noteCount] = text
    fmt.Println("\nNote added successfully.\n")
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
        fmt.Println("\nNote deleted successfully.\n")
        noteCount--
    } else {
        fmt.Println("\nNote not found.")
    }
}

func main() {
    fmt.Println("Welcome to the notes tool!\n")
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
            showNotes()
        case 2:
            addNote()
        case 3:
            deleteNote()
        case 4:
            fmt.Println("\nExiting...")
            return
        default:
            fmt.Println("\nInvalid choice. Please choose again.")
        }
    }
}

func Loeridu1() string{
	
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	return input
}