#!/usr/bin/env bash
# M32: бот продажи VPN-подписок для панели Remnawave. Установщик для Debian 12+ и Ubuntu 22.04+ (нужен OpenSSL 3).
# Запуск от root:
#
#   curl -fsSL https://raw.githubusercontent.com/32-Enterprise/M32-Bot-Remnawave/main/install/install.sh | sudo bash
#
# Что делает: скачивает релиз, проверяет подпись и сумму ДО установки, ставит бинарник и службу systemd от
# пользователя worker. Ничего лишнего не ставит и чужие службы не трогает.
#
# Ключи (через | sudo bash -s -- КЛЮЧИ):
#   --version v1.2.3   поставить эту версию вместо последней
#   --answers ФАЙЛ     взять ответы из файла и не задавать вопросов
#   --answers-example  напечатать образец такого файла и выйти
#   --update-binary    только заменить бинарник уже установленного M32 (после смены ключа подписи)
#   --allow-downgrade  разрешить версию ниже установленной (вместе с --update-binary)
#   --no-anim          без анимации и цвета, чистый текст для журнала (так же при NO_COLOR и выводе не в терминал)
set -euo pipefail

REPO_URL=https://github.com/32-Enterprise/M32-Bot-Remnawave
SCRIPT_URL=https://raw.githubusercontent.com/32-Enterprise/M32-Bot-Remnawave/main/install/install.sh
DOCS_URL=$REPO_URL/blob/main/docs/install.md
RELEASES_URL="${WORKER_RELEASES_URL:-$REPO_URL/releases}"
OS_RELEASE="${WORKER_OS_RELEASE:-/etc/os-release}"
BIN=/usr/local/bin/worker
ETC_DIR=/etc/worker
ENV_FILE=/etc/worker/env
# DONE_FILE появляется, когда установка дошла до конца. Есть env, но нет этого файла: прошлый запуск оборвался.
DONE_FILE=/etc/worker/.install-done
DATA_DIR=/var/lib/worker
UNIT_FILE=/etc/systemd/system/worker.service
# Адрес службы для новой установки (занят: pick_port берёт следующий). Настройки уже есть: адрес даёт service_addr.
HTTP_ADDR=127.0.0.1:8080
CADDYFILE=/etc/caddy/Caddyfile
TG_API_MAIN=https://api.telegram.org
TG_API="${WORKER_TG_API:-$TG_API_MAIN}"
# Вопросы читаются из терминала, а не из stdin: при curl | bash stdin занят самим скриптом.
TTY_IN="${WORKER_INSTALL_TTY:-/dev/tty}"

# Открытый ключ подписи релизов. Должен совпадать с install/release.pub (это проверяет тест).
# BEGIN RELEASE KEY
RELEASE_KEY='-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAiq60Z7R4LqyDf8LfyqPi41sAu3kByiwiJ1mYDyLdCts=
-----END PUBLIC KEY-----'
# END RELEASE KEY

# Длина строк с кириллицей считается по символам только в UTF-8. C.UTF-8 есть в любом Debian и Ubuntu, заодно apt
# пишет по-английски и установщик узнаёт занятый замок apt по тексту при любом языке системы.
_locales=$(locale -a 2>/dev/null || true)
for _l in C.UTF-8 C.utf8 en_US.UTF-8; do
  if grep -qix -- "$_l" <<<"$_locales"; then
    export LC_ALL="$_l"
    break
  fi
done
unset _l _locales

# ── вид M32: цвета, ширина, анимация ────────────────────────────────────────────────────────────────────────────
# Палитра проекта: зелёный #5fb89a, мята #bfeedb, золото #e7c877, янтарь #e6a233, коралл #e8776b, серо-зелёный #8c9a94.
# Без терминала, с NO_COLOR, TERM=dumb или --no-anim вывод чистый: ни цвета, ни крутилок, ни переносов.
ANIM=1
UI_LVL=off
UI_W=80
CARD_W=78
CARD_C=""

# is_tty: вывод идёт в терминал. Отдельной функцией, чтобы подменять в тестах.
is_tty() { [ -t 1 ]; }

ui_init() {
  local n
  if [ "$ANIM" != 1 ] || [ -n "${NO_COLOR:-}" ] || [ "${TERM:-dumb}" = dumb ] || ! is_tty; then
    ANIM=0 UI_LVL=off
  else
    n=$(tput colors 2>/dev/null || echo 8)
    case "${COLORTERM:-}" in
      truecolor | 24bit) UI_LVL=rgb ;;
      *) if [ "${n:-0}" -ge 256 ] 2>/dev/null; then UI_LVL=256; else UI_LVL=8; fi ;;
    esac
  fi
  case "$UI_LVL" in
    rgb)
      A=$'\e[38;2;95;184;154m' A2=$'\e[38;2;191;238;219m' G=$'\e[38;2;231;200;119m' W=$'\e[38;2;230;162;51m'
      E=$'\e[38;2;232;119;107m' M=$'\e[38;2;140;154;148m' K=$'\e[38;2;27;34;32m'
      BGA=$'\e[48;2;95;184;154m' BGW=$'\e[48;2;230;162;51m' BGE=$'\e[48;2;232;119;107m'
      ;;
    256)
      A=$'\e[38;5;72m' A2=$'\e[38;5;158m' G=$'\e[38;5;186m' W=$'\e[38;5;179m' E=$'\e[38;5;167m' M=$'\e[38;5;246m'
      K=$'\e[38;5;234m' BGA=$'\e[48;5;72m' BGW=$'\e[48;5;179m' BGE=$'\e[48;5;167m'
      ;;
    8)
      A=$'\e[32m' A2=$'\e[92m' G=$'\e[33m' W=$'\e[33m' E=$'\e[31m' M=$'\e[37m' K=$'\e[30m'
      BGA=$'\e[42m' BGW=$'\e[43m' BGE=$'\e[41m'
      ;;
    *) A='' A2='' G='' W='' E='' M='' K='' BGA='' BGW='' BGE='' ;;
  esac
  if [ "$UI_LVL" = off ]; then B='' Z=''; else B=$'\e[1m' Z=$'\e[0m'; fi
  n="${COLUMNS:-}"
  if [ -z "$n" ] && is_tty; then n=$(tput cols 2>/dev/null || true); fi
  case "$n" in '' | *[!0-9]*) n=80 ;; esac
  [ "$n" -ge 40 ] || n=40
  [ "$n" -le 80 ] || n=80
  UI_W=$n CARD_W=$((n - 2))
}
ui_init

# vlen СТРОКА: видимая длина в символах, без кодов цвета.
vlen() {
  local s="$1" re=$'\e\\[[0-9;]*m'
  while [[ $s =~ $re ]]; do s="${s/"${BASH_REMATCH[0]}"/}"; done
  printf '%s' "${#s}"
}

# rep СИМВОЛ N: символ N раз подряд.
rep() {
  local s=""
  [ "$2" -gt 0 ] || return 0
  printf -v s '%*s' "$2" ''
  printf '%s' "${s// /$1}"
}

# pad СТРОКА ШИРИНА: строка, добитая пробелами до ширины. printf %-Ns считает байты, кириллица съезжала бы.
pad() {
  local n
  n=$(vlen "$1")
  printf '%s%*s' "$1" $(($2 > n ? $2 - n : 1)) ''
}

pause() { if [ "$ANIM" = 1 ]; then sleep "$1"; fi; }

# wrap_words ПЕРВАЯ ДАЛЬШЕ ТЕКСТ: текст по словам в строки не шире ПЕРВАЯ (первая) и ДАЛЬШЕ (остальные), по строке
# на выход. Слово длиннее строки идёт своей строкой целиком. Цвет, начатый и не сброшенный в строке, сбрасывается
# в её конце и продолжается на следующей.
wrap_words() {
  local max="$1" line="" word words carry="" s re=$'\e\\[[0-9;]*m'
  # IFS явно: ловушка Ctrl-C срабатывает внутри IFS= read, и с пустым IFS строка не делилась бы на слова.
  IFS=$' \t\n' read -ra words <<<"$3"
  for word in "${words[@]}"; do
    if [ -n "$line" ] && [ $(($(vlen "$line") + 1 + $(vlen "$word"))) -gt "$max" ]; then
      printf '%s%s\n' "$line" "${carry:+$Z}"
      line="$carry$word" max="$2"
    else
      line="${line:+$line }$word"
    fi
    s="$word"
    while [[ $s =~ $re ]]; do
      carry="${BASH_REMATCH[0]}" s="${s#*"${BASH_REMATCH[0]}"}"
    done
    [ "$carry" != "$Z" ] || carry=""
  done
  [ -z "$line" ] || printf '%s\n' "$line"
}

# out_line ЗНАК ЦВЕТ ТЕКСТ: строка сообщения. В терминале длинная переносится по словам с отступом под текст,
# в чистом выводе не режется, чтобы её можно было найти поиском по журналу.
out_line() {
  local mark="$1" color="$2" max=$((UI_W - 6)) l
  if [ "$ANIM" != 1 ] || [ "$(vlen "$3")" -le "$max" ]; then
    printf '  %s%s%s%s\n' "$mark" "$color" "$3" "$Z"
    return 0
  fi
  while IFS= read -r l; do
    printf '  %s%s%s%s\n' "$mark" "$color" "$l" "$Z"
    mark="  "
  done < <(wrap_words "$max" "$max" "$3")
}
ok() { out_line "${A}✓$Z " "" "$*"; }
warn() { out_line "${W}!$Z " "" "$*"; }
# bad: ответ не годится. Для ответа из файла причина не печатается сразу, а идёт в общий список (check_answers).
BAD_QUIET=0
BAD_TEXT=""
bad() { if [ "$BAD_QUIET" = 1 ]; then BAD_TEXT="$*"; else out_line "${E}✗$Z " "" "$*"; fi; }
info() { out_line "${A}›$Z " "" "$*"; }
hint() { out_line "  " "$M" "$*"; }

# badge ТЕКСТ [a|w|e]: плашка цветом проекта, без цвета в квадратных скобках.
badge() {
  local bg="$BGA"
  case "${2:-a}" in w) bg="$BGW" ;; e) bg="$BGE" ;; esac
  if [ -n "$bg" ]; then printf '%s%s%s %s %s' "$bg" "$K" "$B" "$1" "$Z"; else printf '[%s]' "$1"; fi
}

# Карточка: рейка слева, без правой рамки, поэтому кириллица и длинные адреса её не ломают.
# card "заголовок" [цвет рейки], дальше cline, crow, cnote, cgap и cend.
card() {
  local c="${2-$A}" fill
  fill=$((CARD_W - 6 - $(vlen "$1")))
  [ "$fill" -ge 3 ] || fill=3
  printf '\n  %s╭─%s %s%s%s %s%s%s\n' "$c" "$Z" "$B" "$1" "$Z" "$c" "$(rep ─ "$fill")" "$Z"
  CARD_C="$c"
}
cline() { printf '  %s│%s %s\n' "$CARD_C" "$Z" "$*"; }
cnote() { card_wrap "$M" "$*"; }
cgap() { printf '  %s│%s\n' "$CARD_C" "$Z"; }
cend() { printf '  %s╰%s%s\n' "$CARD_C" "$(rep ─ $((CARD_W - 3)))" "$Z"; }
# crow КЛЮЧ ЗНАЧЕНИЕ [ширина ключа]: строка «ключ значение» с ключом в колонку. В терминале длинное значение
# переносится по словам под колонку значений и не вылезает за карточку.
crow() {
  local key max l
  key=$(pad "$1" "${3:-13}")
  max=$((CARD_W - 5 - $(vlen "$key")))
  if [ "$ANIM" != 1 ] || [ "$(vlen "$2")" -le "$max" ]; then
    printf '  %s│%s %s%s%s %s\n' "$CARD_C" "$Z" "$M" "$key" "$Z" "$2"
    return 0
  fi
  while IFS= read -r l; do
    printf '  %s│%s %s%s%s %s\n' "$CARD_C" "$Z" "$M" "$key" "$Z" "$l"
    key=$(rep ' ' "$(vlen "$key")")
  done < <(wrap_words "$max" "$max" "$2")
}

# cwrap ТЕКСТ: строка карточки. В терминале длинный текст переносится по словам, рейка на каждой строке;
# в чистом выводе строка не режется, чтобы её можно было найти поиском по журналу.
cwrap() { card_wrap "" "$*"; }

