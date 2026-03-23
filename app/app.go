package app

import (
	"golgo/engine"
)

func Run(args []string) {
	engine.GameOfLife(10, 5)
}
