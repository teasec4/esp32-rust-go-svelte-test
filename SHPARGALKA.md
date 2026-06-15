# 🦀 ESP32 Rust — Шпаргалка

## Установка (один раз)

```bash
# Тулчейн esp-rs
cargo install espup
espup install

# Прошивальщик
cargo install espflash

# После установки — перезапусти терминал или:
. ~/export-esp.sh
```

---

## Компиляция и прошивка

```bash
# Собрать + прошить (одной командой)
cargo run --release
cargo +esp run --releaseasd

# Только собрать (проверить, что компилируется)
cargo build --release


# Прошить уже собранный бинарник
espflash flash target/xtensa-esp32-espidf/release/esp32client

# Мониторинг логов с платы
espflash monitor

# Перезагрузка платы
espflash reset
```

---

## Полезные команды

```bash
# Посмотреть информацию о прошивке на плате
espflash board-info

# Список поддерживаемых чипов
espflash list-targets

# Стереть flash-память
espflash erase-flash

# Прошить на конкретном порту
espflash flash --port /dev/ttyUSB0 target/xtensa-esp32-espidf/release/esp32client
```

ifconfig | grep "inet "`

---

## Порядок запуска всей системы

```bash
# 1. Сервер (терминал 1)
cd server && go run ./cmd/api/

# 2. Web UI (терминал 2)
cd webui && npm run dev

# 3. ESP32 (терминал 3)
cd esp32client && cargo run --release
```

---

## Настройки в esp32client/src/main.rs

```rust
const WIFI_SSID: &str = "Xiaomi_402";    // ← свой WiFi
const WIFI_PASS: &str = "031296131106";   // ← свой пароль
const SERVER_IP: &str = "192.168.1.100";  // ← IP компа в локалке
const SERVER_PORT: u16 = 8080;
const SERVO_PIN: u32 = 18;               // ← пин сервопривода
```

> Узнать свой локальный IP: `ifconfig | grep "inet "` (macOS) или `ip a` (Linux)

---

## Типичные проблемы

| Проблема | Решение |
|---|---|
| `Permission denied` на порту | `sudo chmod 666 /dev/ttyUSB0` или `sudo usermod -aG dialout $USER` |
| Плата не определяется | Проверь кабель (должен быть data-кабель, не только зарядка) |
| Не коннектится к WiFi | Проверь 2.4 ГГц, ESP32 не видит 5 ГГц |
| Сервер не отвечает | Проверь файрвол: `sudo ufw allow 8080` или в macOS System Settings |
| Ошибка `link_patches` | Забыл `. ~/export-esp.sh` или не установил `espup` |

---

## Распиновка ESP32 DevKit

```
         ┌──────────────────────┐
         │  EN              D23 │
         │  VP/D36          D22 │
         │  VN/D39          TX0 │
         │  D34             RX0 │
         │  D35             D21 │
         │  D32             GND │
         │  D33             D19 │
         │  D25             D18 │ ← серво (PWM)
         │  D26             D5  │
         │  D27             D17 │
         │  D14             D16 │
         │  D12             D4  │
         │  GND             D0  │
         │  D13             D2  │
         │  D9              D15 │
         │  D10             D8  │
         │  D11             D7  │
         │  5V              D6  │
         │  3.3V            5V  │
         │  GND             GND │
         │  VIN             GND │
         └──────────────────────┘
```

Серво подключается:
- Коричневый (GND) → GND
- Красный (VCC) → 5V (или внешнее питание)
- Оранжевый (SIGNAL) → GPIO18

---

---

# 🆕 esp32-firmware — сгенерированный проект

## Как генерировался

1. `cargo-generate` не ставился на Rust 1.92 (требовал 1.93+), поставили старую версию:
   ```sh
   cargo install cargo-generate --version 0.21.3
   ```

2. `esp-template` deprecated, поставили `esp-generate`:
   ```sh
   cargo install esp-generate
   ```

3. Сгенерировали с флагами:
   ```sh
   esp-generate --headless \
     --chip esp32 \
     --option unstable-hal \
     --option alloc \
     --option embassy \
     --option wifi \
     --option vscode \
     --option ci \
     --output-path /Users/yg_kovalev/robot \
     esp32-firmware
   ```

4. Перенесли в `esp32-test/esp32-firmware/`

## Выбранные опции

| Опция | Что даёт |
|-------|----------|
| `unstable-hal` | Новые фичи esp-hal (нужен для embassy и wifi) |
| `alloc` | Куча ~96 KB из reclaimed RAM |
| `embassy` | Асинхронный рантайм |
| `wifi` | Wi-Fi через `esp-radio` |
| `vscode` | Конфиги VSCode |
| `ci` | GitHub Actions |

## Следующие шаги

```sh
# 1. Установить ESP toolchain (Xtensa-бекенд)
rustup toolchain install esp

# 2. Прошивальщик
cargo install espflash

# 3. Собрать
cd esp32-test/esp32-firmware
cargo build

# 4. Прошить
cargo run
```

## Зависимости (Cargo.toml)

| Крейт | Версия | Назначение |
|-------|--------|------------|
| `esp-hal` | ~1.1.0 | Hardware Abstraction Layer |
| `esp-rtos` | 0.3.0 | RTOS + embassy |
| `esp-bootloader-esp-idf` | 0.5.0 | Загрузчик |
| `esp-alloc` | 0.10.0 | Аллокатор кучи |
| `esp-radio` | 0.18.0 | Wi-Fi/BT |
| `embassy-executor` | 0.10.0 | Асинхронный экзекьютор |
| `embassy-time` | 0.5.0 | Таймеры |
| `embassy-net` | 0.9.1 | Сетевой стек |
| `smoltcp` | 0.13.0 | TCP/IP стек |
