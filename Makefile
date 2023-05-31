build_device:
	go build -o ./device.exe ./cmd/device/device.go
	cp ./device.exe ./dev1/
	cp ./device.exe ./dev2/
	cp ./device.exe ./dev3/
	cp ./device.exe ./dev4/
	cp ./device.exe ./dev5/
build_hub:
	go build -o ./hub.exe ./cmd/hub/hub.go
build: build_device build_hub
run_device: build_device
	device.exe
run_hub: build_hub
	hub.exe
test:
	go test -v ./...
bench:
	go test -v ./... -bench=. -run=xxx -benchmem
sqlc:
	sqlc generate
