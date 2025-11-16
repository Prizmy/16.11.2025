## Запуск

```bash
make run
```

## Очистка

```bash
make clean
```

## Тестирование

**Важно:** Сервер запускается в одном терминале. Если тестируете через команды (curl), выполняйте их в другом терминале.

**Для удобства:** Импортируйте файл `Workmate.postman_collection.json` в Postman - там уже настроены все запросы.

### Тест 1: Запрос с одной ссылкой

**Через curl (в другом терминале):**
```bash
curl -X POST http://localhost:8080/check \
  -d '{"links": ["google.com"]}'
```

**Через Postman:**
- POST `http://localhost:8080/check`
- Body: `{"links": ["google.com"]}`

**Ожидаемый ответ:**
```json
{"links":{"google.com":"available"},"links_num":1}
```

### Тест 2: Запрос с несколькими ссылками

**Через curl (в другом терминале):**
```bash
curl -X POST http://localhost:8080/check \
  -d '{"links": ["google.com", "github.com", "yandex.ru"]}'
```

**Через Postman:**
- POST `http://localhost:8080/check`
- Body: `{"links": ["google.com", "github.com", "yandex.ru"]}`

**Ожидаемый ответ:**
```json
{"links":{"google.com":"available","github.com":"available","yandex.ru":"available"},"links_num":2}
```

### Тест 3: Получение PDF отчета

**Через curl (в другом терминале):**
```bash
curl -X POST http://localhost:8080/report \
  -d '{"links_list": [1, 2]}' \
  --output report.pdf
```

**Через Postman:**
- POST `http://localhost:8080/report`
- Body: `{"links_list": [1, 2]}`
- В настройках ответа выберите "Send and Download" чтобы сохранить PDF

## Тестирование с остановкой

### Шаг 1: Запустите сервер

```bash
make run
```

### Шаг 2: Отправьте запросы

**Через Postman (удобнее):**
Импортируйте файл `postman_collection.json` в Postman и отправьте запросы:
- Запрос с одной ссылкой
- Запрос с несколькими ссылками
- Запрос на PDF отчет

**Или через команды (в другом терминале):**
```bash
curl -X POST http://localhost:8080/check -d '{"links": ["google.com"]}'
curl -X POST http://localhost:8080/check -d '{"links": ["google.com", "github.com"]}'
```

### Шаг 3: Остановите сервер

В терминале, где запущен сервер `Ctrl+C`.

### Шаг 4: Проверьте сохраненные данные

```bash
cat data.json
```

Вы увидите все отправленные ссылки и их статусы, сохраненные в файле.

### Шаг 5: Запустите сервер снова

```bash
make run
```

### Шаг 6: Запросите PDF отчет

В Postman отправьте запрос:
- POST `http://localhost:8080/report`
- Body: `{"links_list": [1, 2]}`

Вы получите PDF файл с данными, которые были сохранены до остановки сервера.


## Команды Makefile

```bash
make run        # Собрать и запустить проект
make clean      # Очистить все созданные файлы
```

## Примечания

- Данные хранятся в файле `data.json`
- Сервер слушает порт 8080
- Ссылки можно указывать с протоколом (`https://google.com`) или без него (`google.com`)


