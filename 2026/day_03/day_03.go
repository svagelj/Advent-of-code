package main

import (
	Math "aoc_2026/tools/Math"
	// Array "aoc_2026/tools/Array"
	Printer "aoc_2026/tools/Printer"
	rw "aoc_2026/tools/rw"
	"time"

	"fmt"
	"strconv"
	// "slices"
	// "sort"
	// "strings"
	// "math"
	// "bufio"
	// "os"
)

// var must be used for global variables
var testData11 = []string{
	"#.###",
	".##.#",
	"##.##",
	".#.#.",
	".##.#",
}
var testData12 = []string{
	"#...#..",
	".......",
	"..#...#",
	".......",
	"#...#..",
	".......",
	"..#...#",
}
var testData13 = []string{
	"#.#.#",
	".....",
	"#.#.#",
	".....",
	"#.#.#",
}
var testData14 = []string{
	"#####",
	"#####",
	"#####",
	"#####",
	"#####",
}

var testData21 = []string{
	".#...",
	"....#",
	".....",
	"#....",
	"...#.",
}
var testData22 = []string{
	"#..#..#",
	".......",
	".......",
	"#..#..#",
	".......",
	".......",
	"#..#..#",
}
var testData23 = []string{
	"..#....",
	"....#..",
	".#....#",
	"...#...",
	"#....#.",
	"..#....",
	"....#..",
}
var testData24 = []string{
	"#.###",
	".##.#",
	"##.##",
	".#.#.",
	".##.#",
}
var testData25 = []string{
	"#######",
	"#######",
	"#######",
	"#######",
	"#######",
	"#######",
	"#######",
}

var testSolution11, testSolution12, testSolution13, testSolution14 = 1, 2, 5, 30
var testSolution21, testSolution22, testSolution23, testSolution24, testSolution25 = 1, 6, 6, 5, 196

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '" + strconv.Itoa(solValue) + "')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) ([][]int, [][]string) {

	treeList := [][]int{}
	treeMap := [][]string{}
	treeSymbol := "#"
	spaceSymbol := "."

	for i := range fileLines {
		line := fileLines[i]

		mapLine := []string{}
		for j := range line {
			if string(line[j]) == treeSymbol {
				treeList = append(treeList, []int{i, j})
				mapLine = append(mapLine, treeSymbol)
			} else {
				mapLine = append(mapLine, spaceSymbol)
			}
		}

		treeMap = append(treeMap, mapLine)
	}

	return treeList, treeMap
}

func solve1(treeList [][]int, treeMap [][]string, printout bool) int {

	if printout {
		fmt.Println("tree list", treeList)
		Printer.PrintGridStr(treeMap, 2)
	}

	treeSymbol := "#"
	// spaceSymbol := "."
	M, N := len(treeMap), len(treeMap[0])

	sum := 0
	for i := range treeList {
		currY, currX := treeList[i][0], treeList[i][1]
		maxLook := Math.MinInt(M-currY-1, N-currX-1)

		// fmt.Println(i, "|", currY, currX, maxLook)

		// look down and right (in increment amount - we look for squares) to get candidate trees
		for j := range maxLook {

			// look for other corners of a square of size j+1
			isDown := string(treeMap[currY+j+1][currX]) == treeSymbol
			isRight := string(treeMap[currY][currX+j+1]) == treeSymbol
			isDiagonal := string(treeMap[currY+j+1][currX+j+1]) == treeSymbol
			// fmt.Println("  ", j, isDown, isRight, isDiagonal)

			if isDown && isRight && isDiagonal {
				sum = sum + 1
			}

		}
	}

	return sum
}

//----------------------------------------

