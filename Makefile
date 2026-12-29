default: build

test:
	go test $$(go list ./... | grep -v /integration)

e2e:
	go test -count=1 ./integration

corpus:
	./tools/corpus/run.sh

build:
	go build

install: build
	mkdir -p ~/.tflint.d/plugins
	mv ./tflint-ruleset-alicloud ~/.tflint.d/plugins

lint:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	go vet ./...
	staticcheck ./...

.PHONY: default test e2e corpus build install lint
