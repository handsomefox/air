build_device:
	go build -o ./src/device/device.exe --ldflags "-s -w" ./src/device/main.go
build_hub:
	go build -o ./src/hub/hub.exe --ldflags "-s -w" ./src/hub/main.go
build: build_device_win build_hub_win
run_device: build_device
	./src/device/device.exe
run_hub: build_hub
	./src/hub/hub.exe
test:
	go test -v ./...
bench:
	go test -v ./... -bench=. -run=xxx -benchmem
sqlc:
	cd ./src/hub/
	sqlc generate
	cd ..
	cd ..
