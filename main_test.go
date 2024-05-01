package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeSystem struct {
	b            bytes.Buffer
	onReadString func(string) string
	onPick       func(string, ...string) int
	onRandintn   func(int) int
}

func (t *fakeSystem) sleep(_ float64) {}

func (t *fakeSystem) clear() {
	t.b.WriteString(_clear)
}

func (t *fakeSystem) println(s string) {
	t.b.WriteString(s)
	t.b.WriteByte('\n')
}

func (t *fakeSystem) readString(title string) string {
	return t.onReadString(title)
}

func (t *fakeSystem) pick(title string, choices ...string) int {
	return t.onPick(title, choices...)
}

func (t *fakeSystem) randintn(n int) int {
	return t.onRandintn(n)
}

func TestRealAmongFirstThreeBullets(t *testing.T) {
	s := &fakeSystem{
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
