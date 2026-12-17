.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1336-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1336 demo
grafico:
	./bin/ara1336 grafico assets/grafico.svg
serve:
	./bin/ara1336 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1336 grafico /tmp/ara1336-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1336-grafico-check.svg
	./bin/ara1336 demo > /dev/null
	./bin/ara1336 route exemplo/roteiro.json > /dev/null
clean:
	rm -f bin/.ara1336-bin
