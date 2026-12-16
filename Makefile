.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara279-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara279 demo

grafico:
	./bin/ara279 grafico assets/grafico.svg

serve:
	./bin/ara279 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara279 grafico /tmp/grafico-279.svg
	diff assets/grafico.svg /tmp/grafico-279.svg
	./bin/ara279 demo > /dev/null
	./bin/ara279 analisar exemplo/rede.json > /dev/null

clean:
	rm -f bin/.ara279-bin
