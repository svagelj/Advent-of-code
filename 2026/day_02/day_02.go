package main

import (
	// Math "aoc_2026/tools/Math"
	Array "aoc_2026/tools/Array"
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
var testData11 = []string {"obbvb",}
var testData12 = []string {"roygbv",}
var testData13 = []string {"vbgyor",}
var testData14 = []string {"vvvvvv",}

var testSolution11, testSolution12, testSolution13, testSolution14 = 16, 11, 30, 35
var testSolution2 = -1

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '"+strconv.Itoa(solValue)+"')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) (string) {

	instructions := ""

	for i := range fileLines {
		line := fileLines[i]
		instructions = instructions + line
	}

	return instructions
}

func solve1(instructions string, printout bool) int {

	if printout {
		fmt.Println("instructions", instructions)
	}

	// waypoints are infinite repeating pattern (a circle)
	waypoints := []rune {'r', 'o', 'y', 'g', 'b', 'v'}
	nWaypoints := len(waypoints)
	waypointsExt := append(waypoints, waypoints...)
	fmt.Printf("waypoints %#v, %s, %s\n", nWaypoints, string(waypoints), string(waypointsExt))
	
	// Go through all instructions
	sum := 0
	currPos := rune(waypoints[0])
	for i := range instructions {
		// fmt.Println(i, string(currPos), string(instructions[i]))

		// if current position is the same as next, just add the length of waypoints to the sum
		if string(currPos) == string(instructions[i]) {
			sum = sum + nWaypoints
			continue
		}

		// find index of current position on waypoint list
		currInd := Array.GetIndexRuneArray(waypoints, currPos)

		// find the position of the next instruction on extended list starting from current position
		nextInd := currInd + Array.GetIndexRuneArray(waypointsExt[currInd:], rune(instructions[i]))
		
		if nextInd == -1 || currInd == -1 {
			panic("Did not find index for current and/or next ind")
		}

		// get distance by subtract the current position (ind) from next position (ind)
		dist := nextInd - currInd
		// fmt.Println("  yay", currInd, nextInd, dist)

		sum = sum + dist
		currPos = rune(instructions[i])
	}
	
	return sum
}

//----------------------------------------

func solve2(ids []int, printout bool) int {

	if printout {
		fmt.Println("ids:", ids)
	}

	sum := -1
	return sum
}

func main() {

	// data gathering and parsing
	instructionsTest11 := initData(testData11)
	instructionsTest12 := initData(testData12)
	instructionsTest13 := initData(testData13)
	instructionsTest14 := initData(testData14)

	fileName := "day_02_data.txt"
	fileData := rw.ReadFile(fileName)
	ids1 := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(instructionsTest11, true)
	fmt.Println("Test solution 1.1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution11))
	sol1_2_test := solve1(instructionsTest12, true)
	fmt.Println("Test solution 1.2 =", sol1_2_test, "->", checkSolution(sol1_2_test, testSolution12))
	sol1_3_test := solve1(instructionsTest13, true)
	fmt.Println("Test solution 1.3 =", sol1_3_test, "->", checkSolution(sol1_3_test, testSolution13))
	sol1_4_test := solve1(instructionsTest14, true)
	fmt.Println("Test solution 1.4 =", sol1_4_test, "->", checkSolution(sol1_4_test, testSolution14))

	t1 := time.Now()
	sol1 := solve1(ids1, false)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	// fmt.Println()
	// fmt.Println("=== Part 2 ===")
	// sol2_1_test := solve2(idsTest1, true)
	// fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	// t1 = time.Now()
	// sol2 := solve2(ids1, false)
	// dur = time.Since(t1)
	// fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
