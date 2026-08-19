#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

EXAMPLES=(stdlog slog zap zerolog)
DIST="$ROOT/dist"
RESULTS="$ROOT/results"
MODCACHE="$ROOT/.modcache"

mkdir -p "$DIST" "$RESULTS" "$MODCACHE"

bytes_to_kb() {
	echo $(( $1 / 1024 ))
}

bytes_to_mb() {
	awk -v b="$1" 'BEGIN { printf "%.2f", b / 1000000 }'
}

echo "=== Go Logging Comparison Measurements ==="
echo "Date: $(date -Iseconds)"
echo "Go version: $(go version)"
echo ""

echo "=== Binary Size ==="
BINARY_SIZE_FILE="$RESULTS/binary-size.txt"
{
	echo "Go Logging Comparison - Binary Size"
	echo "Date: $(date -Iseconds)"
	echo "Go version: $(go version)"
	echo "Build flags: CGO_ENABLED=0 go build -ldflags=\"-s -w\""
	echo ""
	printf "%-10s %12s %12s %8s\n" "Library" "Size (bytes)" "Size (KB)" "Delta KB"
	printf "%-10s %12s %12s %8s\n" "-------" "------------" "---------" "--------"

	BASELINE_SIZE=0
	for ex in "${EXAMPLES[@]}"; do
		CGO_ENABLED=0 go build -ldflags="-s -w" -o "$DIST/$ex" "./examples/$ex"
		size_bytes=$(stat -c%s "$DIST/$ex")
		size_kb=$(bytes_to_kb "$size_bytes")

		if [[ "$ex" == "stdlog" ]]; then
			BASELINE_SIZE=$size_kb
			delta="baseline"
		else
			delta="+$((size_kb - BASELINE_SIZE))"
		fi

		printf "%-10s %12d %12d %8s\n" "$ex" "$size_bytes" "$size_kb" "$delta"
	done

	echo ""
	echo "=== Dependency count (go list -deps) ==="
	for ex in "${EXAMPLES[@]}"; do
		count=$(go list -deps "./examples/$ex" | wc -l)
		echo "$ex: $count packages"
	done

	echo ""
	echo "=== External module cache size ==="
	for mod in "go.uber.org/zap" "github.com/rs/zerolog"; do
		GOMODCACHE="$MODCACHE" go mod download "$mod" 2>/dev/null || true
		version=$(go list -m -f '{{.Version}}' "$mod")
		mod_path="$(GOMODCACHE="$MODCACHE" go env GOMODCACHE)/${mod}@${version}"
		if [[ -d "$mod_path" ]]; then
			mod_size=$(du -sh "$mod_path" | cut -f1)
			echo "$mod: $mod_size"
		else
			echo "$mod: (not found in cache)"
		fi
	done
	echo "log/slog: 0 (stdlib)"
	echo "log: 0 (stdlib)"
} | tee "$BINARY_SIZE_FILE"

echo ""
echo "=== Running benchmarks ==="
BENCH_FILE="$RESULTS/performance.txt"
go test -bench=. -benchmem -count=5 ./benchmarks | tee "$BENCH_FILE"

echo ""
echo "=== Docker image size ==="
DOCKER_SIZE_FILE="$RESULTS/docker-size.txt"
{
	echo "Go Logging Comparison - Docker Image Size"
	echo "Date: $(date -Iseconds)"
	echo "Go version (local): $(go version)"
	echo "Build image: golang:1.26-alpine (must match local major.minor)"
	echo "Runtime: scratch (payload = /server copied from the image)"
	echo "Size from: docker cp <container>:/server"
	echo ""
	printf "%-10s %12s %10s\n" "Library" "Size (bytes)" "Size (MB)"
	printf "%-10s %12s %10s\n" "-------" "------------" "---------"

	if command -v docker &>/dev/null; then
		for ex in "${EXAMPLES[@]}"; do
			docker build --build-arg "EXAMPLE=$ex" -t "go-logging-$ex" -f docker/Dockerfile . >/dev/null 2>&1
			cid=$(docker create "go-logging-$ex")
			docker cp "$cid:/server" "$DIST/${ex}.image"
			docker rm "$cid" >/dev/null
			size_bytes=$(stat -c%s "$DIST/${ex}.image")
			size_mb=$(bytes_to_mb "$size_bytes")
			printf "%-10s %12s %10s\n" "$ex" "$size_bytes" "$size_mb"
		done
	else
		echo "Docker not available - using local binary size as proxy"
		for ex in "${EXAMPLES[@]}"; do
			size_bytes=$(stat -c%s "$DIST/$ex")
			size_mb=$(bytes_to_mb "$size_bytes")
			printf "%-10s %12s %10s\n" "$ex" "$size_bytes" "$size_mb"
		done
	fi
} | tee "$DOCKER_SIZE_FILE"

echo ""
echo "=== Measurements complete ==="
echo "Results saved to $RESULTS/"

echo ""
echo "=== Generating charts ==="
go run ./scripts/plot
