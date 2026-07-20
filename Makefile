BINARY := plink
CMD    := ./cmd/plink

.PHONY: build install clean tidy

build:
	go build -o $(BINARY) $(CMD)

install:
	go build -o $(HOME)/.local/bin/$(BINARY) $(CMD)

clean:
	rm -f $(BINARY)

tidy:
	go mod tidy