# card_wrap ЦВЕТ ТЕКСТ [СДВИГ]: то же для cwrap и cnote, цвет на каждой строке. Отступ в начале текста (строка
# журнала, команда) повторяется на каждой строке, а перенесённые строки идут глубже на СДВИГ пробелов, по умолчанию
# на два, если отступ есть: видно, где кончается одна строка журнала и начинается следующая.
card_wrap() {
  local color="$1" text="$2" max=$((CARD_W - 4)) lead hang l
  if [ "$ANIM" != 1 ] || [ "$(vlen "$text")" -le "$max" ]; then
    cline "$color$text$Z"
    return 0
  fi
  lead="${text%%[! ]*}"
  text="${text#"$lead"}"
  hang="$lead"
  if [ -n "${3:-}" ]; then
    hang+=$(rep ' ' "$3")
  elif [ -n "$lead" ]; then
    hang+="  "
  fi
  while IFS= read -r l; do
    cline "$lead$color$l$Z"
    lead="$hang"
  done < <(wrap_words $((max - ${#lead})) $((max - ${#hang})) "$text")
}

# banner ТЕКСТ [a|w|e]: широкая цветная полоса итога.
banner() {
  local bg="$BGA" t="  $1  " n
  case "${2:-a}" in w) bg="$BGW" ;; e) bg="$BGE" ;; esac
  if [ -z "$bg" ]; then
    printf '\n  [ %s ]\n' "$1"
    return 0
  fi
  n=$((CARD_W - 2 - $(vlen "$t")))
  [ "$n" -ge 0 ] || n=0
  printf '\n  %s%*s%s\n' "$bg" $((CARD_W - 2)) '' "$Z"
  printf '  %s%s%s%s%*s%s\n' "$bg" "$K" "$B" "$t" "$n" '' "$Z"
  printf '  %s%*s%s\n' "$bg" $((CARD_W - 2)) '' "$Z"
}

# fmt_dur СЕКУНДЫ: «42 с» или «2 мин 05 с».
fmt_dur() {
  if [ "$1" -ge 60 ]; then printf '%d мин %02d с' $(($1 / 60)) $(($1 % 60)); else printf '%d с' "$1"; fi
}

# ── шаги с прогрессом и временем ───────────────────────────────────────────────────────────────────────────────
T0=$SECONDS
STEP_N=0
STEP_T=0
STEP_NAME=""
steps() { STEP_T="$1" STEP_N=0; }

# step НАЗВАНИЕ: шкала ▰▱, номер шага и время с начала установки у правого края.
step() {
  local bar="" i head el fill s=$((SECONDS - T0))
  STEP_N=$((STEP_N + 1)) STEP_NAME="$*"
  for ((i = 1; i <= STEP_T; i++)); do
    if [ "$i" -lt "$STEP_N" ]; then
      bar+="${A}▰"
    elif [ "$i" -eq "$STEP_N" ]; then
      bar+="${A2}▰"
    else
      bar+="${M}▱"
    fi
  done
  printf -v el '%d:%02d' $((s / 60)) $((s % 60))
  head="$bar$Z  $M$STEP_N/$STEP_T$Z  $B$*$Z"
  fill=$((CARD_W - 4 - $(vlen "$head") - ${#el}))
  [ "$fill" -ge 3 ] || fill=3
  printf '\n  %s %s%s %s%s\n' "$head" "$M" "$(rep ─ "$fill")" "$el" "$Z"
}

# ── крутилка поверх долгого дела ───────────────────────────────────────────────────────────────────────────────
SPIN_PID=""
LOG=/dev/null
TASK_LOG=0

# spin_start ТЕКСТ: крутилка с секундами, пока работа идёт в основной оболочке. Без анимации ничего не рисует.
spin_start() {
  [ "$ANIM" = 1 ] || return 0
  printf '\e[?25l' >&"${OUT_FD:-1}"
  (
    trap 'exit 0' TERM
    local i=0 t=$SECONDS f=(⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏)
    while :; do
      printf '\r  %s%s%s %s %s%sс%s\e[K' "$A2" "${f[i % 10]}" "$Z" "$1" "$M" $((SECONDS - t)) "$Z"
      i=$((i + 1))
      sleep 0.1
    done
  ) &
  SPIN_PID=$!
}

spin_stop() {
  [ -n "$SPIN_PID" ] || return 0
  kill "$SPIN_PID" 2>/dev/null || true
  wait "$SPIN_PID" 2>/dev/null || true
  SPIN_PID=""
  # В терминал, а не в stdout: внутри task stdout уходит в журнал дела, и остановка там оставляла бы курсор спрятанным.
  printf '\r\e[K\e[?25h' >&"${OUT_FD:-1}"
}

# task "что делаю|что сделано" КОМАНДА...: крутилка, пока идёт команда, потом строка с итогом и временем.
# Команда идёт в этой же оболочке, переменные, которые она ставит, остаются. Её вывод (например, строки dpkg от apt)
# уходит в журнал установки и без анимации тоже, хвост покажет остановка. Код возврата команды возвращается:
# команда сама останавливает установку (die) или проверяет ошибки явно, set -e внутри неё не действует.
task() {
  local msg="${1%%|*}" done="${1#*|}" t=$SECONDS rc=0 dt
  shift
  if [ "$ANIM" = 1 ]; then spin_start "$msg"; else info "$msg"; fi
  TASK_LOG=1
  "$@" >>"$LOG" 2>&1 || rc=$?
  spin_stop
  TASK_LOG=0
  [ "$rc" -eq 0 ] || return "$rc"
  dt=$((SECONDS - t))
  if [ "$dt" -ge 2 ]; then ok "$done ${M}· $(fmt_dur "$dt")$Z"; else ok "$done"; fi
}

# ── остановка ─────────────────────────────────────────────────────────────────────────────────────────────────
# STAGE: check, на сервере ещё ничего не изменено; install, изменено и повторный запуск продолжит; update, замена;
# back, замена не удалась и прежняя версия снова работает.
# FIX: как исправить остановку. Пусто: исправить причину и повторить ту же команду; cmd: подсказка сама называет
# другую команду; args: ошибка в ключах, карточка показывает ключи.
STAGE=check
FIX=""
DIED=0
DIE_MARK=""

# stage_note [int]: что с сервером и как продолжить. int: после Ctrl-C причины нет, совет только запустить снова.
stage_note() {
  if [ "${1:-}" = int ]; then
    case "$STAGE" in
      install) printf 'Запустите ту же команду, чтобы продолжить: вопросы не повторятся.' ;;
      update) printf 'Запустите ту же команду, чтобы продолжить.' ;;
      *) printf 'На сервере ничего не изменено. Запустите ту же команду, чтобы начать заново.' ;;
    esac
    return 0
  fi
  case "$STAGE:$FIX" in
    install:*) printf 'Исправьте причину и запустите ту же команду снова: установщик продолжит с этого места, вопросы не повторятся.' ;;
    update:*) printf 'Исправьте причину и запустите ту же команду снова.' ;;
    back:*) printf 'Бот работает на прежней версии.' ;;
    *:) printf 'На сервере ничего не изменено. Исправьте причину и запустите ту же команду снова.' ;;
    *) printf 'На сервере ничего не изменено.' ;;
  esac
}

# log_tail: последние строки журнала долгого дела, если остановка случилась внутри него.
log_tail() {
  local l
  [ "$TASK_LOG" = 1 ] && [ -s "$LOG" ] || return 0
  cgap
  cnote "последние строки журнала:"
  tail -n 6 "$LOG" | while IFS= read -r l; do cnote "  $l"; done
}

# die ЧТО [ЧТО СДЕЛАТЬ] [СТРОКИ ЖУРНАЛА]: карточка «Остановился» и выход с кодом 1. Пишет в настоящий терминал,
# даже когда вывод долгого дела уходит в журнал.
die() {
  local l
  spin_stop
  DIED=1
  if [ "${BASHPID:-$$}" != "$$" ] && [ -n "$DIE_MARK" ]; then : >"$DIE_MARK" 2>/dev/null || true; fi
  {
    card "✗  Остановился" "$E"
    cwrap "$B$1$Z"
    if [ -n "${2:-}" ]; then
      cgap
      card_wrap "" "${A}›$Z $2" 2
    fi
    if [ "$FIX" = args ]; then key_rows; fi
    log_tail
    if [ -n "${3:-}" ]; then
      cgap
      printf '%s\n' "$3" | while IFS= read -r l; do cnote "  $l"; done
    fi
    cgap
    cnote "$(stage_note)"
    cend
    printf '\n'
  } >&"${DIE_FD:-2}"
  exit 1
}

# die_fix ЧТО ЧТО СДЕЛАТЬ: остановка, которую не исправить повтором той же команды: подсказка называет другую.
die_fix() {
  FIX=cmd
  die "$@"
}

# die_args ЧТО: ошибка в ключах. Та же команда снова не пройдёт, поэтому в карточке список ключей.
die_args() {
  FIX=args
  die "$1" "Есть такие ключи:"
}

on_int() {
  spin_stop
  DIED=1
  {
    printf '\n'
    card "Прервано" "$W"
    cnote "$(stage_note int)"
    cend
    printf '\n'
  } >&"${DIE_FD:-2}"
  exit 130
}

# on_exit убирает временную папку и возвращает курсор. Выход с ошибкой без карточки (упала команда без своей
# проверки) тоже получает карточку, чтобы установка не обрывалась молча.
on_exit() {
  local rc=$?
  spin_stop
  if [ "$rc" -ne 0 ] && [ "$DIED" != 1 ] && { [ -z "$DIE_MARK" ] || [ ! -e "$DIE_MARK" ]; }; then
    {
      card "✗  Остановился" "$E"
      cwrap "${B}Шаг «${STEP_NAME:-подготовка}» прервался с кодом $rc.$Z"
      log_tail
      cgap
      cnote "$(stage_note)"
      cend
      printf '\n'
    } >&"${DIE_FD:-2}"
  fi
  [ -z "${tmp:-}" ] || rm -rf "$tmp"
}

# ── сервер и релиз ────────────────────────────────────────────────────────────────────────────────────────────
# machine отдаёт архитектуру процессора. Отдельной функцией, чтобы подменять в тестах.
machine() { uname -m; }

# version_at_least A B: версия A не меньше B (по правилам sort -V).
version_at_least() {
  [ -n "$1" ] && [ "$(printf '%s\n%s\n' "$2" "$1" | sort -V | head -n1)" = "$2" ]
}

# have_sudo: на сервере есть sudo. Отдельной функцией, чтобы подменять в тестах.
have_sudo() { command -v sudo >/dev/null 2>&1; }

# run_as root|worker: начало команды в подсказках. На свежем Debian sudo часто нет: тогда root запускает сам,
# а от пользователя worker через runuser.
run_as() {
  if have_sudo; then
    if [ "$1" = root ]; then printf 'sudo '; else printf 'sudo -u worker '; fi
  elif [ "$1" != root ]; then
    printf 'runuser -u worker -- '
  fi
}

require_root() {
  [ "$(id -u)" -eq 0 ] || die_fix "Нужны права root." "Запустите так: curl -fsSL $SCRIPT_URL | sudo bash"
}

check_os() {
  local id version_id
  [ -r "$OS_RELEASE" ] || die_fix "не найден $OS_RELEASE: поддерживаются только Debian 12+ и Ubuntu 22.04+"
  # shellcheck source=/dev/null
  id=$(. "$OS_RELEASE" && echo "${ID:-}")
  # shellcheck source=/dev/null
  version_id=$(. "$OS_RELEASE" && echo "${VERSION_ID:-}")
  case "$id" in
    debian) version_at_least "$version_id" 12 || die_fix "нужен Debian 12 или новее, у вас ${version_id:-неизвестная версия}" ;;
    ubuntu) version_at_least "$version_id" 22.04 || die_fix "нужен Ubuntu 22.04 или новее, у вас ${version_id:-неизвестная версия}" ;;
    *) die_fix "поддерживаются только Debian 12+ и Ubuntu 22.04+, у вас: ${id:-неизвестная система}" ;;
  esac
}

# detect_arch печатает имя архитектуры в названии релиза.
detect_arch() {
  case "$(machine)" in
    x86_64 | amd64) echo amd64 ;;
    aarch64 | arm64) echo arm64 ;;
    *) die_fix "архитектура $(machine) не поддерживается, есть amd64 и arm64" ;;
  esac
}

