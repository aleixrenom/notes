# Notes Tool

## Overview

This command-line Notes tool is for writing, viewing and deleting short notes that are stored locally in *txt.* file. 

Each note is numbered and accessed via the menu of the program.


## Input Validation
* The program accepts all inputs and rejects the invalid menu selections. 
* Empty messages are not accepted.
* The menu is shown until a valid option is entered.
* Whitespace are removed aroound the input.
```
strings.TrimSpace().
```

## Development
The program was developed in Go and uses the following standard packages:

* _fmt_ for user interaction and output.
* _bufio_ for reading user input.
* _os_ for accessing standard input.
* _strings_ for processing and validating text input.


## How to use

Run the tool with the name of the collection you want to open or
create:

```
$ ./notestool [collection]
```

<p> If the collection doesn't exist yet, it's created automatically. <br> If it already exists, your previous notes are loaded right away. </p> 


*Session example:*
```
$ ./notestool [collection]

Welcome to the notes tool!

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
1
```
*After each command the console is cleared, shown here as a separate code block.*
```
Notes:
001 - note one
002 - note two

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
2

Enter the note text:
note three

```

```
Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
1
```

```
Notes:
001 - note one
002 - note two
003 - note three

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
3

Enter the number of note to remove or 0 to cancel:
3
```

```
Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
1
```

```
Notes:
001 - note one
002 - note two

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
4
```

If you run the tool without a collection name, with more than one
argument, or with `help` as the argument, it shows usage
instructions instead of starting the menu:

```
$ ./notestool
Usage: ./notestool [collection]
```

## How data is stored

* Each collection is a plain *.txt*    file on disk with the name "collection".
* Every note is stored on its own line.
* If the file doesn't exist when you open a collection, the new empty file created automatically.
* If the file already exists, its notes are loaded so you can keep working with what you saved last time.
* Adding a note appends a new line to the file.
* Deleting a note removes that line.