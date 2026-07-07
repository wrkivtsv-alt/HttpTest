# Queue broker

## Quick start

**Terminal 1** — старт сервера:

```bash
go build -o broker.exe .
broker.exe 8080
```

**Terminal 2** — прогнать целиком тесты:

```bash
test.bat
```

Expected: `200` x4, then `cat`, `dog`, `404`, `404`, `manager`, `executive`, `404`, `400`, `404`.

## Как проверял ручками.

```bash
curl -XPUT http://127.0.0.1:8080/pet?v=cat
curl -XPUT http://127.0.0.1:8080/pet?v=dog
curl -XPUT http://127.0.0.1:8080/role?v=manager
curl -XPUT http://127.0.0.1:8080/role?v=executive

curl http://127.0.0.1:8080/pet
curl http://127.0.0.1:8080/pet
curl http://127.0.0.1:8080/pet
curl http://127.0.0.1:8080/role
curl http://127.0.0.1:8080/role
curl http://127.0.0.1:8080/role

curl -XPUT http://127.0.0.1:8080/test
curl "http://127.0.0.1:8080/pet?timeout=5"
```

Видимость HTTP статуса

```bash
curl -i -XPUT http://127.0.0.1:8080/pet?v=cat
curl -i http://127.0.0.1:8080/pet
```

