package config

import (
	"context"
	"log"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var DB *mongo.Database

var lock sync.Mutex

func ConnectDB() {

	if DB == nil {
		lock.Lock()
		dbUrl := GetEnv("DB_URI")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client, err := mongo.Connect(options.Client().ApplyURI(dbUrl))

		if err != nil {
			panic(err)
		}

		_ = client.Ping(ctx, readpref.Primary())
		databaseName := GetEnv("DB_NAME")
		DB = client.Database(databaseName)
		log.Println("MongoDB Connected")
		lock.Unlock()
	}

}
