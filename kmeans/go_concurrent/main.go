package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
)

// I avoid fmt.Scanf in favor of bufio.Scanner to save time on dynamic type determination

func nextFloat(scanner *bufio.Scanner) float64 {
	scanner.Scan()
	val, _ := strconv.ParseFloat(scanner.Text(), 64)
	return val
}

func nextInt(scanner *bufio.Scanner) int {
	scanner.Scan()
	val, _ := strconv.Atoi(scanner.Text())
	return val
}

// Point to improve CPU cache locality
type Point struct {
	X, Y, Z float64
}

// CentroidData for fine-grained locking
type CentroidData struct {
	sync.Mutex
	SumX, SumY, SumZ float64
	Count            int
	_pad             [24]byte
}

func main() {
	// 0. CPU Mapping
	cpus := runtime.GOMAXPROCS(0)
	// 1. Input Parsing (kmeans.c lines 6-12)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	k := nextInt(scanner) // #clusters
	n := nextInt(scanner) // #points

	// 2. Data Allocation (kmeans.c lines 13-23)
	mean := make([]Point, k)
	for i := 0; i < k; i++ {
		mean[i] = Point{nextFloat(scanner), nextFloat(scanner), nextFloat(scanner)}
	}
	x := make([]Point, n)
	for i := 0; i < n; i++ {
		x[i] = Point{nextFloat(scanner), nextFloat(scanner), nextFloat(scanner)}
	}

	cluster := make([]int, n)
	globalData := make([]CentroidData, k)
	ptsPerThread := (n + cpus - 1) / cpus

	// 3. Expectation-Maximization Loop (kmeans.c lines 24-59)
	flips := n
	for flips > 0 {
		for j := 0; j < k; j++ {
			globalData[j].SumX = 0.0
			globalData[j].SumY = 0.0
			globalData[j].SumZ = 0.0
			globalData[j].Count = 0
		}

		// 3.1.0. Fork threads for assignment
		var wg sync.WaitGroup
		wg.Add(cpus)
		var totalFlips int64 = 0
		for t := 0; t < cpus; t++ {
			go func(pid int) {
				defer wg.Done()
				start := pid * ptsPerThread
				end := start + ptsPerThread
				if end > n {
					end = n
				}
				if start >= n {
					return
				}

				currFlips := 0
				type localSumsStr struct {
					X, Y, Z float64
					C       int
				}
				localSums := make([]localSumsStr, k)

				// 3.1. Mapping
				for i := start; i < end; i++ {
					dmin := -1.0
					color := cluster[i]
					p := x[i]
					for c := 0; c < k; c++ {
						m := mean[c]
						diff0 := p.X - m.X
						diff1 := p.Y - m.Y
						diff2 := p.Z - m.Z
						dx := diff0*diff0 + diff1*diff1 + diff2*diff2
						if dx < dmin || dmin == -1.0 {
							color = c
							dmin = dx
						}
					}

					if cluster[i] != color {
						currFlips++
						cluster[i] = color
					}

					localSums[color].C++
					localSums[color].X += p.X
					localSums[color].Y += p.Y
					localSums[color].Z += p.Z
				}

				atomic.AddInt64(&totalFlips, int64(currFlips))

				// 3.2. Reduction
				for c := 0; c < k; c++ {
					if localSums[c].C > 0 {
						globalData[c].Lock()
						globalData[c].Count += localSums[c].C
						globalData[c].SumX += localSums[c].X
						globalData[c].SumY += localSums[c].Y
						globalData[c].SumZ += localSums[c].Z
						globalData[c].Unlock()
					}
				}
			}(t)
		}
		// 3.3. Synchronisation
		wg.Wait()
		flips = int(totalFlips)

		// 3.4. Maximization - update
		maxMovement := 0.0
		for i := 0; i < k; i++ {
			cnt := float64(globalData[i].Count)
			if cnt > 0 {
				newX := globalData[i].SumX / cnt
				newY := globalData[i].SumY / cnt
				newZ := globalData[i].SumZ / cnt

				moveX := math.Abs(newX - mean[i].X)
				moveY := math.Abs(newY - mean[i].Y)
				moveZ := math.Abs(newZ - mean[i].Z)
				if moveX > maxMovement {
					maxMovement = moveX
				}
				if moveY > maxMovement {
					maxMovement = moveY
				}
				if moveZ > maxMovement {
					maxMovement = moveZ
				}
				mean[i].X = newX
				mean[i].Y = newY
				mean[i].Z = newZ
			}
		}

		if maxMovement < 0.00001 {
			break
		}
	}

	// 4. Output Formatting (kmeans.c lines 60-64)
	for i := 0; i < k; i++ {
		fmt.Printf("%5.2f %5.2f %5.2f \n", mean[i].X, mean[i].Y, mean[i].Z)
	}
}
