package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!") 
    durations := []int{3, 8, 2, 12, 5}
	sum := 0
	count := 0

	for _, duration := range durations {
		sum += duration

		if duration >= 5 {
			count++
		}

		

	}
	avg := float64(sum) / float64(len(durations))
	fmt.Printf("Sum: %d, Count: %d, Average: %.2f\n", sum, count, avg)
}
