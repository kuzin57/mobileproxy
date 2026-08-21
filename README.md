# mobileproxy

Мобильное приложение на Go: поднимает **SOCKS5 на localhost** и отправляет трафик на **VLESS**-сервер по ссылке `vless://...`.

Один код собирается в приложение для **iOS**, **Android** и десктопа (Fyne + [Xray-core](https://github.com/XTLS/Xray-core)).

## Как это работает

1. Вставляете share-ссылку вида `vless://uuid@host:port?...`.
2. Приложение слушает `127.0.0.1:<порт>` (по умолчанию `10808`).
3. Любой клиент с поддержкой SOCKS5 (Telegram, браузер, другой софт) ходит в этот порт, а ядро Xray туннелирует соединение на VLESS.

Это **не системный VPN**. Трафик всего телефона сам не перехватится — прокси нужно явно указать в приложении-клиенте. Зато не нужны VpnService / Network Extension.

Пока прокси работает, приложение лучше держать открытым: iOS и Android могут усыпить процесс в фоне, и сокет на localhost закроется.

## Поддерживаемые ссылки

Парсятся обычные `vless://` из Xray / v2rayN / Happ:

- транспорт: `tcp`, `ws`, `grpc`, `httpupgrade`, `xhttp` / `splithttp`, `http`
- защита: `none`, `tls`, `reality` (`pbk`, `sid`, `sni`, `fp`, `flow`)

## Запуск на компьютере

Нужен Go 1.26+.

```bash
# CLI — удобно отлаживать ядро
go run ./cmd/cli -link 'vless://...' -port 10808

# Окно с полем ссылки и кнопками Старт/Стоп
go run ./cmd/mobileproxy
```

Проверка:

```bash
curl --socks5-hostname 127.0.0.1:10808 https://ifconfig.me
```

## Сборка под телефоны

Нужны [Fyne](https://docs.fyne.io/started/) CLI, для Android — SDK/NDK, для iOS — macOS и Xcode.

```bash
go install fyne.io/tools/cmd/fyne@latest

make android   # Mobile Proxy.apk
make ios       # .app для устройства
make iossim    # симулятор
```

На Android после установки откройте приложение, вставьте ссылку, нажмите «Запустить», в Telegram: Настройки → Данные и память → Прокси → SOCKS5 → `127.0.0.1` и ваш порт.

## Структура

| Путь | Назначение |
| --- | --- |
| `internal/vless` | разбор `vless://` и сборка JSON для Xray |
| `engine` | старт/стоп прокси (этот пакет можно биндить через gomobile) |
| `cmd/cli` | консольный клиент |
| `cmd/mobileproxy` | UI на Fyne |

## Ограничения MVP

- Нет TUN / глобального VPN и нет обхода для приложений без SOCKS.
- Фоновая работа на мобильных не гарантируется.
- Нет подписок, выбора ноды и статистики трафика.
