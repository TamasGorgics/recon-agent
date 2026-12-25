# Recon Agent Makefile — portable to GNU Make 3.81 and BSD make.
# Unimplemented targets print a message to stderr and exit 1; they never pass silently.

POSTGRES_PORT ?= 5432
DATABASE_URL ?= postgres://recon:recon@localhost:$(POSTGRES_PORT)/recon?sslmode=disable
TEST_DATABASE_URL ?= $(DATABASE_URL)
export DATABASE_URL := $(DATABASE_URL)
export TEST_DATABASE_URL := $(TEST_DATABASE_URL)
PAN_SCAN_TARGETS ?= artifacts

.PHONY: help build lint lint-negative threat-model-check test test-integration test-live test-fault test-demo db-up db-down migrate test-db-clean pan-scan verify fin-coverage must-not demo demo-down demo-reset demo-m1 demo-m2 demo-ops demo-quality

help:
	@echo "Targets:"
	@printf '  %-16s %s\n' 'help' 'list targets'
	@printf '  %-16s %s\n' 'build' 'go build ./...'
	@printf '  %-16s %s\n' 'lint' 'go vet + floatlint + migrationlint + golangci-lint v2.15.0 + scripts/depguard-negative.sh + scripts/lint-negative.sh + scripts/check-threat-model.sh'
	@printf '  %-16s %s\n' 'lint-negative' 'scripts/lint-negative.sh'
	@printf '  %-16s %s\n' 'threat-model-check' 'scripts/check-threat-model_test.sh + scripts/check-threat-model.sh (offline)'
	@printf '  %-16s %s\n' 'test' 'go test -race ./...'
	@printf '  %-16s %s\n' 'test-integration' 'go test -race -tags=integration -parallel=4 -p 1 ./...'
	@printf '  %-16s %s\n' 'test-live' 'manual live LLM test; requires OPENCODE_API_KEY'
	@printf '  %-16s %s\n' 'test-demo' 'scripts/demo_test.sh (fake docker; no daemon or network)'
	@printf '  %-16s %s\n' 'test-fault' 'fault/invariant/concurrency subset (integration+faultinject, -p 1)'
	@printf '  %-16s %s\n' 'db-up' 'docker compose up -d --wait postgres'
	@printf '  %-16s %s\n' 'db-down' 'docker compose down'
	@printf '  %-16s %s\n' 'migrate' 'go run ./cmd/recon migrate up'
	@printf '  %-16s %s\n' 'test-db-clean' 'go run ./cmd/recon testdb clean'
	@printf '  %-16s %s\n' 'pan-scan' 'go run ./tools/panscan $(PAN_SCAN_TARGETS) (scan paths for PANs/secrets; override PAN_SCAN_TARGETS; default: artifacts)'
	@printf '  %-16s %s\n' 'verify' 'db-up migrate build lint fin-coverage test test-integration test-demo threat-model-check must-not'
	@printf '  %-16s %s\n' 'fin-coverage' 'go run ./tools/fincoverage (fail if a FIN requirement is uncovered and unwaived)'
	@printf '  %-16s %s\n' 'must-not' 'scripts/must-not.sh (needs Postgres: db-up migrate; also runs in CI)'
	@printf '  %-16s %s\n' 'demo' 'full-stack demo: build image, seed, cassette pipeline, report, dashboards'
	@printf '  %-16s %s\n' 'demo-down' 'stop the demo stack; volumes and artifacts preserved'
	@printf '  %-16s %s\n' 'demo-reset' 'stop the demo stack, remove its volumes and artifacts/demo'
	@printf '  %-16s %s\n' 'demo-m1' 'M1 end-to-end demo: seed 1, realistic, 14 days'
	@printf '  %-16s %s\n' 'demo-m2' 'M2 end-to-end gate: replay cassettes, no key required'
	@printf '  %-16s %s\n' 'demo-ops' 'M5-04 dashboard data: M1 demo + synthetic ops rows (reset)'
	@printf '  %-16s %s\n' 'demo-quality' 'M5-05 dashboard data: M1 + ops + quality rows (reset; no network/LLM)'

build:
	go build ./...

lint:
	go vet ./...
	go run ./tools/floatlint ./...
	go run ./tools/migrationlint ./migrations
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run
	./scripts/depguard-negative.sh
	./scripts/lint-negative.sh
	./scripts/check-threat-model.sh

lint-negative:
	./scripts/lint-negative.sh

threat-model-check:
	./scripts/check-threat-model_test.sh
	./scripts/check-threat-model.sh

test:
	go test -race ./...

# -p 1: eval/sandbox's CleanupOrphans (by design) drops every recon_eval_% clone,
# including a live clone owned by the concurrently running eval/runner test
# process. Serialize package binaries so destructive cleanup can only touch
# leftovers; -parallel=4 still parallelizes tests within a package.
test-integration:
	go test -race -tags=integration -parallel=4 -p 1 ./...

test-live:
	go test -tags=live -run 'TestLive|TestRecordM2Cassettes' -v -count=1 ./internal/llm ./internal/agent

test-fault:
	go test -race -count=1 -tags='integration faultinject' -p 1 ./internal/fault ./internal/invariants ./internal/executor -run 'Fault|Invariants|Check|Concurrency'

test-demo:
	./scripts/demo_test.sh

db-up:
	docker compose up -d --wait postgres

db-down:
	docker compose down

migrate:
	go run ./cmd/recon migrate up

test-db-clean:
	go run ./cmd/recon testdb clean

pan-scan:
	go run ./tools/panscan $(PAN_SCAN_TARGETS)

verify: db-up migrate build lint fin-coverage test test-integration test-demo threat-model-check must-not
	@echo "verify: OK"

fin-coverage:
	go run ./tools/fincoverage

must-not:
	./scripts/must-not.sh

demo:
	./scripts/demo.sh up

demo-down:
	./scripts/demo.sh down

demo-reset:
	./scripts/demo.sh reset

demo-m1:
	go run ./cmd/recon demo seed --seed 1 --days 14 --difficulty realistic --reset

demo-m2:
	go test -race -tags=integration -run TestMilestone2Gate -v -count=1 ./internal/agent

demo-ops:
	go run ./cmd/recon demo ops --seed 1 --days 14 --difficulty realistic --reset

demo-quality:
	go run ./cmd/recon demo quality --seed 1 --days 14 --difficulty realistic --reset
