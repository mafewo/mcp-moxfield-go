package models

import "time"

// MoxfieldDeck representa la estructura completa de un mazo
type MoxfieldDeck struct {
	PublicID    string                  `json:"publicId"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Format      string                  `json:"format"`
	CreatedAt   time.Time               `json:"createdRequest"`
	Mainboard   map[string]MoxfieldCard `json:"mainboard"`
	Sideboard   map[string]MoxfieldCard `json:"sideboard"`
	Commanders  map[string]MoxfieldCard `json:"commanders"`
}

// MoxfieldCard representa una carta dentro de un mazo o colección
type MoxfieldCard struct {
	Quantity int  `json:"quantity"`
	Card     Card `json:"card"` // Datos simplificados de Scryfall
}

// Card estructura simplificada de la carta (mapeo interno)
type Card struct {
	ScryfallID string `json:"id"`
	Name       string `json:"name"`
	Set        string `json:"set"`
	Cn         string `json:"collector_number"`
}

// MoxfieldDeckSummary para listados
type MoxfieldDeckSummary struct {
	PublicID  string `json:"publicId"`
	Name      string `json:"name"`
	Format    string `json:"format"`
	ViewCount int    `json:"viewCount"`
	LikeCount int    `json:"likeCount"`
}

// SearchDecksResponse representa la respuesta de la búsqueda de mazos
type SearchDecksResponse struct {
	PageNumber   int                   `json:"pageNumber"`
	PageSize     int                   `json:"pageSize"`
	TotalResults int                   `json:"totalResults"`
	Data         []MoxfieldDeckSummary `json:"data"`
}

// CollectionItem para gestionar la colección
type CollectionItem struct {
	ScryfallID string `json:"scryfallId"`
	Quantity   int    `json:"quantity"`
	Condition  string `json:"condition"` // "Near Mint", "Played", etc.
	Language   string `json:"language"`  // "English", "Spanish", etc.
	IsFoil     bool   `json:"isFoil"`
}
