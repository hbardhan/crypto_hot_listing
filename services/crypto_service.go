package services

import (
	"crypto_hot_listing/interfaces"
	"crypto_hot_listing/models"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
)

// cryptoService implements the CryptoService interface
type cryptoService struct{}

// NewCryptoService creates a new instance of cryptoService
func NewCryptoService() interfaces.CryptoService {
	return &cryptoService{}
}

// GetCryptoPrices fetches the latest 10 crypto assets from CoinGecko in INR
func (s *cryptoService) GetCryptoPrices() ([]models.Crypto, error) {
	url := "https://api.coingecko.com/api/v3/coins/markets?vs_currency=inr&per_page=10"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data []models.Crypto
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	// Filter out stablecoins (USDT, USDC)
	var filtered []models.Crypto
	for _, c := range data {
		if c.Symbol != "usdt" && c.Symbol != "usdc" {
			filtered = append(filtered, c)
		}
	}

	// Assign "Hot/Warm/Cold/Stable" status to each coin
	for i := range filtered {
		filtered[i].Status = classifyStatus(filtered[i].PriceChangePercentage24h)
	}

	return filtered, nil
}

// GetHotListings returns top 3 cryptos classified as “Hot” or next best gainers if fewer than 3 hot coins
func (s *cryptoService) GetHotListings(data []models.Crypto) []models.Crypto {
	// Filter only hot coins first
	var hot []models.Crypto
	for _, c := range data {
		if c.Status == "🔥 Hot" {
			hot = append(hot, c)
		}
	}

	// If fewer than 3 hot coins, fill with next-best gainers
	if len(hot) < 3 {
		sort.Slice(data, func(i, j int) bool {
			return data[i].PriceChangePercentage24h > data[j].PriceChangePercentage24h
		})
		for _, c := range data {
			if len(hot) >= 3 {
				break
			}
			if c.Status != "🔥 Hot" {
				hot = append(hot, c)
			}
		}
	}

	return hot
}

// FilterByGroup filters cryptos by gainers, losers, or all
func (s *cryptoService) FilterByGroup(data []models.Crypto, group string) []models.Crypto {
	group = strings.ToLower(group)

	switch group {
	case "gainers":
		var gainers []models.Crypto
		for _, c := range data {
			if c.PriceChangePercentage24h > 0 {
				gainers = append(gainers, c)
			}
		}
		sort.Slice(gainers, func(i, j int) bool {
			return gainers[i].PriceChangePercentage24h > gainers[j].PriceChangePercentage24h
		})
		if len(gainers) > 10 {
			gainers = gainers[:10]
		}
		return gainers

	case "losers":
		var losers []models.Crypto
		for _, c := range data {
			if c.PriceChangePercentage24h < 0 {
				losers = append(losers, c)
			}
		}
		sort.Slice(losers, func(i, j int) bool {
			return losers[i].PriceChangePercentage24h < losers[j].PriceChangePercentage24h
		})
		if len(losers) > 10 {
			losers = losers[:10]
		}
		return losers

	default:
		// Sort all data by gainers
		sort.Slice(data, func(i, j int) bool {
			return data[i].PriceChangePercentage24h > data[j].PriceChangePercentage24h
		})
		if len(data) > 10 {
			data = data[:10]
		}
		return data
	}
}

// classifyStatus categorizes a crypto as Hot, Warm, Stable, or Cold based on 24h change
func classifyStatus(change float64) string {
	switch {
	case change >= 5:
		return "🔥 Hot"
	case change >= 2:
		return "⚡ Warm"
	case change <= -2:
		return "❄️ Cold"
	default:
		return "🧊 Stable"
	}
}
