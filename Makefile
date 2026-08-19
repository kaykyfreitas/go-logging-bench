.PHONY: all examples bench docker measure plot clean

EXAMPLES := stdlog slog zap zerolog
DIST := dist

all: measure

examples:
	@mkdir -p $(DIST)
	@for ex in $(EXAMPLES); do \
		echo "Building $$ex..."; \
		CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST)/$$ex ./examples/$$ex; \
	done

bench:
	@mkdir -p results
	go test -bench=. -benchmem -count=5 ./benchmarks | tee results/performance.txt
	@$(MAKE) plot

plot:
	@mkdir -p results/charts
	go run ./scripts/plot

docker:
	@for ex in $(EXAMPLES); do \
		echo "Building Docker image go-logging-$$ex..."; \
		docker build --build-arg EXAMPLE=$$ex -t go-logging-$$ex -f docker/Dockerfile .; \
	done

measure:
	@chmod +x scripts/measure.sh
	@./scripts/measure.sh

clean:
	rm -rf $(DIST)