# pkg_of ПРОГРАММА: пакет Debian и Ubuntu, в котором она лежит.
pkg_of() {
  case "$1" in
    ss) echo iproute2 ;;
    useradd) echo passwd ;;
    runuser) echo util-linux ;;
    systemctl) echo systemd ;;
    install | sort) echo coreutils ;;
    awk) echo mawk ;;
    *) echo "$1" ;;
  esac
}

# check_tools проверяет, что нужные программы есть. Сам ничего не доустанавливает, а называет пакеты.
check_tools() {
  local c p missing="" pkgs=""
  for c in curl openssl systemctl useradd runuser install sort awk ss; do
    command -v "$c" >/dev/null 2>&1 && continue
    missing="$missing $c"
    p=$(pkg_of "$c")
    case " $pkgs " in *" $p "*) ;; *) pkgs="$pkgs $p" ;; esac
  done
  [ -z "$missing" ] || die "не хватает программ:$missing" "Установите их (apt install$pkgs) и запустите снова"
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

# fetch АДРЕС ФАЙЛ [ЧТО СКАЗАТЬ ПРИ 404]: скачать. GitHub ответил 404: файла нет, связь тут ни при чём.
fetch() {
  local code
  code=$(curl -fsSL --proto '=https' --tlsv1.2 --retry 2 --max-time 300 -o "$2" -w '%{http_code}' "$1") && return 0
  case "$code" in
    *404) die_fix "${3:-нет файла $1}" "Список релизов: $REPO_URL/releases" ;;
  esac
  die "не скачался $1" "Проверьте, что сервер видит github.com, и запустите снова"
}

# latest_tag печатает тег последнего релиза по перенаправлению /latest. Скачивание идёт по этому тегу,
# поэтому выход нового релиза посреди установки не смешает файлы двух версий. После переименования репо
# GitHub сначала ведёт на /latest нового имени, поэтому идём по перенаправлениям до адреса с тегом.
latest_tag() {
  local url="$RELEASES_URL/latest" tag hop
  for hop in 1 2 3 4 5; do
    url=$(curl -sS -o /dev/null -w '%{redirect_url}' --proto '=https' --tlsv1.2 --max-time 30 "$url") ||
      die "не удалось узнать последний релиз" "Проверьте, что сервер видит github.com, и запустите снова"
    [ -n "$url" ] || break
    tag="${url##*/}"
    if printf '%s' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$'; then
      echo "$tag"
      return 0
    fi
  done
  die_fix "не удалось узнать версию последнего релиза (шагов: $hop)" "Укажите версию сами: ... | $(run_as root)bash -s -- --version v1.2.3"
}

# download_release DIR ARCH VERSION кладёт в DIR бинарник, SHA256SUMS и подпись.
download_release() {
  local dir="$1" arch="$2" version="$3" base
  base="$RELEASES_URL/download/$version"
  fetch "$base/SHA256SUMS" "$dir/SHA256SUMS" "релиза $version нет на GitHub"
  fetch "$base/SHA256SUMS.sig" "$dir/SHA256SUMS.sig"
  fetch "$base/worker-linux-$arch" "$dir/worker-linux-$arch"
}

# verify_ed25519 KEY MSG SIG: подпись Ed25519 сходится. Нужен OpenSSL 3 (-rawin), это проверяет check_openssl.
verify_ed25519() {
  openssl pkeyutl -verify -pubin -inkey "$1" -rawin -in "$2" -sigfile "$3" >/dev/null 2>&1
}

# openssl_version печатает вывод openssl version. Отдельной функцией, чтобы подменять в тестах.
openssl_version() { openssl version 2>/dev/null || true; }

# check_openssl: подпись релиза проверяется через OpenSSL 3. В OpenSSL 1.1.1 (Debian 11) проверки Ed25519 нет, а ставить
# без проверки подписи нельзя, поэтому такие системы не поддерживаются. Проверка идёт раньше всего остального.
check_openssl() {
  local v
  v=$(openssl_version)
  case "$v" in
    "OpenSSL "[3-9].* | "OpenSSL "[1-9][0-9].*) ;;
    "") die "не найден openssl. Нужен OpenSSL 3: Debian 12+ или Ubuntu 22.04+ (apt install openssl)" ;;
    *) die_fix "нужен OpenSSL 3 для проверки подписи релиза (Debian 12+, Ubuntu 22.04+), у вас: $v. Установка без проверки подписи не делается" ;;
  esac
}

# verify_release DIR ARCH VERSION: подпись списка сумм вшитым ключом, подписанная версия, сумма бинарника.
# Любая неудача: выход. Версия подписана вместе с суммами: старый подписанный релиз под новым тегом не пройдёт.
verify_release() {
  local dir="$1" arch="$2" version="$3" key want got signed
  case "$RELEASE_KEY" in
    *"BEGIN PUBLIC KEY"*) ;;
    *) die "в этом установщике нет ключа подписи релизов, установка остановлена" ;;
  esac
  key="$dir/release.pub"
  printf '%s\n' "$RELEASE_KEY" >"$key"
  verify_ed25519 "$key" "$dir/SHA256SUMS" "$dir/SHA256SUMS.sig" ||
    die "подпись релиза $version не сошлась, ставить его нельзя" "Запустите снова. Повторится: напишите нам, $REPO_URL/issues"
  signed=$(awk '$1 == "version" {print $2; exit}' "$dir/SHA256SUMS")
  [ "$signed" = "$version" ] || die "версия в подписи (${signed:-нет}) не совпадает с запрошенной ($version): релиз подменён или перепутан"
  want=$(awk -v n="worker-linux-$arch" '$2 == n {print $1}' "$dir/SHA256SUMS")
  [ -n "$want" ] || die "в подписанном списке нет worker-linux-$arch"
  got=$(sha256_of "$dir/worker-linux-$arch")
  [ "$want" = "$got" ] || die "сумма файла не совпала с подписанным списком" "Файл скачался с ошибкой: запустите снова"
  ok "релиз $version настоящий: подпись сошлась"
}

# check_not_downgrade ВЕРСИЯ РАЗРЕШЕНО: версию ниже установленной ставим только с --allow-downgrade.
installed_version() { "$BIN" version 2>/dev/null || true; }

check_not_downgrade() {
  local current
  current=$(installed_version)
  printf '%s' "$current" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || return 0
  if [ "$2" -ne 1 ] && ! version_at_least "$1" "$current"; then
    die_fix "версия $1 ниже установленной $current" "Если это нужно, добавьте --allow-downgrade"
  fi
}

# install_binary кладёт бинарник атомарным переименованием.
install_binary() {
  install -m 0755 -o root -g root "$1" "$BIN.new" && mv -f "$BIN.new" "$BIN"
}

# setup_user_dirs создаёт пользователя worker без оболочки и папки службы.
setup_user_dirs() {
  if ! id -u worker >/dev/null 2>&1; then
    useradd --system --user-group --no-create-home --home-dir "$DATA_DIR" --shell /usr/sbin/nologin worker
  fi
  install -d -o worker -g worker -m 0700 "$DATA_DIR"
  install -d -o root -g worker -m 0750 "$ETC_DIR"
}

# install_unit пишет службу. Текст совпадает с install/worker.service (это проверяет тест).
install_unit() {
  cat >"$UNIT_FILE" <<'UNIT'
[Unit]
Description=M32: бот продажи VPN поверх Remnawave
Documentation=https://github.com/32-Enterprise/M32-Bot-Remnawave
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=worker
Group=worker
WorkingDirectory=/var/lib/worker
# Токены и ключи лежат в /etc/worker/env (root:worker, 640). systemd читает файл до песочницы (systemd.exec: файлы
# EnvironmentFile читаются до изменений файловой системы), а сама служба папку /etc/worker не видит.
EnvironmentFile=/etc/worker/env
ExecStart=/usr/local/bin/worker
Restart=on-failure
RestartSec=3

# Песочница: если в боте найдут дыру, процесс не сможет писать вне своей папки, ставить программы и подняться до root.
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/var/lib/worker
InaccessiblePaths=/etc/worker
StateDirectory=worker
StateDirectoryMode=0700
ProtectHome=true
PrivateTmp=true
PrivateDevices=true
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectKernelLogs=true
ProtectControlGroups=true
ProtectClock=true
ProtectHostname=true
ProtectProc=invisible
RestrictNamespaces=true
RestrictRealtime=true
RestrictSUIDSGID=true
LockPersonality=true
MemoryDenyWriteExecute=true
RemoveIPC=true
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
SystemCallArchitectures=native
SystemCallFilter=@system-service
SystemCallFilter=~@privileged
SystemCallErrorNumber=EPERM
CapabilityBoundingSet=
AmbientCapabilities=
UMask=0077

[Install]
WantedBy=multi-user.target
UNIT
  chmod 0644 "$UNIT_FILE"
  systemctl daemon-reload
}

# ── вопросы ───────────────────────────────────────────────────────────────────────────────────────────────────
# try_input открывает терминал для вопросов на дескрипторе 3, если он есть. Итог в HAVE_TTY.
HAVE_TTY=0
try_input() {
  if { exec 3<"$TTY_IN"; } 2>/dev/null; then HAVE_TTY=1; fi
}

# open_input: то же, но без терминала установка останавливается.
open_input() {
  try_input
  [ "$HAVE_TTY" = 1 ] || die_fix "нет терминала, вопросы задать негде" \
    "Запустите установщик в терминале (при ssh добавьте -t) или дайте ответы файлом: ключ --answers"
}

# read_secret: строка без показа на экране. В терминале вместо символов точки, Backspace стирает.
read_secret() {
  local ch
  ANSWER=""
  if [ "$ANIM" != 1 ]; then
    IFS= read -r -s -u 3 ANSWER || die "ввод оборвался"
    echo >&2
    return 0
  fi
  while IFS= read -r -s -n 1 -d '' -u 3 ch; do
    case "$ch" in
      $'\n' | $'\r')
        echo >&2
        return 0
        ;;
      $'\177' | $'\b')
        if [ -n "$ANSWER" ]; then
          ANSWER="${ANSWER%?}"
          printf '\b \b' >&2
        fi
        ;;
      *)
        ANSWER+="$ch"
        printf '%s•%s' "$M" "$Z" >&2
        ;;
    esac
  done
  echo >&2
  die "ввод оборвался"
}

# read_answer ПОДСКАЗКА [secret] [ЧТО СКАЗАТЬ ПРИ ОБРЫВЕ]: ответ в переменной ANSWER без пробелов по краям.
# Секрет на экране не виден.
read_answer() {
  printf '  %s›%s %s' "$A" "$Z" "$1" >&2
  if [ -n "${2:-}" ]; then
    read_secret
  else
    if ! IFS= read -r -u 3 ANSWER; then
      echo >&2
      die "${3:-ввод оборвался}"
    fi
  fi
  ANSWER="${ANSWER//$'\r'/}"
  ANSWER="${ANSWER#"${ANSWER%%[![:space:]]*}"}"
  ANSWER="${ANSWER%"${ANSWER##*[![:space:]]}"}"
}

# question ЗАГОЛОВОК ПОДСКАЗКА...: заголовок вопроса с номером и подсказки под ним.
Q_N=0
Q_TOTAL=4
question() {
  local title="$1" l
  shift
  Q_N=$((Q_N + 1))
  printf '\n  %s %s%s%s\n' "$(badge "$Q_N/$Q_TOTAL")" "$B" "$title" "$Z"
  for l in "$@"; do hint "$l"; done
}

# tg_get_me ТОКЕН: имя бота, если Telegram принял токен. Не принял: код 1, сервер не видит Telegram: код 2.
# Токен идёт в curl через stdin, а не в аргументах (ps его не покажет).
tg_get_me() {
  local body name
  body=$(printf 'url = "%s/bot%s/getMe"\n' "$TG_API" "$1" | curl -s --max-time 15 -K -) || return 2
  case "$body" in *'"ok":true'*) ;; *) return 1 ;; esac
  name=$(printf '%s' "$body" | sed -n 's/.*"username":"\([^"]*\)".*/\1/p')
  case "$name" in *[!A-Za-z0-9_]*) return 1 ;; esac
  printf '%s' "$name"
}

