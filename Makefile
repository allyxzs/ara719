.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara719-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara719 demo

grafico:
	./bin/ara719 grafico assets/grafico.svg

serve:
	./bin/ara719 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara719 grafico /tmp/ara719-grafico-check.svg
	diff assets/grafico.svg /tmp/ara719-grafico-check.svg
	./bin/ara719 demo > /dev/null
	./bin/ara719 comparar exemplo/antes.ppm exemplo/depois.ppm --saida /tmp/ara719-diff-check.ppm; test $$? -eq 1

clean:
	rm -f bin/.ara719-bin
