package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	// пустой / отрицательный размер
	assert.Empty(t, generateRandomElements(0))
	assert.Empty(t, generateRandomElements(-5))

	// положительный размер
	data := generateRandomElements(10)
	assert.Len(t, data, 10)
	for _, v := range data {
		assert.Greater(t, v, 0)
	}
}

func TestMaximum(t *testing.T) {
	// пустой слайс
	assert.Equal(t, 0, maximum(nil))
	assert.Equal(t, 0, maximum([]int{}))

	// один элемент
	assert.Equal(t, 42, maximum([]int{42}))

	// несколько элементов
	assert.Equal(t, 9, maximum([]int{1, 9, 3, 5}))
	assert.Equal(t, 100, maximum([]int{100, 1, 50}))
}

func TestMaxChunks(t *testing.T) {
	// пустой слайс
	assert.Equal(t, 0, maxChunks(nil))
	assert.Equal(t, 0, maxChunks([]int{}))

	// один элемент
	assert.Equal(t, 7, maxChunks([]int{7}))

	// несколько элементов
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	assert.Equal(t, 10, maxChunks(data))
}
