.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1812-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1812 demo
grafico:
	./bin/ara1812 grafico assets/grafico.svg
serve:
	./bin/ara1812 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1812 grafico /tmp/ara1812-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1812-grafico-check.svg
	./bin/ara1812 demo > /dev/null
	./bin/ara1812 build exemplo/viagem.json > /dev/null
clean:
	rm -f bin/.ara1812-bin
