.PHONY: all clean benchmark kmeans amd

TIME_CMD=/usr/bin/time -f "   Wall Clock Time: %e sec | Total CPU Used: %P"

all: benchmark

benchmark: kmeans amd

kmeans:
	@echo "\n============================================="
	@echo "   K-MEANS CLUSTERING BENCHMARK"
	@echo "============================================="
	@gcc -O3 -lm kmeans/c_baseline/kmeans.c -o kmeans/c_baseline/kmeans_c
	@cd kmeans/go_concurrent && go build -o kmeans_go main.go
	@echo "[*] Generating 1,000,000 random points..."
	@python3 kmeans/geninput.py 50 1000000 > kmeans/input.txt
	@echo "\n--- C Baseline (Single Threaded) ---"
	@$(TIME_CMD) ./kmeans/c_baseline/kmeans_c < kmeans/input.txt > /dev/null
	@echo "\n--- Go Optimized (Scaling test) ---"
	@for cores in 1 2 4 8 16; do \
		echo "\n   -> Running on $$cores Cores:"; \
		GOMAXPROCS=$$cores $(TIME_CMD) ./kmeans/go_concurrent/kmeans_go < kmeans/input.txt > /dev/null; \
	done

amd:
	@echo "\n============================================="
	@echo "   FLOYD-WARSHALL (AMD) BENCHMARK"
	@echo "============================================="
	@gcc -O3 -march=native amd/c_baseline/amd.c -o amd/c_baseline/amd_c
	@cd amd/go_concurrent && go build -o amd_go main.go
	@echo "[*] Generating Graph (1500 vertices, 200,000 edges)..."
	@python3 amd/geninput.py 1500 200000 > amd/input.txt
	@echo "\n--- C Baseline (Single Threaded) ---"
	@$(TIME_CMD) ./amd/c_baseline/amd_c < amd/input.txt > /dev/null
	@echo "\n--- Go Optimized (Scaling test) ---"
	@for cores in 1 2 4 8 16; do \
		echo "\n   -> Running on $$cores Cores:"; \
		GOMAXPROCS=$$cores $(TIME_CMD) ./amd/go_concurrent/amd_go < amd/input.txt > /dev/null; \
	done

clean:
	rm -f kmeans/c_baseline/kmeans_c kmeans/go_concurrent/kmeans_go kmeans/input.txt
	rm -f amd/c_baseline/amd_c amd/go_concurrent/amd_go amd/input.txt
