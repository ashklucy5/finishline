package bootstrap

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/app"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

var ErrAIProviderVaultUnavailable = errors.New(
	"AI provider credentials require an unlocked protected vault",
)

type AIProviderRuntime struct {
	credentials *security.ProviderCredentialStore
	preview     *app.AIObjectivePreviewService
	saved       *app.SavedAIObjectivePreviewService
	transferred bool
}

func NewAIProviderRuntime(
	dataDir string,
	vaultSession *security.VaultSession,
	database *platformsqlite.Database,
	tasks app.SavedAITaskReader,
) (*AIProviderRuntime, error) {
	if strings.TrimSpace(dataDir) == "" ||
		vaultSession == nil ||
		database == nil ||
		tasks == nil {
		return nil, ErrAIProviderVaultUnavailable
	}

	credentialKey, err := vaultSession.DeriveKey(
		security.KeyPurposeProviderCredential,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"derive AI provider credential key: %w",
			err,
		)
	}
	defer clear(credentialKey)

	credentialPath := filepath.Join(
		dataDir,
		"ai-provider-credentials.enc",
	)

	credentialStore, err := security.NewProviderCredentialStore(
		credentialPath,
		credentialKey,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize encrypted AI provider credentials: %w",
			err,
		)
	}

	closeOnError := true

	defer func() {
		if closeOnError {
			_ = credentialStore.Close()
		}
	}()

	router, err := app.NewAIProviderFallbackEvaluator(credentialStore)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize AI provider fallback router: %w",
			err,
		)
	}

	providers := map[app.AIProviderChoice]app.AIObjectiveEvaluator{
		app.AIProviderAuto:        router,
		app.AIProviderGroq:        router,
		app.AIProviderOpenRouter:  router,
		app.AIProviderDeepSeek:    router,
		app.AIProviderHuggingFace: router,
	}

	preview, err := app.NewAIObjectivePreviewService(providers)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize AI objective preview service: %w",
			err,
		)
	}

	saved, err := NewSavedAIObjectivePreview(
		database,
		tasks,
		preview,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize saved AI objective preview: %w",
			err,
		)
	}

	runtime := &AIProviderRuntime{
		credentials: credentialStore,
		preview:     preview,
		saved:       saved,
	}

	closeOnError = false

	return runtime, nil
}

func (r *AIProviderRuntime) Install(
	application *app.Application,
) error {
	if r == nil ||
		application == nil ||
		r.credentials == nil ||
		r.preview == nil ||
		r.saved == nil ||
		r.transferred {
		return ErrAIProviderVaultUnavailable
	}

	if err := application.SetAIProviderRuntime(
		r.credentials,
		r.preview,
		r.saved,
	); err != nil {
		return err
	}

	r.transferred = true

	return nil
}

func (r *AIProviderRuntime) Close() error {
	if r == nil || r.transferred || r.credentials == nil {
		return nil
	}

	return r.credentials.Close()
}
