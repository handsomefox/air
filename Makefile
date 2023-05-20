build_device:
	go build -o device.exe --ldflags "-s -w" ./src/device/main.go
build_hub:
	go build -o hub.exe --ldflags "-s -w" ./src/hub/main.go
build: build_device_win build_hub_win
run_device: build_device
	device.exe
run_hub: build_hub
	hub.exe
test:
	go test -v ./...
bench:
	go test -v ./... -bench=. -run=xxx -benchmem
