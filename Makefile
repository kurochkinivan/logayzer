# Переменные конфигурации
COVERAGE_FILE_OUT ?= coverage.out
COVERAGE_FILE_HTML ?= coverage.html
TARGET ?= logayzer
VERSION ?= 1.0.0
OUTPUT_DIR ?= output
BIN_DIR ?= bin

# Цвета для вывода
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[0;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.DEFAULT_GOAL := help

.PHONY: help
help: ## Показать эту справку
	@echo "$(BLUE)╔═══════════════════════════════════════════════════════╗$(NC)"
	@echo "$(BLUE)║          Logayzer - Анализатор NGINX логов           ║$(NC)"
	@echo "$(BLUE)╚═══════════════════════════════════════════════════════╝$(NC)"
	@echo ""
	@echo "Доступные команды:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sed 's/:.*## /: /g' | column -t -s ':'
	@echo ""

.PHONY: build
build: ## Собрать бинарный файл
	@echo "$(GREEN)▶ Сборка ${TARGET} v${VERSION}...$(NC)"
	@mkdir -p ${BIN_DIR}
	@go build -ldflags="-X 'main.version=${VERSION}'" -o ./${BIN_DIR}/${TARGET} ./cmd/${TARGET}
	@echo "$(GREEN)✓ Сборка завершена: ${BIN_DIR}/${TARGET}$(NC)"

.PHONY: test
test: ## Запустить тесты с покрытием
	@echo "$(GREEN)▶ Запуск тестов...$(NC)"
	@go test -coverpkg='gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/...' \
		--race \
		-count=1 \
		-coverprofile='$(COVERAGE_FILE_OUT)' ./...
	@echo "$(GREEN)▶ Результаты покрытия:$(NC)"
	@go tool cover -func='$(COVERAGE_FILE_OUT)' | grep ^total | tr -s '\t'
	@go tool cover -html='$(COVERAGE_FILE_OUT)' -o ${COVERAGE_FILE_HTML}
	@echo "$(GREEN)✓ HTML отчет сохранен: ${COVERAGE_FILE_HTML}$(NC)"

.PHONY: version
version: ## Показать версию
	@echo "$(YELLOW)${TARGET} v${VERSION}$(NC)"

.PHONY: demo
demo: clean-output prepare-output run-md run-ad run-json ## Запустить демо (все форматы)
	@echo ""
	@echo "$(GREEN)╔═══════════════════════════════════════════════════════╗$(NC)"
	@echo "$(GREEN)║        Демонстрация завершена успешно!               ║$(NC)"
	@echo "$(GREEN)╚═══════════════════════════════════════════════════════╝$(NC)"

.PHONY: clean-output
clean-output: ## Очистить директорию с результатами
	@echo "$(YELLOW)▶ Очистка ${OUTPUT_DIR}...$(NC)"
	@rm -rf ${OUTPUT_DIR}
	@echo "$(GREEN)✓ Очищено$(NC)"

.PHONY: prepare-output
prepare-output:
	@mkdir -p ${OUTPUT_DIR}

.PHONY: run-md
run-md: prepare-output
	@echo "$(YELLOW)▶ Анализ логов (Markdown)...$(NC)"
	@go run ./cmd/${TARGET} \
		--path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" \
		--format markdown \
		--output ${OUTPUT_DIR}/results.md
	@echo "$(GREEN)✓ Результат: ${OUTPUT_DIR}/results.md$(NC)"

.PHONY: run-ad
run-ad: prepare-output
	@echo "$(YELLOW)▶ Анализ логов (AsciiDoc)...$(NC)"
	@go run ./cmd/${TARGET} \
		--path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" \
		--format adoc \
		--output ${OUTPUT_DIR}/results.ad
	@echo "$(GREEN)✓ Результат: ${OUTPUT_DIR}/results.ad$(NC)"

.PHONY: run-json
run-json: prepare-output
	@echo "$(YELLOW)▶ Анализ логов (JSON)...$(NC)"
	@go run ./cmd/${TARGET} \
		--path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" \
		--format json \
		--output ${OUTPUT_DIR}/results.json
	@echo "$(GREEN)✓ Результат: ${OUTPUT_DIR}/results.json$(NC)"