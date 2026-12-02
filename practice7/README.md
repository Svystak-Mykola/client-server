# Практична робота №7

**Тема:** Реалізація міжсервісної взаємодії за протоколом gRPC.

## Мета роботи

Опанувати Protocol Buffers, створення gRPC-сервера та клієнта на Go, виконання Unary RPC і потокову передачу даних.

## Структура проєкту

| Файл або каталог | Призначення |
|---|---|
| `proto/media.proto` | Контракт повідомлень і методів сервісу |
| `proto/*.pb.go` | Файли, що створюються генераторами Protobuf |
| `cmd/server` | Сервер, сховище завдань та RPC-методи |
| `cmd/client` | Консольний клієнт |
| `scripts/setup.ps1` | Генерація Go-коду та встановлення залежностей |
| `screens` | Результати виконання |

## Запуск проєкту

Потрібні Go 1.23 або новіший, PowerShell та компілятор `protoc`, доступний у PATH. Для ручної перевірки можна використовувати `grpcurl`.

Підготовка проєкту:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\setup.ps1
```

Запуск сервера:

```powershell
go run ./cmd/server
```

Сервіс доступний на `127.0.0.1:50051`. Дані зберігаються в оперативній пам’яті. Конвертація медіафайлів імітується.

## Хід виконання роботи

### Рівень 1. Базовий — контракт Protobuf та Unary RPC

Описано формати медіафайлів і структури запитів у файлі `media.proto`. Реалізовано методи `SubmitJob` і `GetJobStatus`. Для кожного завдання створюється UUID, а доступ до сховища синхронізується через `sync.RWMutex`. Якщо ідентифікатор не знайдено, сервер повертає `NotFound`.

**Запуск gRPC-сервера:**

![Запуск сервера](screens/01-server.png)

Ручне тестування через grpcurl у другому терміналі:

```powershell
cmd /c 'echo {"client_id":"manual-client","filename":"image.png","target_format":"MEDIA_FORMAT_WEBP","quality_level":85}|grpcurl -plaintext -d @ localhost:50051 media.MediaService/SubmitJob'
$jobId = 'ВСТАВИТИ_JOB_ID'
cmd /c "echo {`"job_id`":`"$jobId`"}|grpcurl -plaintext -d @ localhost:50051 media.MediaService/GetJobStatus"
```

**Реєстрація завдання та перевірка статусу QUEUED:**

![Unary RPC](screens/02-unary.png)

### Рівень 2. Середній — Server Streaming та Go-клієнт

Додано метод `TrackProgress`, який передає клієнту чотири послідовні оновлення прогресу: 25%, 50%, 75% і 100%. Після завершення завдання отримує статус `COMPLETED`. Скасування клієнтського контексту припиняє обробку.

```powershell
cmd /c "echo {`"job_id`":`"$jobId`"}|grpcurl -plaintext -d @ localhost:50051 media.MediaService/TrackProgress"
cmd /c "echo {`"job_id`":`"$jobId`"}|grpcurl -plaintext -d @ localhost:50051 media.MediaService/GetJobStatus"
```

**Потокова передача прогресу та фінальний статус:**

![Server Streaming](screens/03-stream.png)

Консольний клієнт створює завдання, читає потік через `Recv()` до `io.EOF` та запитує кінцевий стан.

```powershell
go run ./cmd/client
```

**Виконання клієнтського сценарію:**

![Go-клієнт](screens/04-client.png)

## Перевірка роботи програми

```powershell
go vet ./...
go test -v ./...
go build ./...
```

![Перевірки](screens/05-checks.png)

## Висновок

Розроблено навчальний gRPC-сервіс із контрактом Protobuf, потокобезпечним сховищем, Unary RPC та потоковим відстеженням прогресу. Створено консольний Go-клієнт для демонстрації роботи сервісу. Реалізовано перші два рівні завдання.
