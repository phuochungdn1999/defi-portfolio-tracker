package portfolio

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/redis/go-redis/v9"
)

type PriceFeed interface {
	USD(ctx context.Context, symbol string) (float64, error)
}

type Service struct {
	rpcURL string
	prices PriceFeed
	cache  *redis.Client
}

type Holding struct {
	Symbol   string  `json:"symbol"`
	Address  string  `json:"address"`
	Balance  string  `json:"balance"`
	Decimals int     `json:"decimals"`
	USDValue float64 `json:"usdValue"`
}

type Portfolio struct {
	Wallet   string    `json:"wallet"`
	Total    float64   `json:"totalUsd"`
	Holdings []Holding `json:"holdings"`
	FetchedAt time.Time `json:"fetchedAt"`
}

var trackedTokens = []struct {
	Symbol   string
	Address  common.Address
	Decimals int
}{
	{"USDC", common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"), 6},
	{"USDT", common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), 6},
	{"WETH", common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"), 18},
	{"DAI", common.HexToAddress("0x6B175474E89094C44Da98b954EedeAC495271d0F"), 18},
}

func New(rpcURL string, p PriceFeed, c *redis.Client) *Service {
	return &Service{rpcURL: rpcURL, prices: p, cache: c}
}

func (s *Service) Get(ctx context.Context, wallet string) (*Portfolio, error) {
	if cached, err := s.fromCache(ctx, wallet); err == nil && cached != nil {
		return cached, nil
	}

	cli, err := ethclient.DialContext(ctx, s.rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial rpc: %w", err)
	}
	defer cli.Close()

	addr := common.HexToAddress(wallet)
	out := &Portfolio{Wallet: wallet, FetchedAt: time.Now()}

	for _, t := range trackedTokens {
		bal, err := erc20BalanceOf(ctx, cli, t.Address, addr)
		if err != nil {
			continue
		}
		if bal.Sign() == 0 {
			continue
		}
		usd, _ := s.prices.USD(ctx, t.Symbol)
		human := toFloat(bal, t.Decimals)
		h := Holding{
			Symbol: t.Symbol, Address: t.Address.Hex(),
			Balance: bal.String(), Decimals: t.Decimals,
			USDValue: human * usd,
		}
		out.Holdings = append(out.Holdings, h)
		out.Total += h.USDValue
	}

	s.toCache(ctx, wallet, out)
	return out, nil
}

func (s *Service) fromCache(ctx context.Context, k string) (*Portfolio, error) {
	if s.cache == nil {
		return nil, nil
	}
	raw, err := s.cache.Get(ctx, "portfolio:"+k).Bytes()
	if err != nil {
		return nil, err
	}
	var p Portfolio
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) toCache(ctx context.Context, k string, p *Portfolio) {
	if s.cache == nil {
		return
	}
	b, _ := json.Marshal(p)
	s.cache.Set(ctx, "portfolio:"+k, b, 30*time.Second)
}

func toFloat(b *big.Int, decimals int) float64 {
	f := new(big.Float).SetInt(b)
	div := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	q, _ := new(big.Float).Quo(f, div).Float64()
	return q
}
