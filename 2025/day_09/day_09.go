package main

import (
	Math "aoc_2025/tools/Math"
	// Array "aoc_2025/tools/Array"
	// Printer "aoc_2025/tools/Printer"
	rw "aoc_2025/tools/rw"
	"time"

	"fmt"
	"strconv"

	"slices"
	// "sort"
	"strings"
	// "math"
	// "bufio"
	// "os"
)

// var must be used for global variables
var testData = []string {
	"7,1",
	"11,1",
	"11,7",
	"9,7",
	"9,5",
	"2,5",
	"2,3",
	"7,3",
}

var testSolution1, testSolution2 = 50, 24

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '"+strconv.Itoa(solValue)+"')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) ([][]int) {

	nodes := [][]int {}

	for i := range fileLines {
		line := fileLines[i]

		node := []int {}
		_line := strings.Split(line, ",")
		for j := range _line {
			value, err := strconv.Atoi(_line[j])
			if err != nil {
				panic(err)
			}
			node = append(node, value)
		}
		nodes = append(nodes, node)
	}

	return nodes
}

func solve1(nodes [][]int, printout bool) int {

	if printout {
		fmt.Println("nodes", nodes)
	}

	maxS := -1

	for i := range nodes {
		for j := i+1; j < len(nodes); j++ {
			a := Math.AbsInt(nodes[i][0] - nodes[j][0]) + 1
			b := Math.AbsInt(nodes[i][1] - nodes[j][1]) + 1
			s := a*b
			if s > maxS {
				maxS = s
			}
		}
	}

	if maxS < 0 {
		panic("Did not find max area")
	}
	
	return maxS
}

//----------------------------------------

func findLinesIntersection(line1 [][]int, line2 [][]int) bool {

	// algorithm taken from wikipedia for intersection of two lines given by two line segments each with two points
	// this one gives intersection and an information if the actual segments intersect, not just the whole lines
	//
	// https://en.wikipedia.org/wiki/Line%E2%80%93line_intersection#Given_two_points_on_each_line_segment

	// fmt.Println("  ", line1, line2)
	x1, y1 := line1[0][0], line1[0][1]
	x2, y2 := line1[1][0], line1[1][1]

	x3, y3 := line2[0][0], line2[0][1]
	x4, y4 := line2[1][0], line2[1][1]

	// fmt.Println("  ", x1,y1, "->", x2,y2)
	// fmt.Println("  ", x3,y3, "->", x4,y4)

	// check denominator of the equation
	den := float32((x1-x2)*(y3-y4) - (y1-y2)*(x3-x4))
	if den == 0 {
		// This means lines are parallel
		// fmt.Println("  denominator is zero")
		return false
	}

	// Results t1, t2 are parameters of intersection for each line. If 0 <= t <= 1 intersection is on the line segment.
	t1 := float32((x1-x3)*(y3-y4) - (y1-y3)*(x3-x4)) / den
	t2 := -float32((x1-x2)*(y1-y3) - (y1-y2)*(x1-x3)) / den
	// fmt.Println("\t", (x1-x3)*(y3-y4) - (y1-y3)*(x3-x4), d)
	// fmt.Println("\t", (x1-x2)*(y1-y3) - (y1-y2)*(x1-x3), d)
	// fmt.Println("  ", t1, t2)

	if t1 > 0 && t1 < 1 && t2 >= 0 && t2 <= 1 {
		return true
	}

	return false

}

func findLinesIntersection1(lineRectangle [][]int, line2 [][]int) bool {
	// line2 must be from edge defined by nodes order

	p1, p2 := lineRectangle[0], lineRectangle[1]
	p3, p4 := line2[0], line2[1]

	if p1[0] == p2[0] {
		// vertical line of rectangle
		if p3[0] == p4[0] {
			// here we skip cases where lines are parallel - maybe we need to include them
			return false
		}
		
		conditionP3y := p3[1] > Math.MinInt(p1[1], p2[1]) && p3[1] < Math.MaxInt(p1[1], p2[1])
		conditionP4y := p4[1] > Math.MinInt(p1[1], p2[1]) && p4[1] < Math.MaxInt(p1[1], p2[1])

		conditionP1x := p1[0] >= Math.MinInt(p3[0], p4[0]) && p1[0] <= Math.MaxInt(p3[0], p4[0])
		conditionP2x := p2[0] >= Math.MinInt(p3[0], p4[0]) && p2[0] <= Math.MaxInt(p3[0], p4[0])
		
		if conditionP3y && conditionP4y && conditionP1x && conditionP2x {
			return true
		}else {
			return false
		}

	} else if p1[1] == p2[1] {
		// horizontal line of rectangle
		if p3[1] == p4[1] {
			// here we skip cases where lines are parallel - maybe we need to include them
			return false
		}

		conditionP3x := p3[0] > Math.MinInt(p1[0], p2[0]) && p3[0] < Math.MaxInt(p1[0], p2[0])
		conditionP4x := p4[0] > Math.MinInt(p1[0], p2[0]) && p4[0] < Math.MaxInt(p1[0], p2[0])

		conditionP1y := p1[1] >= Math.MinInt(p3[1], p4[1]) && p1[1] <= Math.MaxInt(p3[1], p4[1])
		conditionP2y := p2[1] >= Math.MinInt(p3[1], p4[1]) && p2[1] <= Math.MaxInt(p3[1], p4[1])
		
		if conditionP3x && conditionP4x && conditionP1y && conditionP2y {
			return true
		} else {
			return false
		}

	} else {
		panic("Rectangle line is not vertical or horizontal!")
	}
}

