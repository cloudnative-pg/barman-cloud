/*
Copyright © contributors to CloudNativePG, established as
CloudNativePG a Series of LF Projects, LLC.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

package restorer

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/cloudnative-pg/machinery/pkg/log"

	"github.com/cloudnative-pg/barman-cloud/internal/cmdexec"
	"github.com/cloudnative-pg/barman-cloud/pkg/spool"
	"github.com/cloudnative-pg/barman-cloud/pkg/utils"
)

const (
	endOfWALStreamFlagFilename = "end-of-wal-stream"
	endOfWALStreamFlagPrefix   = endOfWALStreamFlagFilename + "-"
)

var (
	walSegmentRe = regexp.MustCompile(`^([0-9A-F]{8})[0-9A-F]{16}$`)

	// validWALNameRe matches the WAL filename grammar accepted by
	// barman.xlog.is_any_xlog_file without allowing path separators.
	validWALNameRe = regexp.MustCompile(
		`^[0-9A-Fa-f]{8}(?:[0-9A-Fa-f]{16}(?:\.[0-9A-Fa-f]{8}\.backup|\.partial)?|\.history)$`,
	)
)

// ErrWALNotFound is returned when the WAL is not found in the cloud archive
var ErrWALNotFound = errors.New("WAL not found")

// ErrConnectivity is returned when barman-cloud-wal-restore fails due to a
// connectivity issue with the object storage
var ErrConnectivity = errors.New("connectivity failure")

// ErrInvalidWALName is returned when the WAL name is not valid
var ErrInvalidWALName = errors.New("invalid WAL name")

// ErrCLIError is returned when barman-cloud-wal-restore fails with a CLI error
// for a valid WAL name
var ErrCLIError = errors.New("CLI error")

// ErrGeneric is returned when barman-cloud-wal-restore fails with a generic
// error
var ErrGeneric = errors.New("generic error")

// ErrUnrecognizedExitCode is returned when barman-cloud-wal-restore exits with
// an unrecognized exit code
var ErrUnrecognizedExitCode = errors.New("unrecognized exit code")

// WALRestorer is a structure containing every info needed to restore
// some WALs from the object storage
type WALRestorer struct {
	// The spool of WAL files to be archived in parallel
	spool *spool.WALSpool

	// The environment that should be used to invoke barman-cloud-wal-archive
	env []string
}

// Result is the structure filled by the restore process on completion
type Result struct {
	// The name of the WAL file to restore
	WalName string

	// Where to store the restored WAL file
	DestinationPath string

	// If not nil, this is the error that has been detected
	Err error

	// The time when we started barman-cloud-wal-archive
	StartTime time.Time

	// The time when end barman-cloud-wal-archive ended
	EndTime time.Time
}

// New creates a new WAL restorer
func New(
	ctx context.Context,
	env []string,
	spoolDirectory string,
) (restorer *WALRestorer, err error) {
	contextLog := log.FromContext(ctx)
	var walRecoverSpool *spool.WALSpool

	if walRecoverSpool, err = spool.New(spoolDirectory); err != nil {
		contextLog.Info("Cannot initialize the WAL spool", "spoolDirectory", spoolDirectory)
		return nil, fmt.Errorf("while creating spool directory: %w", err)
	}

	restorer = &WALRestorer{
		spool: walRecoverSpool,
		env:   env,
	}
	return restorer, nil
}

// RestoreFromSpool restores a certain file from the spool, returning a boolean flag indicating
// is the file was in the spool or not. If the file was in the spool, it will be moved into the
// specified destination path
func (restorer *WALRestorer) RestoreFromSpool(walName, destinationPath string) (wasInSpool bool, err error) {
	err = restorer.spool.MoveOut(walName, destinationPath)
	switch {
	case err == spool.ErrorNonExistentFile:
		return false, nil

	case err != nil:
		return false, err

	default:
		return true, nil
	}
}

// SetEndOfWALStream add end-of-wal-stream in the spool directory.
//
// Deprecated: use SetEndOfWALStreamFromResults to avoid sharing the same marker
// across WAL timelines.
func (restorer *WALRestorer) SetEndOfWALStream() error {
	return restorer.setEndOfWALStream(endOfWALStreamFlagFilename)
}

// SetEndOfWALStreamFromResults sets timeline-scoped end-of-wal-stream markers
// for missing regular WAL segment files in the passed restore results. It
// returns true if any marker was set or already present.
func (restorer *WALRestorer) SetEndOfWALStreamFromResults(results []Result) (markerSet bool, err error) {
	timelines := make(map[uint32]struct{})
	for _, result := range results {
		if !errors.Is(result.Err, ErrWALNotFound) {
			continue
		}

		timeline, err := timelineFromWALName(result.WalName)
		if err != nil {
			continue
		}
		timelines[timeline] = struct{}{}
	}

	for timeline := range timelines {
		if err := restorer.setEndOfWALStream(endOfWALStreamFlagName(timeline)); err != nil {
			return false, err
		}
	}

	return len(timelines) > 0, nil
}

func (restorer *WALRestorer) setEndOfWALStream(flagName string) error {
	contains, err := restorer.isEndOfWALStream(flagName)
	if err != nil {
		return err
	}

	if contains {
		return nil
	}

	err = restorer.spool.Touch(flagName)
	if err != nil {
		return err
	}

	return nil
}

// IsEndOfWALStream check whether end-of-wal-stream flag is presents in the spool directory.
//
// Deprecated: use ConsumeEndOfWALStreamForWAL to avoid sharing the same marker
// across WAL timelines.
func (restorer *WALRestorer) IsEndOfWALStream() (bool, error) {
	return restorer.isEndOfWALStream(endOfWALStreamFlagFilename)
}

// ConsumeEndOfWALStreamForWAL removes and returns whether an end-of-wal-stream
// marker is present for the requested WAL segment's timeline. Non-WAL names do
// not consume markers.
func (restorer *WALRestorer) ConsumeEndOfWALStreamForWAL(walName string) (markerConsumed bool, err error) {
	timeline, err := timelineFromWALName(walName)
	if err != nil {
		return false, nil
	}

	containsLegacy, err := restorer.isEndOfWALStream(endOfWALStreamFlagFilename)
	if err != nil {
		return false, err
	}
	if containsLegacy {
		if err := restorer.resetEndOfWalStream(endOfWALStreamFlagFilename); err != nil {
			return false, err
		}
	}

	markerConsumed, err = restorer.isEndOfWALStream(endOfWALStreamFlagName(timeline))
	if err != nil {
		return false, err
	}
	if !markerConsumed {
		return false, nil
	}

	if err := restorer.resetEndOfWalStream(endOfWALStreamFlagName(timeline)); err != nil {
		return false, err
	}
	return true, nil
}

func (restorer *WALRestorer) isEndOfWALStream(flagName string) (bool, error) {
	isEOS, err := restorer.spool.Contains(flagName)
	if err != nil {
		return false, fmt.Errorf("failed to check end-of-wal-stream flag: %w", err)
	}

	return isEOS, nil
}

// ClearEndOfWALStream removes the end-of-wal-stream markers of every WAL
// timeline, including the legacy timeline-agnostic one. Unlike
// ConsumeEndOfWALStreamForWAL it does not depend on a WAL name, so it fits
// callers that must discard markers they did not set (e.g. pg_rewind).
func (restorer *WALRestorer) ClearEndOfWALStream() error {
	if err := restorer.spool.RemoveByPrefix(endOfWALStreamFlagFilename); err != nil {
		return fmt.Errorf("failed to remove end-of-wal-stream markers: %w", err)
	}
	return nil
}

// ResetEndOfWalStream remove end-of-wal-stream flag from the spool directory.
//
// Deprecated: use ConsumeEndOfWALStreamForWAL to avoid sharing the same
// marker across WAL timelines, or ClearEndOfWALStream to discard every marker.
func (restorer *WALRestorer) ResetEndOfWalStream() error {
	return restorer.resetEndOfWalStream(endOfWALStreamFlagFilename)
}

func (restorer *WALRestorer) resetEndOfWalStream(flagName string) error {
	err := restorer.spool.Remove(flagName)
	if err != nil {
		return fmt.Errorf("failed to remove end-of-wal-stream flag: %w", err)
	}

	return nil
}

func endOfWALStreamFlagName(timeline uint32) string {
	return fmt.Sprintf("%s%08X", endOfWALStreamFlagPrefix, timeline)
}

// isValidWALName reports whether walName matches the PostgreSQL/Barman WAL
// filename grammar with no path separators.
func isValidWALName(walName string) bool {
	return validWALNameRe.MatchString(walName)
}

// timelineFromWALName extracts the timeline from a regular WAL segment file
// name. It fails with ErrInvalidWALName for any other name.
func timelineFromWALName(walName string) (uint32, error) {
	subMatches := walSegmentRe.FindStringSubmatch(path.Base(walName))
	if subMatches == nil {
		return 0, ErrInvalidWALName
	}

	timeline, _ := strconv.ParseUint(subMatches[1], 16, 32) // 8 hex digits always fit
	return uint32(timeline), nil
}

// RestoreList restores a list of WALs. The first WAL of the list will go directly into the
// destination path, the others will be adopted by the spool
func (restorer *WALRestorer) RestoreList(
	ctx context.Context,
	fetchList []string,
	destinationPath string,
	options []string,
) (resultList []Result) {
	resultList = make([]Result, len(fetchList))
	contextLog := log.FromContext(ctx)
	var waitGroup sync.WaitGroup

	for idx := range fetchList {
		waitGroup.Add(1)
		go func(walIndex int) {
			result := &resultList[walIndex]
			result.WalName = fetchList[walIndex]

			// Determine where to download the file
			var downloadPath string
			if walIndex == 0 {
				// The WAL that PostgreSQL requested will go directly
				// to the destination path (no staging needed)
				downloadPath = destinationPath
				result.DestinationPath = destinationPath
			} else {
				// Prefetched WALs go to a temp file first to avoid race conditions
				// where MoveOut could read a partially-written file
				downloadPath = restorer.spool.TempFileName(result.WalName)
				result.DestinationPath = restorer.spool.FileName(result.WalName)
			}

			result.StartTime = time.Now()
			result.Err = restorer.RestoreContext(ctx, fetchList[walIndex], downloadPath, options)
			result.EndTime = time.Now()

			// For prefetched WALs, commit the temp file to make it visible,
			// or clean up on failure
			if walIndex != 0 {
				if result.Err == nil {
					if commitErr := restorer.spool.Commit(result.WalName); commitErr != nil {
						result.Err = commitErr
					}
				} else if !errors.Is(result.Err, ErrInvalidWALName) {
					// Clean up failed temp file
					restorer.spool.CleanupTemp(result.WalName)
				}
			}

			elapsedWalTime := result.EndTime.Sub(result.StartTime)
			if result.Err == nil {
				contextLog.Info(
					"Restored WAL file",
					"walName", result.WalName,
					"startTime", result.StartTime,
					"endTime", result.EndTime,
					"elapsedWalTime", elapsedWalTime)
			} else if walIndex == 0 {
				// We don't log errors for prefetched WALs but just for the
				// first WAL, which is the one requested by PostgreSQL.
				//
				// The implemented prefetch is speculative and this WAL may just
				// not exist, this means that this may not be a real error.
				if errors.Is(result.Err, ErrWALNotFound) {
					contextLog.Info(
						"WAL file not found in the recovery object store",
						"walName", result.WalName,
						"options", options,
						"startTime", result.StartTime,
						"endTime", result.EndTime,
						"elapsedWalTime", elapsedWalTime)
				} else {
					contextLog.Warning(
						"Failed restoring WAL file (Postgres might retry)",
						"walName", result.WalName,
						"options", options,
						"startTime", result.StartTime,
						"endTime", result.EndTime,
						"elapsedWalTime", elapsedWalTime,
						"error", result.Err)
				}
			}
			waitGroup.Done()
		}(idx)
	}

	waitGroup.Wait()
	return resultList
}

// errorForExitCode maps a barman-cloud-wal-restore exit code to the
// corresponding wrapped sentinel error so callers can identify the
// failure class via errors.Is.
func errorForExitCode(exitCode int, walName string) error {
	// barman-cloud-wal-restore exit codes.
	// nolint: lll
	// source: https://github.com/EnterpriseDB/barman/blob/26ed480cd0268dfd3f8546cc97660d4bd827772a/tests/test_barman_cloud_wal_restore.py
	const (
		exitCodeBucketOrWalNotFound = 1
		exitCodeConnectivityError   = 2
		exitCodeCLIError            = 3
		exitCodeGeneric             = 4
	)

	switch exitCode {
	case exitCodeBucketOrWalNotFound:
		return fmt.Errorf("object storage or file not found %s: %w", walName, ErrWALNotFound)
	case exitCodeConnectivityError:
		return fmt.Errorf("connectivity failure while executing %s, retrying: %w",
			utils.BarmanCloudWalRestore, ErrConnectivity)
	case exitCodeCLIError:
		return fmt.Errorf("CLI error while executing %s for %q: %w",
			utils.BarmanCloudWalRestore, walName, ErrCLIError)
	case exitCodeGeneric:
		return fmt.Errorf("generic error code encountered while executing %s: %w",
			utils.BarmanCloudWalRestore, ErrGeneric)
	default:
		return fmt.Errorf("encountered an unrecognized exit code error: '%d' while executing %s: %w",
			exitCode,
			utils.BarmanCloudWalRestore,
			ErrUnrecognizedExitCode)
	}
}

// Restore restores a WAL file from the object store
func (restorer *WALRestorer) Restore(
	walName, destinationPath string,
	baseOptions []string,
) error {
	return restorer.RestoreContext(context.Background(), walName, destinationPath, baseOptions)
}

// RestoreContext restores a WAL file from the object store, killing and reaping
// the process group if ctx is done.
func (restorer *WALRestorer) RestoreContext(
	ctx context.Context,
	walName, destinationPath string,
	baseOptions []string,
) error {
	return restoreWAL(ctx, walName, destinationPath, baseOptions, restorer.env)
}

func restoreWAL(
	ctx context.Context,
	walName, destinationPath string,
	baseOptions []string,
	env []string,
) error {
	if !isValidWALName(walName) {
		return fmt.Errorf("invalid name for a WAL file %q: %w", walName, ErrInvalidWALName)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	optionsLength := len(baseOptions)
	if optionsLength >= math.MaxInt-2 {
		return fmt.Errorf("can't restore wal file %v, options too long", walName)
	}
	options := make([]string, optionsLength, optionsLength+2)
	copy(options, baseOptions)
	options = append(options, walName, destinationPath)

	barmanCloudWalRestoreCmd := exec.Command(
		utils.BarmanCloudWalRestore,
		options...) // #nosec G204
	barmanCloudWalRestoreCmd.Env = env

	exitCode, err := cmdexec.RunStreamingContext(ctx, barmanCloudWalRestoreCmd, utils.BarmanCloudWalRestore)
	if err == nil {
		return nil
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}

	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		return fmt.Errorf("unexpected failure retrieving %q with %s: %w",
			walName, utils.BarmanCloudWalRestore, err)
	}

	return errorForExitCode(exitCode, walName)
}
