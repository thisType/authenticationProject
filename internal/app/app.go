package app

import (
	"authenticationProject/internal/config"
	"authenticationProject/internal/db"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type App struct {
	Config  config.Config
	MongoDb *mongo.Database
	Client  *mongo.Client
}

func New(ctx context.Context) (*App, error) {
	conf, err := config.ReadEnv()
	if err != nil {
		return nil, err
	}
	mongoCli, err := db.Connect(ctx, conf)
	if err != nil {
		return nil, err
	}
	return &App{
		Config:  conf,
		MongoDb: mongoCli.DB,
		Client:  mongoCli.Client,
	}, nil
}

func (app *App) CloseConnection(ctx context.Context) error {
	if app.Client == nil {
		return nil
	}

	childContext, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	if err := app.Client.Disconnect(childContext); err != nil {
		return fmt.Errorf("Disconnect err:%w", err)
	}
	return nil
}
