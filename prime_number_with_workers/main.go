package main

import (
	"fmt"
	"sync"
	"time"
)

const PRIME_MAX = 1000000

func isPrime(n int) bool {

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func worker(jobs <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for n := range jobs {
		if isPrime(n) {
			result <- n
		}
	}
}

func main() {
	var wg sync.WaitGroup
	start := time.Now()

	jobs := make(chan int, 100)
	result := make(chan int, 100)

	primeRes := 0
	done := make(chan struct{})

	go func() {
		for range result {
			primeRes++
		}
		close(done)
	}()

	for w := 0; w < 10; w++ {
		wg.Add(1)
		go worker(jobs, result, &wg)
	}

	for i := 2; i <= PRIME_MAX; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(result)
	}()

	<-done
	fmt.Println("Time passed ", time.Since(start))
	fmt.Println("prime numbers amount from 0 to 1mil", primeRes)
}
