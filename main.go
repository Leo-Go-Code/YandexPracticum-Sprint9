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
	// ваш код здесь
	if size <= 1 {
		fmt.Println("Size should be more than 1")
		return nil
	}

	result := []int{}
	random := rand.New(rand.NewSource(time.Now().Unix()))

	for i := 0; i < size; i++ {
		result = append(result, int(random.Int63()))
	}

	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) <= 1 {
		fmt.Println("Data is empty or have only 1 element!")
		return 0
	}

	max := 0

	for i := 0; i < len(data); i++ {

		if data[i] < 0 {
			fmt.Printf("Data have negative element!\n It's number %v\n It's value %v\n", data[i], i)
			return 0
		}

		if max < data[i] {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) <= 1 {
		fmt.Println("Data is empty or have only 1 element!")
		return 0
	}

	var wg sync.WaitGroup

	maxSlice := make([]int, 0, CHUNKS)

	eighth := len(data) / CHUNKS

	for j := 0; j < CHUNKS; j++ {
		wg.Add(1)
		go func(j int) {

			begin := eighth * j
			end := begin + eighth
			maxIndex := 0

			if end > len(data) {
				end = len(data)
			}

			if begin >= end {
				return
			}

			for i := begin; i < end; i++ {

				if data[i] < 0 {
					fmt.Printf("Data have negative element!\n It's number %v\n It's value %v\n", data[i], i)
					return
				}

				if maxIndex < data[i] {
					maxIndex = data[i]
				}
			}
			maxSlice = append(maxSlice, maxIndex)

			wg.Done()
		}(j)
	}
	wg.Wait()

	max := 0

	for k := 0; k < len(maxSlice); k++ {
		if max < maxSlice[k] {
			max = maxSlice[k]
		}
	}
	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	finish := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, finish.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	finish = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, finish.Milliseconds())
}

//	Примечание 1: в тех. задании finish требуется выразить в Микросекундах, в то время как в тексте для вывода этого значения стоит сокращение ms, что означает Milliseconds. Я преобразовал finish.Milliseconds(). Если всё же нужны микросекунды, могу сделать finish.Microseconds().
//	Примечание 2: При выводе fmt.Printf из основной функции main() сообщение сливаются. Я бы добавил им \n, но они расположены так, как-будто я не должен их трогать. Мб это специально нужно так для вашей проверки.
//	Надеюсь, из-за этоих моментов не понадобится лишний раз делать пуш и отправлять код на ревью.
