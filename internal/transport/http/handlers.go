package http

import (
	"net/http"
	"strconv"
	"time"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	container *service.Container
}

func NewHandler(c *service.Container) *Handler { return &Handler{container: c} }

func (h *Handler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "ts": time.Now().UTC()})
}

func (h *Handler) Readyz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

// Users

func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.container.Stores.Users.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// Sources

type createSourceReq struct {
	Title          string     `json:"title" binding:"required"`
	AuthorName     string     `json:"author_name" binding:"required"`
	AuthorContact  string     `json:"author_contact,omitempty"`
	LicenseURL     string     `json:"license_url,omitempty"`
	CollectionTime time.Time  `json:"collection_time" binding:"required"`
	CommercialUse  bool       `json:"commercial_use"`
	EditorialUse   bool       `json:"editorial_use"`
	InternalUse    bool       `json:"internal_use"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	Region         string     `json:"region,omitempty"`
	Notes          string     `json:"notes,omitempty"`
}

func (h *Handler) ListSources(c *gin.Context) {
	filter := domain.SourceFilter{
		Status:   domain.SourceStatus(c.Query("status")),
		Keyword:  c.Query("keyword"),
		Page:     atoi(c.Query("page"), 1),
		PageSize: atoi(c.Query("page_size"), 20),
	}
	items, total, err := h.container.SourceService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.Source]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

func (h *Handler) CreateSource(c *gin.Context) {
	var req createSourceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	src, err := h.container.SourceService.Create(c.Request.Context(), application.CreateSourceInput{
		Title: req.Title, AuthorName: req.AuthorName, AuthorContact: req.AuthorContact,
		LicenseURL: req.LicenseURL, CollectionTime: req.CollectionTime,
		CommercialUse: req.CommercialUse, EditorialUse: req.EditorialUse, InternalUse: req.InternalUse,
		ExpiresAt: req.ExpiresAt, Region: req.Region, Notes: req.Notes,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, src)
}

func (h *Handler) GetSource(c *gin.Context) {
	src, err := h.container.SourceService.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, src)
}

func (h *Handler) ConfirmSource(c *gin.Context) {
	src, err := h.container.SourceService.Confirm(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, src)
}

func (h *Handler) RejectSource(c *gin.Context) {
	src, err := h.container.SourceService.Reject(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, src)
}

// Assets

type overrideColorsReq struct {
	Colors []string `json:"colors" binding:"required"`
}

type mergeAssetReq struct {
	TargetAssetID string `json:"target_asset_id" binding:"required"`
}

type replaceAssetReq struct {
	NewAssetID string `json:"new_asset_id" binding:"required"`
}

func (h *Handler) ListAssets(c *gin.Context) {
	filter := domain.AssetFilter{
		SourceID:        c.Query("source_id"),
		Status:          domain.AssetStatus(c.Query("status")),
		Keyword:         c.Query("keyword"),
		Color:           c.Query("color"),
		Page:            atoi(c.Query("page"), 1),
		PageSize:        atoi(c.Query("page_size"), 20),
		IncludeArchived: c.Query("include_archived") == "true",
	}
	items, total, err := h.container.AssetService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.Asset]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

func (h *Handler) GetAsset(c *gin.Context) {
	a, err := h.container.AssetService.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) UploadAsset(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	src := c.PostForm("source_id")
	title := c.PostForm("title")
	if src == "" || title == "" {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	fh, err := file.Open()
	if err != nil {
		respondError(c, err)
		return
	}
	defer fh.Close()
	data := make([]byte, file.Size)
	if _, err := fh.Read(data); err != nil {
		respondError(c, err)
		return
	}
	a, err := h.container.AssetService.Upload(c.Request.Context(), application.UploadAssetInput{
		SourceID: src,
		Title:    title,
		Filename: file.Filename,
		MimeType: file.Header.Get("Content-Type"),
		Data:     data,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

func (h *Handler) OverrideColors(c *gin.Context) {
	var req overrideColorsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	a, err := h.container.AssetService.OverrideColors(c.Request.Context(), c.Param("id"), req.Colors, actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) ActivateAsset(c *gin.Context) {
	a, err := h.container.AssetService.Activate(c.Request.Context(), c.Param("id"), actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) DeprecateAsset(c *gin.Context) {
	a, err := h.container.AssetService.Deprecate(c.Request.Context(), c.Param("id"), actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) MergeAsset(c *gin.Context) {
	var req mergeAssetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	a, err := h.container.AssetService.Merge(c.Request.Context(), c.Param("id"), req.TargetAssetID, actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) ReplaceAsset(c *gin.Context) {
	var req replaceAssetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	a, err := h.container.AssetService.Replace(c.Request.Context(), c.Param("id"), req.NewAssetID, actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) AssetHistory(c *gin.Context) {
	entries, err := h.container.AssetService.History(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": entries})
}

func (h *Handler) SearchSimilarAssets(c *gin.Context) {
	colors := c.QueryArray("color")
	if len(colors) == 0 {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}
	limit := atoi(c.Query("limit"), 10)
	assets, err := h.container.AssetService.SearchSimilar(c.Request.Context(), colors, limit)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, assets)
}

// Color cards

type createColorCardReq struct {
	Name     string         `json:"name" binding:"required"`
	Code     string         `json:"code" binding:"required"`
	HexValue string         `json:"hex_value" binding:"required"`
	RGBValue string         `json:"rgb_value,omitempty"`
	Crafts   []domain.Craft `json:"crafts,omitempty"`
}

func (h *Handler) ListColorCards(c *gin.Context) {
	filter := domain.ColorCardFilter{
		Name:     c.Query("name"),
		Craft:    domain.Craft(c.Query("craft")),
		Page:     atoi(c.Query("page"), 1),
		PageSize: atoi(c.Query("page_size"), 20),
	}
	items, total, err := h.container.ColorService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.ColorCard]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

func (h *Handler) CreateColorCard(c *gin.Context) {
	var req createColorCardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	card, err := h.container.ColorService.Create(c.Request.Context(), application.CreateColorCardInput{
		Name: req.Name, Code: req.Code, HexValue: req.HexValue, RGBValue: req.RGBValue, Crafts: req.Crafts,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, card)
}

func (h *Handler) GetColorCard(c *gin.Context) {
	card, err := h.container.ColorService.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, card)
}

type updateColorCardReq struct {
	Name     string         `json:"name,omitempty"`
	HexValue string         `json:"hex_value,omitempty"`
	RGBValue string         `json:"rgb_value,omitempty"`
	Crafts   []domain.Craft `json:"crafts,omitempty"`
}

func (h *Handler) UpdateColorCard(c *gin.Context) {
	var req updateColorCardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	card, err := h.container.ColorService.Update(c.Request.Context(), c.Param("id"), req.Name, req.HexValue, req.RGBValue, req.Crafts)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, card)
}

func (h *Handler) DeleteColorCard(c *gin.Context) {
	if err := h.container.ColorService.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, OKResp{Message: "deleted"})
}

// Schemes

type createSchemeReq struct {
	Name         string   `json:"name" binding:"required"`
	Description  string   `json:"description,omitempty"`
	AssetIDs     []string `json:"asset_ids,omitempty"`
	ColorCardIDs []string `json:"color_card_ids,omitempty"`
}

type addSchemeAssetReq struct {
	AssetID string `json:"asset_id" binding:"required"`
}

func (h *Handler) ListSchemes(c *gin.Context) {
	filter := domain.SchemeFilter{
		Status:   domain.SchemeStatus(c.Query("status")),
		Keyword:  c.Query("keyword"),
		AssetID:  c.Query("asset_id"),
		Page:     atoi(c.Query("page"), 1),
		PageSize: atoi(c.Query("page_size"), 20),
	}
	if c.Query("favorite") != "" {
		fav := c.Query("favorite") == "true"
		filter.Favorite = &fav
	}
	items, total, err := h.container.SchemeService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.Scheme]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

func (h *Handler) CreateScheme(c *gin.Context) {
	var req createSchemeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	sch, err := h.container.SchemeService.Create(c.Request.Context(), application.CreateSchemeInput{
		Name: req.Name, Description: req.Description, AssetIDs: req.AssetIDs, ColorCardIDs: req.ColorCardIDs,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, sch)
}

func (h *Handler) GetScheme(c *gin.Context) {
	sch, err := h.container.SchemeService.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) AddSchemeAsset(c *gin.Context) {
	var req addSchemeAssetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	sch, err := h.container.SchemeService.AddAsset(c.Request.Context(), c.Param("id"), req.AssetID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) RemoveSchemeAsset(c *gin.Context) {
	sch, err := h.container.SchemeService.RemoveAsset(c.Request.Context(), c.Param("id"), c.Param("asset_id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) SubmitScheme(c *gin.Context) {
	sch, err := h.container.SchemeService.Submit(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) ApproveScheme(c *gin.Context) {
	sch, err := h.container.SchemeService.Approve(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) RejectScheme(c *gin.Context) {
	sch, err := h.container.SchemeService.Reject(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) ArchiveScheme(c *gin.Context) {
	sch, err := h.container.SchemeService.Archive(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (h *Handler) ToggleFavoriteScheme(c *gin.Context) {
	sch, err := h.container.SchemeService.ToggleFavorite(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

// Exports

type createExportReq struct {
	SchemeID       string                 `json:"scheme_id" binding:"required"`
	Purpose        domain.ExportPurpose   `json:"purpose" binding:"required"`
	Notes          string                 `json:"notes,omitempty"`
	Watermark      domain.WatermarkPolicy `json:"watermark"`
	ValidFrom      time.Time              `json:"valid_from" binding:"required"`
	ValidUntil     time.Time              `json:"valid_until" binding:"required"`
	IdempotencyKey string                 `json:"idempotency_key,omitempty"`
}

func (h *Handler) ListExports(c *gin.Context) {
	filter := domain.ExportFilter{
		Status:   domain.ExportStatus(c.Query("status")),
		SchemeID: c.Query("scheme_id"),
		Purpose:  domain.ExportPurpose(c.Query("purpose")),
		Page:     atoi(c.Query("page"), 1),
		PageSize: atoi(c.Query("page_size"), 20),
	}
	items, total, err := h.container.ExportService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.ExportApplication]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

func (h *Handler) CreateExport(c *gin.Context) {
	var req createExportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrInvalidArgument)
		return
	}
	exp, err := h.container.ExportService.Apply(c.Request.Context(), application.CreateExportInput{
		SchemeID: req.SchemeID, ApplicantID: actorID(c), Purpose: req.Purpose, Notes: req.Notes,
		Watermark: req.Watermark, ValidFrom: req.ValidFrom, ValidUntil: req.ValidUntil,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exp)
}

func (h *Handler) GetExport(c *gin.Context) {
	exp, err := h.container.ExportService.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, exp)
}

func (h *Handler) ApproveExport(c *gin.Context) {
	exp, err := h.container.ExportService.Approve(c.Request.Context(), c.Param("id"), actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, exp)
}

func (h *Handler) RejectExport(c *gin.Context) {
	exp, err := h.container.ExportService.Reject(c.Request.Context(), c.Param("id"), actorID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, exp)
}

func (h *Handler) IssueExport(c *gin.Context) {
	packagePayload := []byte("offline-package-content")
	exp, err := h.container.ExportService.Issue(c.Request.Context(), c.Param("id"), packagePayload)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, exp)
}

func (h *Handler) RevokeExport(c *gin.Context) {
	exp, err := h.container.ExportService.Revoke(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, exp)
}

// Risks

func (h *Handler) ListRisks(c *gin.Context) {
	filter := domain.RiskFilter{
		Kind:     domain.RiskKind(c.Query("kind")),
		Severity: domain.RiskSeverity(c.Query("severity")),
		Page:     atoi(c.Query("page"), 1),
		PageSize: atoi(c.Query("page_size"), 20),
	}
	if c.Query("resolved") != "" {
		r := c.Query("resolved") == "true"
		filter.Resolved = &r
	}
	items, total, err := h.container.RiskService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.Risk]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

func (h *Handler) ResolveRisk(c *gin.Context) {
	if err := h.container.RiskService.Resolve(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, OKResp{Message: "resolved"})
}

// Audit

func (h *Handler) ListAudit(c *gin.Context) {
	filter := domain.AuditFilter{
		ActorID:    c.Query("actor_id"),
		Action:     domain.AuditAction(c.Query("action")),
		Resource:   c.Query("resource"),
		ResourceID: c.Query("resource_id"),
		Page:       atoi(c.Query("page"), 1),
		PageSize:   atoi(c.Query("page_size"), 20),
	}
	if c.Query("from") != "" {
		if t, err := time.Parse(time.RFC3339, c.Query("from")); err == nil {
			filter.From = t
		}
	}
	if c.Query("to") != "" {
		if t, err := time.Parse(time.RFC3339, c.Query("to")); err == nil {
			filter.To = t
		}
	}
	items, total, err := h.container.AuditService.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, PaginatedResp[*domain.AuditEntry]{Items: items, Total: total, Page: filter.Page, Size: filter.PageSize})
}

// Helpers

func atoi(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func actorID(c *gin.Context) string {
	if u, ok := c.Get("user"); ok {
		if user, ok := u.(*domain.User); ok {
			return user.ID
		}
	}
	return c.GetHeader("X-User-ID")
}
