.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara247-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara247 demo
grafico:
	./bin/ara247 grafico assets/grafico.svg
serve:
	./bin/ara247 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara247 grafico /tmp/grafico-247.svg
	diff assets/grafico.svg /tmp/grafico-247.svg
	./bin/ara247 demo > /dev/null
	./bin/ara247 analisar exemplo/blogs-exemplo.json > /dev/null
clean:
	rm -f bin/.ara247-bin
