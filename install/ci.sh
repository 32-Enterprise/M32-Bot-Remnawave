#!/usr/bin/env bash
# Проверка установщика на чистой системе в CI (.github/workflows/install.yml): M32 ставится по-настоящему, со службой
# systemd и https через Caddy, ответы берутся из файла. Telegram, панель и сервер релизов фейковые, на 127.0.0.1
# (cmd/worker/installci_test.go). Вне GitHub Actions не запускается.
#
#   install/ci.sh fresh СИСТЕМА     новая установка при занятом порте 8080, перезапуск, повторные запуски
#   install/ci.sh upgrade СИСТЕМА   настоящий релиз v0.1.8, обновление на текущий код, откат на v0.1.8 через смену схемы
#   install/ci.sh release-fresh СИСТЕМА    новая установка последнего выпуска с GitHub
#   install/ci.sh release-update СИСТЕМА   v0.1.8 и обновление до последнего выпуска командой worker update
#
# СИСТЕМА это образ: debian:12, ubuntu:22.04. Два последних сценария проверяют уже опубликованный выпуск, их запускают
# руками после него (docs/release.md).
#
# Сборка идёт на машине GitHub, а установка в контейнере с systemd: на самой машине стоит много лишнего, и порт 443
# бывает занят её собственным прокси.
set -euo pipefail

OLD=v0.1.8
NEW=v99.0.0
RELEASES_PAGE=https://github.com/32-Enterprise/M32-Bot-Remnawave/releases
# Для .internal Caddy выпускает сертификат сам и наружу за ним не ходит.
DOMAIN=bot.m32.internal
BOT_TOKEN=123456789:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw
PASSWORD=ci-owner-password
ENV_FILE=/etc/worker/env
DB=/var/lib/worker/worker.db
SUBSCRIBER=777

say() { printf '\n== %s\n' "$*"; }
fail() {
  printf '\nОШИБКА: %s\n' "$*" >&2
  exit 1
}

# prepare_release: бинарник текущего кода выложен как релиз $NEW и подписан ключом этой проверки. $W/install.sh это
# наш установщик с этим ключом вместо настоящего.
prepare_release() {
  local arch dir="$W/releases/download/$NEW" bin
  arch=$(go env GOARCH)
  bin="$dir/worker-linux-$arch"
  mkdir -p "$dir"
  CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$NEW" -o "$bin" ./cmd/worker
  "$bin" sign keygen >"$W/keys"
  (cd "$dir" && { echo "version $NEW" && sha256sum "worker-linux-$arch"; } >SHA256SUMS)
  RELEASE_SIGNING_KEY=$(sed -n 's/^RELEASE_SIGNING_KEY=//p' "$W/keys") go run ./cmd/sign "$dir/SHA256SUMS" "$dir/SHA256SUMS.sig"
  PUB=$(sed -n '/BEGIN PUBLIC KEY/,/END PUBLIC KEY/p' "$W/keys") awk '
    /^# BEGIN RELEASE KEY/ {print; print "RELEASE_KEY=\047" ENVIRON["PUB"] "\047"; skip = 1}
    /^# END RELEASE KEY/ {skip = 0}
    !skip' install/install.sh >"$W/install.sh"
}

start_fakes() {
  local i
  FAKES_DIR="$W" "$W/fakes" -test.run '^TestInstallFakes$' -test.timeout 0 >"$W/fakes.log" 2>&1 &
  FAKES_PID=$!
  for ((i = 0; i < 60; i++)); do
    [ ! -s "$W/fakes.env" ] || break
    sleep 0.5
  done
  [ -s "$W/fakes.env" ] || fail "фейки не поднялись: $(cat "$W/fakes.log")"
  # shellcheck source=/dev/null
  . "$W/fakes.env"
}

# answer КЛЮЧ ЗНАЧЕНИЕ: вписывает ответ в образец, как это сделал бы человек.
answer() {
  grep -q "^$1=\$" "$W/worker.conf" || fail "в образце нет $1"
  sed "s|^$1=\$|$1=$2|" "$W/worker.conf" >"$W/worker.conf.new"
  mv "$W/worker.conf.new" "$W/worker.conf"
}

