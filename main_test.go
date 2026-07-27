package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	inputSlicesLen := []struct {
		size        int
		expectedLen int
	}{
		{0, 0},
		{-1, 0},
		{-100, 0},
		{1, 1},
		{100, 100},
		{1000, 1000},
		{100000, 100000},
	}

	for _, length := range inputSlicesLen {
		assert.Equal(t, length.expectedLen, len(generateRandomElements(length.size)))
	}
}

func TestMaximum(t *testing.T) {
	input := []struct {
		slice       []int
		expectedMax int
	}{
		{[]int{0, 1, 2, 3, 4, 5}, 5},
		{[]int{0, 1, 2, 3, 4, 5, 12455234}, 12455234},
		{[]int{99999999, 1, 2, 3, 4, 5, 12455234, 0}, 99999999},
		{[]int{}, -1},
		{[]int{5}, 5},
		{[]int{5, 5}, 5},
		{[]int{5, 5, 5}, 5},
		{[]int{0}, 0},
		{[]int{-1, 1, 0}, 1},
		{[]int{-1, 0}, 0},
	}

	for _, element := range input {
		assert.Equal(t, element.expectedMax, maximum(element.slice))
	}

}

func TestMaxChunks(t *testing.T) {
	input := []struct {
		testName    string
		slice       []int
		expectedMax int
	}{
		{"Элементов меньше CHUNKS(5)", []int{0, 1, 2, 3, 4, 5}, 5},
		{"Элементов меньше CHUNKS(12455234)", []int{0, 1, 2, 3, 4, 5, 12455234}, 12455234},
		{"Элементов равно CHUNKS(99999999)", []int{99999999, 1, 2, 3, 4, 5, 12455234, 0}, 99999999},
		{"Ноль элементов", []int{}, -1},
		{"Один элемент", []int{5}, 5},
		{"Два одинаковых элемента", []int{5, 5}, 5},
		{"Три одинаковых элемента", []int{5, 5, 5}, 5},
		{"Один нулевой элемент", []int{0}, 0},
		{"-110", []int{-1, 1, 0}, 1},
		{"-10", []int{-1, 0}, 0},
		{"Элементов больше CHUNKS(0)", []int{-1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 0},
		{"Элементов больше CHUNKS(20)", []int{-1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20}, 20},
	}

	for _, element := range input {
		assert.Equal(t, element.expectedMax, maxChunks(element.slice), element.testName)
	}

}
