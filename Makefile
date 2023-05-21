build_device:
	go build -o ./src/device/device.exe --ldflags "-s -w" ./src/device/main.go
build_hub:
	go build -o ./src/hub/hub.exe --ldflags "-s -w" ./src/hub/main.go
build: build_device_win build_hub_win
run_device: build_device
	cd ./src/device/
	device.exe
	cd ..
	cd ..
run_hub: build_hub
	./src/hub/
	./src/hub/hub.exe
	cd ..
	cd ..
test:
	go test -v ./...
bench:
	go test -v ./... -bench=. -run=xxx -benchmem
sqlc:
	cd ./src/hub/
	sqlc generate
	cd ..
	cd ..
