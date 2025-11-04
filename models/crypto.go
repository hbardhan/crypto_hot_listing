package models

type Crypto struct {
	ID                       string  `json:"id"`
	Symbol                   string  `json:"symbol"`
	Name                     string  `json:"name"`
	CurrentPrice             float64 `json:"current_price"`
	PriceChangePercentage24h float64 `json:"price_change_percentage_24h"`
	Status                   string  `json:"status"` // 🔥 Hot, ⚡ Warm, 🧊 Stable, ❄️ Cold
}

type Response struct {
	Timestamp   string   `json:"timestamp"`
	GroupBy     string   `json:"group_by"`
	Data        []Crypto `json:"data"`
	HotListings []Crypto `json:"hot_listings"`
}
