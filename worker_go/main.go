package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
	"worker/config"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/redis/go-redis/v9"
)

type App struct {
	cfg        *config.Main
	rdb        *redis.Client
	pdb        *pgxpool.Pool
	httpClient http.Client
}

var app App

func init() {

}

func pingRdb(ctx context.Context, rdb *redis.Client, wg *sync.WaitGroup, errChannel chan<- error) {
	defer wg.Done()
	err := rdb.Ping(ctx).Err()
	if err != nil {
		errChannel <- fmt.Errorf("Can't reach redis %s\n", err)
		return
	}
	log.Println("Redis OK")
}

func pingPostgress(ctx context.Context, pdb *pgxpool.Pool, wg *sync.WaitGroup, errChannel chan<- error) {
	defer wg.Done()
	err := pdb.Ping(ctx)
	if err != nil {
		errChannel <- fmt.Errorf("Can't reach postgress %s\n", err)
		return
	}
	log.Println("Postgress OK")
}

func main() {
	initCtx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	var wg sync.WaitGroup

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Can't load config variables")
	}

	var client = http.Client{Timeout: time.Second * 5, Transport: &http.Transport{
		MaxIdleConnsPerHost: 5,
		MaxIdleConns:        5,
	}}
	app.httpClient = client

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.External.CacheHost,
		Username: cfg.External.CacheUser,
		Password: cfg.External.CachePass,
		DB:       0,
	})

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.External.DbUser,
		cfg.External.DbPass,
		cfg.External.DbHost,
		cfg.External.DbPort,
		cfg.External.DbName)

	pdb, err := pgxpool.New(initCtx, dsn)
	if err != nil {
		log.Fatalf("Can't reach postrgress\n%s", err)
	}

	errChannel := make(chan error, 2)

	wg.Add(2)
	go pingRdb(initCtx, rdb, &wg, errChannel)
	go pingPostgress(initCtx, pdb, &wg, errChannel)
	wg.Wait()
	close(errChannel)

	for err := range errChannel {
		if err != nil {
			log.Fatalf("Failed to ping external resource\n%s", err)
		}
	}

	app.cfg = cfg
	app.rdb = rdb
	app.pdb = pdb
	log.Println("All resources ready")

	http.HandleFunc("/game_versions", CalculateGameVersions)
}
