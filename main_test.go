package main

import (
	"math/big"
	"testing"
)

func TestC(t *testing.T) {
	result := c(42, 6)
	expected := big.NewInt(5245786)
	if result.Cmp(expected) != 0 {
		t.Errorf("c(42, 6) should be %d, but got %d", expected, result)
	}
}

func TestFactorial(t *testing.T) {
	result := factorial(5)
	expected := big.NewInt(120)
	if result.Cmp(expected) != 0 {
		t.Errorf("factorial(5) should be %d, but got %d", expected, result)
	}
}
