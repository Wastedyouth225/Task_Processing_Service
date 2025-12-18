# Task Processing Service

Мини-сервис на Go для фоновой обработки задач.

## Описание

Сервис позволяет:

* Создавать задачи через HTTP POST `/tasks`
* Асинхронно обрабатывать их воркерами
* Поддерживать несколько типов задач:

    * `email` — обычная задача 
    * `report` — имитация обработки отчёта
    * `fail` — имитация задачи, которая падает
* Graceful shutdown сервера и воркеров 

Проект демонстрирует навыки:

* Goroutine и Channels в Go
* Контекст и graceful shutdown
* Структурированную архитектуру (`cmd`, `internal/handler`, `internal/service`, `internal/queue`, `internal/model`)
* Работа с JSON API

---

## Структура проекта

```
Task_Processing_Service/
├── cmd/
│   └── app/
│       └── main.go       
├── internal/
│   ├── handler/
│   │   └── task_handler.go
│   ├── service/
│   │   └── task_service.go
│   ├── queue/
│   │   └── worker.go
│   └── model/
│       └── task.go
├── go.mod
└── README.md
```

---

## Запуск локально

1. Клонируем репозиторий:

```bash
git clone https://github.com/Wastedyouth225/Task_Processing_Service.git
cd Task_Processing_Service
```

2. Подтягиваем зависимости:

```bash
go mod tidy
```

3. Запускаем сервер:

```bash
go run cmd/app/main.go
```

Сервер стартует на `localhost:8080`.

---

## Примеры запросов

### Создание email задачи

```bash
curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"type":"email","payload":"Hello, this is an email task"}'
```

### Создание report задачи

```bash
curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"type":"report","payload":"Report data"}'
```

### Создание fail задачи

```bash
curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"type":"fail","payload":"Test failure"}'
```

---

## Логи сервера

* **Создание задач:** JSON ответа от POST запроса
* **Обработка воркерами:** в терминале сервера появятся сообщения:

```
[Worker 0] Processing task <ID> (email)
[Worker 0] Task <ID> DONE
[Worker 1] Processing task <ID> (report)
[Worker 1] Task <ID> DONE
[Worker 2] Processing task <ID> (fail)
[Worker 2] Task <ID> FAILED
```

* **Graceful shutdown:** Ctrl+C в терминале:

```
Shutdown signal received
Stopping workers...
Application stopped gracefully
```

---

## Использование 

* Фоновые задачи веб-приложений (отправка email, формирование отчётов, обработка данных)
* Основы микросервисной архитектуры
* Демонстрация навыков Go для реальных проектов
