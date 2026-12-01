package main

import (
	// Math "aoc_2025/tools/Math"
	// Array "aoc_2025/tools/Array"
	// Printer "aoc_2025/tools/Printer"
	rw "aoc_2025/tools/rw"
	"time"

	"fmt"
	"strconv"

	"slices"
	// "sort"
	"strings"
	"math"
	// "bufio"
	// "os"

	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/optimize/convex/lp"
)

// var must be used for global variables
var testData = []string {
	"[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}",
	"[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}",
	"[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}",
}

var testSolution1, testSolution2 = 7, 33

//------------------------------------------------------

func checkSolution(testValue int, solValue int) string {
	if testValue == solValue {
		return "passed   :)"
	} else {
		return "failed   :(   (should be '"+strconv.Itoa(solValue)+"')"
	}
}

//------------------------------------------------------

func initData(fileLines []string) ([]string, [][][]int, [][]int) {

	states := []string {}
	buttons := [][][]int {}
	voltages := [][]int {}

	for i := range fileLines {
		line := fileLines[i]
		_line := strings.Split(line, " ")

		// first element is state
		states = append(states, _line[0][1:len(_line[0])-1])

		// last element is voltages
		lastInd := len(_line)-1
		_volts := strings.Split(_line[lastInd][1:len(_line[lastInd])-1], ",")
		volts := []int {}
		for _,v := range _volts {
			value, err := strconv.Atoi(v)
			if err != nil {
				panic(err)
			}
			volts = append(volts, value)
		}
		voltages = append(voltages, volts)

		// middle elements are buttons
		btns := _line[1:lastInd]
		button := [][]int {}
		for _,buttonStr := range btns {
			
			_button := strings.Split(buttonStr[1:len(buttonStr)-1], ",")
			leds := []int {}
			for _, led := range _button {
				value, err := strconv.Atoi(led)
				if err != nil {
					panic(err)
				}
				leds = append(leds, value)
			}
			button = append(button, leds)
		}
		buttons = append(buttons, button)
	}

	return states, buttons, voltages
}

func pressButton(state string, button []int) string {

	_state := []rune {}
	for _,v := range state {
		_state = append(_state, v)
	}

	for _,ind := range button {
		if _state[ind] == '.' {
			_state[ind] = '#'
		} else {
			_state[ind] = '.'
		}
	}

	return string(_state)
}

func searchLeastPresses(stateGoal string, buttons [][]int) int {

	visited := []string {}
	queue := []string {""}
	depthQ := []int {0}
	for range stateGoal {
		queue[0] = queue[0] + "."
	}

	maxIter := 999
	k := 0
	for k < maxIter && len(queue) > 0 {

		state := queue[0]
		queue = queue[1:]
		depth := depthQ[0]
		depthQ = depthQ[1:]

		// press all the buttons and add results to queue
		for _, button := range buttons {
			newState := pressButton(state, button)

			// Check exit condition
			if stateGoal == newState {
				return depth+1
			}

			// if new state was already visited, there is a better path to this new state -> skip it here
			if !slices.Contains(visited, newState) {
				queue = append(queue, newState)
				depthQ = append(depthQ, depth+1)
				visited = append(visited, newState)
			}
		}

		k = k + 1

	}

	fmt.Println("ERROR Max iteration steps was reached without finding goal state!")
	return -999
}

func solve1(states []string, buttonsArray [][][]int, printout bool) int {

	if printout {
		fmt.Println("states", states)
		fmt.Println("buttons", buttonsArray)
	}

	n := 0

	if len(states) != len(buttonsArray) {
		panic("Len of states != len of buttons array")
	}

	// loop over all cases (machines)
	for i := range states {

		stateGoal := states[i]
		buttons := buttonsArray[i]

		if printout {
			fmt.Println()
			fmt.Println(i, stateGoal, buttons)
		}

		// Breadth first search
		k := searchLeastPresses(stateGoal, buttons)
		n = n + k

		if printout {
			fmt.Println("   ->", k)
		}

	}
	
	return n
}

//----------------------------------------

func pressButton2(state []int, button []int) []int {

	_state := slices.Clone(state)

	for _,ind := range button {
		_state[ind] = _state[ind] + 1
	}

	return _state
}

func isStateOvershot(state []int, goalState []int) bool {

	if len(state) != len(goalState) {
		panic("States are not the same lengths")
	}

	for i := range state {
		if state[i] > goalState[i]{
			return true
		}
	}

	return false
}

func areSameStates(state1 []int, state2 []int) bool {

	if len(state1) != len(state2) {
		panic("States are not the same lengths")
	}

	for i := range state1 {
		if state1[i] != state2[i]{
			return false
		}
	}

	return true
}