# panel_status АДРЕС ТОКЕН [КУКА]: первой строкой код ответа панели на запрос версии (000, если панель не
# отвечает), второй версия Remnawave, если панель её назвала.
panel_status() {
  local out version
  out=$({
    printf 'url = "%s/api/system/metadata"\nheader = "Authorization: Bearer %s"\n' "$1" "$2"
    if [ -n "${3:-}" ]; then printf 'header = "Cookie: %s"\n' "$3"; fi
  } | curl -s -w '\n%{http_code}' --max-time 15 -K - 2>/dev/null) || true
  printf '%s\n' "${out##*$'\n'}"
  version=$(printf '%s' "$out" | grep -o '"version"[[:space:]]*:[[:space:]]*"[^"]*"' | head -n1 | sed 's/.*"\([^"]*\)"$/\1/' || true)
  case "$version" in *[!0-9A-Za-z.+-]*) version="" ;; esac
  printf '%s\n' "${version:0:24}"
}

# gate_cookie ВВОД: кука ворот панели из ссылки входа (https://panel/...?имя=значение) или из строки имя=значение.
# Печатает имя=значение. Не похоже ни на то, ни на другое: код 1.
gate_cookie() {
  local v="$1"
  case "$v" in
    *\?*) v="${v#*\?}" ;;
  esac
  v="${v%%&*}"
  v="${v%%#*}"
  printf '%s' "$v" | grep -Eq '^[A-Za-z0-9._~-]+=[A-Za-z0-9._~%+/:@-]+$' || return 1
  printf '%s' "$v"
}

# resolve_a ДОМЕН: IPv4-адреса из A-записи.
resolve_a() {
  getent ahostsv4 "$1" 2>/dev/null | awk '$2 == "STREAM" {print $1}' | sort -u || true
}

# server_ips: адреса этого сервера. Не нашлись среди интерфейсов (сервер за NAT): внешний адрес со стороннего сервиса.
server_ips() {
  if command -v ip >/dev/null 2>&1; then
    ip -4 -o addr show scope global | awk '{split($4, a, "/"); print a[1]}'
  else
    hostname -I | tr ' ' '\n' | grep -E '^[0-9.]+$' || true
  fi
}

external_ip() {
  curl -4 -fsS --max-time 10 https://api.ipify.org 2>/dev/null || true
}

# this_server_ip АДРЕС...: тот из адресов, что принадлежит этому серверу; ни один: пусто.
this_server_ip() {
  local ip mine
  mine=$(server_ips)
  for ip in "$@"; do
    if printf '%s\n' "$mine" | grep -Fxq "$ip"; then
      echo "$ip"
      return 0
    fi
  done
  mine=$(external_ip)
  for ip in "$@"; do
    if [ -n "$mine" ] && [ "$ip" = "$mine" ]; then
      echo "$ip"
      return 0
    fi
  done
}

check_bot_token() {
  local name="" rc=0
  if ! printf '%s' "$1" | grep -Eq '^[0-9]{5,}:[A-Za-z0-9_-]{20,}$'; then
    bad "Это не похоже на токен бота. Он выглядит как 123456789:AAH... и выдаётся в @BotFather."
    return 1
  fi
  spin_start "спрашиваю Telegram"
  name=$(tg_get_me "$1") || rc=$?
  spin_stop
  if [ "$rc" -eq 2 ]; then
    bad "Этот сервер не видит api.telegram.org, токен не проверить, и бот здесь работать не будет. Спросите хостера или возьмите другой сервер."
    return 1
  fi
  if [ "$rc" -ne 0 ] || [ -z "$name" ]; then
    bad "Токен не принят Telegram. Проверьте, что скопировали его целиком из @BotFather."
    return 1
  fi
  BOT_USERNAME="$name"
}

# check_password ПАРОЛЬ: годится ли пароль владельца. Предел тот же, что у worker admin password.
check_password() {
  [ "${#1}" -ge 10 ] || {
    bad "Короче 10 символов."
    return 1
  }
}

check_owner_id() {
  printf '%s' "$1" | grep -Eq '^[1-9][0-9]{0,14}$' || {
    bad "Telegram ID это число, например 123456789. Узнать его можно у бота @userinfobot."
    return 1
  }
}

# check_dns ДОМЕН: имя домена похоже на домен, а его A-запись смотрит на этот сервер. Найденный адрес в DOMAIN_IP.
check_dns() {
  local ips list=()
  DOMAIN_IP=""
  if ! printf '%s' "$1" | grep -Eq '^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{1,62}$'; then
    bad "Нужно имя домена без https:// и без слэшей, например bot.example.com."
    return 1
  fi
  spin_start "смотрю A-запись $1"
  ips=$(resolve_a "$1")
  if [ -n "$ips" ]; then
    mapfile -t list <<<"$ips"
    DOMAIN_IP=$(this_server_ip "${list[@]}")
  fi
  spin_stop
  if [ -z "$ips" ]; then
    bad "У домена $1 нет A-записи. Создайте её на адрес этого сервера и подождите, пока обновится DNS."
    return 1
  fi
  if [ -z "$DOMAIN_IP" ]; then
    bad "A-запись $1 смотрит на ${ips//$'\n'/, }, а это не адрес сервера. Поправьте запись и подождите DNS."
    return 1
  fi
}

# url_host АДРЕС печатает хост так же, как Go в u.Hostname(): без схемы, без userinfo (всё до последней @ в
# авторитете), без порта, без скобок IPv6. Авторитет кончается на первом /, ? или #.
url_host() {
  local rest="${1#*://}" host
  rest="${rest%%[/?#]*}"
  rest="${rest##*@}"
  case "$rest" in
    \[*) host="${rest#\[}"; host="${host%%\]*}" ;;
    *) host="${rest%%:*}" ;;
  esac
  printf '%s' "$host" | tr '[:upper:]' '[:lower:]'
}

# ipv4_octets АДРЕС: четыре числа 0-255 без ведущих нулей, по одному в строке. Не IPv4: код 1.
ipv4_octets() {
  local o
  printf '%s' "$1" | grep -Eq '^(0|[1-9][0-9]{0,2})(\.(0|[1-9][0-9]{0,2})){3}$' || return 1
  for o in ${1//./ }; do
    [ "$o" -le 255 ] || return 1
    echo "$o"
  done
}

# inside_host ХОСТ: этот сервер, своя сеть (10/8, 172.16/12, 192.168/16, 127/8, ::1, fc00::/7) или имя без точки.
# Туда ключ панели можно слать по http. IP проверяется точно: 10.example.com и 127.0.0.1.evil.com не внутренние.
inside_host() {
  local a b rest
  [ "$1" = localhost ] && return 0
  if rest=$(ipv4_octets "$1"); then
    { read -r a; read -r b; } <<<"$rest"
    case "$a" in 10 | 127) return 0 ;; esac
    [ "$a" -eq 192 ] && [ "$b" -eq 168 ] && return 0
    [ "$a" -eq 172 ] && [ "$b" -ge 16 ] && [ "$b" -le 31 ] && return 0
    return 1
  fi
  case "$1" in
    *:*)
      [ "$1" = "::1" ] && return 0
      printf '%s' "$1" | grep -Eqi '^f[cd][0-9a-f]{2}:[0-9a-f:]*$' && return 0
      return 1
      ;;
    *.*) return 1 ;;
    "") return 1 ;;
    *) return 0 ;;
  esac
}

# check_panel_url АДРЕС: полный адрес, а по http только панель на этом сервере или в своей сети.
check_panel_url() {
  if ! printf '%s' "$1" | grep -Eq '^https?://[^[:space:]"\\]+$'; then
    bad "Нужен полный адрес панели, например https://panel.example.com"
    return 1
  fi
  case "$1" in
    http://*) inside_host "$(url_host "$1")" || {
      bad "По http ключ панели шёл бы по сети открытым текстом. Для панели на другом сервере нужен https."
      return 1
    } ;;
  esac
}

# check_panel АДРЕС ТОКЕН: панель отвечает как Remnawave и принимает токен. Код ответа в PANEL_CODE (пусто, если до
# запроса не дошло), версия панели в PANEL_VERSION.
check_panel() {
  local url="$1" token="$2" res
  PANEL_VERSION=""
  check_panel_url "$url" || return 1
  if ! printf '%s' "$token" | grep -Eq '^[^[:space:]"\\]+$'; then
    bad "В токене панели не должно быть пробелов и кавычек."
    return 1
  fi
  spin_start "стучусь в панель"
  res=$(panel_status "$url" "$token" "${PANEL_COOKIE:-}")
  spin_stop
  PANEL_CODE="${res%%$'\n'*}"
  case "$res" in *$'\n'*) PANEL_VERSION="${res#*$'\n'}" ;; esac
  case "$PANEL_CODE" in
    200) ;;
    401 | 403)
      bad "Панель на месте, но токен не принят (код $PANEL_CODE). Нужен API-токен из панели."
      return 1
      ;;
    *)
      # Только имя: в адресе мог оказаться секрет из ссылки входа.
      bad "Панель $(url_host "$url") не отвечает как Remnawave (код $PANEL_CODE)."
      return 1
      ;;
  esac
}

# ask_panel спрашивает адрес и API-токен панели. Токен не принят: адрес верный, спрашивается только токен.
# Панель не ответила: возможно, она за воротами, тогда нужна ссылка входа или кука. Адрес, токен и кука из файла
# ответов пробуются первыми, не подошли: спрашиваются.
ask_panel() {
  local url="${ANS[PANEL_URL]:-}" token="${ANS[PANEL_TOKEN]:-}" cookie=""
  if given PANEL_COOKIE; then cookie="$PANEL_COOKIE"; fi
  while :; do
    if [ -n "$url" ]; then
      ANSWER="$url" url=""
    else
      read_answer "Адрес панели: "
    fi
    PANEL_URL="${ANSWER%/}"
    check_panel_url "$PANEL_URL" || continue
    while :; do
      if [ -n "$token" ]; then
        ANSWER="$token" token=""
      else
        read_answer "API-токен: " secret
      fi
      PANEL_TOKEN="$ANSWER"
      PANEL_COOKIE="$cookie" PANEL_CODE=""
      check_panel "$PANEL_URL" "$PANEL_TOKEN" && return 0
      case "$PANEL_CODE" in "" | 401 | 403) continue ;; esac
      break
    done
    # Ворота перед панелью (nginx пускает только с секретной кукой из ссылки входа) рвут соединение: код 000.
    [ "$PANEL_CODE" = 000 ] || continue
    hint "Если панель открывается только секретной ссылкой, вставьте эту ссылку или куку имя=значение."
    hint "Такой ссылки нет: нажмите Enter и введите адрес панели заново."
    read_answer "Ссылка входа: " secret
    [ -n "$ANSWER" ] || continue
    if ! PANEL_COOKIE=$(gate_cookie "$ANSWER"); then
      bad "Это не ссылка с секретом и не кука имя=значение."
      continue
    fi
    check_panel "$PANEL_URL" "$PANEL_TOKEN" && return 0
  done
}

# ports_note после ответа про домен говорит, как будет с https: Caddy сам или конфиг для вашего nginx.
ports_note() {
  [ "${SRV_PROBED:-0}" = 1 ] || return 0
  if [ -r "$CADDYFILE" ] && grep -Fxq "$DOMAIN {" "$CADDYFILE"; then
    ok "Caddy уже настроен для $DOMAIN"
  elif [ -n "$SRV_P80$SRV_P443" ]; then
    warn "порты заняты (80: ${SRV_P80:-свободен}, 443: ${SRV_P443:-свободен}): Caddy не ставлю, в конце дам конфиг nginx"
  elif [ "${SRV_CADDY:-0}" = 1 ]; then
    warn "на сервере уже стоит Caddy: конфиг для $DOMAIN добавите по подсказке в конце"
  else
    ok "порты 80 и 443 свободны: https настрою сам, программой Caddy"
  fi
}

