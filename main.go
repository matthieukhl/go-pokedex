package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	cfg := config{}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		slicedInput := cleanInput(input)
		command, ok := commands[slicedInput[0]]
		if ok {
			_ = commands[command.name].callback(&cfg)
		} else {
			fmt.Println("Unknown command")
		}
	}
}