func removeDependentRows(A *mat.Dense, b []float64) (*mat.Dense, []float64) {
	m, n := A.Dims()
	keptRows := make([]int, 0, n) // at most n independent rows

	// Loop over all rows
	for i := 0; i < m; i++ {
		row := mat.NewVecDense(n, nil)
		rowVec := A.RawRowView(i)
		row.SetVec(0, 0) // initialize
		for j := 0; j < n; j++ {
			row.SetVec(j, rowVec[j])
		}

		// Check if row is linearly independent from kept rows
		if len(keptRows) == 0 {
			keptRows = append(keptRows, i)
			continue
		}

		// Build temporary matrix of kept rows + candidate
		temp := mat.NewDense(len(keptRows)+1, n, nil)
		for k, r := range keptRows {
			for j := 0; j < n; j++ {
				temp.Set(k, j, A.At(r, j))
			}
		}
		for j := 0; j < n; j++ {
			temp.Set(len(keptRows), j, row.AtVec(j))
		}

		// Check rank
		var svd mat.SVD
		ok := svd.Factorize(temp, mat.SVDThin)
		if !ok {
			panic("SVD failed")
		}
		singularValues := svd.Values(nil)
		tol := 1e-9
		rank := 0
		for _, s := range singularValues {
			if s > tol {
				rank++
			}
		}

		if rank > len(keptRows) { // row increases rank → keep it
			keptRows = append(keptRows, i)
		}
	}

	// Build reduced A and b
	Ared := mat.NewDense(len(keptRows), n, nil)
	bred := make([]float64, len(keptRows))
	for i, r := range keptRows {
		for j := 0; j < n; j++ {
			Ared.Set(i, j, A.At(r, j))
		}
		bred[i] = b[r]
	}

	return Ared, bred
}

func gaussianElimination(_A *mat.Dense, _b *mat.VecDense) (*mat.Dense, *mat.VecDense) {

	A := _A
	b := _b

	// From https://en.wikipedia.org/wiki/Gaussian_elimination#Pseudocode 

	m, n := A.Dims()
	// fmt.Println("m,n", m,n)
	
	h := 0 // Initialization of the pivot row
	k := 0 // Initialization of the pivot column
	
	for h < m && k < n {

		// fmt.Println(h,k)

		// Find the k-th pivot by finding largest value in k-th column
		i_max := 0
		_maxValue := float64(9999)
		for i := range(m) {
			// fmt.Println("  ", i,k)
			if A.At(i,k) > _maxValue {
				i_max = i
				_maxValue = A.At(i,k)
			}
		}
		
		if A.At(i_max, k) == 0 {
			// No pivot in this column, pass to next column
			k = k + 1
		} else {
			
			// swap rows h and i_max
			for i := range(n) {
				_a := A.At(h, i)
				A.Set(h, i, A.At(i_max, i))
				A.Set(i_max, i, _a)
			}
			_v := b.AtVec(h)
			b.SetVec(h, b.AtVec(i_max))
			b.SetVec(i_max, _v)

			// Do for all rows below pivot: 
			for i := h + 1; i < m; i++ {
				f := A.At(i, k) / A.At(h, k)

				// Fill with zeros the lower part of pivot column
				A.Set(i, k, 0)
				
				// TODO do the same for b
				// Do for all remaining elements in current row
				for j := k + 1; j < n; j++ {
					val := A.At(i, j) - A.At(h, j) * f
					A.Set(i, j, val)
				}
				valVec := b.AtVec(i) - b.AtVec(h) * f
				b.SetVec(i, valVec)
			}

			// Increase pivot row and column
			h = h + 1
			k = k + 1
		}
	}

	// delete rows that have all zeros
	keepRows := []int {}
	for i := range(m) {
		allZeros := true
		for j := range(n) {
			if A.At(i,j) != 0 {
				allZeros = false
				break
			}
		}

		if !allZeros {
			keepRows = append(keepRows, i)
		}
	}
	fmt.Println("keep rows", keepRows)
	fmt.Println("b", b)

	Ared := mat.NewDense(len(keepRows), n, nil)
	_bRed := []float64 {}
	for i,ind := range(keepRows) {
		Ared.SetRow(i, A.RawRowView(ind))
		_bRed = append(_bRed, b.AtVec(ind))
		fmt.Println(i, ind, b.AtVec(ind))
	}
	bRed := mat.NewVecDense(len(keepRows), _bRed)

	return Ared, bRed
}

func searchLeastPresses22(target []float64, buttons [][]int) int {
	m := len(target)        // counters
	n := len(buttons)       // buttons

	// Build A matrix (m x n)
	A := mat.NewDense(m, n, nil)
	for j, btn := range buttons {
		for _, i := range btn {
			A.Set(i, j, 1)
		}
	}

	b := mat.NewVecDense(len(target), target)

	fmt.Println("A:", strMat(A))
	fmt.Println("b:", b)

	// Reduce dependent rows
	Ared, bred := removeDependentRows(A, target)

	fmt.Println()
	fmt.Println("Aa:", strMat(Ared))
	fmt.Println("ba:", bred)

	// Objective: minimize sum(x)
	c := make([]float64, n)
	for i := range c {
		c[i] = 1
	}

	// Solve LP
	opt, x, err := lp.Simplex(c, Ared, bred, 0, nil)
	if err != nil {
		panic(err)
	}

	// Optional integrality check
	for _, v := range x {
		if math.Abs(v-math.Round(v)) > 1e-9 {
			panic("fractional LP solution detected")
		}
	}

	return int(opt)
}

