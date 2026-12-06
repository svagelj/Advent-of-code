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
	"[9] [*9] [/2] [1->9] [oct] [bksp]",
}

var testSolution1, testSolution2 = 4268, -1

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

	buttons := []string{}

	for i := range fileLines {
		line := fileLines[i]
		_line := strings.Split(line, "] [")
		// fmt.Println("_line", _line)

		buttons = append(buttons, _line[0][1:])

		// First and last button string still contain [ and ] so they have to be added separately
		_line = _line[1:]
		for j := range len(_line) - 1 {
			buttons = append(buttons, _line[j])
		}

		lastElement := _line[len(_line)-1]
		// fmt.Println("  last element", lastElement, len(lastElement)-1)
		buttons = append(buttons, lastElement[:len(lastElement)-1])
	}

	return buttons
}

func pressButton(state int, button string) int {

	if string(button[0]) == "*" {
		// fmt.Println("  multiply")
		if state == 0 {
			return 0
		}

		value, err := strconv.Atoi(string(button[1:]))
		if err != nil {
			panic(err)
		}
		return value * state
	} else if string(button[0]) == "/" {
		if state == 0 {
			return 0
		}

		value, err := strconv.Atoi(string(button[1:]))
		if err != nil {
			panic(err)
		}
		// fmt.Println("  divide", value)
		if value == 0 {
			panic("dividing by 0")
		}
		return state / value
	} else if button == "oct" {
		// fmt.Println("  octal")
		octalString := strconv.FormatInt(int64(state), 8)
		value, err := strconv.Atoi(octalString)
		if err != nil {
			panic(err)
		}
		return value
	} else if button == "bksp" {
		// fmt.Println("  remove (backspace)")
		if state == 0 {
			return 0
		}

		stateStr := strconv.Itoa(state)
		if len(stateStr) == 1 {
			return 0
		} else {
			value, err := strconv.Atoi(stateStr[:len(stateStr)-1])
			if err != nil {
				panic(err)
			}
			return value
		}
	} else if len(strings.Split(button, "->")) == 2 {
		// fmt.Println("  replace")
		replace := strings.Split(button, "->")
		newValueString := strings.ReplaceAll(strconv.Itoa(state), replace[0], replace[1])
		value, err := strconv.Atoi(newValueString)
		if err != nil {
			panic(err)
		}
		return value
	} else {
		// fmt.Println("  add", button)
		value, err := strconv.Atoi(strconv.Itoa(state) + button)
		if err != nil {
			panic(value)
		}
		return value
	}

	return -1
}

func testButtonPresses() {
	newValue := pressButton(0, "3")
	fmt.Println("    new value", newValue)
	newValue = pressButton(3, "3")
	fmt.Println("    new value", newValue)

	newValue = pressButton(123, "*11")
	fmt.Println("    new value", newValue)
	newValue = pressButton(0, "*11")
	fmt.Println("    new value", newValue)

	newValue = pressButton(118, "/7")
	fmt.Println("    new value", newValue)
	newValue = pressButton(16, "/7")
	fmt.Println("    new value", newValue)
	newValue = pressButton(2, "/7")
	fmt.Println("    new value", newValue)

	newValue = pressButton(101, "1->8")
	fmt.Println("    new value", newValue)

	newValue = pressButton(123, "oct")
	fmt.Println("    new value", newValue)

	newValue = pressButton(26, "bksp")
	fmt.Println("    new value", newValue)
	newValue = pressButton(2, "bksp")
	fmt.Println("    new value", newValue)
}

func solve1(buttons []string, printout bool) int {

	if printout {
		fmt.Println("buttons", buttons)
	}

	// testButtonPresses()

	// Init queue
	stateQueue := []int{0}
	nPressQueue := []int{0}

	// Brute force solution - visit every node to check if different state is reached
	visited := make(map[int]int)
	nPress := 3
	maxIter := 100
	i := 0
	for true {
		currState := stateQueue[0]
		stateQueue = stateQueue[1:]
		currPressN := nPressQueue[0]
		nPressQueue = nPressQueue[1:]

		// press all the buttons
		for j := range buttons {
			newState := pressButton(currState, buttons[j])

			// add to visited
			n, ok := visited[newState]
			if ok {
				visited[newState] = n + 1
			} else {
				visited[newState] = 1
			}

			// exit condition
			if currPressN+1 < nPress {
				stateQueue = append(stateQueue, newState)
				nPressQueue = append(nPressQueue, currPressN+1)
			}
		}

		if i+1 >= maxIter {
			fmt.Println("max iter reached", maxIter)
			break
		}
		if len(stateQueue) == 0 {
			break
		}

		i = i + 1
	}

	fmt.Println("final map", visited)

	sum := 0
	for state := range visited {
		sum = sum + state
	}

	return sum
}

//----------------------------------------

func solve2(patterns []string, printout bool) int {

	if printout {
		fmt.Println("patterns", patterns)
	}

	sum := -1
	return sum
}

func main() {

	// data gathering and parsing
	buttonsTest1 := initData(testData1)

	fileName := "day_05_data.txt"
	fileData := rw.ReadFile(fileName)
	buttons := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(buttonsTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(buttons, true)
	dur := time.Since(t1)
	fmt.Println("\nSolution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	// patternsTest2 := initData(testData2)

	// fmt.Println()
	// fmt.Println("=== Part 2 ===")
	// sol2_1_test := solve2(patternsTest2, true)
	// fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	// t1 = time.Now()
	// sol2 := solve2(instructions, false)
	// dur = time.Since(t1)
	// fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
