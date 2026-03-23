package console

import (
	"fmt"
	"strings"
)

const WALL_SYMBOL = "|"
const ALIVE_SYMBOL = "x"
const DEAD_SYMBOL = "o"
const HOME = "\033[H"
const SAVE_POS = "\0337"
const RESTORE_POS = "\0338"
const CLEAR_SCREEN = "\033[2J"

func PrintWorld(world [][]byte) {
	builder := strings.Builder{}
	for y := range len(world) {
		builder.WriteString(WALL_SYMBOL)
		builder.WriteString(" ")
		for x := range len(world) {
			builder.WriteString(getSymbolForState(world[x][y]))
			builder.WriteString(" ")
		}
		builder.WriteString(WALL_SYMBOL)
		builder.WriteString("\n")
	}
	fmt.Print(builder.String())
}

func Save() {
	fmt.Print(SAVE_POS)
}

func Restore() {
	fmt.Print(RESTORE_POS)
}

func Reset() {
	fmt.Print(HOME + CLEAR_SCREEN)
}

func getSymbolForState(state byte) string {
	if state == 1 {
		return ALIVE_SYMBOL
	}
	return DEAD_SYMBOL
}
