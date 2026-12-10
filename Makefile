.PHONY: build web check run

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

# Local test server on this machine only; .env (optional, HYPER_* lines) overrides these defaults.
run: build
	@export HYPER_LISTEN_ADDR=127.0.0.1:8080 HYPER_PUBLIC_URL=http://localhost:8080 HYPER_DATA_DIR=./data \
		HYPER_ADMIN_USERNAME=admin HYPER_ADMIN_PASSWORD=admin; \
	set -a; if [ -f .env ]; then . ./.env; fi; set +a; \
	echo "Open $$HYPER_PUBLIC_URL and log in as $$HYPER_ADMIN_USERNAME (default password: admin)"; \
	exec ./hyper
