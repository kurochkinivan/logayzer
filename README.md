# 📊 Logayzer

Консольный анализатор NGINX-логов на Go. Читает локальные файлы, glob-паттерны и URL, собирает статистику и выгружает отчёт в Markdown, AsciiDoc или JSON.

## Quick Start

```bash
git clone https://github.com/kurochkinivan/logayzer.git
cd logayzer

# Запуск демонстрации с анализом логов и формированием отчетов в Markdown, AsciiDoc и JSON.
make demo

# Анализ логов по URL
go run ./cmd/logayzer --path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" --format markdown

# Локальный файл
go run ./cmd/logayzer --path ./input/example.log1.txt --format markdown --output report.md

# Glob-паттерн
go run ./cmd/logayzer --path "./input/*.txt" --format json --output report.json

# Фильтрация по дате
go run ./cmd/logayzer --path ./input/example.log1.txt --from 2024-01-01 --to 2024-01-31 --format markdown
```

## Флаги CLI

| Флаг | Короткий | Описание |
|------|----------|----------|
| `--path` | `-p` | Путь к логам: файл, glob-паттерн или URL |
| `--format` | `-f` | Формат отчёта: `markdown`, `adoc`, `json` |
| `--output` | `-o` | Файл для сохранения (иначе stdout) |
| `--from` | | Начало диапазона дат (`YYYY-MM-DD`) |
| `--to` | | Конец диапазона дат (`YYYY-MM-DD`) |

## Статистика в отчёте

- Общее количество запросов
- Средний и максимальный размер ответа
- 95-й перцентиль размера ответа
- Топ-10 запрашиваемых ресурсов
- Частота кодов ответа
- Распределение запросов по дням недели
- Уникальные протоколы передачи данных

## Пример отчета

![report example](readme/report.png)

## Make

```bash
make demo    # Запустить анализ во всех форматах → ./output/
make build   # Собрать бинарный файл → ./bin/logayzer
make test    # Тесты + HTML-отчёт покрытия → coverage.html
make help    # Список всех команд
```

## Тестирование

```bash
make test
```

Unit-тесты покрывают слои приложения, домена и инфраструктуры. Покрытие — **80%**. Black-box тесты проходят на **100%**.