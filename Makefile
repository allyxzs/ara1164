.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1164-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1164 demo
grafico:
	./bin/ara1164 grafico assets/grafico.svg
serve:
	./bin/ara1164 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1164 grafico /tmp/ara1164-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1164-grafico-check.svg
	./bin/ara1164 demo > /dev/null
	./bin/ara1164 plan exemplo/plano.json > /dev/null
clean:
	rm -f bin/.ara1164-bin
