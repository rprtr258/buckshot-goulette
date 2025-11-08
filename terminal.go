package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/charmbracelet/huh"
)

const _clear = "\033[H\033[2J"

type platform interface {
	sleep(time.Duration)
	clear()
	println(string)
	readString(string, func(string) error) string
	pick(string, ...string) int
	randintn(int) int
}

type termPlatform struct{}

func (t termPlatform) sleep(d time.Duration) {
	time.Sleep(d)
}

// clear terminal
func (t termPlatform) clear() {
	fmt.Print(_clear)
}

func (t termPlatform) println(s string) {
	fmt.Println(s)
}

func (t termPlatform) readString(title string, validate func(string) error) string {
	var result string
	_ = huh.NewInput().
		Title(title).
		Prompt("> ").
		Validate(validate).
		Value(&result).
		Run()
	return result
}

func (t termPlatform) pick(title string, choices ...string) int {
	options := make([]huh.Option[int], len(choices))
	for i, choice := range choices {
		options[i] = huh.NewOption(choice, i)
	}

	var choice int
	_ = huh.NewSelect[int]().
		Title(title).
		Options(options...).
		Value(&choice).
		Run()
	return choice
}

func (t termPlatform) randintn(n int) int {
	return rand.Intn(n)
}
