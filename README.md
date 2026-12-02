# High-Performance Concurrent Algorithms in Go

**Author:** Daiana Tei  
**Context:** Concurrent and Distributed Systems Lab (M.Sc. Computer Science, Technische Universität Dresden)

📄 **[K-Means Clustering Scalability Report](docs/KMeans_Scalability_Report.pdf)**  
📄 **[Floyd-Warshall Scalability Report](docs/FloydWarshall_Scalability_Report.pdf)**  

---

## Overview

* **Goal:** Re-architect sequential C baselines of **3D K-Means Clustering** and **Floyd-Warshall** into hardware-aware concurrent Go implementations.
* **Problem:** Naive multithreading causes **OS futex contention**, **NUMA interconnect saturation**, and **L1/L2 cache invalidation storms** (False Sharing) via the MESI protocol.
* **Solution:** Used buffered I/O, contiguous memory layouts, thread-local accumulation, **64-byte cache-line padding**, fine-grained mutexes, and row-wise domain decomposition.
* **Result:** Achieved a **9.07x local speedup** and **17.30x server speedup** for K-Means. Achieved a **3.10x local speedup** and **10.93x server speedup** for Floyd-Warshall over C baselines.

---

## Features

* **64-Byte Cache-Line Alignment:**  
  Padded shared structs with an explicit 24-byte array to occupy exactly 64 bytes. Eliminates hardware False Sharing across CPU cores.
* **Thread-Local Stack Accumulation:**  
  Goroutines accumulate partial cluster sums in isolated stack-allocated slices. Mutexes are acquired only once per iteration during reduction.
* **Lock-Free Domain Decomposition:**  
  Statically partitioned the flattened adjacency matrix into disjoint row blocks. Enables 100% lock-free concurrent writes with barrier synchronization.
* **Unreachable-Path Pruning:**  
  Skipped disconnected intermediate vertices in Floyd-Warshall. Eliminated integer overflow checks, achieving a 1.8x single-threaded speedup.
* **Syscall-Minimized I/O:**  
  Replaced standard I/O with a pre-allocated 10 MB buffer scanner. Eliminated thousands of user-to-kernel context switches.
* **Automated Docker Benchmarks:**  
  Compiled C baselines and Go binaries inside an isolated container. Benchmarked scaling across 1 to 16 cores.

---

## Tech Stack

* **Languages:** Go, C, Python
* **Concurrency:** Goroutines, Mutex, WaitGroup, Atomics
* **Compilers & Build Tools:** Go Compiler, GCC, GNU Make
* **Containerization:** Docker, Docker Compose

---

## Quick Start

### Run Multi-Core Benchmarks via Docker Compose

```bash
git clone https://github.com/ThreightEE/high-performance-concurrent-algorithms.git
cd high-performance-concurrent-algorithms
docker compose up --build
```

### Run Locally via Makefile

```bash
make clean benchmark
```

---

## Benchmark Results Output

Running `docker compose up --build` evaluates scaling from 1 to 16 cores:

```text
=============================================
   K-MEANS CLUSTERING BENCHMARK
=============================================
[*] Generating 1,000,000 random points...

--- C Baseline (Single Threaded) ---
   Wall Clock Time: 91.93 sec | Total CPU Used: 99%

--- Go Optimized (Scaling test) ---

   -> Running on 1 Cores:
   Wall Clock Time: 90.61 sec | Total CPU Used: 99%

   -> Running on 2 Cores:
   Wall Clock Time: 43.39 sec | Total CPU Used: 202%

   -> Running on 8 Cores:
   Wall Clock Time: 17.54 sec | Total CPU Used: 608%

   -> Running on 16 Cores:
   Wall Clock Time: 10.14 sec | Total CPU Used: 1478%

=============================================
   FLOYD-WARSHALL (AMD) BENCHMARK
=============================================
[*] Generating Graph (1500 vertices, 200,000 edges)...

--- C Baseline (Single Threaded) ---
   Wall Clock Time: 5.98 sec | Total CPU Used: 110%

--- Go Optimized (Scaling test) ---

   -> Running on 1 Cores:
   Wall Clock Time: 6.30 sec | Total CPU Used: 111%

   -> Running on 2 Cores:
   Wall Clock Time: 3.92 sec | Total CPU Used: 204%

   -> Running on 8 Cores:
   Wall Clock Time: 2.26 sec | Total CPU Used: 409%

   -> Running on 16 Cores:
   Wall Clock Time: 1.93 sec | Total CPU Used: 503%
```

### Local 16-Core Container Benchmark

