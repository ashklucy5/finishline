//go:build windows

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "FINISHLINE BACKUP EXPORT:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet(
		"finishline-backup-export",
		flag.ContinueOnError,
	)

	dataDir := flags.String(
		"data-dir",
		"",
		"Existing FINISHLINE data directory; defaults to application configuration",
	)

	outputPath := flags.String(
		"output",
		"",
		"Destination path for the FLBKUP02 archive",
	)

	if err := flags.Parse(args); err != nil {
		return err
	}

	if len(flags.Args()) != 0 {
		return errors.New("unexpected positional arguments")
	}

	if strings.TrimSpace(*outputPath) == "" {
		return errors.New("--output is required")
	}

	// Resolve the same application data directory used by FINISHLINE.
	cfg, err := config.Load(config.Options{
		DataDir: *dataDir,
	})
	if err != nil {
		return fmt.Errorf("load FINISHLINE configuration: %w", err)
	}

	databasePath := filepath.Join(
		cfg.DataDir,
		"finishline.db",
	)

	// Never create a replacement database or export an empty profile.
	databaseInfo, err := os.Lstat(databasePath)
	if err != nil {
		return fmt.Errorf(
			"cannot find existing FINISHLINE database at %s: %w",
			databasePath,
			err,
		)
	}

	if !databaseInfo.Mode().IsRegular() {
		return errors.New("FINISHLINE database is not a regular file")
	}

	absoluteOutput, err := filepath.Abs(*outputPath)
	if err != nil {
		return fmt.Errorf("resolve archive destination: %w", err)
	}

	if !strings.EqualFold(
		filepath.Ext(absoluteOutput),
		".flbackup",
	) {
		return errors.New("archive filename must end in .flbackup")
	}

	if _, err := os.Lstat(absoluteOutput); err == nil {
		return errors.New("backup destination already exists; choose another filename")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect archive destination: %w", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	fmt.Println("FINISHLINE PORTABLE BACKUP")
	fmt.Println("--------------------------")
	fmt.Printf("Data directory: %s\n", cfg.DataDir)
	fmt.Printf("Database: %s\n", databasePath)

	// Load the existing Windows DPAPI-protected vault master key.
	masterStore, err := security.NewDPAPIVaultMasterKeyStore(
		cfg.DataDir,
	)
	if err != nil {
		return fmt.Errorf("initialize DPAPI master-key store: %w", err)
	}

	masterKey, err := masterStore.LoadMasterKey(ctx)
	if err != nil {
		return fmt.Errorf("load existing DPAPI master key: %w", err)
	}
	defer clear(masterKey)

	// Load the existing database key.
	// Because the database already exists, a missing protected key
	// must cause an error rather than generating a replacement.
	keyProvider, err := security.NewKeyProvider(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("initialize DPAPI database-key provider: %w", err)
	}

	databaseKey, err := keyProvider.LoadOrCreate(
		ctx,
		databasePath,
	)
	if err != nil {
		return fmt.Errorf("load existing DPAPI database key: %w", err)
	}
	defer clear(databaseKey)

	// Open the existing encrypted database.
	database, err := sqlite.Open(
		ctx,
		sqlite.Config{
			Path:           databasePath,
			Key:            databaseKey,
			ReaderPoolSize: 4,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		return fmt.Errorf("open existing SQLCipher database: %w", err)
	}

	databaseClosed := false

	defer func() {
		if !databaseClosed {
			_ = database.Close()
		}
	}()

	// Construct the existing backup service.
	service, err := backup.NewService(
		database,
		cfg.DataDir,
	)
	if err != nil {
		return fmt.Errorf("initialize backup service: %w", err)
	}

	// Generate a portable 256-bit recovery key.
	recoveryKey, err := backup.GenerateRecoveryKey()
	if err != nil {
		return fmt.Errorf("generate recovery key: %w", err)
	}

	credential, err := backup.NewRecoveryKeyCredential(
		recoveryKey,
	)
	if err != nil {
		return fmt.Errorf("initialize recovery credential: %w", err)
	}
	defer credential.Close()

	fmt.Println("Creating encrypted portable archive...")

	manifest, createErr := service.CreatePortable(
		ctx,
		absoluteOutput,
		backup.Keys{
			MasterKey:   masterKey,
			DatabaseKey: databaseKey,
		},
		credential,
	)

	closeErr := database.Close()
	databaseClosed = true

	if createErr != nil {
		return errors.Join(
			fmt.Errorf("create portable archive: %w", createErr),
			closeErr,
		)
	}

	if closeErr != nil {
		return fmt.Errorf("close SQLCipher database: %w", closeErr)
	}

	// Independently verify the resulting archive header.
	archiveInfo, err := os.Stat(absoluteOutput)
	if err != nil {
		return fmt.Errorf("inspect completed archive: %w", err)
	}

	if !archiveInfo.Mode().IsRegular() ||
		archiveInfo.Size() <= 40 {
		return errors.New("completed portable archive is invalid or empty")
	}

	archiveFile, err := os.Open(absoluteOutput)
	if err != nil {
		return fmt.Errorf("open completed archive for verification: %w", err)
	}

	var magic [8]byte

	_, readErr := io.ReadFull(archiveFile, magic[:])
	closeArchiveErr := archiveFile.Close()

	if readErr != nil {
		return fmt.Errorf("read portable archive header: %w", readErr)
	}

	if closeArchiveErr != nil {
		return fmt.Errorf("close portable archive: %w", closeArchiveErr)
	}

	if string(magic[:]) != "FLBKUP02" {
		return errors.New("archive format verification failed")
	}

	fmt.Println()
	fmt.Println("PORTABLE BACKUP CREATED SUCCESSFULLY")
	fmt.Println("------------------------------------")
	fmt.Println("Result: PASS")
	fmt.Println("Format: FLBKUP02")
	fmt.Printf("Archive: %s\n", absoluteOutput)
	fmt.Printf("Size: %d bytes\n", archiveInfo.Size())
	fmt.Printf("Schema version: %s\n", manifest.SchemaVersion)
	fmt.Printf("Files included: %d\n", len(manifest.Files))

	fmt.Println()
	fmt.Println("YOUR PORTABLE RECOVERY KEY")
	fmt.Println("------------------------------------")
	fmt.Println(recoveryKey)
	fmt.Println("------------------------------------")
	fmt.Println("SAVE THIS KEY SECURELY.")
	fmt.Println("It cannot be recovered from the archive if lost.")
	fmt.Println("Do not share it or upload it to source control.")

	return nil
}
