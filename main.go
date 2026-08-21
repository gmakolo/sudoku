package main

import (
	"fmt"
	"os"
)

func main() {
	// the  code is to print error if there are not 9 input arguments
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	// next we create the 9x9 grid
	grid := make([][]int, 9)
	for i := range grid {
		grid[i] = make([]int, 9)
	}

	// parsing the arguments into the grid
	for i, arg := range os.Args[1:] {
		if len(arg) != 9 {
			fmt.Println("Error")
			return
		}

		// we are converting each character to number
		for j, ch := range arg {
			if ch == '.' {
				grid[i][j] = 0
			} else if ch >= '1' && ch <= '9' {
				grid[i][j] = int(ch - '0')
			} else {
				fmt.Println("Error")
				return
			}
		}
	}

	// we are checking if the initial grid is a valid one
	if !isValidGrid(grid) {
		fmt.Println("Error")
		return
	}

	// to solve the Sudoku
	if !solveSudoku(grid) {
		fmt.Println("Error")
		return
	}

	// finally we print the solved grid with the function
	printGrid(grid)
}

// Check if a number can be placed at given position
func isValid(grid [][]int, row, col, num int) bool {
	// Check the row
	for x := 0; x < 9; x++ {
		if grid[row][x] == num {
			return false
		}
	}

	// Check the column
	for x := 0; x < 9; x++ {
		if grid[x][col] == num {
			return false
		}
	}

	// Check the 3x3 box
	startRow := row - row%3
	startCol := col - col%3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if grid[i+startRow][j+startCol] == num {
				return false
			}
		}
	}

	return true
}

// our solve sudoku function
func solveSudoku(grid [][]int) bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if grid[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if isValid(grid, row, col, num) {
						grid[row][col] = num
						if solveSudoku(grid) {
							return true
						}
						grid[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func isValidGrid(grid [][]int) bool {
	// to check both the rows and columns
	for i := 0; i < 9; i++ {
		rowCheck := make([]bool, 10)
		colCheck := make([]bool, 10)

		for j := 0; j < 9; j++ {
			// we check the row first
			if grid[i][j] != 0 {
				if rowCheck[grid[i][j]] {
					return false
				}
				rowCheck[grid[i][j]] = true
			}

			// to check the column
			if grid[j][i] != 0 {
				if colCheck[grid[j][i]] {
					return false
				}
				colCheck[grid[j][i]] = true
			}
		}
	}

	// were checking the 3x3 boxes
	for box := 0; box < 9; box++ {
		boxCheck := make([]bool, 10)
		startRow := (box / 3) * 3
		startCol := (box % 3) * 3

		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				val := grid[startRow+i][startCol+j]
				if val != 0 {
					if boxCheck[val] {
						return false
					}
					boxCheck[val] = true
				}
			}
		}
	}

	return true
}

// this is  to print the grid in the format in the question
func printGrid(grid [][]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Print(grid[i][j])
			if j < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println("$")
	}
	fmt.Println("$")
}
