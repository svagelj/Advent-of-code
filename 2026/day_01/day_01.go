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
var testData = []string {
	"57",
	"57",
	"55",
	"57",
	"76",
	"78",
	"57",
	"45",
	"43",
	"78",
	"43",
	"76",
	"43",
	"78",
	"57",
	"45",
	"57",
	"76",
	"43",
	"43",
	"76",
}

var testSolution1, testSolution2 = 186276, 193050

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '"+strconv.Itoa(solValue)+"')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) ([]int) {

	ids := []int {}

	for i := range fileLines {
		line := fileLines[i]

		val, err := strconv.Atoi(line[:])
		if err != nil {
			panic(err)
		}

		ids = append(ids, val)
	}

	return ids
}

func countNumberOfOccurrences(ids []int) map[int]int {

	count := make(map[int]int)

	for i := range ids {
		val, found := count[ids[i]]
		if found == true {
			count[ids[i]] = val + 1
		} else {
			count[ids[i]] = 1
		}
	}

	return count
}

func getMostCommonIds(countMap map[int]int) []int {

	commonIds := []int {}
	commonNumbers := []int {}
	nBest := 3
	
	for k,v := range countMap {
		if len(commonIds) < nBest {
			commonIds = append(commonIds, k)
			commonNumbers = append(commonNumbers, v)
		} else {
			// find arg of min number
			minArg := 0
			minVal := commonNumbers[0]
			for i := range len(commonNumbers[1:]) {
				if commonNumbers[i+1] < minVal {
					minArg = i+1
					minVal = commonNumbers[i+1]
				}
			}

			// Replace the smallest one with current one if current is bigger than smaller one
			if minVal < v {
				commonIds[minArg] =  k
				commonNumbers[minArg] = v
			}
		}
	}

	fmt.Println("  most common", commonIds, commonNumbers)
	
	return commonIds
}

func solve1(ids []int, printout bool) int {

	if printout {
		fmt.Println("ids", ids)
	}

	// count the number of occurrences of each id in array
	count := countNumberOfOccurrences(ids)

	if printout {
		fmt.Println("count map", count)
	}

	// get three most common ids
	commonIds := getMostCommonIds(count)

	mult := 1
	for i := range commonIds {
		mult = mult * commonIds[i]
	}

	return mult
}

//----------------------------------------

func getLeastCommonIds(countMap map[int]int) []int {

	commonIds := []int {}
	commonNumbers := []int {}
	nBest := 3

	for k,v := range countMap {
		if len(commonIds) < nBest {
			commonIds = append(commonIds, k)
			commonNumbers = append(commonNumbers, v)
		} else {
			// find arg of min number
			maxArg := 0
			maxVal := commonNumbers[0]
			for i := range len(commonNumbers[1:]) {
				if commonNumbers[i+1] > maxVal {
					maxArg = i+1
					maxVal = commonNumbers[i+1]
				}
			}

			// Replace the smallest one with current one if current is bigger than smaller one
			if maxVal > v {
				commonIds[maxArg] =  k
				commonNumbers[maxArg] = v
			}
		}
	}

	fmt.Println("  least common", commonIds, commonNumbers)
	
	return commonIds
}

func solve2(ids []int, printout bool) int {

	if printout {
		fmt.Println("ids:", ids)
	}

	if printout {
		fmt.Println("ids", ids)
	}

	// count the number of occurrences of each id in array
	count := countNumberOfOccurrences(ids)

	if printout {
		fmt.Println("count map", count)
	}

	// get three most common ids
	commonIds := getLeastCommonIds(count)

	mult := 1
	for i := range commonIds {
		mult = mult * commonIds[i]
	}

	return mult
}

func main() {

	// data gathering and parsing
	idsTest1 := initData(testData)

	fileName := "day_01_data.txt"
	fileData := rw.ReadFile(fileName)
	ids1 := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(idsTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(ids1, false)
	dur := time.Since(t1)
	fmt.Println("Solution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	fmt.Println()
	fmt.Println("=== Part 2 ===")
	sol2_1_test := solve2(idsTest1, true)
	fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	t1 = time.Now()
	sol2 := solve2(ids1, false)
	dur = time.Since(t1)
	fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
