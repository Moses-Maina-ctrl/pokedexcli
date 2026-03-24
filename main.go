package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		sanitizedInput := cleanInput(userInput)
		if len(sanitizedInput) == 0 {
			continue
		}
		fmt.Println("Your command was:", strings.ToLower(sanitizedInput[0]))
	}
}
