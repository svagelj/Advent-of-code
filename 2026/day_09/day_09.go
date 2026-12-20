package main

import (
	// Math "aoc_2026/tools/Math"
	// Array "aoc_2026/tools/Array"
	Printer "aoc_2026/tools/Printer"
	rw "aoc_2026/tools/rw"
	"time"

	"fmt"
	"slices"
	"strconv"
	// "sort"
	// "math"
	// "strings"
	// "bufio"
	// "os"
)

// var must be used for global variables
var testData0 = []string{
	"...#..",
	"......",
	"F...F.",
	"L..7..",
	"......",
	"...#..",
}

var testData1 = []string{
	"..........",
	".|.F..|...",
	"..|....-..",
	"...L.F-..J",
	"L...#...-.",
	".....-...|",
	"..7#L..|..",
	"|.........",
	"..||..-.-.",
	"..........",
}

var testSolution1, testSolution2 = 1853455, -1

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '" + strconv.Itoa(solValue) + "')"
	}
}

func checkSolutionStr(testValue string, solValue string) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '" + solValue + "')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) [][]string {

	board := [][]string{}

	for i := range fileLines {
		line := fileLines[i]

		_line := []string{}
		for j := range line {
			_line = append(_line, string(line[j]))
		}
		board = append(board, _line)
	}
	return board
}

func analyzeOneSpot(board [][]string, i int, j int, yLen int, xLen int) ([]int, []int) {

	blocking := []int{}
	wanting := []int{}

	// sides of the board
	if i == 0 {
		blocking = append(blocking, 1)
	}
	if j == 0 {
		blocking = append(blocking, 2)
	}
	if i == yLen-1 {
		blocking = append(blocking, 4)
	}
	if j == xLen-1 {
		blocking = append(blocking, 3)
	}

	// looking up
	if i != 0 {
		// fmt.Println("  up", board[i-1][j])
		switch board[i-1][j] {
		case "#", "L", "-", "J":
			blocking = append(blocking, 1)
		case "|", "7", "F":
			wanting = append(wanting, 1)
		}
	}

	// looking down
	if i != yLen-1 {
		// fmt.Println("  down", board[i+1][j])
		switch board[i+1][j] {
		case "#", "F", "-", "7":
			blocking = append(blocking, 4)
		case "|", "L", "J":
			wanting = append(wanting, 4)
		}
	}

	// looking left
	if j != 0 {
		// fmt.Println("  left", board[i][j-1])
		switch board[i][j-1] {
		case "#", "J", "|", "7":
			blocking = append(blocking, 2)
		case "-", "L", "F":
			wanting = append(wanting, 2)
		}
	}

	// looking right
	if j != xLen-1 {
		// fmt.Println("  right", board[i][j+1])
		switch board[i][j+1] {
		case "#", "L", "|", "F":
			blocking = append(blocking, 3)
		case "-", "J", "7":
			wanting = append(wanting, 3)
		}
	}

	return blocking, wanting
}

func addFromWantingTwoDirections(board [][]string, wanting []int, i int, j int) ([][]string, int) {

	added := 0

	// from the top
	if slices.Contains(wanting, 1) && slices.Contains(wanting, 2) {
		board[i][j] = "J"
		added = added + 1
	} else if slices.Contains(wanting, 1) && slices.Contains(wanting, 3) {
		board[i][j] = "L"
		added = added + 1
	} else if slices.Contains(wanting, 1) && slices.Contains(wanting, 4) {
		board[i][j] = "|"
		added = added + 1
	}

	// from left
	if slices.Contains(wanting, 2) && slices.Contains(wanting, 3) {
		board[i][j] = "-"
		added = added + 1
	} else if slices.Contains(wanting, 2) && slices.Contains(wanting, 4) {
		board[i][j] = "7"
		added = added + 1
	}

	// from right
	if slices.Contains(wanting, 3) && slices.Contains(wanting, 4) {
		board[i][j] = "F"
		added = added + 1
	}

	return board, added
}

