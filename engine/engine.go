package engine

import (
	"golgo/console"
	"time"
)

func GameOfLife(worldSize int, amountCycles int) {
	console.Reset()
	world := CreateWorld(worldSize)
	for i := 0; i < amountCycles; i++ {
		console.Save()
		console.PrintWorld(world.Grid)
		time.Sleep(1 * time.Second)
		console.Restore()
	}
}

func applyRules(world *World) {
	
}
