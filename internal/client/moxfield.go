package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/mafewo/mcp-moxfield-go/pkg/models"
)

const baseURL = "https://api.moxfield.com/v2"

// Client es el cliente para interactuar con la API de Moxfield
type Client struct {
	httpClient *http.Client
	userAgent  string
}

// NewClient crea una nueva instancia del cliente de Moxfield
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}

// GetDeck recupera un mazo por su ID público
func (c *Client) GetDeck(publicID string) (*models.MoxfieldDeck, error) {
	url := fmt.Sprintf("%s/decks/all/%s", baseURL, publicID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error de API Moxfield: status %d", resp.StatusCode)
	}

	var deck models.MoxfieldDeck
	if err := json.NewDecoder(resp.Body).Decode(&deck); err != nil {
		return nil, err
	}

	return &deck, nil
}

// SearchDecks busca mazos de un usuario (según especificación, se usa para listar mazos de usuario)
func (c *Client) SearchDecks(userName string, pageNumber, pageSize int) (*models.SearchDecksResponse, error) {
	u, err := url.Parse(fmt.Sprintf("%s/users/%s/decks", baseURL, userName))
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	q.Set("pageSize", fmt.Sprintf("%d", pageSize))
	u.RawQuery = q.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error de API Moxfield: status %d", resp.StatusCode)
	}

	var searchResponse models.SearchDecksResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		return nil, err
	}

	return &searchResponse, nil
}