# ask_all задаёт вопросы. Каждый ответ проверяется сразу, неверный спрашивается заново. Ответ, который уже дал файл
# (--answers), не спрашивается: его проверил check_answers. Ничего не пишет на диск.
ask_all() {
  local where key
  Q_N=0 Q_TOTAL=0
  for key in BOT_TOKEN OWNER_TG_ID DOMAIN; do given "$key" || Q_TOTAL=$((Q_TOTAL + 1)); done
  if ! given PANEL_URL || ! given PANEL_TOKEN; then Q_TOTAL=$((Q_TOTAL + 1)); fi

  if ! given BOT_TOKEN; then
    question "Токен бота" "Создайте бота в @BotFather командой /newbot и вставьте его токен." \
      "Ввод скрыт: вставьте токен и нажмите Enter."
    while :; do
      read_answer "Токен: " secret
      BOT_TOKEN="$ANSWER"
      check_bot_token "$BOT_TOKEN" && break
    done
  fi
  ok "Telegram знает этого бота: @$BOT_USERNAME"

  if ! given OWNER_TG_ID; then
    question "Ваш Telegram ID" "Этот аккаунт станет владельцем: ему придут уведомления и запросы на подтверждение." \
      "Свой ID покажет бот @userinfobot."
    while :; do
      read_answer "Telegram ID: "
      OWNER_ID="$ANSWER"
      check_owner_id "$OWNER_ID" && break
    done
  fi
  ok "владелец: $OWNER_ID"

  if ! given DOMAIN; then
    # За NAT у интерфейса внутренний адрес, а A-запись должна смотреть на внешний.
    where="${SRV_IP:-}"
    if [ -z "$where" ] || inside_host "$where"; then where=$(external_ip); fi
    question "Домен" "Адрес бота, кабинета и админки, например bot.example.com." \
      "A-запись домена должна смотреть на ${where:-адрес этого сервера}."
    while :; do
      read_answer "Домен: "
      DOMAIN="${ANSWER,,}"
      check_dns "$DOMAIN" && break
    done
  fi
  ok "$DOMAIN смотрит на этот сервер ($DOMAIN_IP)"
  ports_note

  if ! given PANEL_URL || ! given PANEL_TOKEN; then
    question "Панель Remnawave" "Адрес панели, например https://panel.example.com." \
      "API-токен создаётся в настройках панели. Ввод скрыт."
    ask_panel
  fi
  ok "Remnawave${PANEL_VERSION:+ $PANEL_VERSION} отвечает, токен принят"
  SECRET_KEY=$(openssl rand -base64 32)
}

# ── файл ответов ──────────────────────────────────────────────────────────────────────────────────────────────
# Ключи файла --answers: ответы на те же вопросы. Образец answers_example сверяет с этим списком тест.
ANSWERS_NEED=(BOT_TOKEN OWNER_TG_ID DOMAIN PANEL_URL PANEL_TOKEN)
ANSWERS_MAY=(PANEL_COOKIE ADMIN_PASSWORD)
ANSWERS_FILE=""
ANSWERS_BAD=()
declare -A ANS=()

# given КЛЮЧ: ответ есть в файле.
given() { [ -n "${ANS[$1]:-}" ]; }

answers_example() {
  cat <<EXAMPLE
# Ответы для установщика M32. Впишите значения после знака = и запустите на сервере:
#   curl -fsSL $SCRIPT_URL | sudo bash -s -- --answers worker.conf
# Строки с # это пояснения. Своё пояснение пишите отдельной строкой: после значения оно станет его частью.
# Здесь токены и пароль: никому не пересылайте файл, а после установки удалите его.

# Токен бота. Создайте бота в @BotFather командой /newbot, он пришлёт токен вида 123456789:AAH...
BOT_TOKEN=

# Ваш Telegram ID, число. Его покажет бот @userinfobot. Этот аккаунт станет владельцем.
OWNER_TG_ID=

# Домен для бота, кабинета и админки без https://, например bot.example.com. Его A-запись уже должна смотреть на этот сервер.
DOMAIN=

# Адрес панели Remnawave, например https://panel.example.com
PANEL_URL=

# API-токен панели, он создаётся в её настройках.
PANEL_TOKEN=

# Дальше по желанию, можно оставить пустым.

# Панель открывается только по секретной ссылке? Вставьте эту ссылку целиком.
PANEL_COOKIE=

# Пароль для входа в админку, не короче 10 символов. Пусто: зададите его после установки командой.
ADMIN_PASSWORD=
EXAMPLE
}

# answers_stop: в ANSWERS_BAD есть ошибки, установка останавливается одним списком. Значений в нём нет.
answers_stop() {
  [ "${#ANSWERS_BAD[@]}" -eq 0 ] ||
    die "в файле ответов есть ошибки" "Исправьте их в $ANSWERS_FILE:" "$(printf '%s\n' "${ANSWERS_BAD[@]}")"
}

# lock_answers: в файле токены и пароль, читать его должен только владелец.
lock_answers() {
  local mode
  mode=$(stat -c %a "$ANSWERS_FILE" 2>/dev/null || stat -f %Lp "$ANSWERS_FILE" 2>/dev/null || true)
  case "$mode" in '' | 0 | *00) return 0 ;; esac
  if chmod 600 "$ANSWERS_FILE" 2>/dev/null; then
    warn "$ANSWERS_FILE с токенами могли читать другие пользователи сервера. Закрыл: теперь его читает только владелец."
  else
    warn "$ANSWERS_FILE с токенами могут читать другие пользователи сервера. Закройте его: chmod 600 $ANSWERS_FILE"
  fi
}

# read_answers разбирает ANSWERS_FILE в ANS. Файл читается построчно и не исполняется. Ошибки называют номер строки,
# но не саму строку: в ней может быть токен.
read_answers() {
  local line key n=0
  local -A seen=()
  [ -f "$ANSWERS_FILE" ] && [ -r "$ANSWERS_FILE" ] ||
    die_fix "нет файла ответов $ANSWERS_FILE" "Образец: curl -fsSL $SCRIPT_URL | bash -s -- --answers-example > worker.conf"
  lock_answers
  while IFS= read -r line || [ -n "$line" ]; do
    n=$((n + 1))
    # Блокнот Windows ставит в начало файла метку UTF-8.
    [ "$n" -gt 1 ] || line="${line#$'\xef\xbb\xbf'}"
    line="${line#"${line%%[![:space:]]*}"}"
    case "$line" in '' | '#'*) continue ;; esac
    key="${line%%=*}"
    key="${key%"${key##*[![:space:]]}"}"
    case "$key" in '' | *[!A-Z_]*) key="" ;; esac
    if [ -z "$key" ] || [ "${line#*=}" = "$line" ]; then
      ANSWERS_BAD+=("строка $n: нужен вид КЛЮЧ=значение, ключ большими буквами")
    elif [[ " ${ANSWERS_NEED[*]} ${ANSWERS_MAY[*]} " != *" $key "* ]]; then
      ANSWERS_BAD+=("строка $n: неизвестный ключ $key, есть ${ANSWERS_NEED[*]} ${ANSWERS_MAY[*]}")
    elif [ -n "${seen[$key]:-}" ]; then
      ANSWERS_BAD+=("строка $n: $key уже есть в строке ${seen[$key]}")
    else
      seen[$key]=$n
      ANS[$key]=$(unquote "${line#*=}")
    fi
  done <"$ANSWERS_FILE"
  answers_stop
}

# file_check КЛЮЧ ПРОВЕРКА АРГУМЕНТЫ...: ответ из файла проходит проверку своего вопроса, отказ идёт в ANSWERS_BAD.
file_check() {
  local key="$1" rc=0
  shift
  BAD_QUIET=1
  "$@" || rc=$?
  BAD_QUIET=0
  [ "$rc" -eq 0 ] || ANSWERS_BAD+=("$key: $BAD_TEXT")
  return "$rc"
}

# check_answers проверяет все ответы из файла и собирает все отказы: исправлять по одному за запуск не придётся.
check_answers() {
  local n
  BOT_TOKEN="${ANS[BOT_TOKEN]:-}" OWNER_ID="${ANS[OWNER_TG_ID]:-}" DOMAIN="${ANS[DOMAIN]:-}"
  PANEL_URL="${ANS[PANEL_URL]:-}" PANEL_TOKEN="${ANS[PANEL_TOKEN]:-}" PANEL_COOKIE="" PANEL_CODE=""
  DOMAIN="${DOMAIN,,}" PANEL_URL="${PANEL_URL%/}"
  if given BOT_TOKEN; then file_check BOT_TOKEN check_bot_token "$BOT_TOKEN" || true; fi
  if given OWNER_TG_ID; then file_check OWNER_TG_ID check_owner_id "$OWNER_ID" || true; fi
  if given DOMAIN; then file_check DOMAIN check_dns "$DOMAIN" || true; fi
  if given ADMIN_PASSWORD; then file_check ADMIN_PASSWORD check_password "${ANS[ADMIN_PASSWORD]}" || true; fi
  n=${#ANSWERS_BAD[@]}
  if given PANEL_COOKIE && ! PANEL_COOKIE=$(gate_cookie "${ANS[PANEL_COOKIE]}"); then
    ANSWERS_BAD+=("PANEL_COOKIE: Это не ссылка с секретом и не кука имя=значение.")
  fi
  if given PANEL_URL; then file_check PANEL_URL check_panel_url "$PANEL_URL" || true; fi
  # К панели запрос идёт, когда годится всё, что для него нужно.
  if [ "${#ANSWERS_BAD[@]}" -gt "$n" ] || ! given PANEL_URL || ! given PANEL_TOKEN; then return 0; fi
  file_check PANEL_TOKEN check_panel "$PANEL_URL" "$PANEL_TOKEN" && return 0
  case "$PANEL_CODE" in
    '' | 401 | 403) ;;
    *)
      # Не ответила сама панель: дело в адресе, а не в токене.
      ANSWERS_BAD[n]="PANEL_URL: $BAD_TEXT"
      given PANEL_COOKIE || ANSWERS_BAD[n]+=" Если она открывается только по секретной ссылке, впишите эту ссылку в PANEL_COOKIE."
      ;;
  esac
}

# take_answers: настройки из файла ответов. Неверный ответ останавливает установку. Чего в файле нет, спросит ask_all,
# а без терминала это тоже остановка.
take_answers() {
  local key missing=()
  try_input
  check_answers
  for key in "${ANSWERS_NEED[@]}"; do given "$key" || missing+=("$key"); done
  if [ "$HAVE_TTY" != 1 ] && [ "${#missing[@]}" -gt 0 ]; then
    for key in "${missing[@]}"; do ANSWERS_BAD+=("$key: не заполнен"); done
  fi
  answers_stop
  if [ "${#missing[@]}" -gt 0 ]; then info "в файле ответов не хватает ${missing[*]}, спрошу только это"; fi
  ask_all
}

# show_key показывает ключ шифрования один раз: без него не открыть бэкапы и секреты в базе.
KEY_SHOWN=0
show_key() {
  KEY_SHOWN=1
  card "Ключ шифрования SECRET_KEY" "$W"
  cline "Сохраните его сейчас в менеджере паролей: без него не открыть бэкапы."
  cline "И больше установщик его не покажет: он лежит только в $ENV_FILE."
  cgap
  cline "    $B$A2$SECRET_KEY$Z"
  cgap
  cend
  # Оборвалось здесь: env ещё не записан, повторный запуск сделает новый ключ. Это надо сказать прямо.
  read_answer "Сохранили? Нажмите Enter, чтобы продолжить " "" \
    "ввод оборвался, этот ключ не сохранён: при повторном запуске будет новый"
}

# write_env пишет настройки службы. Файл создаётся закрытым (umask 077), потом root:worker 640 и подменяется целиком.
write_env() {
  (
    umask 077
    local tmp
    tmp=$(mktemp "$ETC_DIR/.env.XXXXXX")
    {
      printf 'BOT_TOKEN=%s\n' "$BOT_TOKEN"
      printf 'OWNER_TG_ID=%s\n' "$OWNER_ID"
      printf 'PUBLIC_URL=https://%s\n' "$DOMAIN"
      printf 'PANEL_URL=%s\n' "$PANEL_URL"
      printf 'PANEL_TOKEN=%s\n' "$PANEL_TOKEN"
      if [ -n "${PANEL_COOKIE:-}" ]; then printf 'PANEL_COOKIE=%s\n' "$PANEL_COOKIE"; fi
      printf 'SECRET_KEY=%s\n' "$SECRET_KEY"
      printf 'DB_PATH=%s/worker.db\n' "$DATA_DIR"
      printf 'HTTP_ADDR=%s\n' "$HTTP_ADDR"
      # Токен проверен у своего сервера Bot API (WORKER_TG_API): служба ходит туда же.
      if [ "$TG_API" != "$TG_API_MAIN" ]; then printf 'TELEGRAM_API_URL=%s\n' "$TG_API"; fi
    } >"$tmp"
    # Владелец root, группа worker читает: службе записывать в свои настройки нечего.
    chown root:worker "$tmp"
    chmod 640 "$tmp"
    mv -f "$tmp" "$ENV_FILE"
  )
}

