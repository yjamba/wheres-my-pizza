package app

import (
	"wheres-my-pizza/internal/app/config"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/postgres"
)

type App struct {
	config *config.Config

	db       *postgres.DB
	rabbitMq *rabbitmq.RMQ
}

func NewApp(config *config.Config) *App {
	return &App{
		config: config,
	}
}

func (a *App) Init() error {
	a.db = postgres.NewDB(a.config.DB)
	if err := a.db.Connect(); err != nil {
		return err
	}

	rabbitMq, err := rabbitmq.New(a.config.BrokerConfig)
	if err != nil {
		return err
	}
	a.rabbitMq = rabbitMq

	return nil
}

func (a *App) Run() error {
	// Application logic to start services goes here
	return nil
}
