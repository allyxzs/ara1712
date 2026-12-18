.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1712-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1712 demo
grafico:
	./bin/ara1712 grafico assets/grafico.svg
serve:
	./bin/ara1712 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1712 grafico /tmp/ara1712-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1712-grafico-check.svg
	./bin/ara1712 demo > /dev/null
	./bin/ara1712 analyze exemplo/sessions.json > /dev/null
clean:
	rm -f bin/.ara1712-bin
