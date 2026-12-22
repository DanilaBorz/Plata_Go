package quote

import (
	"encoding/json"
	"time"

	"github.com/DanilaBorz/Plata_Go/internal/domain"
)

type requestUpdateDTO struct {
	Pair string `json:"pair"`
}

type updateResponseDTO struct {
	UpdateID  string              `json:"update_id"`
	Pair      string              `json:"pair"`
	Status    domain.UpdateStatus `json:"status"`
	Price     *json.Number        `json:"price,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
	Error     string              `json:"error,omitempty"`
}

func updateFromDomain(update domain.QuoteUpdate) updateResponseDTO {
	result := updateResponseDTO{
		UpdateID:  update.ID,
		Pair:      update.Pair.String(),
		Status:    update.Status,
		CreatedAt: update.CreatedAt,
		UpdatedAt: update.UpdatedAt,
	}
	if update.Price != nil {
		price := json.Number(update.Price.String())
		result.Price = &price
	}
	if update.Status == domain.StatusFailed {
		result.Error = "quote update failed after retries"
	}
	return result
}

type latestResponseDTO struct {
	Pair      string      `json:"pair"`
	Price     json.Number `json:"price"`
	UpdatedAt time.Time   `json:"updated_at"`
	UpdateID  string      `json:"update_id"`
}

func latestFromDomain(update domain.QuoteUpdate) latestResponseDTO {
	return latestResponseDTO{
		Pair:      update.Pair.String(),
		Price:     json.Number(update.Price.String()),
		UpdatedAt: update.UpdatedAt,
		UpdateID:  update.ID,
	}
}
