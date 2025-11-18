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
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(10000) + 1 // положительные числа от 1 до 10000
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, val := range data {
		if val > max {
			max = val
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		chunkSize = 1 // если данных меньше 8
	}

	// Определяем реальное количество кусков
	numChunks := (len(data) + chunkSize - 1)
	if numChunks > CHUNKS {
		numChunks = CHUNKS
	}

	var wg sync.WaitGroup
	maxValues := make([]int, numChunks) // только нужное количество слотов

	for i := 0; i < numChunks; i++ {
		wg.Add(1)
		startIdx := i * chunkSize
		endIdx := startIdx + chunkSize

		// Не выходим за пределы
		if endIdx > len(data) {
			endIdx = len(data)
		}

		// Если startIdx >= len(data), ничего не делаем
		if startIdx >= len(data) {
			go func(idx int) {
				defer wg.Done()
				maxValues[idx] = 0 // не должно быть таких случаев при правильной numChunks
			}(i)
		} else {
			go func(chunk []int, idx int) {
				defer wg.Done()
				maxValues[idx] = maximum(chunk)
			}(data[startIdx:endIdx], i)
		}
	}

	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
