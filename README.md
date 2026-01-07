# Goph-Nadzor

Goph-Nadzor — это система автоматической модерации и цензурирования сообщений, построенная на базе Apache Kafka и Go. Проект демонстрирует работу с потоковой обработкой данных, фильтрацией контента и управлением состоянием пользователей (блокировки).

## Основные компоненты

1.  **Nadzor (Supervisor)**: Центральный сервис системы. Он реализует логику цензурирования сообщений и блокировки пользователей. Анализирует входящий поток сообщений и принимает решение о допуске или фильтрации контента.
2.  **Agent**: Вспомогательное приложение с REST API. Позволяет создавать сообщения, добавлять слова в список цензуры и блокировать пользователей, отправляя соответствующие события в Kafka.
3.  **Consumer**: Сервис для вычитки и логирования сообщений, успешно прошедших модерацию. Демонстрирует конечный результат работы системы.

## Технологический стек
- **Go 1.25**
- **Apache Kafka 4.1.1** (в режиме KRaft)
- **Goka** (библиотека для потоковой обработки)
- **Gin** (HTTP framework для Agent)
- **Docker & Docker Compose**

## Как запустить проект

Для запуска всей инфраструктуры и сервисов используется Docker Compose.

1.  Убедитесь, что у вас установлен Docker и Docker Compose.
2.  Клонируйте репозиторий.
3.  В корне проекта запустите:
    ```bash
    make run
    ```
4.  Дождитесь запуска всех контейнеров:
5. Для остановки контейнеров:
    ```bash
    make down
    ```


После запуска:
- **Agent API** будет доступен по адресу: `http://localhost:8080`
- **Kafka UI** (для мониторинга топиков): `http://localhost:8083`

## Просмотр логов
Чтобы увидеть, как `consumer` вычитывает прошедшие модерацию сообщения:

```bash
docker logs consumer
```

Для наблюдения за процессом фильтрации в `nadzor` введите:

```bash
docker logs nadzor
```

## Руководство по тестированию

Вы можете взаимодействовать с системой через `Agent`, используя `curl`.

### 1. Отправка сообщения
Отправляет сообщение от одного пользователя другому. Если в тексте есть запрещенные слова или отправитель заблокирован, сообщение будет обработано сервисом `nadzor`.

```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_1",
           "recipient_id": "user_2",
           "text": "Привет! Как дела?",
           "created_at": "2026-01-07T12:00:00Z"
         }'
```

### 2. Добавление слова в список цензуры
После добавления слова, все новые сообщения, содержащие это слово, будут подвергаться цензуре.

```bash
curl -X POST http://localhost:8080/word/censor \
     -H "Content-Type: application/json" \
     -d '{
           "word": "плохое_слово",
           "censored_at": "2026-01-07T12:00:00Z"
         }'
```

### 3. Блокировка пользователя
Заблокированные пользователи не могут отправлять сообщения тем, кто их заблокировал.

```bash
curl -X POST http://localhost:8080/user/block \
     -H "Content-Type: application/json" \
     -d '{
           "user_id": "user_1",
           "blocked_by_id": "admin",
           "blocked_at": "2026-01-07T12:00:00Z"
         }'
```

## Коллекция запросов для тестирования
#### Оба сообщения проходят
```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_1",
           "recipient_id": "user_2",
           "text": "Привет! Как дела?",
           "created_at": "2026-01-07T12:00:00Z"
         }'
```
```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_2",
           "recipient_id": "user_1",
           "text": "норм",
           "created_at": "2026-01-07T12:00:00Z"
         }'
```
#### Сообщения от user_2 не проходят до user_1
```bash
curl -X POST http://localhost:8080/user/block \
     -H "Content-Type: application/json" \
     -d '{
           "user_id": "user_2",
           "blocked_by_id": "user_1",
           "blocked_at": "2026-01-07T12:00:00Z"
         }'
```
```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_1",
           "recipient_id": "user_2",
           "text": "Ты в блоке!",
           "created_at": "2026-01-07T12:00:00Z"
         }'
```
```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_2",
           "recipient_id": "user_1",
           "text": "да за что???",
           "created_at": "2026-01-07T12:00:00Z"
         }'
```
```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_2",
           "recipient_id": "user_3",
           "text": "меня user_1 заблочил, представь!",
           "created_at": "2026-01-07T12:00:00Z"
         }'
```
#### Блокировка слов 
(если приклеены знаки препинания, то это уже другое слово :) )
```bash
curl -X POST http://localhost:8080/word/censor \
     -H "Content-Type: application/json" \
     -d '{
           "word": "плохое_слово",
           "censored_at": "2026-01-07T12:00:00Z"
         }'
```
```bash
curl -X POST http://localhost:8080/message/send \
     -H "Content-Type: application/json" \
     -d '{
           "sender_id": "user_1",
           "recipient_id": "user_2",
           "text": "ты -- плохое_слово !",
           "created_at": "2026-01-07T12:00:00Z"
         }'
````
