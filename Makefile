.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1924-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1924 demo
grafico:
	./bin/ara1924 grafico assets/grafico.svg
serve:
	./bin/ara1924 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1924 grafico /tmp/ara1924-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1924-grafico-check.svg
	./bin/ara1924 demo > /dev/null
	./bin/ara1924 pair exemplo/vinhos.json > /dev/null
clean:
	rm -f bin/.ara1924-bin
