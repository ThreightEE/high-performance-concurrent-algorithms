FROM golang:1.22-bullseye

# - GCC for compiling the C baseline
# - Python3 for generating the 1,000,000 point dataset
# - time for benchmarking execution speed
RUN apt-get update && apt-get install -y \
    gcc \
    python3 \
    time \
    make \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace
COPY . .
# When the container starts, automatically clean and run the benchmarks
CMD ["make", "clean", "benchmark"]
