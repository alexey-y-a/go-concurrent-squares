package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

func main() {
	numCh := make(chan int)
	resultCh := make(chan int)

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			numCh <- rand.IntN(101)
		}
		close(numCh)
	}()

	go func() {
		defer wg.Done()
		for num := range numCh {
			resultCh <- num * num
		}
		close(resultCh)
	}()

	var results []int
	for squared := range resultCh {
		results = append(results, squared)
	}

	wg.Wait()
	fmt.Println("Результаты:", results)
}
