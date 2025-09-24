APP=spoolcatcher
BIN=bin/$(APP)

build:
	go build -o $(BIN) ./cmd/spoolcatcher

run: build
	./$(BIN) --config ./config.yaml

clean:
	rm -rf bin data logs