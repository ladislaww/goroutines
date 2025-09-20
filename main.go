package main

import (
	"fmt"
	"math/rand"
	"time"
	"sync"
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

	scr := rand.NewSource(time.Now().Unix())
	r := rand.New(scr)
	

	sliceOfRandom := make([]int,size)
	
	for i := 0; i < size; i++{
		randomNum := r.Int()
		sliceOfRandom[i] = randomNum
	}

	return sliceOfRandom
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data{
		if v > max{
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	chunkSize := len(data) / CHUNKS
	maxSlice := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}
		wg.Add(1)
		go func(idx,s,e int) {
			defer wg.Done()
			maxSlice[idx] = maximum(data[s:e])
		}(i, start, end)
	}
	wg.Wait()

	return maximum(maxSlice)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	generated:= generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max:=maximum(generated)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	max = maxChunks(generated)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
