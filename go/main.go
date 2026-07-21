package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func measure(iterations int, task func() int) []int64 {
	// Warm up once (not measured), mirroring the original benchmark.
	_ = task()
	times := make([]int64, 0, iterations)
	for i := 0; i < iterations; i++ {
		start := time.Now()
		found := task()
		elapsed := time.Since(start).Milliseconds()
		_ = found
		times = append(times, elapsed)
	}
	return times
}

func report(name string, times []int64) {
	if len(times) == 0 {
		fmt.Printf("%s: no measurements\n", name)
		return
	}
	var sum, max, min int64
	min = times[0]
	for _, t := range times {
		sum += t
		if t > max {
			max = t
		}
		if t < min {
			min = t
		}
	}
	avg := sum / int64(len(times))
	fmt.Printf("%s: %dms (max: %dms, min: %dms)\n", name, avg, max, min)
}

func atoiOr(s string, fallback int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return fallback
}

func main() {
	size := DefaultSize
	iterations := 3
	if len(os.Args) > 1 {
		size = atoiOr(os.Args[1], DefaultSize)
	}
	if len(os.Args) > 2 {
		iterations = atoiOr(os.Args[2], 3)
	}

	fmt.Printf("Go benchmark: size=%d, iterations=%d\n", size, iterations)
	input := Generate(size)

	seqTimes := measure(iterations, func() int { return len(FilterSequential(input)) })
	report("sequential", seqTimes)

	parTimes := measure(iterations, func() int { return len(FilterParallel(input)) })
	report("parallel", parTimes)

	fmt.Printf("%d files found.\n", len(FilterSequential(input)))
}
