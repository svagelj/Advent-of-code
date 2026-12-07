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
	// "math"
	"strings"
	// "bufio"
	// "os"
)

// var must be used for global variables
var testData1 = []string{
	"A is at 10606,13707",
	"B is +17,-161 from A",
	"C is -91,+60 from D",
	"E is at 10379,13888",
	"G is +0,-0 from H",
	"SHOVEL is between F and C",
	"F is at 9960,13817",
	"D is between E and B",
}

var testSolution1, testSolution2 = "10185,13797", -1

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

func initData(fileLines []string) map[string]([]string) {

	instructions := make(map[string]([]string))
	badKeys := []string{}

	for i := range fileLines {
		line := fileLines[i]
		_line := strings.Split(line, " ")
		// fmt.Println("_line", _line)

		key := _line[0]
		_, ok := instructions[key]
		if ok {
			// Ignore cases where same location id has multiple entries i.e. multiple descriptions of same location
			badKeys = append(badKeys, key)
			delete(instructions, key)
		} else {
			instructions[key] = _line[2:]
		}
	}
	// fmt.Println("bad keys", badKeys)
	// fmt.Println("len", len(instructions))

	return instructions
}

func getNextLocation(instructions map[string]([]string), location string, depth int) []int {

	instruction, ok := instructions[location]
	if !ok {
		panic("The location is not in map '" + location + "'")
	}
	// fmt.Println(depth, location, instruction)

	// exit condition
	if instruction[0] == "at" {
		location := strings.Split(instruction[1], ",")
		x, err := strconv.Atoi(location[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(location[1])
		if err != nil {
			panic(err)
		}

		return []int{x, y}
	}

	// call recursively if necessary
	if instruction[0] == "between" {
		node1 := instruction[1]
		node2 := instruction[3]
		// fmt.Println("  ", depth, node1, node2)

		loc1 := getNextLocation(instructions, node1, depth+1)
		loc2 := getNextLocation(instructions, node2, depth+1)

		// evaluate instructions
		x := (loc1[0] + loc2[0]) / 2
		y := (loc1[1] + loc2[1]) / 2
		// fmt.Println("   ", depth, loc1, loc2, "->", x, y)
		return []int{x, y}
	} else {
		// "Y is dx,dy from X"
		node := instruction[2]
		loc := getNextLocation(instructions, node, depth+1)

		delta := strings.Split(instruction[0], ",")
		dx, err := strconv.Atoi(delta[0])
		if err != nil {
			panic(err)
		}
		dy, err := strconv.Atoi(delta[1])
		if err != nil {
			panic(err)
		}

		// evaluate instructions
		x := loc[0] + dx
		y := loc[1] + dy
		return []int{x, y}
	}
}

func solve1(instructions map[string]([]string), printout bool) string {

	if printout {
		fmt.Println("instructions")
		for k, v := range instructions {
			fmt.Println("  ", k, v)
		}
	}

	entryPoint := "SHOVEL"

	location := getNextLocation(instructions, entryPoint, 0)
	fmt.Println(entryPoint, "location is", location)

	return fmt.Sprintf("%d", location[0]) + "," + fmt.Sprintf("%d", location[1])
}

//----------------------------------------

func solve2(instructions map[string]([]string), printout bool) string {

	if printout {
		fmt.Println("buttons", instructions)
	}

	return "sad"
}

func main() {

	// data gathering and parsing
	instructionsTest1 := initData(testData1)

	fileName := "day_07_data.txt"
	fileData := rw.ReadFile(fileName)
	instructions := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(instructionsTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolutionStr(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(instructions, false)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	// fmt.Println()
	// fmt.Println("=== Part 2 ===")
	// sol2_1_test := solve2(buttonsTest1, true)
	// fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	// t1 = time.Now()
	// sol2 := solve2(instructions, false)
	// dur = time.Since(t1)
	// fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
