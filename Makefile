STATICCHECK ?= $(shell go env GOPATH)/bin/staticcheck
GOVULNCHECK ?= $(shell go env GOPATH)/bin/govulncheck

.PHONY: check vuln fuzz build types web web-check

# Всё, что должно быть зелёным перед коммитом. Тесты ядра идут второй раз на настоящей SQLite: фейк хранилища
# в памяти не должен прятать расхождения с базой.
check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "не отформатировано:"; echo "$$out"; exit 1; fi
	go vet ./...
	$(STATICCHECK) ./...
	go test -race ./...
	WORKER_CORE_STORE=sqlite go test -race ./core/...

# Известные уязвимости в Go и зависимостях, до которых доходит наш код. Нужна сеть.
vuln:
	$(GOVULNCHECK) ./...

# Каждый fuzz-тест по FUZZTIME (в CI 30s). Найденный вход сохраняется в testdata/fuzz рядом с тестом.
FUZZTIME ?= 30s
fuzz:
	@set -e; for pkg in $$(go list ./...); do \
		for name in $$(go test -list '^Fuzz' $$pkg | grep '^Fuzz' || true); do \
			echo "== $$pkg $$name"; \
			go test $$pkg -run '^$$' -fuzz "^$$name$$" -fuzztime $(FUZZTIME); \
		done; \
	done

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o bin/worker ./cmd/worker

# Типы фронта из структур ответов api. CI запускает это и падает, если файл изменился.
types:
	go run ./cmd/gen-types -o web/src/lib/types.gen.ts

# Сборка фронта в web/build, оттуда её вшивает бинарник. Нужен Node.js, пользователю он не нужен.
web:
	cd web && npm ci && npm run build

# Проверки фронта: типы Svelte, тесты, сборка с проверкой веса, уязвимости уровня high. Зависимости: npm ci в web/.
web-check:
	cd web && npm run check && npm test && npm run build && npm run size && npm run audit