# readable_lines: строки вывода worker для карточки остановки. worker пишет журнал в JSON: из него берутся сообщение
# и ошибка, иначе причина тонула бы в метке времени. Длина режется по символам (UTF-8 включён в начале), а не
# по байтам: кириллица не рвётся посреди буквы. Секреты worker в журнал не пишет.
readable_lines() {
  local l m e
  while IFS= read -r l; do
    case "$l" in
      "{"*)
        m=$(printf '%s' "$l" | sed -n 's/.*"msg":"\([^"]*\)".*/\1/p')
        e=$(printf '%s' "$l" | sed -n 's/.*"err":"\([^"]*\)".*/\1/p')
        if [ -n "$m" ]; then l="$m${e:+: $e}"; fi
        ;;
    esac
    printf '%s\n' "${l:0:160}"
  done
}

# service_tail: последние строки журнала службы для карточки остановки. Служба падает по кругу с одной ошибкой: строка
# печатается один раз.
service_tail() {
  journalctl -u worker -n 6 --no-pager -o cat 2>/dev/null | readable_lines | uniq || true
}

# env_value КЛЮЧ: значение из /etc/worker/env (файл не подключается как скрипт). Файла или ключа нет: пусто.
# Повтор ключа и кавычки читаются как в самой службе: действует последний, кавычки вокруг значения снимаются.
env_value() {
  local v
  [ -r "$ENV_FILE" ] || return 0
  v=$(sed -n "s/^$1=//p" "$ENV_FILE" | tail -n1)
  unquote "$v"
}

# unquote СТРОКА: без пробелов по краям и без пары кавычек вокруг.
unquote() {
  local v="${1//$'\r'/}"
  v="${v#"${v%%[![:space:]]*}"}"
  v="${v%"${v##*[![:space:]]}"}"
  case "$v" in \"*\" | \'*\') [ "${#v}" -lt 2 ] || v="${v:1:${#v}-2}" ;; esac
  printf '%s' "$v"
}

# service_addr: адрес, по которому служба отвечает на этом сервере. Главный HTTP_ADDR из настроек службы: владелец
# мог его сменить. Служба слушает на всех адресах (пусто, 0.0.0.0, [::]): 127.0.0.1.
service_addr() {
  local a host
  a=$(env_value HTTP_ADDR)
  a="${a:-$HTTP_ADDR}"
  host="${a%:*}"
  case "$host" in '' | 0.0.0.0 | '[::]') host=127.0.0.1 ;; esac
  printf '%s:%s' "$host" "${a##*:}"
}

# health_ok: служба ответила 200. Другой код (редирект на вход) это чужая программа на том же порту.
health_ok() {
  [ "$(curl -s --max-time 2 -o /dev/null -w '%{http_code}' "http://$(service_addr)/healthz" 2>/dev/null)" = 200 ]
}

# wait_health ждёт до 60 секунд, пока служба ответит два раза подряд.
wait_health() {
  local i ok=0
  for ((i = 0; i < 60; i++)); do
    if health_ok; then
      ok=$((ok + 1))
      [ "$ok" -ge 2 ] && return 0
    else
      ok=0
    fi
    sleep 1
  done
  return 1
}

# ── https ─────────────────────────────────────────────────────────────────────────────────────────────────────
# port_busy ПОРТ: порт уже слушает какая-то служба сервера.
port_busy() {
  ss -ltnH | awk '{print $4}' | grep -Eq "[:.]$1\$"
}

# port_owner ПОРТ: имя программы, которая слушает порт; «занят», если имя не видно; пусто, если порт свободен.
port_owner() {
  local line name
  line=$(ss -ltnpH 2>/dev/null | awk -v p="$1" '{n = split($4, a, ":"); if (a[n] == p) {print; exit}}' || true)
  [ -n "$line" ] || return 0
  name=$(printf '%s' "$line" | sed -n 's/.*users:(("\([^"]*\)".*/\1/p')
  case "$name" in '' | *[!A-Za-z0-9._-]*) name=занят ;; esac
  printf '%s' "$name"
}

# pick_port: порт для новой службы, 8080 или первый свободный за ним. Кто занял 8080, решать не надо: снаружи бота
# видно только через https.
pick_port() {
  local p who holder=""
  for ((p = 8080; p < 8100; p++)); do
    who=$(port_owner "$p")
    if [ -z "$who" ]; then
      HTTP_ADDR="127.0.0.1:$p"
      [ "$p" -eq 8080 ] || ok "порт 8080 уже занят$holder, бот займёт $p"
      return 0
    fi
    if [ "$p" -eq 8080 ] && [ "$who" != занят ]; then holder=" ($who)"; fi
  done
  die "порты с 8080 по 8099 заняты, боту негде работать" "Освободите любой из них. Кто их занял: ss -ltnp"
}

# check_port: адрес из настроек прошлой установки не занят чужой программой: иначе служба не запустится.
check_port() {
  local addr who
  addr=$(service_addr)
  who=$(port_owner "${addr##*:}")
  case "$who" in '' | worker) return 0 ;; esac
  [ "$who" != занят ] || who="другая программа"
  die "порт ${addr##*:} для бота занят: $who" \
    "Впишите в $ENV_FILE другой, например HTTP_ADDR=127.0.0.1:$((${addr##*:} + 1)), и запустите снова"
}

caddy_present() {
  command -v caddy >/dev/null 2>&1
}

# apt_get запускает apt-get и ждёт, пока система отпустит замок apt (на свежем сервере идёт автообновление).
# apt-get update замок списков сам не ждёт, поэтому повторяем только при занятом замке, до 10 минут.
apt_get() {
  local i err
  for i in $(seq 1 120); do
    if { err=$(DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=60 "$@" 2>&1 1>&4); } 4>&1; then
      return 0
    fi
    case "$err" in
      *"Could not get lock"* | *"Unable to lock"* | *"Unable to acquire the dpkg frontend lock"*)
        [ "$i" -gt 1 ] || warn "apt занят автообновлением системы, жду..."
        sleep 5
        ;;
      *)
        printf '%s\n' "$err" >&2
        return 1
        ;;
    esac
  done
  die "apt занят дольше 10 минут" "Дождитесь конца автообновления системы и запустите установщик снова"
}

CADDY_KEYRING=/usr/share/keyrings/caddy-stable-archive-keyring.gpg
CADDY_LIST=/etc/apt/sources.list.d/caddy-stable.list

# dearmor: ключ OpenPGP из текстового вида в двоичный, то же, что gpg --dearmor. apt читает .gpg только двоичным,
# а gpg на свежем Debian нет: тело ключа это base64 между пустой строкой после заголовка и строкой суммы =XXXX.
dearmor() {
  tr -d '\r' | sed -e '1,/^$/d' -e '/^=/,$d' -e '/^-----END/,$d' | base64 -d
}

# install_caddy ставит Caddy из официального репозитория проекта. Ошибки проверяет сам: идёт под крутилкой.
install_caddy() {
  { curl -fsSL --proto '=https' --tlsv1.2 https://dl.cloudsmith.io/public/caddy/stable/gpg.key | dearmor >"$CADDY_KEYRING"; } &&
    [ -s "$CADDY_KEYRING" ] ||
    die "не скачался ключ репозитория Caddy" "Проверьте, что сервер видит dl.cloudsmith.io, и запустите снова"
  curl -fsSL --proto '=https' --tlsv1.2 https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt -o "$CADDY_LIST" ||
    die "не скачался список пакетов Caddy" "Проверьте, что сервер видит dl.cloudsmith.io, и запустите снова"
  chmod 0644 "$CADDY_KEYRING" "$CADDY_LIST"
  apt_get update -qq || die "apt не обновил список пакетов" "Ошибка apt в журнале ниже: исправьте и запустите снова"
  apt_get install -y -qq caddy || die "apt не поставил Caddy" "Ошибка apt в журнале ниже: исправьте и запустите снова"
}

# caddy_config печатает Caddyfile для домена и адреса службы. Текст совпадает с install/Caddyfile.tmpl (это
# проверяет тест).
caddy_config() {
  sed -e "s/{{DOMAIN}}/$DOMAIN/g" -e "s/127\.0\.0\.1:8080/$(service_addr)/" <<'CADDY'
{{DOMAIN}} {
	encode zstd gzip
	reverse_proxy 127.0.0.1:8080 {
		header_up X-Real-IP {remote_host}
	}
}
CADDY
}

# nginx_config печатает кусок конфига nginx для домена.
nginx_config() {
  cat <<NGINX
server {
    listen 80;
    server_name $DOMAIN;
    # Бэкап для переезда из другого бота загружается в админке файлом до 512 МБ.
    client_max_body_size 512m;

    location / {
        proxy_pass http://$(service_addr);
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$remote_addr;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}
NGINX
}

# print_proxy_hint: на сервере уже есть свой веб-сервер. Ничего не меняем, печатаем готовый конфиг. Конфиг идёт
# без рейки карточки, чтобы его можно было скопировать целиком.
print_proxy_hint() {
  card "https настроите вы" "$W"
  cwrap "$1"
  cwrap "Caddy не ставлю и ваш веб-сервер не трогаю. Конфиг nginx ниже: положите его в /etc/nginx/conf.d/worker.conf, проверьте nginx -t, перечитайте конфиг и выпустите сертификат:"
  card_wrap "$A2" "  certbot --nginx -d $DOMAIN"
  cgap
  cnote "Другой прокси: направьте домен на http://$(service_addr) с X-Real-IP."
  cnote "Пока https для домена нет, Telegram не сможет присылать боту сообщения."
  cend
  printf '\n%s' "$A2"
  nginx_config
  printf '%s\n' "$Z"
}

# setup_https: свободны 80 и 443 и своего Caddy нет, ставим Caddy и пишем Caddyfile. Иначе только подсказка.
# Результат в HTTPS_DONE (1: Caddy настроен).
setup_https() {
  HTTPS_DONE=0
  # Прошлый запуск уже настроил Caddy для этого домена: не ставим второй раз и не печатаем подсказку про чужой Caddy.
  if [ -r "$CADDYFILE" ] && grep -Fxq "$DOMAIN {" "$CADDYFILE" && own_caddy; then
    HTTPS_DONE=1
    ok "Caddy уже настроен для $DOMAIN"
    return 0
  fi
  if port_busy 80 || port_busy 443; then
    print_proxy_hint "Порт 80 или 443 уже занят: скорее всего, панелью или nginx."
    return 0
  fi
  if caddy_present; then
    print_proxy_hint "На сервере уже стоит Caddy."
    return 0
  fi
  task "ставлю Caddy из официального репозитория|Caddy поставлен из официального репозитория" install_caddy || die "Caddy не поставился"
  caddy_config >"$CADDYFILE"
  chmod 0644 "$CADDYFILE"
  systemctl enable caddy >/dev/null 2>&1 || true
  systemctl restart caddy || die "Caddy не запустился" "Причина в journalctl -u caddy -n 50"
  HTTPS_DONE=1
  ok "Caddy настроен для $DOMAIN, сертификат он выпустит сам"
}

# ── вход в админку ────────────────────────────────────────────────────────────────────────────────────────────
# worker_cmd КОМАНДА...: команда установленного бинарника от пользователя службы и с её настройками.
worker_cmd() { runuser -u worker -- env WORKER_ENV_FILE="$ENV_FILE" "$BIN" "$@"; }

# save_password ПАРОЛЬ: передаёт его команде worker от пользователя службы двумя строками на вход (printf встроенный:
# пароля нет в списке процессов). Подсказки команды скрыты, ошибки видны.
save_password() { printf '%s\n%s\n' "$1" "$1" | worker_cmd admin password >/dev/null; }

# set_owner_password спрашивает пароль владельца. Короткий или не совпал: ещё попытка, всего три. Откуда пароль,
# помнит PASSWORD_FROM: now (спросили), answers (файл ответов), пусто (сейчас не задан). Это нужно итогу.
PASSWORD_FROM=""
set_owner_password() {
  local i pw
  card "Пароль владельца"
  cline "С ним и кодом из Telegram вы входите в админку."
  cline "Не короче 10 символов, ввод скрыт."
  cend
  for i in 1 2 3; do
    printf '  %s›%s Пароль: ' "$A" "$Z" >&2
    read_secret
    pw="${ANSWER//$'\r'/}"
    printf '  %s›%s Ещё раз: ' "$A" "$Z" >&2
    read_secret
    if ! check_password "$pw"; then
      :
    elif [ "$pw" != "${ANSWER//$'\r'/}" ]; then
      bad "Пароли не совпали."
    elif save_password "$pw"; then
      PASSWORD_FROM=now
      ok "Пароль владельца задан"
      return 0
    fi
    [ "$i" -eq 3 ] || warn "Пароль не задан, попробуйте ещё раз."
  done
  warn "Пароль не задан. Позже: $(run_as worker)worker admin password"
}

# admin_link печатает ссылку на админку: без неё адрес админки отвечает 404, ворота прячут её от сканеров.
# Команда работает без сети и без бота. Не вышло: код 1.
admin_link() {
  local out
  out=$(worker_cmd admin link 2>/dev/null) || return 1
  printf '%s\n' "$out" | grep -Eo 'https?://[^[:space:]]+' | head -n1 || true
}

# ── заставка и паспорт сервера ────────────────────────────────────────────────────────────────────────────────
LOGO=(
  "███╗   ███╗ ██████╗ ██████╗ "
  "████╗ ████║ ╚════██╗╚════██╗"
  "██╔████╔██║  █████╔╝ █████╔╝"
  "██║╚██╔╝██║  ╚═══██╗██╔═══╝ "
  "██║ ╚═╝ ██║ ██████╔╝███████╗"
  "╚═╝     ╚═╝ ╚═════╝ ╚══════╝"
)

# logo_line СТРОКА: заливка градиентом проекта (зелёный, мята, золото), тень тёмно-зелёным #1f6b5b.
logo_line() {
  local s="$1" n=${#1} i ch t r g b out=""
  if [ "$UI_LVL" != rgb ] || [ "$n" -ne 28 ]; then
    printf '%s%s%s' "$A" "$s" "$Z"
    return 0
  fi
  for ((i = 0; i < n; i++)); do
    ch="${s:i:1}"
    case "$ch" in
      " ") out+=" " ;;
      "█")
        t=$((i * 1000 / (n - 1)))
        if [ "$t" -le 550 ]; then
          r=$((95 + 96 * t / 550)) g=$((184 + 54 * t / 550)) b=$((154 + 65 * t / 550))
        else
          t=$((t - 550))
          r=$((191 + 40 * t / 450)) g=$((238 - 38 * t / 450)) b=$((219 - 100 * t / 450))
        fi
        out+=$'\e[38;2;'"$r;$g;${b}m$ch"
        ;;
      *) out+=$'\e[38;2;31;107;91m'"$ch" ;;
    esac
  done
  printf '%s%s' "$out" "$Z"
}

