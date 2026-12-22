package quote

import (
	"fmt"

	"github.com/DanilaBorz/Plata_Go/internal/domain"
	"github.com/shopspring/decimal"
)

type rowScanner interface {
	Scan(dest ...any) error
}

const returningFields = `
	id::text,
	pair,
	status,
	price::text,
	attempts,
	created_at,
	updated_at,
	COALESCE(lease_token::text, ''),
	COALESCE(last_error, '')`

func scanQuoteUpdate(row rowScanner) (domain.QuoteUpdate, error) {
	var (
		update domain.QuoteUpdate
		pair   string
		status string
		price  *string
	)

	err := row.Scan(
		&update.ID,
		&pair,
		&status,
		&price,
		&update.Attempts,
		&update.CreatedAt,
		&update.UpdatedAt,
		&update.LeaseToken,
		&update.ErrorMessage,
	)
	if err != nil {
		return domain.QuoteUpdate{}, err
	}
	if price != nil {
		parsedPrice, err := decimal.NewFromString(*price)
		if err != nil {
			return domain.QuoteUpdate{}, fmt.Errorf("parse quote price: %w", err)
		}
		update.Price = &parsedPrice
	}

	update.Status, err = domain.ParseUpdateStatus(status)
	if err != nil {
		return domain.QuoteUpdate{}, err
	}

	update.Pair, err = domain.ParseCurrencyPair(pair)
	if err != nil {
		return domain.QuoteUpdate{}, err
	}

	return update, nil
}
