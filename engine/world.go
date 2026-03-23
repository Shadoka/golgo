package engine

const DEAD byte = 0
const ALIVE byte = 1

type World struct {
	Size int
	Grid [][]byte
}

func CreateWorld(size int) *World {
	grid := make([][]byte, size)
	for i := range grid {
		grid[i] = make([]byte, size)
	}
	return &World{size, grid}
}

func (world *World) AliveNeighbours(x int, y int) byte {
	result := byte(0)
	for yOffset := -1; yOffset <= 1; yOffset++ {
		for xOffset := -1; xOffset <= 1; xOffset++ {
			result += world.GetCell(x+xOffset, y+yOffset)
		}
	}
	return result
}

func (world *World) CopyGrid() [][]byte {
	return [][]byte{}
}

func (world *World) GetCell(x int, y int) byte {
	if x < 0 || x >= world.Size || y < 0 || y >= world.Size {
		return DEAD
	}
	return world.Grid[x][y]
}

func (world *World) Equals(other *World) bool {
	if len(world.Grid) != len(other.Grid) {
		return false
	}

	for i := range world.Grid {
		for j := range world.Grid[i] {
			if world.Grid[i][j] != other.Grid[i][j] {
				return false
			}
		}
	}
	return true
}