# splash: крупное M32 с подписью справа. Без цвета одна строка: в журнале заставка не нужна.
splash() {
  local i side
  if [ "$UI_LVL" = off ]; then
    printf '\nM32 · установщик бота продажи VPN-подписок для Remnawave\n%s\n' "$REPO_URL"
    return 0
  fi
  side=("" "$(badge M32)  ${M}для Remnawave$Z" "${B}Бот продажи VPN-подписок$Z"
    "${M}Telegram · кабинет · админка$Z" "" "${G}установщик$Z")
  printf '\n'
  for i in 0 1 2 3 4 5; do
    if [ "$UI_W" -ge 66 ]; then
      printf '  %s     %s\n' "$(logo_line "${LOGO[i]}")" "${side[i]}"
    else
      printf '  %s\n' "$(logo_line "${LOGO[i]}")"
    fi
    pause 0.04
  done
  [ "$UI_W" -ge 66 ] || printf '\n  %s  %sБот продажи VPN-подписок%s\n' "$(badge M32)" "$B" "$Z"
  printf '\n  %s%s%s\n' "$M" "$REPO_URL" "$Z"
}

# srv_probe собирает паспорт сервера в SRV_*. Только читает, сеть не трогает.
srv_probe() {
  SRV_HOST=$(hostname 2>/dev/null || echo '?')
  # shellcheck source=/dev/null
  SRV_OS=$( (. "$OS_RELEASE" 2>/dev/null && printf '%s' "${PRETTY_NAME:-}") || true)
  SRV_ARCH=$(machine 2>/dev/null || true)
  SRV_CPU=$(nproc 2>/dev/null || echo '?')
  SRV_RAM=$(awk '/^MemTotal:/ {printf "%.1f", $2 / 1048576}' /proc/meminfo 2>/dev/null || true)
  SRV_DISK=$(df -Pk / 2>/dev/null | awk 'NR == 2 {printf "%.0f", $4 / 1048576}' || true)
  SRV_IP=$(server_ips 2>/dev/null | head -n1 || true)
  SRV_P80=$(port_owner 80)
  SRV_P443=$(port_owner 443)
  SRV_CADDY=0
  if caddy_present; then SRV_CADDY=1; fi
  SRV_PROBED=1
}

# m32_complete: установка дошла до конца, и бинарник со службой на месте. Метка есть, а бинарник или службу удалили
# (раздел «Удаление» в docs/install.md): повторный запуск ставит их заново с прежними настройками.
m32_complete() { [ -e "$DONE_FILE" ] && [ -x "$BIN" ] && [ -e "$UNIT_FILE" ]; }

# m32_state: что уже стоит на этом сервере.
m32_state() {
  if m32_complete; then
    printf '%sустановлен%s %s' "$A2" "$Z" "$(installed_version)"
  elif [ -e "$DONE_FILE" ] && [ -e "$ENV_FILE" ]; then
    printf '%sустановлен не полностью%s: нет бинарника или службы' "$W" "$Z"
  elif [ -e "$ENV_FILE" ]; then
    printf '%sустановка не закончена%s: продолжу с места сбоя' "$W" "$Z"
  else
    printf '%sне установлен%s' "$M" "$Z"
  fi
}

# own_caddy: Caddy на этом сервере настроил прошлый запуск установщика, в Caddyfile прокси на службу.
own_caddy() { [ -r "$CADDYFILE" ] && grep -Fq "reverse_proxy $(service_addr) " "$CADDYFILE"; }

# port_label ВЛАДЕЛЕЦ: кто слушает порт, с цветом. Свободный порт и свой Caddy спокойным цветом, чужое предупреждением.
port_label() {
  case "$1" in
    "") printf '%sсвободен%s' "$A2" "$Z" ;;
    caddy) if own_caddy; then printf '%scaddy (наш)%s' "$A2" "$Z"; else printf '%scaddy%s' "$W" "$Z"; fi ;;
    *) printf '%s%s%s' "$W" "$1" "$Z" ;;
  esac
}

passport() {
  local ports
  if [ -z "$SRV_P80$SRV_P443" ]; then
    ports="80 и 443 ${A2}свободны$Z"
  elif [ "$SRV_P80" = "$SRV_P443" ]; then
    ports="80 и 443: $(port_label "$SRV_P80")"
  else
    ports="80: $(port_label "$SRV_P80"), 443: $(port_label "$SRV_P443")"
  fi
  card "Сервер"
  crow "имя" "$SRV_HOST ${M}·$Z ${SRV_OS:-Linux}"
  crow "железо" "${SRV_ARCH:-?} ${M}·$Z ядер ${SRV_CPU} ${M}·$Z RAM ${SRV_RAM:-?} ГБ ${M}·$Z диск свободно ${SRV_DISK:-?} ГБ"
  crow "адрес" "${SRV_IP:-не определился}"
  crow "порты" "$ports"
  crow "M32" "$(m32_state)"
  cend
}

# key_rows: ключи установщика строками карточки, для справки и для ошибки в ключах.
key_rows() {
  crow "--answers ФАЙЛ" "ответы из файла, без вопросов" 19
  crow "--answers-example" "напечатать образец такого файла" 19
  crow "--version v1.2.3" "поставить эту версию вместо последней" 19
  crow "--update-binary" "только заменить бинарник установленного M32" 19
  crow "--allow-downgrade" "разрешить откат версии (с --update-binary)" 19
  crow "--no-anim" "без анимации и цвета: чистый текст для журнала" 19
  crow "-h, --help" "эта справка" 19
}

usage() {
  splash
  # Команда вне карточки: она длиннее строки, а скопировать её надо целиком.
  printf '\n  %sЗапуск от root:%s\n  %scurl -fsSL %s | %sbash%s\n' "$M" "$Z" "$A2" "$SCRIPT_URL" "$(run_as root)" "$Z"
  card "Ключи"
  cnote "После bash -s --, например: ... | $(run_as root)bash -s -- --version v1.2.3"
  cgap
  key_rows
  cend
  printf '\n'
}

# ── итог ──────────────────────────────────────────────────────────────────────────────────────────────────────
# todo ТЕКСТ: следующий шаг итога с номером. todo_link СТРОКА: ссылка или команда под ним, целиком в одну строку, чтобы
# её можно было скопировать. todo_note ТЕКСТ: пояснение под ним.
TODO_N=0
todo() {
  TODO_N=$((TODO_N + 1))
  card_wrap "" "$A$TODO_N.$Z $*" 3
}
todo_link() { cline "   $A2$*$Z"; }
todo_note() { card_wrap "$M" "   $*" 0; }

# finale: полоса итога, что делать дальше по шагам и команды, которые пригодятся.
finale() {
  local took password
  took=$(fmt_dur $((SECONDS - T0)))
  TODO_N=0
  if [ "${HTTPS_DONE:-0}" -eq 1 ]; then
    banner "✓  M32 РАБОТАЕТ   ·   $took"
  else
    banner "!  M32 РАБОТАЕТ, ОСТАЛСЯ HTTPS   ·   $took" w
  fi

  card "Что дальше"
  [ "${HTTPS_DONE:-0}" -eq 1 ] || todo "Настройте https по подсказке выше: без него бот не отвечает, а ссылки ниже не открываются."
  todo "Откройте своего бота и нажмите «Старт», иначе он не сможет прислать вам запрос на вход:"
  if [ -n "${BOT_USERNAME:-}" ]; then
    todo_link "https://t.me/$BOT_USERNAME"
  else
    todo_note "бот тот, чей токен вы вписали"
  fi
  if [ -n "${ADMIN_URL:-}" ]; then
    todo "Откройте админку. Ссылка секретная, никому её не пересылайте:"
    todo_link "$ADMIN_URL"
    [ "${HTTPS_DONE:-0}" -ne 1 ] || todo_note "Не открылась сразу: подождите минуту, выпускается сертификат."
  else
    todo "Откройте админку. Ссылку на неё покажет команда или /admin в боте:"
    todo_link "$(run_as worker)worker admin link"
  fi
  case "$PASSWORD_FROM" in
    now) password="пароль, который вы сейчас задали" ;;
    answers) password="пароль из файла ответов" ;;
    *) password="пароль владельца" ;;
  esac
  todo "Войдите: Telegram ID $(env_value OWNER_TG_ID) и $password. Потом нажмите кнопку с кодом, которую пришлёт бот."
  if [ -z "$PASSWORD_FROM" ]; then
    todo_note "Пароля нет или забыли его: задайте новый командой"
    todo_link "$(run_as worker)worker admin password"
  fi
  todo "Пройдите первую настройку, она откроется сама: название, тариф, касса, поддержка, проверка. После неё бот продаёт."
  if [ -n "$ANSWERS_FILE" ]; then
    if [ "$KEY_SHOWN" != 1 ]; then
      todo "Сохраните ключ шифрования в менеджере паролей: без него не открыть бэкапы. Его покажет команда:"
      todo_link "$(run_as root)grep SECRET_KEY $ENV_FILE"
    fi
    if [ -e "$ANSWERS_FILE" ]; then
      todo "Удалите файл ответов: в нём токены и пароль, а настройки уже записаны."
      todo_link "$(run_as root)rm $ANSWERS_FILE"
    fi
  fi
  cend

  card "Пригодится" "$M"
  crow "кабинет" "https://$DOMAIN/app  ${M}сюда заходят абоненты$Z" 15
  crow "обновить" "${A2}$(run_as root)worker update$Z  ${M}сначала бэкап, при сбое вернёт прежнюю версию$Z" 15
  crow "ссылка админки" "$(run_as worker)worker admin link" 15
  crow "новый пароль" "$(run_as worker)worker admin password" 15
  crow "бэкап сейчас" "$(run_as worker)worker backup" 15
  crow "бэкапы" "$DATA_DIR/backups  ${M}новый каждые сутки, копируйте на другой сервер$Z" 15
  crow "журнал" "journalctl -u worker -f" 15
  crow "документация" "$DOCS_URL" 15
  cend
  printf '\n'
}

# already_installed: установка уже закончена, повторно ничего не ставим.
already_installed() {
  card "M32 уже установлен"
  crow "версия" "$(installed_version)" 15
  crow "обновить" "${A2}$(run_as root)worker update$Z  ${M}сначала бэкап, при сбое вернёт прежнюю версию$Z" 15
  crow "ссылка админки" "$(run_as worker)worker admin link" 15
  cend
  printf '\n'
}