write_answers() {
  bash install/install.sh --answers-example >"$W/worker.conf"
  answer BOT_TOKEN "$BOT_TOKEN"
  answer OWNER_TG_ID 42
  answer DOMAIN "$DOMAIN"
  answer PANEL_URL "$PANEL_URL"
  answer PANEL_TOKEN "$PANEL_TOKEN"
  answer ADMIN_PASSWORD "$PASSWORD"
}

# installer УСТАНОВЩИК АДРЕС_РЕЛИЗОВ КЛЮЧИ...: запуск, как у человека через curl | sudo bash. Пустой адрес: GitHub.
installer() {
  local script="$1" releases="$2"
  shift 2
  cat "$script" | sudo env CURL_CA_BUNDLE="$W/ca.pem" WORKER_TG_API="$TG_API" WORKER_RELEASES_URL="$releases" \
    bash -s -- "$@" 2>&1 | tee "$W/out.log"
}

setting() { sudo sed -n "s/^$1=//p" "$ENV_FILE"; }
query() { sudo sqlite3 -readonly "$DB" "$1"; }

# alive ВЕРСИЯ: служба работает, отвечает по своему адресу и не перезапускается по кругу, версия та.
alive() {
  local i addr restarts
  addr=$(setting HTTP_ADDR)
  for ((i = 0; i < 30; i++)); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' "http://$addr/healthz")" != 200 ] || break
    sleep 1
  done
  [ "$i" -lt 30 ] || fail "http://$addr/healthz не отвечает"
  # Сам счётчик не ноль после возврата прежней версии: systemd в Debian 12 и Ubuntu 22.04 его не сбрасывает.
  restarts=$(systemctl show -p NRestarts --value worker)
  sleep 5
  systemctl is-active --quiet worker || fail "служба не active"
  [ "$(systemctl show -p NRestarts --value worker)" = "$restarts" ] || fail "служба перезапускается"
  [ "$(worker version)" = "$1" ] || fail "версия $(worker version), ждали $1"
  echo "служба жива, $1, $addr"
}

# bot_answers: абонент пишет /start, обновление идёт на домен через Caddy, бот отвечает.
bot_answers() {
  local i before
  before=$(curl -fsS "$TG_API/test/sent?chat=$SUBSCRIBER")
  # После перезапуска бот ставит вебхук заново, а Caddy не сразу готов с сертификатом.
  for ((i = 0; i < 30; i++)); do
    ! curl -sS --fail-with-body -X POST "$TG_API/test/start?chat=$SUBSCRIBER" 2>&1 || break
    sleep 1
  done
  for ((i = 0; i < 20; i++)); do
    if [ "$(curl -fsS "$TG_API/test/sent?chat=$SUBSCRIBER")" -gt "$before" ]; then
      echo "бот ответил на /start"
      return 0
    fi
    sleep 0.5
  done
  fail "бот не ответил на /start"
}

# admin_opens: ссылка на админку открывает страницу, без ссылки адрес отвечает 404.
admin_opens() {
  local link code
  link=$(sudo -u worker worker admin link | grep -Eo 'https://[^[:space:]]+')
  rm -f "$W/jar"
  # Ссылка ставит браузеру пропуск и ведёт его на /admin/ страницей, а не редиректом: второй шаг делаем сами.
  curl -kfsS --max-time 15 -c "$W/jar" -o /dev/null "$link" || fail "ссылка на админку не открылась"
  curl -kfsS --max-time 15 -b "$W/jar" -o "$W/admin.html" "https://$DOMAIN/admin/" || fail "админка не открылась"
  grep -q '<script' "$W/admin.html" || fail "по ссылке не страница админки: $(head -c 300 "$W/admin.html")"
  code=$(curl -ks -o /dev/null -w '%{http_code}' "https://$DOMAIN/admin/")
  [ "$code" = 404 ] || fail "админка без ссылки ответила $code, ждали 404"
  echo "админка открывается"
}

