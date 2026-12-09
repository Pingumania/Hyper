.PHONY: build web check

# The full binary with the web UI embedded; a plain go build embeds a placeholder page instead.
build: web
	go build -tags spa -o hyper ./cmd/hyper

web: web/node_modules
	cd web && npm run build

web/node_modules: web/package-lock.json
	cd web && npm ci
	touch web/node_modules

check: web/node_modules
	go vet ./...
	go test -count=1 ./...
	cd web && npm run check && npm test
