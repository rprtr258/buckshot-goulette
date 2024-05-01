package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/charmbracelet/huh"
)

var sprintf = fmt.Sprintf // to not import fmt in main.go

const _clear = "\033[H\033[2J"

type system interface {
	sleep(float64)
	clear()
	println(string)
	readString(string) string
	pick(string, ...string) int
	randintn(int) int
}

type realSystem struct{}

func (t realSystem) sleep(f float64) {
	time.Sleep(time.Duration(f * float64(time.Second)))
}

func (t realSystem) clear() {
	// clear terminal
	fmt.Print(_clear)
}

func (t realSystem) println(s string) {
	fmt.Println(s)
}

func (t realSystem) readString(title string) string {
	var result string
	huh.NewInput().
		Title(title).
		Prompt("> ").
		Validate(func(s string) error {
			// if s == "" {
			// 	return errors.New("имя не может быть пустым")
			// }
			// if s == firstPlayerName {
			// 	return errors.New("имя не может совпадать с первым игроком")
			// }
			return nil
		}).
		Value(&result).
		Run()
	return result
}

func (t realSystem) pick(title string, choices ...string) int {
	options := make([]huh.Option[int], len(choices))
	for i, choice := range choices {
		options[i] = huh.NewOption(choice, i)
	}

	var choice int
	huh.NewSelect[int]().
		Title(title).
		Options(options...).
		Value(&choice).
		Run()
	return choice
}

func (t realSystem) randintn(n int) int {
	return rand.Intn(n)
}
