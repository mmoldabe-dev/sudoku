package main

import (
	"fmt"
	"os"
	"sudoku/grid"
)

func main() {
	b, err := grid.Parse(os.Args[1:])
	if err != nil {
		fmt.Println("Error")
		return
	}

	sol, ok := grid.Solve(b)
	if !ok {
		fmt.Println("Error")
		return
	}

	grid.Print(sol)
}
