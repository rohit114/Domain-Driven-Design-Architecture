SERVICES := ordering billing notification shipment webhooks _all

.PHONY: tidy build run-% docker-%
tidy:
	go mod tidy

build:
	@for s in $(SERVICES); do go build -o bin/$$s ./cmd/$$s || exit 1; done

run-%:
	go run ./cmd/$*

docker-%:
	docker build --build-arg SERVICE=$* -t shop-$* .
