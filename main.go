package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/matthieukhl/go-pokedex/internal/client"
	"github.com/matthieukhl/go-pokedex/internal/commands"
	"github.com/matthieukhl/go-pokedex/internal/tools"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := commands.GetCommands()
	cfg := client.Config{}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		slicedInput := tools.CleanInput(input)
		command, ok := commands[slicedInput[0]]
		if ok {
			_ = commands[command.Name].Callback(&cfg)
		} else {
			fmt.Println("Unknown command")
		}
	}
}
