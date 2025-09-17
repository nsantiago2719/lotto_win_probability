package main

import (
	"fmt"
	"math/big"
)

// this computes the number of combinations you need to draw r balls from n balls
func main() {
	// n = number of balls
	// r = number of balls you want to draw
	// example is n = 42 and r = 6
	sixFortyTwo := c(42, 6)
	fmt.Println(sixFortyTwo)
}

func c(n int64, r int64) *big.Int {
	// formula is n! / (n-r)!*r!
	return factorial(n).Div(factorial(n), factorial(n-r).Mul(factorial(r), factorial(n-r)))
}

func factorial(n int64) *big.Int {
	// formula is n!
	// 5! = 1 * 2 * 3 * ... * n
	fac := new(big.Int)
	// sets value of fac to the product of all integers from 1 to n
	fac.MulRange(1, n)
	return fac
}
