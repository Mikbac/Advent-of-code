package main

// Created by MikBac on 2026
//
// requires z3:
// brew install z3 && z3 --version
// sudo apt update && sudo apt install z3 && z3 --version

import (
	"fmt"
	"math/big"
	"os"
	"strings"
	"utils/lineReader"

	"github.com/Z3Prover/z3/src/api/go"
)

func main() {
	//lines := lineReader.ReadStringsFromFile("sample")
	lines := lineReader.ReadStringsFromFile("input")
	answer := solution(lines)

	fmt.Printf("Answer: %s,%s\n", answer[0].RatString(), answer[1].RatString())
}

func solution(lines []string) [2]*big.Rat {
	ctx := z3.NewContext()
	solver := ctx.NewSolver()
	two := ctx.MkReal(2, 1)

	for _, line := range lines {
		if strings.Contains(line, " is at ") {
			details := strings.Split(line, " is at ")
			position := parseRealCoordinates(ctx, details[1])
			for axis, coordinate := range pointVariables(ctx, details[0]) {
				solver.Assert(ctx.MkEq(coordinate, position[axis]))
			}
		} else if strings.Contains(line, " from ") {
			details := strings.Split(line, " is ")
			translation := strings.Split(details[1], " from ")
			delta := parseRealCoordinates(ctx, translation[0])
			base := pointVariables(ctx, translation[1])
			for axis, coordinate := range pointVariables(ctx, details[0]) {
				solver.Assert(ctx.MkEq(coordinate, ctx.MkAdd(base[axis], delta[axis])))
			}
		} else if strings.Contains(line, " is between ") {
			details := strings.Split(line, " is between ")
			endpoints := strings.Split(details[1], " and ")
			p1 := pointVariables(ctx, endpoints[0])
			p2 := pointVariables(ctx, endpoints[1])
			for axis, mid := range pointVariables(ctx, details[0]) {
				solver.Assert(ctx.MkEq(mid, ctx.MkDiv(ctx.MkAdd(p1[axis], p2[axis]), two)))
			}
		}
	}

	if solver.Check() != z3.Satisfiable {
		os.Exit(1)
	}
	model := solver.Model()
	var answer [2]*big.Rat
	for axis, coordinate := range pointVariables(ctx, "X") {
		value := model.GetConstInterp(coordinate.GetDecl())
		answer[axis] = parseModelCoordinate(value.String())
	}
	return answer
}

func pointVariables(ctx *z3.Context, name string) [2]*z3.Expr {
	return [2]*z3.Expr{ctx.MkRealConst(name + "_x"), ctx.MkRealConst(name + "_y")}
}

func parseRealCoordinates(ctx *z3.Context, text string) [2]*z3.Expr {
	coordinates := strings.Split(text, ",")
	x, _ := new(big.Rat).SetString(coordinates[0])
	y, _ := new(big.Rat).SetString(coordinates[1])
	realSort := ctx.MkRealSort()
	return [2]*z3.Expr{ctx.MkNumeral(x.RatString(), realSort), ctx.MkNumeral(y.RatString(), realSort)}
}

func parseModelCoordinate(text string) *big.Rat {
	number, sign := text, ""
	if unsigned, ok := strings.CutPrefix(number, "(- "); ok {
		number = strings.TrimSuffix(unsigned, ")")
		sign = "-"
	}
	if fraction, ok := strings.CutPrefix(number, "(/ "); ok {
		numerator, denominator, _ := strings.Cut(strings.TrimSuffix(fraction, ")"), " ")
		number = strings.TrimSuffix(numerator, ".0") + "/" + strings.TrimSuffix(denominator, ".0")
	}
	coordinate, _ := new(big.Rat).SetString(sign + number)
	return coordinate
}
