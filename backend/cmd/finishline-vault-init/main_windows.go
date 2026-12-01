//go:build windows

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "FINISHLINE VAULT INITIALIZATION:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet(
		"finishline-vault-init",
		flag.ContinueOnError,
	)

	dataDir := flags.String(
		"data-dir",
		"",
		"Existing FINISHLINE data directory",
	)

	if err := flags.Parse(args); err != nil {
		return err
	}

	if len(flags.Args()) != 0 {
		return errors.New("unexpected positional arguments")
	}

	cfg, err := config.Load(config.Options{
		DataDir: *dataDir,
	})
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	fmt.Println("FINISHLINE EXISTING PROFILE VAULT CHECK")
	fmt.Println("---------------------------------------")
	fmt.Printf("Data directory: %s\n", cfg.DataDir)

	// 1. Require an existing regular SQLCipher database.
	databasePath := filepath.Join(
		cfg.DataDir,
		"finishline.db",
	)

	databaseInfo, err := os.Lstat(databasePath)
	if err != nil {
		return fmt.Errorf("inspect existing database: %w", err)
	}

	if !databaseInfo.Mode().IsRegular() {
		return errors.New("database is not a regular file")
	}

	// 2. Require the existing protected database key.
	databaseKeyPath := filepath.Join(
		cfg.DataDir,
		"keys",
		"database.key.dpapi",
	)

	keyInfo, err := os.Lstat(databaseKeyPath)
	if err != nil {
		return fmt.Errorf(
			"existing DPAPI database key is unavailable: %w",
			err,
		)
	}

	if !keyInfo.Mode().IsRegular() {
		return errors.New("DPAPI database key is not a regular file")
	}

	keyProvider, err := security.NewKeyProvider(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("initialize database key provider: %w", err)
	}

	databaseKey, err := keyProvider.LoadOrCreate(
		ctx,
		databasePath,
	)
	if err != nil {
		return fmt.Errorf("load existing database key: %w", err)
	}
	defer clear(databaseKey)

	// 3. Verify that the existing SQLCipher database opens
	// and passes SQLite integrity_check.
	database, err := sqlite.Open(
		ctx,
		sqlite.Config{
			Path:           databasePath,
			Key:            databaseKey,
			ReaderPoolSize: 1,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		return fmt.Errorf("open existing SQLCipher database: %w", err)
	}

	var integrity string

	integrityErr := database.Writer().
		QueryRowContext(
			ctx,
			"PRAGMA integrity_check",
		).
		Scan(&integrity)

	closeErr := database.Close()

	if integrityErr != nil || closeErr != nil {
		return errors.Join(
			fmt.Errorf("database integrity verification: %w", integrityErr),
			closeErr,
		)
	}

	if integrity != "ok" {
		return fmt.Errorf(
			"database integrity check returned %q",
			integrity,
		)
	}

	fmt.Println("Existing SQLCipher database: PASS")
	fmt.Println("Existing DPAPI database key: PASS")
	fmt.Println("Database integrity: PASS")

	// 4. Initialize the separate vault stores.
	masterStore, err := security.NewDPAPIVaultMasterKeyStore(
		cfg.DataDir,
	)
	if err != nil {
		return fmt.Errorf("initialize DPAPI vault store: %w", err)
	}

	metadataStore, err := security.NewFileVaultMetadataStore(
		cfg.DataDir,
	)
	if err != nil {
		return fmt.Errorf("initialize vault metadata store: %w", err)
	}

	// Inspect both stores before allowing initialization.
	existingMasterKey, masterErr := masterStore.LoadMasterKey(ctx)
	clear(existingMasterKey)

	existingMetadata, metadataErr := metadataStore.LoadMetadata(ctx)
	clear(existingMetadata)

	masterMissing := errors.Is(
		masterErr,
		security.ErrVaultStoreNotFound,
	)

	metadataMissing := errors.Is(
		metadataErr,
		security.ErrVaultStoreNotFound,
	)

	if masterErr != nil && !masterMissing {
		return fmt.Errorf("inspect existing vault master key: %w", masterErr)
	}

	if metadataErr != nil && !metadataMissing {
		return fmt.Errorf("inspect existing vault metadata: %w", metadataErr)
	}

	// A partial vault must never be silently repaired by generating
	// a different master key.
	if masterMissing != metadataMissing {
		return security.ErrVaultInitializationIncomplete
	}

	creatingNewVault := masterMissing && metadataMissing

	if creatingNewVault {
		// 5. Fail closed if the vault directory contains
		// any unexpected existing state.
		if err := requireDirectoryEmptyOrAbsent(
			filepath.Join(cfg.DataDir, "vault"),
		); err != nil {
			return fmt.Errorf("vault state preflight: %w", err)
		}

		// 6. Do not create a replacement master key if
		// encrypted attachment files already exist.
		if err := requireDirectoryEmptyOrAbsent(
			filepath.Join(cfg.DataDir, "attachments"),
		); err != nil {
			return fmt.Errorf("attachment state preflight: %w", err)
		}
	}

	manager, err := security.NewVaultManager(
		masterStore,
		metadataStore,
	)
	if err != nil {
		return fmt.Errorf("construct vault manager: %w", err)
	}

	// Open initializes a new vault only when both protected
	// master key and metadata are absent. Otherwise it validates
	// the existing vault.
	session, err := manager.Open(ctx)
	if err != nil {
		return fmt.Errorf("open or initialize vault: %w", err)
	}

	if err := session.Close(); err != nil {
		return fmt.Errorf("close initialized vault session: %w", err)
	}

	// 7. Reopen independently to verify persistent DPAPI storage
	// and authenticated metadata.
	reopened, err := manager.Open(ctx)
	if err != nil {
		return fmt.Errorf("verify persistent vault reopening: %w", err)
	}

	if err := reopened.Close(); err != nil {
		return fmt.Errorf("close verification session: %w", err)
	}

	fmt.Println("Vault master-key persistence: PASS")
	fmt.Println("Vault metadata authentication: PASS")
	fmt.Println("Vault reopening: PASS")

	if creatingNewVault {
		fmt.Println("Vault initialization: CREATED")
	} else {
		fmt.Println("Vault initialization: EXISTING VAULT VERIFIED")
	}

	fmt.Println()
	fmt.Println("RESULT: PASS")
	fmt.Println("Existing SQLCipher database was preserved.")
	fmt.Println("Existing database encryption key was preserved.")

	return nil
}

func requireDirectoryEmptyOrAbsent(path string) error {
	entries, err := os.ReadDir(path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if len(entries) != 0 {
		return fmt.Errorf(
			"%s contains %d existing entries; refusing new vault initialization",
			path,
			len(entries),
		)
	}

	return nil
}
