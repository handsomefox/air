build_device:
	go build -o ./device.exe ./cmd/device/device.go
	mkdir -p ./dev1/
	mkdir -p ./dev2/
	mkdir -p ./dev3/
	mkdir -p ./dev4/
	cp ./device.exe ./dev1/
	cp ./device.exe ./dev2/
	cp ./device.exe ./dev3/
	cp ./device.exe ./dev4/
	rm ./device.exe
build_hub:
	go build -o ./hub.exe ./cmd/hub/hub.go
build: build_device build_hub
run_device: build_device
	./dev1/device.exe
run_hub: build_hub
	hub.exe
test:
	go test -v ./...
bench:
	go test -v ./... -bench=. -run=xxx -benchmem
sqlc:
	sqlc generate
