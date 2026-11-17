OUT_DIR := ../dist

.PHONY: build-linux build-windows test clean

build-linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 \
	go build -buildmode=c-shared -o $(OUT_DIR)/linux-x64/libfiscal.so ./cbridge

build-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
	go build -buildmode=c-shared -o $(OUT_DIR)/windows-x64/fiscal.dll ./cbridge

test:
	go test ./...

clean:
	rm -rf $(OUT_DIR)
