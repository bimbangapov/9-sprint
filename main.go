package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	elements := make([]int, size)
	for i := 0; i < size; i++ {
		elements[i] = rand.Intn(1000_0000_000)
	}
	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return -1
	}

	if len(data) == 1 {
		return data[0]
	}

	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return -1
	}

	if len(data) == 1 {
		return data[0]
	}

	if len(data) <= CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	outputSlice := make([]int, CHUNKS)

	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {

		wg.Add(1)
		from := i * chunkSize
		to := from + chunkSize

		chunk := data[from:to]

		if i == CHUNKS-1 {
			chunk = data[from:]
		}

		go func(slice []int) {
			outputSlice[i] = maximum(chunk)
			wg.Done()
		}(chunk)
	}
	wg.Wait()
	return maximum(outputSlice)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(slice)
	elapsed1 := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(slice)
	elapsed2 := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed2)

	fmt.Printf("Батчевой поиск в %.2f раз быстрее \n", float64(elapsed1)/float64(elapsed2))

}
