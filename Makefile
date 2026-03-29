.PHONY: build clean install test

BINARY_NAME=ggufview
SOURCE_FILE=ggufview.go

build:
	go build -o $(BINARY_NAME) $(SOURCE_FILE)

clean:
	rm -f $(BINARY_NAME)

install: build
	cp $(BINARY_NAME) $(GOPATH)/bin/ || cp $(BINARY_NAME) ~/go/bin/

test:
	echo "GGUFtestbinarydata" > test.gguf
	./$(BINARY_NAME) test.gguf 2
	rm -f test.gguf
