package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/binn/defi-portfolio-tracker/internal/portfolio"
	"github.com/binn/defi-portfolio-tracker/internal/price"
	"github.com/binn/defi-portfolio-tracker/internal/server"
	"github.com/redis/go-redis/v9"
)

func main() {
	rpc := mustEnv("ETH_RPC_URL")
	cgKey := os.Getenv("COINGECKO_API_KEY")

	rdb := redis.NewClient(&redis.Options{Addr: getEnv("REDIS_ADDR", "localhost:6379")})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Printf("redis unavailable, falling back to in-memory cache: %v", err)
	}

	prices := price.NewCoinGecko(cgKey, rdb, 30*time.Second)
	svc := portfolio.New(rpc, prices, rdb)

	srv := server.New(svc)
	addr := getEnv("ADDR", ":8080")
	log.Printf("api listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, srv))
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing required env: %s", k)
	}
	return v
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
