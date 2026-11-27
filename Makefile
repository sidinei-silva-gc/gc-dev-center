TAGS := webkit2_41

.PHONY: dev build test tidy

dev:
	wails dev -tags $(TAGS)

build:
	wails build -tags $(TAGS)

test:
	go test -tags $(TAGS) ./...

tidy:
	go mod tidy
