package cache

import (
	"crypto_hot_listing/models"
	"sync"
	"time"
)

var (
	mu          sync.RWMutex
	CryptoData  []models.Crypto
	LastUpdated time.Time
)

func Update(data []models.Crypto) {
	mu.Lock()
	defer mu.Unlock()
	CryptoData = data
	LastUpdated = time.Now()
}

func Get() ([]models.Crypto, time.Time) {
	mu.RLock()
	defer mu.RUnlock()
	return CryptoData, LastUpdated
}
