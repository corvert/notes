# 🚀 Notes Tool
This is a simple command-line notes tool written in Go. It allows users to manage notes by showing existing notes, adding new notes, and deleting existing notes.




## Explanation:


1. **Run**: Launch the executable, providing the desired filename for your notes database, e.g., `./notestool coding_ideas`.
2. **Interact**: Engage with the user-friendly menu system to perform various operations on your notes:
   - **Show notes**: Display all existing notes.
   - **Add a note**: Append a new note to your database.
   - **Delete a note**: Remove a specific note from your collection.
   - **Exit**: Quit the Notes Tool when you're done.

## Features

- **Efficient Note Management**: Easily organize and access your notes with dedicated functions for viewing, adding, and deleting.
- **Error Handling**: Robust error handling ensures smooth operation even in the face of unexpected issues during file operations and user input.
- **Simplicity**: Enjoy a straightforward and intuitive interface that prioritizes ease of use, allowing you to focus on your notes without unnecessary complexity.

## 📝 Usage:

To run the program you will need to follow these steps:
- Run the program
```
  ./notestool coding_ideas //"coding_ideas" is the name for a new database
```
- When it starts you can see it the Welcome message
- Menu list suggests the user to choose one of the following opeartions(1. Show notes; 2. Add a note; 3. Delete a note; 4. Exit)

```
Welcome to the notes tool!

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
```

- User enters "1" and the tool shows the existing list of notes
- Right after it was printed, it shows the main menu again - to let user choose oher options or exit

```
Notes:
001 - note one
002 - note two

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.

```

- User enters "2" and the tool suggest them to type in some note text
    
```
Enter the note text:
note three //for instance this is the user input
```

- Right after the operation is done, user is back to the main menu
- User can now check if the note was written to the notes' list by entering "1" again and will see the new note added, nd after will be back to the main menu

```
Notes:
001 - note one
002 - note two
003 - note three
```

- By choosing "3", user can delete the note out of the list by it's number written to the command line, and if they change their mind type in "0" and then returned to the main menu

```
Enter the number of note to remove or 0 to cancel:
```
- After the operation is done user is returned to the main menu, they can check the note to be deleted by choosing "1", and the edited notes list will be showed on the screen
```
Notes:
001 - note one
002 - note two
```
- After user is done, and wants to exit the tool they need to type in "4" and the tool is closed

*Incase of an invalid input by the user, the programm will repeat the last promt again.*

## Contributors:

__Joakim Ungerson__<br>
__Orvet Priimägi__<br>
__Rauno Tilts__<br>
<br>