| Algorithm | Implementation | Cores | Time | CPU | Speedup |
| :--- | :--- | :---: | :---: | :---: | :---: |
| **K-Means** | **C Baseline** | 1 | `91.93 s` | `99%` | `1.00x` |
| **K-Means** | **Go Optimized** | 1 | `90.61 s` | `99%` | `1.01x` |
| **K-Means** | **Go Optimized** | 2 | `43.39 s` | `202%` | `2.12x` |
| **K-Means** | **Go Optimized** | 4 | `27.04 s` | `368%` | `3.40x` |
| **K-Means** | **Go Optimized** | 8 | `17.54 s` | `608%` | `5.24x` |
| **K-Means** | **Go Optimized** | **16** | **`10.14 s`** | **`1478%`** | **`9.07x`** |
| **Shortest Path** | **C Baseline** | 1 | `5.98 s` | `110%` | `1.00x` |
| **Shortest Path** | **Go Optimized** | 1 | `6.30 s` | `111%` | `0.95x` |
| **Shortest Path** | **Go Optimized** | 2 | `3.92 s` | `204%` | `1.53x` |
| **Shortest Path** | **Go Optimized** | 8 | `2.26 s` | `409%` | `2.65x` |
| **Shortest Path** | **Go Optimized** | **16** | **`1.93 s`** | **`503%`** | **`3.10x`** |

---

## Architecture

### Concurrent Execution Pipelines

```mermaid
flowchart TB
    subgraph KMeans [K-Means Pipeline]
        direction TB
        K1[Load Dataset] --> K2[Contiguous Memory Layout]
        K2 --> K3[Fork Goroutines]
        K3 --> K4[Lock-Free Expectation]
        K4 --> K5[Mutex Reduction]
        K5 --> K6[Barrier & Maximization]
    end

    subgraph FW [Shortest Path Pipeline]
        direction TB
        F1[Load Matrix] --> F2[Outer Loop]
        F2 --> F3[Row-Wise Partitioning]
        F3 --> F4[Branch Pruning]
        F4 --> F5[Lock-Free Row Relaxation]
        F5 --> F6[Barrier]
    end
```

---

### UML Module & Memory Structure

```mermaid
classDiagram
    direction TB

    class KMeansEngine {
        +int cpus
        +int k
        +int n
        +Point[] mean
        +Point[] x
        +CentroidData[] globalData
        +main()
    }

    class Point {
        <<24-Byte Struct>>
        +float64 X
        +float64 Y
        +float64 Z
    }

    class CentroidData {
        <<64-Byte Aligned Struct>>
        +Mutex mu
        +float64 SumX
        +float64 SumY
        +float64 SumZ
        +int Count
        +byte[24] _pad
    }

    class FloydWarshallEngine {
        +int cpus
        +int v
        +uint32[] dists
        +main()
    }

    KMeansEngine *-- Point : N points, K centroids
    KMeansEngine *-- CentroidData : K cluster locks
```

---

### 64-Byte Cache-Line Isolation Schema

```mermaid
erDiagram
    L1_CACHE_LINE_0 ||--|| CENTROID_0 : "Core 1 lock"
    L1_CACHE_LINE_1 ||--|| CENTROID_1 : "Core 2 lock"
    GOROUTINE }|--|{ THREAD_LOCAL_SUM : "Private accumulation"
    THREAD_LOCAL_SUM }|--|| CENTROID_0 : "Mutex reduction"

    CENTROID_0 {
        uint64 Mutex "8B"
        float64 SumX "8B"
        float64 SumY "8B"
        float64 SumZ "8B"
        int64 Count "8B"
        byte_24 _pad "24B padding"
    }

    THREAD_LOCAL_SUM {
        float64 X "Stack-allocated"
        float64 Y "Stack-allocated"
        float64 Z "Stack-allocated"
        int64 C "Point count"
    }
```

---

## Mathematical & Complexity Formulation

**K-Means Objective & Parallel Complexity:**  

$$ \text{argmin}_{\mathbf{S}} \sum_{c=1}^{k} \sum_{\mathbf{x}_i \in S_c} \lVert \mathbf{x}_i - \boldsymbol{\mu}_c \rVert_2^2, \qquad T_{\text{par}} = \mathcal{O}\left(\frac{I \cdot N \cdot K}{P} + I \cdot K\right) $$

**Floyd-Warshall Recurrence:**  

$$ d_{i,j}^{(k)} = \min\left(d_{i,j}^{(k-1)}, \; d_{i,k}^{(k-1)} + d_{k,j}^{(k-1)}\right) $$

**Amdahl's Law Parallel Fraction:**  

$$ S(P) = \frac{1}{(1 - P_{\text{frac}}) + \frac{P_{\text{frac}}}{P}} \implies P_{\text{frac}} = \frac{S(P) - 1}{S(P) \cdot (1 - \frac{1}{P})} $$

---

## Repository Structure

```text
high-performance-concurrent-algorithms/
├── amd/
│   ├── c_baseline/amd.c                       # Sequential C baseline
│   ├── go_concurrent/main.go                  # Lock-free row-partitioned Go implementation
│   └── geninput.py                            # Directed weighted graph generator
├── kmeans/
│   ├── c_baseline/kmeans.c                    # Sequential C baseline
│   ├── go_concurrent/main.go                  # Cache-aligned concurrent Go implementation
│   └── geninput.py                            # 3D coordinate generator
├── docs/                                      # Scalability & analysis reports
├── Dockerfile                                 # Go 1.22 + GCC benchmark image
├── docker-compose.yml
└── Makefile
```
