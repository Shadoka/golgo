package engine

import (
	"golgo/assert"
	"testing"
)

func TestCreateWorld(t *testing.T) {
	expectedGrid := [][]CellState{
		{0, 0},
		{0, 0},
	}
	expectedWorld := &World{
		Size: 2,
		Grid: expectedGrid,
	}

	actualWorld := CreateWorld(2)

	assert.True(t, actualWorld.Equals(expectedWorld))
}