main() {
  local version="" update_only=0 allow_downgrade=0 resume=0 show_help=0 arch
  ANSWERS_FILE=""
  # tmp не local: ловушка EXIT срабатывает уже после выхода из main
  while [ $# -gt 0 ]; do
    case "$1" in
      --version)
        [ $# -ge 2 ] || die_args "после --version нужна версия, например v1.2.3"
        version="$2"
        shift 2
        ;;
      --answers)
        case "${2:-}" in '' | -*) die_args "после --answers нужен файл, например worker.conf" ;; esac
        ANSWERS_FILE="$2"
        shift 2
        ;;
      --answers-example)
        answers_example
        exit 0
        ;;
      --update-binary)
        update_only=1
        shift
        ;;
      --allow-downgrade)
        allow_downgrade=1
        shift
        ;;
      --no-anim)
        ANIM=0
        shift
        ;;
      -h | --help)
        show_help=1
        shift
        ;;
      *) die_args "неизвестный ключ $1" ;;
    esac
  done
  if [ -n "$version" ]; then
    printf '%s' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || die_args "версия задаётся как v1.2.3"
  fi
  if [ -n "$ANSWERS_FILE" ] && [ "$update_only" -eq 1 ]; then
    die_args "--answers нужен для установки, а --update-binary настройки не трогает: оставьте один ключ"
  fi
  ui_init
  if [ "$show_help" -eq 1 ]; then
    usage
    exit 0
  fi

  T0=$SECONDS
  exec 7>&2 8>&1
  DIE_FD=7 OUT_FD=8
  tmp=$(mktemp -d)
  DIE_MARK="$tmp/.died"
  LOG="$tmp/install.log"
  trap on_exit EXIT
  trap on_int INT TERM HUP

  splash
  srv_probe
  passport
  if [ "$update_only" -eq 1 ]; then steps 3; else steps 6; fi

  step "Проверка сервера"
  check_openssl
  require_root
  check_os
  check_tools
  arch=$(detect_arch)
  # Коротко, без пояснений: на Debian с длинным PRETTY_NAME строка должна помещаться в 80 колонок.
  ok "${SRV_OS:-Linux} · $arch · $(openssl_version | awk '{print $1, $2}')"

  if [ -e "$ENV_FILE" ] && [ "$update_only" -eq 0 ]; then
    if m32_complete; then
      already_installed
      exit 0
    fi
    resume=1
    if [ -e "$DONE_FILE" ]; then
      warn "M32 был установлен, но нет бинарника или службы. Ставлю их заново с прежними настройками: вопросы не задаются, SECRET_KEY не меняется."
      # Настройки и пароль уже есть, а файл мог устареть.
      ANSWERS_FILE=""
    else
      warn "Прошлая установка не закончена. Продолжаю с места сбоя: вопросы заново не задаются, SECRET_KEY не меняется."
    fi
  fi

  # Файл разбирается до скачивания релиза. При продолжении настройки уже записаны, из него нужен только пароль: файл
  # могли успеть удалить.
  if [ -n "$ANSWERS_FILE" ] && { [ "$resume" -eq 0 ] || [ -e "$ANSWERS_FILE" ]; }; then read_answers; fi

  step "Релиз"
  if [ -z "$version" ]; then
    spin_start "узнаю последнюю версию"
    version=$(latest_tag)
    spin_stop
  fi
  task "скачиваю $version для $arch|скачан $version для $arch" download_release "$tmp" "$arch" "$version"
  verify_release "$tmp" "$arch" "$version"

  if [ "$update_only" -eq 1 ]; then
    replace_binary "$version" "$tmp/worker-linux-$arch" "$allow_downgrade"
    return 0
  fi

  run_install "$resume" "$tmp/worker-linux-$arch"
}

# SCHEMA_NEWER: так бинарник говорит, что база новее его и он её не откроет (store.ErrSchemaNewer, сверяет тест).
SCHEMA_NEWER="база создана более новой версией worker"

# backup_db: бэкап базы перед заменой бинарника, так же как перед worker update: установленный бинарник командой
# backup от пользователя worker. Путь к бэкапу в BACKUP_PATH. В бинарнике нет такой команды или база новее его:
# замена без бэкапа с предупреждением. Бэкап не удался по другой причине: остановка, бинарник не тронут.
BACKUP_PATH=""
backup_db() {
  local out
  spin_start "делаю бэкап базы"
  if out=$(worker_cmd backup 2>&1); then
    spin_stop
    case "$out" in *"Бэкап готов: "*) BACKUP_PATH="${out##*Бэкап готов: }" ;; esac
    ok "бэкап базы готов${BACKUP_PATH:+: $BACKUP_PATH}"
    return 0
  fi
  spin_stop
  case "$out" in
    *"неизвестная команда"*)
      warn "в установленной версии нет команды backup: заменяю без бэкапа"
      return 0
      ;;
    *"$SCHEMA_NEWER"*)
      warn "установленная версия старше базы, не открывает её и бэкап сделать не может: заменяю без бэкапа"
      return 0
      ;;
  esac
  die "бэкап базы не сделан, бинарник не заменён" "Причина ниже. Бэкап вручную: $(run_as worker)worker backup" \
    "$(printf '%s\n' "$out" | tail -n 6 | readable_lines)"
}

# replace_binary ВЕРСИЯ БИНАРНИК РАЗРЕШЁН_ОТКАТ: --update-binary. Сначала бэкап базы, как перед worker update.
# Итог только после ответа службы: при Restart=on-failure systemctl restart успешен, даже если новый бинарник сразу
# падает. Служба не ответила: возвращается прежний бинарник.
replace_binary() {
  step "Замена бинарника"
  [ -x "$BIN" ] || die_fix "M32 не установлен: $BIN не найден" "Для новой установки запустите установщик без --update-binary"
  check_not_downgrade "$1" "$3"
  backup_db
  cp -p "$BIN" "$BIN.old" || die "копия прежней версии не сделана, ничего не заменено" "Проверьте, есть ли место на диске: df -h"
  STAGE=update
  # Дальше Ctrl-C и обрыв ssh не останавливают: иначе на сервере осталась бы непроверенная версия без отката.
  trap '' INT TERM HUP PIPE
  if install_binary "$2" && systemctl restart worker; then
    task "жду ответа службы|служба отвечает" wait_up || true
  fi
  [ "$SERVICE_UP" = 1 ] || roll_back "$1" "$(service_tail)" || true
  rm -f "$BIN.old"
  banner "✓  БИНАРНИК ЗАМЕНЁН   ·   $1"
  card "Дальше"
  if [ -n "$BACKUP_PATH" ]; then crow "бэкап базы" "$BACKUP_PATH" 15; fi
  crow "ссылка админки" "$(run_as worker)worker admin link" 15
  crow "журнал" "journalctl -u worker -f" 15
  cend
  printf '\n'
}

# wait_up: wait_health с итогом в SERVICE_UP. Код возврата task не годится: оборвался терминал, строка итога не
# напечаталась, и живая версия сошла бы за упавшую.
SERVICE_UP=0
wait_up() {
  SERVICE_UP=0
  wait_health || return 1
  SERVICE_UP=1
}

# roll_back ВЕРСИЯ ЖУРНАЛ: новая версия не поднялась, на место встаёт прежняя, установка останавливается. Новая могла
# успеть поменять схему базы, и прежняя такую не откроет: тогда база возвращается из бэкапа, сделанного перед заменой.
roll_back() {
  local out why="Почему не заработала, видно из её журнала ниже"
  case "$2" in *"$SCHEMA_NEWER"*) why="База уже новее этой версии. Как вернуться вместе с базой: $DOCS_URL, раздел «Откат»" ;; esac
  warn "$1 не отвечает, возвращаю прежнюю версию"
  systemctl stop worker || true
  mv -f "$BIN.old" "$BIN" || die "$1 не заработала, а прежняя версия не вернулась на место" "Верните её сами: mv $BIN.old $BIN && systemctl restart worker" "$2"
  if [ -n "$BACKUP_PATH" ]; then
    out=$(worker_cmd backup 2>&1) || true
    case "$out" in
      *"$SCHEMA_NEWER"*)
        out=$(worker_cmd restore "$BACKUP_PATH" 2>&1) ||
          die "$1 не заработала и успела поменять базу, а вернуть базу из бэкапа не вышло" \
            "Верните её сами: $(run_as worker)worker restore $BACKUP_PATH, потом $(run_as root)systemctl start worker" \
            "$(printf '%s\n' "$out" | tail -n 6 | readable_lines)"
        warn "новая версия успела поменять базу. $out"
        warn "оплаты и покупки за время замены остались в отложенной базе: сверьте оплаты в кассах"
        ;;
    esac
  fi
  systemctl start worker || true
  task "жду ответа прежней версии|прежняя версия отвечает" wait_up || true
  if [ "$SERVICE_UP" = 1 ]; then
    STAGE=back
    die "$1 не заработала, вернул прежнюю версию" "$why" "$2"
  fi
  die "$1 не заработала, вернул прежнюю версию, но она тоже не отвечает" "Причина в journalctl -u worker -n 50" "$(service_tail)"
}

# run_install RESUME БИНАРНИК: вопросы, установка, запуск, https. RESUME=1: настройки уже записаны прошлым запуском,
# вопросы не задаются и SECRET_KEY не трогается, остальные шаги выполняются заново (все они повторяемы).
run_install() {
  local resume="$1" binary="$2" url
  step "Настройка"
  if [ "$resume" -eq 1 ]; then
    try_input
    url=$(env_value PUBLIC_URL)
    DOMAIN="${url#https://}"
    BOT_USERNAME=$(tg_get_me "$(env_value BOT_TOKEN)" 2>/dev/null || true)
    ok "настройки из прошлого запуска: $ENV_FILE, домен $DOMAIN"
    check_port
  else
    # Вопросы идут до установки: оборвали на любом, на сервере ничего не изменено.
    if [ -n "$ANSWERS_FILE" ]; then
      take_answers
    else
      open_input
      ask_all
    fi
    pick_port
    # Никого не спрашивали: за экраном может никого не быть, а вывод попасть в журнал. Где ключ, скажет итог.
    if [ -z "$ANSWERS_FILE" ] || [ "$Q_TOTAL" -gt 0 ]; then show_key; fi
  fi

  step "Установка"
  STAGE=install
  # Метка конца прошлой установки снимается до первых изменений: оборвётся посередине, и следующий запуск продолжит,
  # а не скажет «M32 уже установлен».
  rm -f "$DONE_FILE"
  install_binary "$binary"
  setup_user_dirs
  install_unit
  [ "$resume" -eq 1 ] || write_env
  ok "программа и служба worker на месте, настройки в $ENV_FILE"
  # restart, а не enable --now: служба могла остаться с прошлого запуска и работать на прежних настройках.
  { systemctl enable worker && systemctl restart worker; } >/dev/null 2>&1 ||
    die "служба не запустилась" "Причина в journalctl -u worker -n 50" "$(service_tail)"
  task "жду ответа службы|служба отвечает" wait_health ||
    die "служба не ответила за 60 секунд" "Причина в journalctl -u worker -n 50" "$(service_tail)"

  step "https"
  setup_https

  step "Вход в админку"
  if given ADMIN_PASSWORD; then
    if save_password "${ANS[ADMIN_PASSWORD]}"; then
      PASSWORD_FROM=answers
      ok "Пароль владельца задан"
    else
      warn "Пароль не задан. Позже: $(run_as worker)worker admin password"
    fi
  elif [ "$resume" -eq 1 ]; then
    if [ "$HAVE_TTY" = 1 ]; then
      read_answer "Задать пароль владельца для админки сейчас? [д/Н] "
      case "$ANSWER" in [yYдД]*) set_owner_password ;; esac
    fi
  elif [ -n "$ANSWERS_FILE" ] && [ "$HAVE_TTY" != 1 ]; then
    warn "Пароля владельца в файле ответов нет. Задайте его: $(run_as worker)worker admin password"
  else
    set_owner_password
  fi
  : >"$DONE_FILE"
  ADMIN_URL=$(admin_link) || ADMIN_URL=""
  finale
}

# WORKER_INSTALL_SOURCE_ONLY нужен тестам: подключить функции и ничего не запускать.
if [ -z "${WORKER_INSTALL_SOURCE_ONLY:-}" ]; then
  main "$@"
fi
