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
	"Seed: abcde",
	"Password start: 60",
	"Password length: 8",
}

var testSolution1, testSolution2 = "dceacbed", -1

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

func initData(fileLines []string) (string, []int) {

	seed := ""
	parameters := []int{}

	for i := range fileLines {
		line := fileLines[i]
		_line := strings.Split(line, ": ")
		// fmt.Println("_line", _line)

		if i == 0 {
			seed = _line[1]
		} else {
			value, err := strconv.Atoi(_line[1])
			if err != nil {
				panic(err)
			}

			parameters = append(parameters, value)
		}
	}

	return seed, parameters
}

func solve1(seed string, parameters []int, printout bool) string {

	if printout {
		fmt.Println("seed:", seed, "parameters:", parameters)
	}

	result := seed
	i := 1
	for len(result) < parameters[0]+parameters[1] {

		_stringAdd := result[i-1 : i-1+i]
		n := len(_stringAdd)
		for j := range _stringAdd {
			result = result + string(_stringAdd[n-1-j])
		}

		i = i + 1
	}

	paswd := result[parameters[0]-1 : parameters[0]+parameters[1]-1]

	return paswd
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
	seedTest1, parametersTest1 := initData(testData1)

	fileName := "day_08_data.txt"
	fileData := rw.ReadFile(fileName)
	seed, parameters := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(seedTest1, parametersTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolutionStr(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(seed, parameters, false)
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
