package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	automaticDailyRetention  = 7
	automaticWeeklyRetention = 4

	automaticPrefix = "automatic-"
	automaticSuffix = ".flbackup"
	automaticLayout = "2006-01-02"
)

var (
	ErrAutomaticBackupBusy = errors.New(
		"automatic backup is already running",
	)

	ErrAutomaticBackupClosed = errors.New(
		"automatic backup service is closed",
	)

	ErrAutomaticBackupVerification = errors.New(
		"automatic backup verification failed",
	)
)

type AutomaticService struct {
	mu sync.Mutex

	service     *Service
	directory   string
	session     *security.VaultSession
	databaseKey []byte
	clock       clock.Clock

	lastVerifiedDay  string
	lastVerifiedPath string

	closed bool
}

type managedBackup struct {
	Name string
	Path string
	Date time.Time
}

func NewAutomaticService(
	database *sqlite.Database,
	dataDir string,
	session *security.VaultSession,
	databaseKey []byte,
	c clock.Clock,
) (*AutomaticService, error) {
	if database == nil ||
		session == nil ||
		c == nil ||
		len(databaseKey) != security.PurposeKeySize {

		return nil, errors.New(
			"automatic backup dependencies are invalid",
		)
	}

	service, err := NewService(
		database,
		dataDir,
	)
	if err != nil {
		return nil, err
	}

	ownedSession, err := session.CloneForBackup()
	if err != nil {
		return nil, err
	}

	return &AutomaticService{
		service: service,

		directory: filepath.Join(
			service.dataDir,
			"backups",
			"automatic",
		),

		session: ownedSession,

		databaseKey: append(
			[]byte(nil),
			databaseKey...,
		),

		clock: c,
	}, nil
}

func (s *AutomaticService) Close() error {
	if s == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	s.closed = true

	clear(s.databaseKey)
	s.databaseKey = nil

	s.lastVerifiedPath = ""
	s.lastVerifiedDay = ""

	return s.session.Close()
}

