package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakePlatform struct {
	b            bytes.Buffer
	onReadString func(string) string
	onPick       func(string, ...string) int
	onRandintn   func(int) int
}

func (t *fakePlatform) sleep(time.Duration) {}

func (t *fakePlatform) clear() {
	t.b.WriteString(_clear)
}

func (t *fakePlatform) println(s string) {
	t.b.WriteString(s)
	t.b.WriteByte('\n')
}

func (t *fakePlatform) readString(title string, validate func(string) error) string {
	res := t.onReadString(title)
	if err := validate(res); err != nil {
		panic(err)
	}
	return res
}

func (t *fakePlatform) pick(title string, choices ...string) int {
	return t.onPick(title, choices...)
}

func (t *fakePlatform) randintn(n int) int {
	return t.onRandintn(n)
}

func TestRealAmongFirstThreeBullets(t *testing.T) {
	s := &fakePlatform{
		b: bytes.Buffer{},
		onReadString: func(title string) string {
			switch title {
			case "Первый участник, представьтесь":
				return "aboba"
			case "Второй участник, представьтесь":
				return "dealer"
			default:
				require.FailNow(t, "unexpected title", title)
				panic(1)
			}
		},
		onPick: func(title string, options ...string) int {
			switch title {
			case "\033[31maboba\033[0m, выбери цель:":
				return 0
			default:
				require.FailNow(t, "unexpected title", title)
				panic(1)
			}
		},
		onRandintn: func(int) int {
			return 0
		},
	}
	run(s)
	require.Equal(t, "aboba\n", s.b.String())
}
