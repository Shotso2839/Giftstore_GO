package parser

import "context"

type CatalogSaver interface {
	UpsertCatalogGift(ctx context.Context, giftID string, name string) error
}
