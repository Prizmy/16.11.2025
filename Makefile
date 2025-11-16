BINARY_NAME=workmate
BUILD_DIR=build
DATA_FILE=data.json

.PHONY: run clean stop

run:
	@PID=$$(lsof -ti:8080 2>/dev/null); \
	if [ -n "$$PID" ]; then \
		echo "Остановка процесса на порту 8080 (PID: $$PID)..."; \
		kill -9 $$PID 2>/dev/null || true; \
		sleep 1; \
	fi
	@echo "Установка зависимостей..."
	@go mod download
	@go mod tidy
	@echo "Сборка проекта..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "Запуск сервера..."
	@$(BUILD_DIR)/$(BINARY_NAME)

clean:
	@echo "Очистка..."
	@rm -rf $(BUILD_DIR)
	@rm -f $(DATA_FILE)
	@rm -f *.pdf
	@go clean
	@echo "Очистка завершена"
