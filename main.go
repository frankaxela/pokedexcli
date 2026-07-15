package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()

		command := cleanInput(input)[0]
		switch command {
		case "exit":
			if err := commandExit(); err != nil {
				fmt.Fprintln(os.Stderr, "error executing exit command:", err)
			}
		case "help":
			if err := commandHelp(); err != nil {
				fmt.Fprintln(os.Stderr, "error executing help command:", err)
			}
		case "map":
			if err := commandMap(); err != nil {
				fmt.Fprintln(os.Stderr, "error executing map command:", err)
			}
		case "mapb":
			if err := commandMapb(); err != nil {
				fmt.Fprintln(os.Stderr, "error executing mapb command:", err)
			}
		default:
			fmt.Println("Unknown command")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error reading input:", err)
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
	config      struct {
		next     string
		previous string
	}
}

var supportedCommands map[string]*cliCommand

func init() {
	supportedCommands = map[string]*cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display help information",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous map",
			callback:    commandMapb,
		},
	}
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, cmd := range supportedCommands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap() error {
	var url string
	var res *http.Response
	if supportedCommands["map"].config.next != "" {
		url = supportedCommands["map"].config.next
	} else {
		url = "https://pokeapi.co/api/v2/location-area"
	}
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	locationAreaResponse := locationAreaResponse{}
	if err := json.Unmarshal(body, &locationAreaResponse); err != nil {
		return err
	}

	for _, area := range locationAreaResponse.Results {
		fmt.Println(area.Name)
	}

	supportedCommands["map"].config.next = locationAreaResponse.Next
	supportedCommands["map"].config.previous = locationAreaResponse.Previous
	return nil
}

func commandMapb() error {
	var url string
	var res *http.Response
	if supportedCommands["map"].config.previous != "" {
		url = supportedCommands["map"].config.previous
	}
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	locationAreaResponse := locationAreaResponse{}
	if err := json.Unmarshal(body, &locationAreaResponse); err != nil {
		return err
	}

	for _, area := range locationAreaResponse.Results {
		fmt.Println(area.Name)
	}

	supportedCommands["map"].config.next = locationAreaResponse.Next
	supportedCommands["map"].config.previous = locationAreaResponse.Previous
	return nil
}

type locationArea struct {
	Id                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            string `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				Url  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"location"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int `json:"chance"`
				MinLevel        int `json:"min_level"`
				MaxLevel        int `json:"max_level"`
				ConditionValues []struct {
					Name string `json:"name"`
					Url  string `json:"url"`
				} `json:"condition_values"`
				EncounterMethod struct {
					Name string `json:"name"`
					Url  string `json:"url"`
				} `json:"method"`
			}
			Version struct {
				Name string `json:"name"`
				Url  string `json:"url"`
			} `json:"version"`
			MaxChance int `json:"max_chance"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type locationAreaResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []locationArea `json:"results"`
}