// RunIfDue verifies or creates one same-vault backup for the
// current UTC day.
//
// The return value is true only when a new verified archive
// has been published.
func (s *AutomaticService) RunIfDue(
	ctx context.Context,
) (bool, error) {
	if s == nil || ctx == nil {
		return false, errors.New(
			"automatic backup service and context are required",
		)
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	if !s.mu.TryLock() {
		return false, ErrAutomaticBackupBusy
	}
	defer s.mu.Unlock()

	if s.closed {
		return false, ErrAutomaticBackupClosed
	}

	now := s.clock.Now().UTC()

	if now.IsZero() || now.UnixMilli() < 0 {
		return false, errors.New(
			"invalid automatic backup clock",
		)
	}

	today := now.Format(automaticLayout)

	if s.lastVerifiedDay == today &&
		s.lastVerifiedPath != "" {

		info, err := os.Lstat(
			s.lastVerifiedPath,
		)

		if err == nil &&
			info.Mode().IsRegular() &&
			info.Size() > archiveHeaderSize {

			return false, nil
		}
	}

	if err := ensureBackupDirectory(
		filepath.Dir(s.directory),
	); err != nil {
		return false, err
	}

	if err := ensureBackupDirectory(
		s.directory,
	); err != nil {
		return false, err
	}

	var created bool

	err := s.session.WithBackupMaterial(
		ctx,
		func(masterKey, backupKey []byte) error {
			var err error

			created, err = s.runWithKeys(
				ctx,
				now,
				Keys{
					MasterKey:   masterKey,
					BackupKey:   backupKey,
					DatabaseKey: s.databaseKey,
				},
			)

			return err
		},
	)

	return created, err
}

func (s *AutomaticService) runWithKeys(
	ctx context.Context,
	now time.Time,
	keys Keys,
) (bool, error) {
	today := now.Format(automaticLayout)

	archives, err := listManagedBackups(
		s.directory,
	)
	if err != nil {
		return false, err
	}

	// Reopening FINISHLINE must not create another
	// archive when a valid backup already exists today.
	for _, archive := range archives {
		if archive.Date.Format(automaticLayout) != today {
			continue
		}

		if err := ctx.Err(); err != nil {
			return false, err
		}

		if err := verifyAutomaticArchive(
			ctx,
			s.directory,
			archive.Path,
			keys,
		); err == nil {
			s.lastVerifiedDay = today
			s.lastVerifiedPath = archive.Path

			return false, s.prune(
				ctx,
				today,
			)
		}

		// Preserve invalid or unreadable archive evidence.
		// Create a new archive instead of overwriting it.
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}

	work, err := os.MkdirTemp(
		s.directory,
		".automatic-work-*",
	)
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(work)

	stagedArchive := filepath.Join(
		work,
		"candidate.flbackup",
	)

	if _, err := s.service.Create(
		ctx,
		stagedArchive,
		keys,
	); err != nil {
		return false, fmt.Errorf(
			"create automatic backup: %w",
			err,
		)
	}

	// Do not publish or prune until an actual restore has
	// verified the archive, keys, database and attachments.
	if err := verifyAutomaticArchive(
		ctx,
		work,
		stagedArchive,
		keys,
	); err != nil {
		return false, err
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	key, err := id.NewUUIDv7At(now)
	if err != nil {
		return false, err
	}

	name := automaticPrefix +
		today +
		"-" +
		key.String() +
		automaticSuffix

	destination := filepath.Join(
		s.directory,
		name,
	)

	if err := publishNoReplace(
		stagedArchive,
		destination,
	); err != nil {
		return false, err
	}

	s.lastVerifiedDay = today
	s.lastVerifiedPath = destination

	// A valid new recovery point now exists.
	if err := s.prune(
		ctx,
		today,
	); err != nil {
		return true, err
	}

	return true, nil
}

func verifyAutomaticArchive(
	ctx context.Context,
	parent string,
	archivePath string,
	keys Keys,
) (resultErr error) {
	work, err := os.MkdirTemp(
		parent,
		".automatic-verify-*",
	)
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	target := filepath.Join(
		work,
		"restored-profile",
	)

	restored, err := NewRestoreService().Restore(
		ctx,
		archivePath,
		target,
		keys.BackupKey,
	)
	if err != nil {
		return fmt.Errorf(
			"%w: %v",
			ErrAutomaticBackupVerification,
			err,
		)
	}

	defer func() {
		resultErr = errors.Join(
			resultErr,
			restored.Close(),
		)
	}()

	if !bytes.Equal(
		restored.MasterKey,
		keys.MasterKey,
	) ||
		!bytes.Equal(
			restored.DatabaseKey,
			keys.DatabaseKey,
		) {

		return ErrAutomaticBackupVerification
	}

	return ctx.Err()
}

func ensureBackupDirectory(
	directory string,
) error {
	err := os.Mkdir(
		directory,
		0700,
	)
	if err != nil &&
		!errors.Is(err, os.ErrExist) {

		return err
	}

	info, err := os.Lstat(directory)
	if err != nil {
		return err
	}

	if !info.IsDir() ||
		info.Mode()&os.ModeSymlink != 0 {

		return errors.New(
			"automatic backup directory is invalid",
		)
	}

	return nil
}

func parseManagedBackupName(
	name string,
) (time.Time, bool) {
	value, ok := strings.CutPrefix(
		name,
		automaticPrefix,
	)
	if !ok {
		return time.Time{}, false
	}

	value, ok = strings.CutSuffix(
		value,
		automaticSuffix,
	)
	if !ok ||
		len(value) != 47 ||
		value[10] != '-' {

		return time.Time{}, false
	}

	date, err := time.Parse(
		automaticLayout,
		value[:10],
	)
	if err != nil {
		return time.Time{}, false
	}

	key, err := id.Parse(value[11:])
	if err != nil ||
		key.IsZero() ||
		key.String() != value[11:] {

		return time.Time{}, false
	}

	return date, true
}

func listManagedBackups(
	directory string,
) ([]managedBackup, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}

	archives := make(
		[]managedBackup,
		0,
	)

	for _, entry := range entries {
		date, ok := parseManagedBackupName(
			entry.Name(),
		)
		if !ok {
			continue
		}

		path := filepath.Join(
			directory,
			entry.Name(),
		)

		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if err != nil {
			return nil, err
		}

		if !info.Mode().IsRegular() ||
			info.Size() <= archiveHeaderSize {

			continue
		}

		archives = append(
			archives,
			managedBackup{
				Name: entry.Name(),
				Path: path,
				Date: date,
			},
		)
	}

	sort.Slice(
		archives,
		func(i, j int) bool {
			return archives[i].Name >
				archives[j].Name
		},
	)

	return archives, nil
}

func retentionVictims(
	archives []managedBackup,
	today string,
) []managedBackup {
	daily := make(map[string]bool)
	weeks := make(map[string]bool)

	weeklyCount := 0

	var victims []managedBackup

	for _, archive := range archives {
		date := archive.Date.Format(
			automaticLayout,
		)

		// Preserve future-dated recovery points when
		// the device clock has moved backwards.
		if date > today {
			continue
		}

		year, week := archive.Date.ISOWeek()

		weekKey := fmt.Sprintf(
			"%04d-W%02d",
			year,
			week,
		)

		if date == today {
			daily[date] = true
			weeks[weekKey] = true

			// Preserve today's competing recovery points.
			continue
		}

		if daily[date] {
			victims = append(
				victims,
				archive,
			)
			continue
		}

		if len(daily) < automaticDailyRetention {
			daily[date] = true
			weeks[weekKey] = true
			continue
		}

		if !weeks[weekKey] &&
			weeklyCount < automaticWeeklyRetention {

			weeks[weekKey] = true
			weeklyCount++
			continue
		}

		victims = append(
			victims,
			archive,
		)
	}

	return victims
}

func (s *AutomaticService) prune(
	ctx context.Context,
	today string,
) error {
	archives, err := listManagedBackups(
		s.directory,
	)
	if err != nil {
		return err
	}

	victims := retentionVictims(
		archives,
		today,
	)

	for _, victim := range victims {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := os.Remove(
			victim.Path,
		); err != nil &&
			!errors.Is(err, os.ErrNotExist) {

			return err
		}
	}

	return nil
}
