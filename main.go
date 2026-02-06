package main

import (
	"fmt"
	"math/rand"
	"slices"
	"time"
)

type Hand int

const (
	Rock Hand = iota
	Paper
	Scissors
)

var handNames = map[Hand]string{
	Rock:     "rock",
	Paper:    "paper",
	Scissors: "scissors",
}

type GameState int

const (
	MAIN_MENU GameState = iota
	NEW_GAME
	HISTORY
	STATS
	CPU_TURN
	TIED
	WON
	LOST
	QUIT
	TURN_OFF
	INPUT_ERROR
)

var gameStates = map[GameState]string{
	MAIN_MENU:   "MAIN_MENU",
	NEW_GAME:    "NEW_GAME",
	HISTORY:     "HISTORY",
	STATS:       "STATS",
	CPU_TURN:    "CPU_TURN",
	TIED:        "TIED",
	WON:         "WON",
	LOST:        "LOST",
	QUIT:        "QUIT",
	TURN_OFF:    "TURN_OFF",
	INPUT_ERROR: "INPUT_ERROR",
}

type Message int

const (
	MAIN_MENU_MESSAGE Message = iota
	NEW_GAME_MESSAGE
	TIED_MESSAGE
	LOST_MESSAGE
	WON_MESSAGE
	HISTORY_MESSAGE
	STATS_MESSAGE
	QUIT_MESSAGE
	INPUT_ERROR_MESSAGE
)

var messagesByState = map[GameState]Message{
	MAIN_MENU:   MAIN_MENU_MESSAGE,
	NEW_GAME:    NEW_GAME_MESSAGE,
	TIED:        TIED_MESSAGE,
	LOST:        LOST_MESSAGE,
	WON:         WON_MESSAGE,
	INPUT_ERROR: INPUT_ERROR_MESSAGE,
	HISTORY:     HISTORY_MESSAGE,
	STATS:       STATS_MESSAGE,
	QUIT:        QUIT_MESSAGE,
}

var messages = map[Message]string{
	MAIN_MENU_MESSAGE:   "Hello, this is a rock-paper-scissors !\nNew game : 1\nDisplay history : 2\nDisplay stats : 3\nExit: q\n",
	NEW_GAME_MESSAGE:    "New game !\n\nRock : 1\nPaper : 2\nScissors : 3\nBack to main menu : m\n",
	TIED_MESSAGE:        "It's a tie.\nPlay again : 1\nBack to main menu : m\n",
	LOST_MESSAGE:        "You lost...\nPlay again : 1\nBack to main menu : m\n",
	WON_MESSAGE:         "You won !\nPlay again : 1\nBack to main menu : m\n",
	INPUT_ERROR_MESSAGE: "Invalid input, press enter to go back to precedent screen.\n",
	HISTORY_MESSAGE:     "This is not implemented yet. Come back later !\nPress enter to go back to precedent screen.\n",
	STATS_MESSAGE:       "This is not implemented yet. Come back later !\nPress enter to go back to precedent screen.\n",
	QUIT_MESSAGE:        "Bye !\n\n",
}

func main() {

	var currentState GameState = MAIN_MENU
	var lastState GameState = currentState
	var userChoice string = ""

	for currentState != TURN_OFF {

		clearTerminalDisplay()

		if currentState == CPU_TURN {
			currentState = playGame(userChoice)
			continue
		}

		displayMessageOnTerminal(getMessageAccordingToState(currentState))
		userChoice = getUserInput()

		var availableInputs []string = getAvailableInputsAccordingToState(currentState)
		if slices.Contains(availableInputs, "any") {
			userChoice = "any"
		}

		var validatedUserInput bool = validateUserInput(userChoice, availableInputs)

		if validatedUserInput == false {
			lastState = currentState
			currentState = INPUT_ERROR
			continue
		}

		currentState = getNewStateAccordingToInput(userChoice, currentState, lastState)
	}
}

func getAvailableInputsAccordingToState(currentState GameState) []string {
	availableInputs := map[GameState][]string{
		MAIN_MENU:   {"1", "2", "3", "q"},
		NEW_GAME:    {"1", "2", "3", "q"},
		TIED:        {"1", "m"},
		LOST:        {"1", "m"},
		WON:         {"1", "m"},
		INPUT_ERROR: {"any"},
		STATS:       {"any"},
		HISTORY:     {"any"},
		QUIT:        {"any"},
	}

	return availableInputs[currentState]
}

func getNewStateAccordingToInput(input string, currentState GameState, lastState GameState) GameState {

	states := map[GameState]map[string]GameState{
		MAIN_MENU: {
			"1": NEW_GAME,
			"2": HISTORY,
			"3": STATS,
			"q": QUIT,
		},
		NEW_GAME: {
			"1": CPU_TURN,
			"2": CPU_TURN,
			"3": CPU_TURN,
			"q": MAIN_MENU,
		},
		TIED: {
			"1": NEW_GAME,
			"m": MAIN_MENU,
		},
		LOST: {
			"1": NEW_GAME,
			"m": MAIN_MENU,
		},
		WON: {
			"1": NEW_GAME,
			"m": MAIN_MENU,
		},
		INPUT_ERROR: {
			"any": lastState,
		},
		HISTORY: {
			"any": MAIN_MENU,
		},
		STATS: {
			"any": MAIN_MENU,
		},
		QUIT: {
			"any": TURN_OFF,
		},
	}

	return states[currentState][input]
}

func playGame(input string) GameState {
	var cpuHand Hand = getCpuHand()
	var result GameState = getGameResult(getUserHandFromInput(input), cpuHand)

	return result
}

func getCpuHand() Hand {
	s := rand.NewSource(time.Now().UnixNano())
	r := rand.New(s)

	return Hand(r.Intn(len(handNames)))
}

func getUserHandFromInput(input string) Hand {
	if input == "1" {
		return Rock
	}

	if input == "2" {
		return Paper
	}

	return Scissors
}

func getGameResult(userHand Hand, cpuHand Hand) GameState {
	if userHand == cpuHand {
		return TIED
	}

	if userHand == Rock && cpuHand == Scissors {
		return WON
	}

	if userHand == Paper && cpuHand == Rock {
		return WON
	}

	if userHand == Scissors && cpuHand == Paper {
		return WON
	}

	return LOST
}

func getMessageAccordingToState(currentState GameState) string {
	return messages[messagesByState[currentState]]
}

func validateUserInput(userChoice string, expectedInputs []string) bool {
	if slices.Contains(expectedInputs, "any") {
		return true
	}
	return slices.Contains(expectedInputs, userChoice)
}

func clearTerminalDisplay() {
	displayMessageOnTerminal("\033[H\033[2J")
}

func displayMessageOnTerminal(message string) {
	fmt.Println(message)
}

func getUserInput() string {
	var input string
	fmt.Scanln(&input)

	return input
}
