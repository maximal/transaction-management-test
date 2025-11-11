# Casino Transaction Management System

* [Task Description](docs/task.md)
* [Database Structure](database/README.md)
* [Message Queue Rationale](docs/message-queue.md)
* [Transaction Viewer Frontend Description](frontend/README.md)
* [OpenAPI Specification](api/openapi.yml)


## Online Demo

* Transaction viewer and generator: https://transaction-viewer.maximals.ru
* OpenAPI Specification: https://transaction-viewer.maximals.ru/api/

Demo database contains 99 users with different transactions count for each one.

Demo sites will be available from Nov 1 till Dec 31 2025.


## Build and Run

### Using Docker
```shell
docker compose build
```

Run Docker containers:
```shell
docker compose up -d
```

Create database:
```shell
docker compose exec database psql -U root -d database -a -f /var/www/database/database.pgsql.sql
```

Open web frontend: http://localhost

### Without Docker
Local build with `make`:
```shell
make
make test
```


## Overview

The system constists of four parts: web server, transactions consumer, transactions generator, web frontend.

### API Server
Provides basic API endpoints: healthchecks, transactions listing and generating.

Uses [Gin](https://gin-gonic.com/) web framework.

### Transactions Generator
For generating test transactions. Pushes transactions to the message queue.

### Transactions Consumer
Listens for the message queue and inserts transactions to the database.

Uses RabbitMQ and PostgreSQL.

### Web Frontend
Transactions viewer and generator user fronend written in Vue.js framework using TypeScript with composition API.


## Author
* https://github.com/maximal
* https://maximals.ru