func solve2(treeList [][]int, treeMap [][]string, printout bool) int {

	if printout {
		fmt.Println("tree list", treeList)
		Printer.PrintGridStr(treeMap, 2)
	}

	treeSymbol := "#"
	// spaceSymbol := "."
	M, N := len(treeMap), len(treeMap[0])

	sum := 0
	for i := range treeList {
		currY, currX := treeList[i][0], treeList[i][1]
		maxLook := Math.MinInt(M-currY-1, N-currX-1)

		// fmt.Println(i, "|", currY, currX, maxLook)

		// look down and right (in increment amount - we look for squares) to get candidate trees
		for j := range maxLook {
			_j := j + 1

			// Rotation means moving (checking) normal square corners by a set amount (rotInd)
			// Like the square can rotate around current point:
			// 		rotation of down point: currX + rotInd*left, rotation of right point: currY + rotInd*down
			// 		rotation of diagonal point: diagX + rotInd*left and diagY + rotInd*down

			maxRot := Math.MinInt(currX, M-(currY+_j+1))
			// fmt.Println("  size", _j, j, "max rot", maxRot, M-(currY+_j+1))

			for rotInd := range maxRot + 1 {
				// fmt.Println("    rot", rotInd)

				// look for other corners of a square of size _j = j+1
				isDown := string(treeMap[currY+_j][currX-rotInd]) == treeSymbol
				isRight := string(treeMap[currY+rotInd][currX+_j]) == treeSymbol
				isDiagonal := string(treeMap[currY+_j+rotInd][currX+_j-rotInd]) == treeSymbol
				// fmt.Println("     ", isDown, isRight, isDiagonal)

				if isDown && isRight && isDiagonal {
					sum = sum + 1
				}
			}

		}
	}

	return sum
}

func main() {

	// data gathering and parsing
	treeListTest11, treeMapTest11 := initData(testData11)
	treeListTest12, treeMapTest12 := initData(testData12)
	treeListTest13, treeMapTest13 := initData(testData13)
	treeListTest14, treeMapTest14 := initData(testData14)

	fileName := "day_03_data.txt"
	fileData := rw.ReadFile(fileName)
	treeList, treeMap := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(treeListTest11, treeMapTest11, true)
	fmt.Println("Test solution 1.1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution11))
	sol1_2_test := solve1(treeListTest12, treeMapTest12, true)
	fmt.Println("Test solution 1.2 =", sol1_2_test, "->", checkSolution(sol1_2_test, testSolution12))
	sol1_3_test := solve1(treeListTest13, treeMapTest13, true)
	fmt.Println("Test solution 1.3 =", sol1_3_test, "->", checkSolution(sol1_3_test, testSolution13))
	sol1_4_test := solve1(treeListTest14, treeMapTest14, true)
	fmt.Println("Test solution 1.4 =", sol1_4_test, "->", checkSolution(sol1_4_test, testSolution14))

	t1 := time.Now()
	sol1 := solve1(treeList, treeMap, false)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	treeListTest21, treeMapTest21 := initData(testData21)
	treeListTest22, treeMapTest22 := initData(testData22)
	treeListTest23, treeMapTest23 := initData(testData23)
	treeListTest24, treeMapTest24 := initData(testData24)

	fmt.Println()
	fmt.Println("=== Part 2 ===")
	sol2_1_test := solve2(treeListTest21, treeMapTest21, true)
	fmt.Println("Test solution 2.1 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution21))
	sol2_2_test := solve2(treeListTest22, treeMapTest22, true)
	fmt.Println("Test solution 2.2 =", sol2_2_test, "->", checkSolution(sol2_2_test, testSolution22))
	sol2_3_test := solve2(treeListTest23, treeMapTest23, true)
	fmt.Println("Test solution 2.3 =", sol2_3_test, "->", checkSolution(sol2_3_test, testSolution23))
	sol2_4_test := solve2(treeListTest24, treeMapTest24, true)
	fmt.Println("Test solution 2.4 =", sol2_4_test, "->", checkSolution(sol2_4_test, testSolution24))

	t1 = time.Now()
	sol2 := solve2(treeList, treeMap, false)
	dur = time.Since(t1)
	fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
