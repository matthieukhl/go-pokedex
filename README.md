# Go Pokedex

## Context

This project is part of boot.dev's guided projects. It's a REPL program that allows user to navigate through Pokemon location areas, catch Pokemon, inspect their detailed information and list all caught Pokemon from the Pokedex. It leverages the [PokeApi](https://pokeapi.co/docs/v2#pokemon) to retrieve information.

## Usage

Build the program

```bash
go build -o pokedexcli .
```

Run the program

```bash
./pokedexcli
```

### Commands

- `help`: Displays a help message
- `map`: Get the next page of locations
- `mapb`: Get the previous page of locations
- `exit`: Exit the Pokedex
- `explore`: Returns the list of all Pokemon in a given area
- `catch`: Throws a Pokeball at a Pokemon for a chance to catch it. If catched, Pokemon information is added to the user's Pokedex.
- `inspect`: Retrieves detailed information about a caught Pokemon
- `pokedex`: Prints a list of all the names of the Pokemon the user has caught
