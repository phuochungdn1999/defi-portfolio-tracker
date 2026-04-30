package price

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var symbolToID = map[string]string{
	"USDC": "usd-coin",
	"USDT": "tether",
	"WETH": "weth",
	"DAI":  "dai",
}

type CoinGecko struct {
	apiKey string
	cache  *redis.Client
	ttl    time.Duration
	client *http.Client
}

func NewCoinGecko(key string, c *redis.Client, ttl time.Duration) *CoinGecko {
	return &CoinGecko{apiKey: key, cache: c, ttl: ttl, client: &http.Client{Timeout: 5 * time.Second}}
}

func (c *CoinGecko) USD(ctx context.Context, symbol string) (float64, error) {
	id, ok := symbolToID[strings.ToUpper(symbol)]
	if !ok {
		return 0, fmt.Errorf("unsupported symbol %q", symbol)
	}
	cacheKey := "price:" + id

	if c.cache != nil {
		if v, err := c.cache.Get(ctx, cacheKey).Float64(); err == nil {
			return v, nil
		}
	}

	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd", id)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if c.apiKey != "" {
		req.Header.Set("x-cg-demo-api-key", c.apiKey)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var body map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, err
	}
	v := body[id]["usd"]
	if c.cache != nil && v > 0 {
		c.cache.Set(ctx, cacheKey, v, c.ttl)
	}
	return v, nil
}
