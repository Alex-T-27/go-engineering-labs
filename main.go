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


func analyzeTasks(duration []int, threshold int) (int, int, float64) {
	if len(duration) == 0 {
    return 0, 0, 0.0
	}
	sum := 0
	count := 0
	for _, d := range duration {
		sum += d
		if d >= threshold {
			count++
		}
	}
	avg := float64(sum) / float64(len(duration))
	return sum, count, avg
}

func filterTasks(durations []int, threshold int) []int {
	filtered := []int{}
	for _, duration := range durations {
		if duration >= threshold {
			filtered = append(filtered, duration)
		}
	}
	return filtered
}

func countByStatus(statuses []string, targetStatus string) int {
	count := 0
	for _, status := range statuses {
		if status == targetStatus {
			count++
		}
	}
	return count
}
