wheres-my-pizza/
├── cmd/
│   └── main.go         
│
├── internal/
│   ├── app/              # точка сборки приложения
│   │   ├── server.go
│   │   └── routes.go
│   │
│   ├── kitchen/             # 
│   │   ├── handler/
│   │   │   └── http.go
│   │   ├── service/
│   │   │   └── service.go
│   │   ├── repository/
│   │   │   └── postgres.go
│   │   └── model.go
│   │
│   ├── notification/          # 
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model.go
│   │
│   ├── order/             # 
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model.go
│   │
│   ├── tracking
│   │     ├── handler/
│   │     ├── service/
│   │     ├── repository/
│   │     └── model.go
│   │
│   └── shared/           # общие утилиты
│       ├── config/
│       │   └── config.go
│       ├── db/
│       │   └── postgres.go
│       ├── logger/
│       │   └── logger.go
│       ├── broker/
│       │   └── rabbitmq.go
│       └── http/
│           └── response.go
│
├── migrations/
│   └── *.sql
│
├── Dockerfile
├── docker-compose.yml
└── go.mod