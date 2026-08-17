package service

import (
	"context"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/platform/adapter"
	"github.com/cry049/pattern-platform/internal/platform/storage"
	"github.com/cry049/pattern-platform/internal/repository"
)

type Container struct {
	Stores *application.Stores

	SourceService *application.SourceService
	AssetService  *application.AssetService
	ColorService  *application.ColorCardService
	SchemeService *application.SchemeService
	ExportService *application.ExportService
	RiskService   *application.RiskService
	AuditService  *application.AuditService
}

func NewMemoryContainer(storageRoot string) (*Container, error) {
	store := repository.NewMemoryStore()
	ls, err := storage.NewLocalStorage(storageRoot, 50*1024*1024, []string{"image/png", "image/jpeg", "image/webp", "application/zip"})
	if err != nil {
		return nil, err
	}
	notifier := adapter.NewLocalNotificationAdapter()
	callback := adapter.NewLocalCallbackAdapter()
	scheduler := adapter.NewLocalSchedulerAdapter()

	userRepo := repository.NewMemoryUserRepo(store)
	sourceRepo := repository.NewMemorySourceRepo(store)
	assetRepo := repository.NewMemoryAssetRepo(store)
	cardRepo := repository.NewMemoryColorCardRepo(store)
	schemeRepo := repository.NewMemorySchemeRepo(store)
	exportRepo := repository.NewMemoryExportRepo(store)
	riskRepo := repository.NewMemoryRiskRepo(store)
	auditRepo := repository.NewMemoryAuditRepo(store)

	stores := &application.Stores{
		Users:     userRepo,
		Sources:   sourceRepo,
		Assets:    assetRepo,
		Cards:     cardRepo,
		Schemes:   schemeRepo,
		Exports:   exportRepo,
		Risks:     riskRepo,
		Audits:    auditRepo,
		Storage:   ls,
		Notifier:  notifier,
		Callback:  callback,
		Scheduler: scheduler,
	}

	storageFile := NewStorageFileAdapter(ls)
	notifierAdapter := &NotifierAdapter{A: notifier}
	schedulerAdapter := &SchedulerAdapter{A: scheduler}

	srcSvc := application.NewSourceService(sourceRepo, auditRepo, riskRepo, notifierAdapter)
	assetSvc := application.NewAssetService(assetRepo, sourceRepo, schemeRepo, cardRepo, riskRepo, auditRepo, storageFile, notifierAdapter)
	colorSvc := application.NewColorCardService(cardRepo, auditRepo)
	schemeSvc := application.NewSchemeService(schemeRepo, assetRepo, sourceRepo, auditRepo, riskRepo, notifierAdapter)
	exportSvc := application.NewExportService(exportRepo, schemeRepo, assetRepo, sourceRepo, storageFile, auditRepo, riskRepo, notifierAdapter, schedulerAdapter)
	riskSvc := application.NewRiskService(riskRepo, sourceRepo, assetRepo, schemeRepo, exportRepo, auditRepo)
	auditSvc := application.NewAuditService(auditRepo)

	return &Container{
		Stores:        stores,
		SourceService: srcSvc,
		AssetService:  assetSvc,
		ColorService:  colorSvc,
		SchemeService: schemeSvc,
		ExportService: exportSvc,
		RiskService:   riskSvc,
		AuditService:  auditSvc,
	}, nil
}

func SeedUsers(c *Container) error {
	users := []*domain.User{
		{ID: "user-admin", Username: "alice.admin", Email: "alice@pattern.local", Role: domain.RoleAdmin, Status: "active"},
		{ID: "user-reviewer", Username: "bob.reviewer", Email: "bob@pattern.local", Role: domain.RoleReviewer, Status: "active"},
		{ID: "user-designer", Username: "carol.designer", Email: "carol@pattern.local", Role: domain.RoleDesigner, Status: "active"},
		{ID: "user-visitor", Username: "dave.visitor", Email: "dave@pattern.local", Role: domain.RoleVisitor, Status: "active"},
	}
	for _, u := range users {
		if err := c.Stores.Users.Upsert(context.Background(), u); err != nil {
			return err
		}
	}
	return nil
}