func isRectangleValid(nodes [][]int, nodeInd1 int, nodeInd2 int) bool {

	p1, p2 := nodes[nodeInd1], nodes[nodeInd2]
	rectangleLineSegments := [][][]int {{p1, {p1[0], p2[1]}}, {{p1[0], p2[1]}, p2},
										{p2, {p2[0], p1[1]}}, {{p2[0], p1[1]}, p1}}

	// for each side of rectangle find if any other line segment intersects
	for k := range rectangleLineSegments {
		// k = 2
		rectangleLine := rectangleLineSegments[k]

		// fmt.Println()
		// loop over all nodes (in ordered way to process edge of the available area) and check for intersections 
		var _p1, _p2 []int
		for i := range nodes {
			if i == 0 {
				_p1 = nodes[len(nodes)-1]
				_p2 = nodes[i]
			} else {
				_p1 = nodes[i-1]
				_p2 = nodes[i]
			}

			// skip current border segment if it's the same as rectangle line
			if ((slices.Equal(rectangleLine[0], _p1) || slices.Equal(rectangleLine[1], _p2)) ||
				(slices.Equal(rectangleLine[0], _p2) || slices.Equal(rectangleLine[1], _p1))) {
				
					continue
			}
			
			line2 := [][]int {_p1, _p2}
			
			// fmt.Println(line1, line2)
			foundIntersection := findLinesIntersection(rectangleLine, line2)
			// fmt.Println("  ", foundIntersection)

			if foundIntersection {
				// panic("testing")
				return false
			}
		}

		// panic("testing 2")
	}

	return true
}

func solve2(nodes [][]int, printout bool) int {

	if printout {
		fmt.Println("nodes", nodes)
	}

	// TODO first use 'coordinate compression' to reduce size of the tile map

	// TODO find first few largest and then check each one from largest to smallest if it's inside the area

	// flood fill inside area - too large of an area

	// when stepping through all pairs, check paths from one point to another
	// if path contains only tiles then this is legal rectangle

	fastMode := true

	// go through all the pairs
	pairs := [][3]int {}
	maxS := -1
	maxP := [] int {-1,-1}
	for i := range nodes {
		for j := i+1; j < len(nodes); j++ {
			a := Math.AbsInt(nodes[i][0] - nodes[j][0]) + 1
			b := Math.AbsInt(nodes[i][1] - nodes[j][1]) + 1
			s := a*b

			if fastMode {
				if s > maxS && isRectangleValid(nodes, i,j) {
					maxS = s
					maxP = []int {i,j}
				}
			} else {
				added := false
				for k := range pairs {
					if s > pairs[k][0] {
						pairs = slices.Insert(pairs, k, [3]int {s,i,j})
						added = true
						break
					}
				}
				if !added {
					pairs = append(pairs, [3]int {s,i,j})
				}
			}
		}
	}

	if fastMode {
		fmt.Println(maxS, nodes[maxP[0]], nodes[maxP[1]])
		return maxS
	}

	fmt.Println("done all pairs")

	if printout {
		fmt.Println("pairs", pairs)
	}

	// now go through pairs from largest area to lowest and test each pair if it forms a valid rectangle
	for _,pair := range pairs {

		s,nodeInd1, nodeInd2 := pair[0], pair[1], pair[2]
		isValid := isRectangleValid(nodes, nodeInd1, nodeInd2)

		if printout {
			fmt.Println(s, nodes[nodeInd1], nodes[nodeInd2], "->", isValid)
		}

		if isValid {
			maxS = s
			break
		}
	}

	return maxS
}

func main() {

	// data gathering and parsing
	nodesTest1 := initData(testData)

	fileName := "day_09_data.txt"
	fileData := rw.ReadFile(fileName)
	nodes1 := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(nodesTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(nodes1, false)
	dur := time.Since(t1)
	fmt.Println("Solution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	fmt.Println()
	fmt.Println("=== Part 2 ===")
	sol2_1_test := solve2(nodesTest1, true)
	fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	// 4735268538 from part 1
	// 4622711940 is too high
	// 1534701749 is too low

	t1 = time.Now()
	sol2 := solve2(nodes1, false)
	dur = time.Since(t1)
	fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")
}
