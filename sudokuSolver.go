// Sample Sudoku solving project
package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

//go:embed resources/sudokuTemplate.txt
var templateContent string

// IsValid checks if the value is valid for the puzzle
func IsValid(board *[9][9]uint8, row, col int, val uint8) bool {
	for i := range 9 {
		if board[i][col] == val || board[row][i] == val {
			return false
		}
	}

	// Getting the starting position of the sub-grid
	subRowStart := (row / 3) * 3
	subColStart := (col / 3) * 3

	for i := range 3 {
		for j := range 3 {
			if board[subRowStart+i][subColStart+j] == val {
				return false
			}
		}
	}
	return true
}

// SolveSudoku solves the Sudoku puzzle
// returns false if the puzzle couldn't be solved
func SolveSudoku(board *[9][9]uint8) bool {
	for row := range 9 {
		for col := range 9 {
			if board[row][col] == 0 {
				for i := uint8(1); i <= 9; i++ {
					if IsValid(board, row, col, i) {
						board[row][col] = i
						if SolveSudoku(board) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

// PrintSudoku prints the Sudoku board to the terminal
func PrintSudoku(board *[9][9]uint8) {
	for row := range 9 {
		if row > 0 && row%3 == 0 {
			fmt.Println("------+-------+------")
		}
		for col := range 9 {
			if col > 0 && col%3 == 0 {
				fmt.Print("| ")
			}
			fmt.Printf("%d ", board[row][col])
		}
		fmt.Println()
	}
}

// ReadSudoku reads the Sudoku from the file
func ReadSudoku(reader io.ByteReader) *[9][9]uint8 {
	var row, col int
	var board [9][9]uint8
	for row < 9 {
		b, err := reader.ReadByte()

		if err != nil {
			break
		}

		val, err := strconv.Atoi(string(b))
		if err == nil {
			board[row][col] = uint8(val)
			col++
			if col > 8 {
				col = 0
				row++
			}
		}
	}

	return &board
}

func main() {
	// check for arguments
	if len(os.Args) < 3 {
		fmt.Println("ERROR in usage! Required arguments are:")
		fmt.Printf("%s <command> <filename>\n", os.Args[0])
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("  template")
		fmt.Println("    - builds a template to the target file")
		fmt.Println("  solve")
		fmt.Println("    - Solves the sudoku stored in the target file")
		os.Exit(1)
	}

	if os.Args[1] != "template" && os.Args[1] != "solve" {
		fmt.Println("Error with the command. Only `template` and `solve` commands allowed")
		os.Exit(1)
	}

	filePath := os.Args[2]

	if os.Args[1] == "template" {
		fp, err := os.Create(filePath)
		if err != nil {
			log.Fatalln("Couldn't write to the designated template file")
		}
		defer fp.Close()

		fp.WriteString(templateContent)

		fmt.Println("Template file created!")
		fmt.Println("Change values in the file to match the sudoku puzzle.")
		fmt.Println("Keep zeroes for empty values!")
		os.Exit(0)
	}

	if os.Args[1] == "solve" {
		fp, err := os.Open(filePath)
		if err != nil {
			log.Fatalln("Couldn't open the file")
		}
		defer fp.Close()

		bReader := bufio.NewReader(fp)

		board := ReadSudoku(bReader)

		if SolveSudoku(board) {
			PrintSudoku(board)
		} else {
			log.Fatalln("Couldn't solve the sudoku")
		}
	}
}
