.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1360-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1360 demo
grafico:
	./bin/ara1360 grafico assets/grafico.svg
serve:
	./bin/ara1360 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1360 grafico /tmp/ara1360-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1360-grafico-check.svg
	./bin/ara1360 demo > /dev/null
	./bin/ara1360 curate exemplo/acervo.json > /dev/null
clean:
	rm -f bin/.ara1360-bin