func addFromBlockingTwoDirections(board [][]string, blocking []int, i int, j int) ([][]string, int) {

	added := 0

	// from the top
	if slices.Contains(blocking, 1) && slices.Contains(blocking, 2) {
		board[i][j] = "F"
		added = added + 1
	} else if slices.Contains(blocking, 1) && slices.Contains(blocking, 3) {
		board[i][j] = "7"
		added = added + 1
	} else if slices.Contains(blocking, 1) && slices.Contains(blocking, 4) {
		board[i][j] = "-"
		added = added + 1
	}

	// from left
	if slices.Contains(blocking, 2) && slices.Contains(blocking, 3) {
		board[i][j] = "|"
		added = added + 1
	} else if slices.Contains(blocking, 2) && slices.Contains(blocking, 4) {
		board[i][j] = "L"
		added = added + 1
	}

	// from right
	if slices.Contains(blocking, 3) && slices.Contains(blocking, 4) {
		board[i][j] = "J"
		added = added + 1
	}

	return board, added
}

func insertDeducedPlaces(board [][]string, depth int) [][]string {

	xLen := len(board[0])
	yLen := len(board)

	nChanged := 0
	for i := range xLen {
		for j := range yLen {

			if (i == 0 && j == 0) || (i == 0 && j == xLen-1) || (i == yLen-1 && j == 0) || (i == yLen-1 && j == xLen-1) {
				continue
			}

			if board[i][j] == "." {
				// fmt.Println("analyze one", i, j)
				blocking, wanting := analyzeOneSpot(board, i, j, yLen, xLen)
				// fmt.Println("  ", wanting, blocking)

				// 1. wants both directions
				_board, nAdded1 := addFromWantingTwoDirections(board, wanting, i, j)
				board = _board
				if nAdded1 != 0 {
					nChanged = nChanged + 1
				} else if nAdded1 > 1 {
					panic("added more than 1_1: " + fmt.Sprintf("%c", nAdded1))
				}

				// 2. Blocking both directions
				_board, nAdded2 := addFromBlockingTwoDirections(board, blocking, i, j)
				board = _board
				if nAdded2 != 0 {
					nChanged = nChanged + 1
				} else if nAdded2 > 1 {
					panic("added more than 1_2: " + fmt.Sprintf("%c", nAdded2))
				}
			}
		}
	}

	// fmt.Println(depth, "changed", nChanged)
	if nChanged != 0 {
		board = insertDeducedPlaces(board, depth+1)
	}

	return board
}

func getPriceOfBoard(board [][]string) int {

	elementPrice := map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
	}

	sumPrice := 0

	xLen := len(board[0])
	yLen := len(board)
	for i := range xLen {
		for j := range yLen {
			element := board[i][j]
			if element != "#" && element != "." {
				basePrice, ok := elementPrice[element]
				if !ok {
					panic("Element not in price: " + string(element))
				}

				sumPrice = sumPrice + basePrice*(1+i+1000*j)
			}
		}
	}

	return sumPrice
}

func solve1(board [][]string, printout bool) int {

	if printout {
		Printer.PrintGridStr(board, 2)
	}

	xLen := len(board[0])
	yLen := len(board)

	// insert corners
	filledBoard := board
	if filledBoard[0][0] == "." {
		filledBoard[0][0] = "F"
	}
	if filledBoard[0][xLen-1] == "." {
		filledBoard[0][xLen-1] = "7"
	}
	if filledBoard[yLen-1][0] == "." {
		filledBoard[yLen-1][0] = "L"
	}
	if filledBoard[yLen-1][xLen-1] == "." {
		filledBoard[yLen-1][xLen-1] = "J"
	}

	// insert all deduced blocks
	filledBoard = insertDeducedPlaces(board, 0)

	if printout {
		fmt.Println()
		fmt.Println("filled board")
		Printer.PrintGridStr(filledBoard, 2)
	}

	// calculate the cost of final map
	price := getPriceOfBoard(filledBoard)

	return price
}

//----------------------------------------

func solve2(seed string, parameters []int, printout bool) int {

	if printout {
		fmt.Println("seed:", seed, "parameters:", parameters)
	}

	sum := 0
	return sum
}

func main() {

	// data gathering and parsing
	boardTest1 := initData(testData1)

	fileName := "day_09_data.txt"
	fileData := rw.ReadFile(fileName)
	board := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(boardTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(board, false)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	// fmt.Println()
	// fmt.Println("=== Part 2 ===")
	// sol2_1_test := solve2(seedTest1, parametersTest1, true)
	// fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	// t1 = time.Now()
	// sol2 := solve2(instructions, false)
	// dur = time.Since(t1)
	// fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
