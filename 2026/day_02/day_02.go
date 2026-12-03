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

var testData21 = []string {"rybryb",}
var testData22 = []string {"vrvbvg",}
var testData23 = []string {"groovyyoyo",}
var testData24 = []string {"roygbvroygbvroygbv",}

var testSolution11, testSolution12, testSolution13, testSolution14 = 16, 11, 30, 35
var testSolution21, testSolution22, testSolution23, testSolution24 = 32, 33, 55, 103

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

func getInstructionsMap(instructions string) (map[string]int) {

	instructionsMap := make(map[string]int)

	for i := range instructions {
		value, ok := instructionsMap[string(instructions[i])]
		if ok == true {
			instructionsMap[string(instructions[i])] = value + 1
		} else {
			instructionsMap[string(instructions[i])] = 1
		}
	}

	return instructionsMap
}

func solve2(instructions string, printout bool) int {

	if printout {
		fmt.Println("instructions:", instructions)
	}

	nInstructions := len(instructions)

	// waypoints are infinite repeating pattern (a circle)
	waypoints := []string {"r", "o", "y", "g", "b", "v"}
	nWaypoints := len(waypoints)
	fmt.Printf("waypoints %#v, %#v, %s \n", nInstructions, nWaypoints, waypoints)

	instructionsMap := getInstructionsMap(instructions)
	fmt.Println("map", instructionsMap)
	
	// Go through all instructions
	sum := 0
	currPos := waypoints[0]
	for range nInstructions {
		// fmt.Println(i, currPos, instructionsMap, len(instructionsMap), sum)

		// Exit condition
		if len(instructionsMap) == 0 {
			break
		}

		// If there are more same positions available in the map
		value, ok := instructionsMap[currPos]
		if ok == true {
			sum = sum + nWaypoints*value
			delete(instructionsMap, currPos)
			continue
		} else {
			// find index of current position on waypoint list
			currInd := Array.GetIndexStringArray(waypoints, currPos)

			dist := -1
			nextInd := -999

			// find next position
			for j := range nWaypoints-1 {
				nextInd = currInd-1 - j
				if nextInd < 0 {
					nextInd = nWaypoints + nextInd
				}

				value, ok := instructionsMap[waypoints[nextInd]]
				// fmt.Println("   ", j, nextInd, waypoints[nextInd])
				if ok {
					dist = nWaypoints-1 - j
					instructionsMap[waypoints[nextInd]] = value - 1
					break
				}
			}

			// fmt.Println("  currInd, nextInd", currInd, nextInd, "->", dist)

			if dist < 1 {
				panic("distance is not found")
			}



			// update current position
			currPos = waypoints[nextInd]
			sum = sum + dist
		}

	}
	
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
	instructions := initData(fileData)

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
	sol1 := solve1(instructions, false)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	// data gathering and parsing
	instructionsTest21 := initData(testData21)
	instructionsTest22 := initData(testData22)
	instructionsTest23 := initData(testData23)
	instructionsTest24 := initData(testData24)

	fmt.Println()
	fmt.Println("=== Part 2 ===")
	sol2_1_test := solve2(instructionsTest21, true)
	fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution21))
	sol2_2_test := solve2(instructionsTest22, true)
	fmt.Println("Test solution 2 =", sol2_2_test, "->", checkSolution(sol2_2_test, testSolution22))
	sol2_3_test := solve2(instructionsTest23, true)
	fmt.Println("Test solution 2 =", sol2_3_test, "->", checkSolution(sol2_3_test, testSolution23))
	sol2_4_test := solve2(instructionsTest24, true)
	fmt.Println("Test solution 2 =", sol2_4_test, "->", checkSolution(sol2_4_test, testSolution24))

	t1 = time.Now()
	sol2 := solve2(instructions, false)
	dur = time.Since(t1)
	fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