func strMat(x mat.Matrix) string {
	fa := mat.Formatted(x, mat.Prefix(""), mat.Squeeze())
 	return fmt.Sprint("\n", fa)
}

func searchLeastPresses2(stateGoal []float64, buttons [][]int) int {

	// buttons = buttons[:len(buttons)-1]
	// fmt.Println("buttons 2:", buttons)

	// Create system A*x = b
	b := mat.NewVecDense(len(stateGoal), stateGoal)

	// s := mat.NewVecDense(6, []float64 {1, 3, 0, 3, 1, 2})
	// fmt.Println("solution", strMat(s))

	// Create the matrix - columns are button vectors
	a := []float64 {}
	for range (len(stateGoal) * len(buttons)) {
		a = append(a, 0)
	}
	for i, button := range buttons {
		for _,j := range button {
			a[j*len(buttons)+i] = 1
		}
	}
	A := mat.NewDense(len(stateGoal), len(buttons), a)
	
	// fmt.Println("A:", strMat(A))
	// fmt.Println("b:", b)

	Ared, bred := removeDependentRows(A, stateGoal)
	// fmt.Println("A*:", strMat(Ared))
	// fmt.Println("b*:", bred)

	// Reduce the system
	// Ared, bred := gaussianElimination(A, b)
	// fmt.Println("A':", strMat(Ared))
	// fmt.Println("b':", bred)

	// panic("trol")

	// try normal solver
	if false {
		var x2, prod2 mat.VecDense
		x2.SolveVec(A, b)
		prod2.MulVec(A,&x2)

		fmt.Println("x", x2)
		fmt.Println("mult", prod2)
	}

	// Try optimize simplex function
	// c is vector multiplied with x to get value to optimize
	// opt is is cT*x, so in this case it is the value we want
	if true {
		// fmt.Println()
		c := slices.Repeat([]float64{1}, len(buttons))
		opt, x, err := lp.Simplex(c, Ared, bred, 0, nil)
		// fmt.Println("opt", opt)
		// fmt.Println("sol", x)

		if err != nil {
			panic(err)
		}

		var p mat.VecDense
		p.MulVec(Ared, mat.NewVecDense(len(x), x))
		// fmt.Println("mult", p)

		return int(opt)
	}

	opt := -1

	return int(opt)
}

func solve2(voltages [][]int, buttonsArray [][][]int, printout bool) int {

	if printout {
		fmt.Println("voltages", voltages)
		fmt.Println("buttons", buttonsArray)
	}

	n := 0

	if len(voltages) != len(buttonsArray) {
		panic("Len of states != len of buttons array")
	}

	// loop over all cases (machines)
	for i := range voltages {

		// i = 1
		stateGoal := voltages[i]
		buttons := buttonsArray[i]

		if printout {
			fmt.Println()
			fmt.Println(i, stateGoal, buttons)
		}

		// Convert int slice to float64 slice
		stateGoalFloat64 := []float64{}
		for _,v := range stateGoal {
			stateGoalFloat64 = append(stateGoalFloat64, float64(v))
		}

		k := searchLeastPresses22(stateGoalFloat64, buttons)
		n = n + k

		if printout {
			fmt.Println("   ->", k)
		}

		// break
	}

	return n
}

func main() {

	// data gathering and parsing
	statesTest1, buttonsTest1, voltagesTest1 := initData(testData)

	fileName := "day_10_data.txt"
	fileData := rw.ReadFile(fileName)
	states1, buttons1, voltages1 := initData(fileData)

	// ---------------------------------------------
	fmt.Println("=== Part 1 ===")
	sol1_1_test := solve1(statesTest1, buttonsTest1, true)
	fmt.Println("Test solution 1 =", sol1_1_test, "->", checkSolution(sol1_1_test, testSolution1))

	t1 := time.Now()
	sol1 := solve1(states1, buttons1, false)
	dur := time.Since(t1)
	fmt.Println("Solution part 1 =", sol1, "(ET =", dur, ")")

	// ---------------------------------------------

	fmt.Println()
	fmt.Println("=== Part 2 ===")
	sol2_1_test := solve2(voltagesTest1, buttonsTest1, true)
	fmt.Println("Test solution 2 =", sol2_1_test, "->", checkSolution(sol2_1_test, testSolution2))

	// 19173 is too low

	t1 = time.Now()
	sol2 := solve2(voltages1, buttons1, false)
	dur = time.Since(t1)
	fmt.Println("Solution part 2 =", sol2, "(ET =", dur, ")")

}
