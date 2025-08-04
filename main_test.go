package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type TestsMaximum struct {
	data   []int
	result int
}

type TestGenerator struct {
	size   int
	result []int
}

func TestGenerateRandomElements(t *testing.T) {

	tests := []TestGenerator{
		{0, nil},
		{1, nil},
		{-5, nil},
	}

	for _, item := range tests {
		gen := generateRandomElements(item.size)
		require.Equal(t, item.result, gen)
	}

	gen := generateRandomElements(997)
	require.Equal(t, 997, len(gen))
}

func TestMaximum(t *testing.T) {
	tests := []TestsMaximum{
		{nil, 0},
		{[]int{1}, 0},
		{[]int{234, 73, -34, 8542, 348, 386}, 0},
		{[]int{234, 73, 34, 8542, 348, 386}, 8542},
	}

	for _, item := range tests {
		max := maximum(item.data)
		require.Equal(t, item.result, max)
	}
}

// те же тесты, что и TestMaximum()
func TestMaxChunks(t *testing.T) {
	tests := []TestsMaximum{
		{nil, 0},
		{[]int{1}, 0},
		{[]int{234, 73, -34, 8542, 348, 386}, 0},
		{[]int{234, 73, 34, 8542, 348, 386}, 8542},
	}

	for _, item := range tests {
		max := maximum(item.data)
		require.Equal(t, item.result, max)
	}
}
