COVERAGE_FILE_OUT ?= coverage.out
COVERAGE_FILE_HTML ?= coverage.html

TARGET ?= logayzer

.PHONY: build
build:
	@echo "Выполняется go build для таргета ${TARGET}"
	@mkdir -p bin
	@go build -ldflags="-X 'main.version=1.0.0'" -o ./bin/${TARGET} ./cmd/${TARGET}

.PHONY: test
test:
	@go test -coverpkg='gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/...' \
		--race \
		-count=1 \
		-coverprofile='$(COVERAGE_FILE_OUT)' ./... 
	@go tool cover -func='$(COVERAGE_FILE_OUT)' | grep ^total | tr -s '\t'
	@go tool cover -html='$(COVERAGE_FILE_OUT)' -o ${COVERAGE_FILE_HTML}

.PHONY: run-md
run-md: 
	@echo "Running logayzer..."
	@go run ./cmd/${TARGET} \
  		--path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" \
  		--format markdown \
  		--output output/results.md 

.PHONY: run-ad
run-ad: 
	@echo "Running logayzer..."
	@go run ./cmd/${TARGET} \
  		--path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" \
  		--format adoc \
  		--output output/results.ad 

.PHONY: run-json
run-json: 
	@echo "Running logayzer..."
	@go run ./cmd/${TARGET} \
  		--path "https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs" \
  		--format json \
  		--output output/results.json 