# no_secrets: в выводе установщика нет ни ответов из файла, ни ключа шифрования.
no_secrets() {
  local s
  for s in "$BOT_TOKEN" "$PASSWORD" "$PANEL_TOKEN" "$(setting SECRET_KEY)"; do
    ! grep -qF -- "$s" "$W/out.log" || fail "секрет в выводе установщика"
  done
}

fresh() {
  local sum busy
  say "8080 занят чужой программой"
  python3 -m http.server 8080 --bind 127.0.0.1 >/dev/null 2>&1 &
  busy=$!
  sleep 1

  say "новая установка"
  chmod 644 "$W/worker.conf"
  installer "$W/install.sh" "$RELEASES_URL" --answers "$W/worker.conf"
  kill "$busy"
  no_secrets
  [ "$(stat -c %a "$W/worker.conf")" = 600 ] || fail "файл ответов остался открыт другим"
  [ "$(sudo stat -c '%U:%G %a' "$ENV_FILE")" = "root:worker 640" ] || fail "права настроек: $(sudo stat -c '%U:%G %a' "$ENV_FILE")"
  [ "$(setting HTTP_ADDR)" = 127.0.0.1:8081 ] || fail "порт службы $(setting HTTP_ADDR), ждали 8081"
  alive "$NEW"
  bot_answers
  admin_opens

  say "перезапуск службы"
  sudo systemctl restart worker
  alive "$NEW"
  bot_answers
  systemctl is-enabled --quiet worker || fail "служба не запустится после перезагрузки сервера"

  say "повторный запуск той же командой"
  sum=$(sudo sha256sum "$ENV_FILE")
  installer "$W/install.sh" "$RELEASES_URL" --answers "$W/worker.conf"
  grep -q "M32 уже установлен" "$W/out.log" || fail "повторный запуск не узнал установку"
  alive "$NEW"

  say "продолжение оборванной установки"
  sudo rm /etc/worker/.install-done
  installer "$W/install.sh" "$RELEASES_URL" --answers "$W/worker.conf"
  [ "$(sudo sha256sum "$ENV_FILE")" = "$sum" ] || fail "настройки изменились"
  alive "$NEW"
  bot_answers
  admin_opens
}

