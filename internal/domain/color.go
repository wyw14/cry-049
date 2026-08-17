package domain

import (
	"context"
	"time"
)

type Craft string

const (
	CraftWeaving    Craft = "weaving"
	CraftPrinting   Craft = "printing"
	CraftEmbroidery Craft = "embroidery"
	CraftKnitting   Craft = "knitting"
	CraftDyeing     Craft = "dyeing"
)

type ColorCard struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	HexValue  string    `json:"hex_value"`
	RGBValue  string    `json:"rgb_value,omitempty"`
	Crafts    []Craft   `json:"crafts"`
	Version   int       `json:"version"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *ColorCard) touch() {
	c.UpdatedAt = time.Now().UTC()
	c.Version++
}

func (c *ColorCard) Update(name, hex, rgb string, crafts []Craft) error {
	if name != "" {
		c.Name = name
	}
	if hex != "" {
		c.HexValue = hex
	}
	if rgb != "" {
		c.RGBValue = rgb
	}
	if crafts != nil {
		c.Crafts = crafts
	}
	c.touch()
	return nil
}

type ColorCardRepository interface {
	Create(ctx context.Context, c *ColorCard) error
	Get(ctx context.Context, id string) (*ColorCard, error)
	List(ctx context.Context, filter ColorCardFilter) ([]*ColorCard, int64, error)
	Update(ctx context.Context, c *ColorCard) error
	Delete(ctx context.Context, id string) error
}

type ColorCardFilter struct {
	Name     string
	Craft    Craft
	PageSize int
	Page     int
}
