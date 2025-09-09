default: build

clean: 
	rm -rf event-planing-api
	go mod tidy
	go clean

build: clean
	go build -o ./ src/*.go

run:
	go run src/event-planing-api.go 