upgrade() {
  local before want users
  say "установка $OLD с GitHub"
  installer install/install.sh "" --version "$OLD" --answers "$W/worker.conf"
  alive "$OLD"
  bot_answers
  before=$(query 'PRAGMA user_version')
  users=$(query 'SELECT count(*) FROM users')
  [ "$users" -gt 0 ] || fail "абонент не записан"

  say "обновление на текущий код"
  installer "$W/install.sh" "$RELEASES_URL" --update-binary
  alive "$NEW"
  want=$(find store/migrations -name '*.sql' -exec basename {} \; | sort | sed -n '$s/_.*//p')
  want=$((10#$want))
  [ "$before" -lt "$want" ] || fail "у $OLD схема $before, у текущего кода $want: миграции не проверяются"
  [ "$(query 'PRAGMA user_version')" = "$want" ] || fail "схема $(query 'PRAGMA user_version'), ждали $want"
  [ "$(query 'SELECT count(*) FROM users')" = "$users" ] || fail "абоненты потерялись"
  echo "схема базы: была $before, стала $want"
  bot_answers
  admin_opens

  say "откат на $OLD: базу она не откроет, установщик возвращает $NEW"
  if installer install/install.sh "" --update-binary --allow-downgrade --version "$OLD"; then
    fail "откат через смену схемы выдан за удачный"
  fi
  grep -q "вернул прежнюю версию" "$W/out.log" || fail "нет слов про возврат прежней версии"
  alive "$NEW"
  [ "$(query 'SELECT count(*) FROM users')" = "$users" ] || fail "абоненты потерялись"
  bot_answers
}

# latest_release: тег последнего выпуска на GitHub.
latest_release() {
  local url
  url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$RELEASES_PAGE/latest")
  echo "${url##*/}"
}

release_fresh() {
  local latest
  latest=$(latest_release)
  say "новая установка $latest с GitHub"
  installer install/install.sh "" --answers "$W/worker.conf"
  no_secrets
  alive "$latest"
  bot_answers
  admin_opens
}

release_update() {
  local latest users
  latest=$(latest_release)
  [ "$latest" != "$OLD" ] || fail "на GitHub нет выпуска новее $OLD"
  say "установка $OLD с GitHub"
  installer install/install.sh "" --version "$OLD" --answers "$W/worker.conf"
  alive "$OLD"
  bot_answers
  users=$(query 'SELECT count(*) FROM users')

  say "worker update до $latest"
  sudo worker update
  alive "$latest"
  [ "$(query 'SELECT count(*) FROM users')" = "$users" ] || fail "абоненты потерялись"
  bot_answers
  admin_opens
}

# on_exit: при сбое показывает журналы служб. Секреты в них фейковые.
on_exit() {
  local rc=$?
  [ -z "${FAKES_PID:-}" ] || kill "$FAKES_PID" 2>/dev/null || true
  [ "$rc" -ne 0 ] || return 0
  say "журнал worker"
  sudo journalctl -u worker -n 60 --no-pager -o cat || true
  say "журнал caddy"
  sudo journalctl -u caddy -n 30 --no-pager -o cat || true
  say "фейки"
  tail -n 30 "$W/fakes.log" || true
}

# start_system ОБРАЗ: чистая система с systemd в контейнере m32. Ставится только то, без чего она не похожа на обычный
# сервер (curl, sudo), и то, чем пользуется сама проверка (sqlite3, python3, ss).
start_system() {
  printf '%s\n' "FROM public.ecr.aws/docker/library/$1" \
    'RUN apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq systemd systemd-sysv curl ca-certificates sudo iproute2 sqlite3 python3 >/dev/null' \
    'CMD ["/sbin/init"]' | sudo podman build -q -t m32-ci -
  sudo podman run -d --name m32 --privileged --systemd=always -v "$PWD:/repo:ro" -v "$W:/w" m32-ci >/dev/null
  # Часть служб в контейнере не нужна и не встаёт, поэтому degraded здесь норма: важно, что systemd загрузился.
  sudo podman exec m32 systemctl is-system-running --wait || true
}

# inside СЦЕНАРИЙ: часть внутри контейнера.
inside() {
  cd /repo
  W=/w
  trap on_exit EXIT
  start_fakes
  cat /etc/ssl/certs/ca-certificates.crt "$W/releases.pem" >"$W/ca.pem"
  echo "$(ip -4 -o addr show scope global | awk '{split($4, a, "/"); print a[1]; exit}') $DOMAIN" >>/etc/hosts
  write_answers
  "${1//-/_}"
  say "готово: $1"
}

main() {
  [ "${GITHUB_ACTIONS:-}" = true ] || fail "сценарий меняет систему и работает только в GitHub Actions"
  if [ "${1:-}" = --inside ]; then
    inside "$2"
    return
  fi
  case "${1:-}" in
  fresh | upgrade | release-fresh | release-update) ;;
  *) fail "запуск: install/ci.sh fresh|upgrade|release-fresh|release-update СИСТЕМА" ;;
  esac
  cd "$(dirname "$0")/.."
  W=$(mktemp -d)
  say "сборка"
  case "$1" in
  release-*) mkdir -p "$W/releases/download/$OLD" ;; # фейковый сервер релизов здесь не нужен, но без папки не встанет
  *) prepare_release ;;
  esac
  CGO_ENABLED=0 go test -c -tags installci -o "$W/fakes" ./cmd/worker
  say "система ${2:-debian:12}"
  start_system "${2:-debian:12}"
  sudo podman exec -e GITHUB_ACTIONS=true m32 bash /repo/install/ci.sh --inside "$1"
}

main "$@"
