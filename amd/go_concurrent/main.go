package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"sync"
)

func nextInt(scanner *bufio.Scanner) int {
	scanner.Scan()
	val, _ := strconv.Atoi(scanner.Text())
	return val
}

func nextUint32(scanner *bufio.Scanner) uint32 {
	scanner.Scan()
	val, _ := strconv.ParseUint(scanner.Text(), 10, 32)
	return uint32(val)
}

func main() {
	// 0. CPU Mapping
	cpus := runtime.GOMAXPROCS(0)
	// 1. Input Parsing
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	v := nextInt(scanner)
	e := nextInt(scanner)

	// 2. 1D Flat Slice Allocation
	dists := make([]uint32, v*v)
	// Allocates distances matrix
	for i := 0; i < v*v; i++ {
		dists[i] = math.MaxUint32
	}
	for i := 0; i < v; i++ {
		dists[i*v+i] = 0
	}

	for i := 0; i < e; i++ {
		source := nextInt(scanner)
		dest := nextInt(scanner)
		cost := nextUint32(scanner)
		idx := source*v + dest
		if cost < dists[idx] {
			dists[idx] = cost
		}
	}

	rowsPerThread := (v + cpus - 1) / cpus
	// 3. Floyd-Warshall Algorithm
	for k := 0; k < v; k++ {
		var wg sync.WaitGroup
		wg.Add(cpus)

		rowK := k * v
		// 3.1. Fork threads
		for t := 0; t < cpus; t++ {
			go func(pid int) {
				defer wg.Done()
				// Thread is responsible for consecutive V/P(threads) rows
				startRow := pid * rowsPerThread
				endRow := startRow + rowsPerThread
				if startRow >= v {
					return
				}
				if endRow > v {
					endRow = v
				}

				for i := startRow; i < endRow; i++ {
					if i == k {
						continue
					}

					distIK := dists[i*v+k]
					// If there is no path from i to k, skip the j loop entirely
					if distIK == math.MaxUint32 {
						continue
					}
					rowI := i * v

					for j := 0; j < v; j++ {
						if j == i || j == k {
							continue
						}

						distKJ := dists[rowK+j]
						if distKJ != math.MaxUint32 {
							intermediary := distIK + distKJ
							if intermediary < dists[rowI+j] {
								dists[rowI+j] = intermediary
							}
						}
					}
				}
			}(t)
		}
		// 3.2. Synchronisation before advancing to k+1
		wg.Wait()
	}

	// 5. Compute final solution
	var smd uint32 = 0
	var paths uint32 = 0

	for i := 0; i < v; i++ {
		rowI := i * v
		for j := 0; j < v; j++ {
			if i != j {
				dist := dists[rowI+j]
				if dist != math.MaxUint32 {
					smd += dist
					paths++
				}
			}
		}
	}
	// 6. Output Formatting
	solution := smd / paths
	fmt.Printf("%d\n", solution)
}
