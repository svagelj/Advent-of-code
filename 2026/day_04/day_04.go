package main

import (
	// Math "aoc_2026/tools/Math"
	// Array "aoc_2026/tools/Array"
	// Printer "aoc_2026/tools/Printer"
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
var testData1 = []string{
	"rgbrgbrgbr",
	"?rv",
	"o??v???y",
	"??bg?v??",
	"??b?????",
	"???",
}

var testData2 = []string{
	"rro??",
	"?g",
	"?g???",
	"??r?????",
	"??g?",
	"??",
	"yy?v?o",
	"???v",
	"b?g??",
	"?y??v?or",
	"????r?o",
	"??",
	"?????",
	"?r??v?r",
}

var testSolution1, testSolution2 = 16, 16

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '" + strconv.Itoa(solValue) + "')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) []string {

	patterns := []string{}

	for i := range fileLines {
		line := fileLines[i]
		patterns = append(patterns, line)
	}

	return patterns
}

func testInstructions(pattern string, instructions []string) bool {

	lenInstructions := len(instructions)
	for i := range pattern {
		if string(pattern[i]) != "?" && string(pattern[i]) != instructions[i%lenInstructions] {
			return false
		}
	}

	return true
}

func processOnePattern(pattern string, elements []string) int {

	// Solve some edge cases first
	nKnown := 0
	// firstKnownInd := -1
	// lastKnownInd := -1
	for i := range pattern {
		if string(pattern[i]) != "?" {
			nKnown = nKnown + 1
			// if firstKnownInd == -1 {
			// 	firstKnownInd = i
			// }
			// lastKnownInd = i
		}
	}

	if nKnown <= 1 {
		return 1
	} else if nKnown == len(pattern) {
		instructions := []string{}
		for i := range pattern {
			instructions = append(instructions, string(pattern[i]))

			test := testInstructions(pattern, instructions)
			if test == true {
				return len(instructions)
			}
		}
	}

	// Solve general - brute force
	queue := elements
	nMax := 9999999
	for range nMax {
		currInstr := []string{}
		for j := range queue[0] {
			currInstr = append(currInstr, string(queue[0][j]))
		}
		queue = queue[1:]

		test := testInstructions(pattern, currInstr)
		if test == true {
			return len(currInstr)
		}
		// fmt.Println("curr", currInstr, "failed test")

		// Modify current instructions and append to queue
		if len(currInstr) < len(pattern) {
			for j := range elements {
				newInstr := ""
				for k := range currInstr {
					newInstr = newInstr + currInstr[k]
				}
				newInstr = newInstr + elements[j]
				queue = append(queue, newInstr)
			}
		}

		if len(queue) == 0 {
			// fmt.Println("Queue is empty", queue)
			break
		}
	}
	// fmt.Println("after queue", queue)

	return -1
}

func solve1(patterns []string, printout bool) int {

	if printout {
		fmt.Println("patterns", patterns)
	}

	elements := []string{"r", "o", "y", "g", "b", "v"}

	sum := 0
	for i := range patterns {
		pattern := patterns[i]

		n := processOnePattern(pattern, elements)
		sum = sum + n

		if printout || n == -1 {
			fmt.Println("  ", pattern, "->", n)
		}
	}

	return sum
}

//----------------------------------------

func processOnePattern2(pattern string) int {

	// Solution idea:
	// Divide the whole pattern by increasingly larger number of equal substrings
	// Current size of substring is a solution if
	// 		all substrings are the same, ignoring ?
	//	or
	// 		i-th element of each substring is the same or ?
	//
	//		x1 y1 z1 x2 y2 z2 ...:
	//		x1 y1 z1
	//		x2 y2 z2
	// 		...
	//		x1 == x2 and y1 == y2 and z1 == z2 and ...

	N := len(pattern)

	for substringSize := range len(pattern) - 1 {

		size := substringSize + 1
		stopThisSize := false

		// i is i-th element in substring
		for i := range size {

			// j is j-th substring in the original pattern
			curr := ""
			for j := 0; j < N; j = j + size {
				if i+j >= N {
					// We have to break because we jump by size and thus often leave original pattern size
					break
				}

				if curr == "" && string(pattern[j+i]) != "?" {
					curr = string(pattern[i+j])
				} else {
					if string(pattern[i+j]) != "?" && string(pattern[i+j]) != curr {
						// break from this size
						stopThisSize = true
						break
					}
				}
			}

			if stopThisSize {
				break
			}
		}

		if stopThisSize == false {
			return size
		}

	}

	return -2
}

func solve2(patterns []string, printout bool) int {

	if printout {
		fmt.Println("patterns", patterns)
	}

	pattern := ""
	for i := range patterns {
		pattern = pattern + patterns[i]
	}
	if printout {
		fmt.Println("Final pattern", len(pattern), pattern)
	}

	sum := processOnePattern2(pattern)

	return sum
}

func main() {

	// data gathering and parsing
	patternsTest1 := initData(testData1)

	fileName := "day_04_data.txt"
	fileData := rw.ReadFile(fileName)
	patterns := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(patternsTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(patterns, false)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	patternsTest2 := initData(testData2)

	fmt.Println()
	fmt.Println("=== Part 2 ===")
	sol2_1_test := solve2(patternsTest2, true)
	fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	t1 = time.Now()
	sol2 := solve2(patterns, false)
	dur = time.Since(t1)
	fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
