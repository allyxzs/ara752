.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara752-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara752 demo

grafico:
	./bin/ara752 grafico assets/grafico.svg

serve:
	./bin/ara752 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara752 grafico /tmp/ara752-grafico-check.svg
	diff assets/grafico.svg /tmp/ara752-grafico-check.svg
	./bin/ara752 demo > /dev/null
	./bin/ara752 gerar exemplo/pedido.json > /dev/null

clean:
	rm -f bin/.ara752-bin
