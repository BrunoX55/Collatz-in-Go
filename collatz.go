// Collatz in go
package main

import (
	"fmt"
	"sync"
)

func evaluate(n int, res chan<- []int, wg *sync.WaitGroup) {
	defer wg.Done()
	s := []int{}
	for n != 1 {
		s = append(s, n)
		if n%2 == 0 {
			n = n / 2
		} else {
			n = 3*n + 1
		}
	}
	s = append(s, n)
	res <- s
}

func main() {
	var n int
	var wg sync.WaitGroup
	fmt.Scan(&n)
	s := make([][]int, 0)
	ch := make(chan []int)

	for n != 0 {
		wg.Add(1)
		go evaluate(n, ch, &wg)
		n -= 1
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for i := range ch {
		s = append(s, i)
	}

	for _, k := range s {
		fmt.Println(k)
	}
}
