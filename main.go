package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		input := ""
		if scanner.Scan() {
			input = scanner.Text()
		}

		cleanedInput := cleanInput(input)
		firstWord := cleanedInput[0]
		fmt.Printf("Your command was: %s\n", firstWord)

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
	}

}
