export PATH 					:= .bin:${PATH}

format: .bin/goimports .bin/ory  # formats the source code
	.bin/ory dev headers copyright --type=open-source
	.bin/goimports -w .

help:
	@cat Makefile | grep '^[^ ]*:' | grep -v '^\.bin/' | grep -v '.SILENT:' | grep -v '^node_modules:' | grep -v help | sed 's/:.*#/#/' | column -s "#" -t

licenses: .bin/licenses  # checks open-source licenses
	.bin/licenses

test:  # runs all tests
	go test ./...

.bin/goimports: Makefile
	GOBIN=$(shell pwd)/.bin go install golang.org/x/tools/cmd/goimports@latest

.bin/licenses: Makefile
	curl https://raw.githubusercontent.com/ory/ci/master/licenses/install | sh

.bin/mockgen:
	go build -o .bin/mockgen github.com/golang/mock/mockgen

.bin/ory: Makefile
	curl https://raw.githubusercontent.com/ory/meta/master/install.sh | bash -s -- -b .bin ory v0.1.48
	touch .bin/ory

gen:  # generates mocks
	./generate-mocks.sh

.DEFAULT_GOAL := help
