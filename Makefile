STATICCHECK ?= $(shell go env GOPATH)/bin/staticcheck
GOVULNCHECK ?= $(shell go env GOPATH)/bin/govulncheck
GREMLINS ?= $(shell go env GOPATH)/bin/gremlins

.PHONY: check cover-core vuln fuzz mutate build types web web-check demo shots readme-shots

# Всё, что должно быть зелёным перед коммитом. Тесты ядра идут на фейке с замером покрытия (cover-core), потом второй
# раз на настоящей SQLite: фейк хранилища в памяти не должен прятать расхождения с базой. Второй прогон без -race:
# гонки в коде ядра уже ловит первый прогон, а на SQLite под -race он шёл около 10 минут и грузил CI и ноутбук.
# Тесты одновременных запросов на SQLite проверяют «ровно один раз» и без -race.
check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "не отформатировано:"; echo "$$out"; exit 1; fi
	go vet ./...
	$(STATICCHECK) ./...
	go test -race $$(go list ./... | grep -v '/core$$')
	@$(MAKE) --no-print-directory cover-core
	WORKER_CORE_STORE=sqlite go test -timeout 20m ./core/...

# Покрытие тестами ядра не ниже CORE_COVER процентов. Ниже: печатает 20 функций с самым низким покрытием и падает.
CORE_COVER ?= 95
cover-core:
	@set -e; prof="$$(mktemp)"; trap 'rm -f "$$prof"' EXIT; \
	go test -race -coverprofile="$$prof" ./core/; \
	total="$$(go tool cover -func="$$prof" | awk '/^total:/ {sub("%", "", $$NF); print $$NF}')"; \
	echo "покрытие core: $$total% (порог $(CORE_COVER)%)"; \
	if awk -v t="$$total" -v m="$(CORE_COVER)" 'BEGIN {exit !(t < m)}'; then \
		echo "покрытие core ниже порога, хуже всего покрыты:"; \
		go tool cover -func="$$prof" | grep -v '^total:' | sort -k3 -n | head -20; \
		exit 1; \
	fi

# Мутационные тесты ядра: gremlins портит код core по одному месту и прогоняет тесты, выживший мутант значит место,
# которое тесты не проверяют. Долго, поэтому не входит в check: в CI раз в неделю и по кнопке (mutate.yml). Отчёт
# в bin/mutate.json, свои флаги через MUTATE_FLAGS (например -E для исключения файлов).
# -count=1: время первого прогона тестов задаёт предел для мутанта, а взятый из кэша прогон дал бы предел в секунду,
# и почти все мутанты вышли бы «зависшими». --test-cpu не задаём: gremlins v0.6.0 передаёт его go test одной
# строкой «-cpu N», и прогон мутанта ломался бы на разборе флагов, а не на тестах.
MUTATE_FLAGS ?=
mutate:
	@mkdir -p bin
	GOFLAGS=-count=1 $(GREMLINS) unleash ./core -E '^coretest/' --timeout-coefficient 5 -o bin/mutate.json $(MUTATE_FLAGS)

# Известные уязвимости в Go и зависимостях, до которых доходит наш код. Нужна сеть.
vuln:
	$(GOVULNCHECK) ./...

# Каждый fuzz-тест по FUZZTIME (в CI 30s). Найденный вход сохраняется в testdata/fuzz рядом с тестом.
# Go до исправления go.dev/issue/75804 (оно в ветке 1.28) изредка роняет тест на конце -fuzztime гонкой своего таймера:
# «--- FAIL» с единственной строкой «context deadline exceeded», без найденного входа. Только такой тест
# прогоняется второй раз целиком; любое другое падение и второе такое же роняют цель.
FUZZTIME ?= 30s
fuzz:
	@set -e; for pkg in $$(go list ./...); do \
		for name in $$(go test -list '^Fuzz' $$pkg | grep '^Fuzz' || true); do \
			for try in 1 2; do \
				echo "== $$pkg $$name"; \
				if out="$$(go test $$pkg -run '^$$' -fuzz "^$$name$$" -fuzztime $(FUZZTIME) 2>&1)"; then \
					printf '%s\n' "$$out"; break; \
				fi; \
				printf '%s\n' "$$out"; \
				body="$$(printf '%s\n' "$$out" | awk '/^--- FAIL: /{f=1; next} /^FAIL$$/{f=0} f')"; \
				if [ "$$try" = 2 ] || [ "$$body" != "    context deadline exceeded" ]; then exit 1; fi; \
				echo "== $$name: гонка таймера Go на конце -fuzztime без найденного входа, повтор"; \
			done; \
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

# Витрина для работы над дизайном (docs/development.md, «Витрина»): весь Worker в процессе с фейковыми панелью
# и Telegram, правдоподобные данные, вход владельца выполнен. Слушает DEMO_ADDR (127.0.0.1:8099), пока не прервут.
# DEMO_STYLE=card|wallet|aura ставит вид кабинета. DEMO_YES=1: витрина сама жмёт «Да» владельца, денежные настройки
# из админки применяются сразу.
# Перед запуском собирает фронт: сервер отдаёт вшитую сборку.
DEMO_ADDR ?= 127.0.0.1:8099
DEMO_STATE ?= $(CURDIR)/web/.demo/state.json
demo:
	cd web && npm run build
	DEMO_ADDR=$(DEMO_ADDR) DEMO_STATE=$(DEMO_STATE) DEMO_STYLE=$(DEMO_STYLE) DEMO_YES=$(DEMO_YES) go test -tags demo -run TestDemo ./cmd/worker -timeout 0 -v -count=1

# Снимки всех экранов витрины в web/.demo/shots (витрина должна работать). Свои аргументы: SHOTS="admin users".
SHOTS ?=
shots:
	cd web && DEMO_STATE=$(DEMO_STATE) node scripts/shots.mjs $(SHOTS)

# Картинки README в docs/assets/readme (<имя>-light.webp и -dark.webp) из витрины, запущенной с DEMO_YES=1: снимки
# админки и Mini App, сборка на ровном фоне, сжатие cwebp. Настройки витрины возвращает как были.
# Только часть картинок: make readme-shots README_SHOTS="hero views".
README_SHOTS ?=
readme-shots:
	cd web && DEMO_STATE=$(DEMO_STATE) node scripts/readme-shots.mjs $(README_SHOTS)
