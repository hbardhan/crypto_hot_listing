package interfaces

import "crypto_hot_listing/models"

type CryptoService interface {
	GetCryptoPrices() ([]models.Crypto, error)
	FilterByGroup([]models.Crypto, string) []models.Crypto
	GetHotListings([]models.Crypto) []models.Crypto
}
