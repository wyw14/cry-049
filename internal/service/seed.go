package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
)

// SeedData seeds the in-memory container with a small, deterministic demo dataset.
// It is safe to call multiple times: existing IDs are skipped because each repository
// Create method returns ErrAlreadyExists for duplicate IDs.
func SeedData(c *Container) error {
	ctx := context.Background()
	if err := SeedUsers(c); err != nil {
		return err
	}
	sources := []*domain.Source{
		{
			ID: "src-cloud-mountain", Title: "云山纹样采集", AuthorName: "李纹样",
			LicenseURL: "https://example.local/license/cloud", CollectionTime: parseTime("2025-09-01T00:00:00Z"),
			Authorization: domain.AuthorizationScope{
				CommercialUse: true, EditorialUse: true, InternalUse: true,
				ExpiresAt: timePtr(parseTime("2027-12-31T23:59:59Z")), Region: "CN-SW",
			},
			Status: domain.SourceStatusConfirmed, Notes: "来源于本地非遗博物馆授权",
		},
		{
			ID: "src-river-flow", Title: "江流纹样采集", AuthorName: "李纹样",
			LicenseURL: "https://example.local/license/river", CollectionTime: parseTime("2025-10-12T00:00:00Z"),
			Authorization: domain.AuthorizationScope{
				CommercialUse: false, EditorialUse: true, InternalUse: true, Region: "CN-SE",
			},
			Status: domain.SourceStatusConfirmed, Notes: "内部使用授权",
		},
		{
			ID: "src-unknown-trial", Title: "待确认来源", AuthorName: "匿名",
			CollectionTime: parseTime("2025-11-01T00:00:00Z"),
			Status:         domain.SourceStatusUnconfirmed, Notes: "尚未签署协议",
		},
	}
	for _, s := range sources {
		_ = c.Stores.Sources.Create(ctx, s)
	}

	assets := []*domain.Asset{
		{
			ID: "asset-cloud-001", SourceID: "src-cloud-mountain", Title: "云山主纹样",
			Sha256: hashOf("cloud-001"), MimeType: "image/png", SizeBytes: 102400,
			OriginalKey: "cloud/001.png", ThumbnailKey: "cloud/001_thumb.png",
			DominantColors: []string{"#2F4F6F", "#B0C4DE"}, Status: domain.AssetStatusActive,
		},
		{
			ID: "asset-cloud-002", SourceID: "src-cloud-mountain", Title: "云山辅纹样",
			Sha256: hashOf("cloud-002"), MimeType: "image/png", SizeBytes: 98000,
			OriginalKey: "cloud/002.png", ThumbnailKey: "cloud/002_thumb.png",
			DominantColors: []string{"#1A2B3C", "#3F5C7A"}, Status: domain.AssetStatusActive,
		},
		{
			ID: "asset-river-001", SourceID: "src-river-flow", Title: "江流主纹样",
			Sha256: hashOf("river-001"), MimeType: "image/jpeg", SizeBytes: 88000,
			OriginalKey: "river/001.jpg", ThumbnailKey: "river/001_thumb.jpg",
			DominantColors: []string{"#1B4F72", "#5DADE2"}, Status: domain.AssetStatusActive,
		},
		{
			ID: "asset-draft-001", SourceID: "src-unknown-trial", Title: "待入库草稿",
			Sha256: hashOf("draft-001"), MimeType: "image/webp", SizeBytes: 76000,
			OriginalKey: "draft/001.webp", ThumbnailKey: "draft/001_thumb.webp",
			DominantColors: []string{"#000000", "#FFFFFF"}, Status: domain.AssetStatusDraft,
		},
	}
	for _, a := range assets {
		_ = c.Stores.Assets.Create(ctx, a)
	}

	cards := []*domain.ColorCard{
		{ID: "color-azure", Name: "云青", Code: "CA-001", HexValue: "#2F4F6F", RGBValue: "47,79,111", Crafts: []domain.Craft{domain.CraftWeaving, domain.CraftPrinting}, Status: "active", Version: 1},
		{ID: "color-mist", Name: "雾白", Code: "CA-002", HexValue: "#B0C4DE", RGBValue: "176,196,222", Crafts: []domain.Craft{domain.CraftPrinting, domain.CraftDyeing}, Status: "active", Version: 1},
		{ID: "color-ink", Name: "墨黑", Code: "CA-003", HexValue: "#1A2B3C", RGBValue: "26,43,60", Crafts: []domain.Craft{domain.CraftWeaving, domain.CraftKnitting}, Status: "active", Version: 1},
		{ID: "color-river", Name: "江蓝", Code: "CA-004", HexValue: "#1B4F72", RGBValue: "27,79,114", Crafts: []domain.Craft{domain.CraftDyeing, domain.CraftPrinting}, Status: "active", Version: 1},
		{ID: "color-azure-v2", Name: "云青-修订", Code: "CA-005", HexValue: "#2A4A6A", RGBValue: "42,74,106", Crafts: []domain.Craft{domain.CraftEmbroidery}, Status: "active", Version: 2},
	}
	for _, c2 := range cards {
		_ = c.Stores.Cards.Create(ctx, c2)
	}

	schemes := []*domain.Scheme{
		{
			ID: "scheme-spring-2026", Name: "春日山水-2026", Description: "春季新品云山主方案",
			Status: domain.SchemeStatusApproved, Version: 1,
			AssetRefs: []domain.SchemeAssetRef{
				{AssetID: "asset-cloud-001", DisplayOrder: 0},
				{AssetID: "asset-cloud-002", DisplayOrder: 1},
			},
			PaletteRefs: []domain.SchemePaletteRef{
				{ColorCardID: "color-azure"},
				{ColorCardID: "color-mist"},
			},
		},
		{
			ID: "scheme-river-summer", Name: "夏日江流-2026", Description: "夏季新品江流方案",
			Status: domain.SchemeStatusSubmitted, Favorite: true, Version: 1,
			AssetRefs: []domain.SchemeAssetRef{
				{AssetID: "asset-river-001", DisplayOrder: 0},
			},
			PaletteRefs: []domain.SchemePaletteRef{
				{ColorCardID: "color-river"},
			},
		},
		{
			ID: "scheme-draft-autumn", Name: "秋日草稿", Description: "尚未提交的草稿方案",
			Status: domain.SchemeStatusDraft, Version: 1,
		},
	}
	for _, s := range schemes {
		_ = c.Stores.Schemes.Create(ctx, s)
	}
	return nil
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Now().UTC()
	}
	return t
}

func timePtr(t time.Time) *time.Time { return &t }

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
