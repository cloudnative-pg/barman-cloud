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

package spool

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/cloudnative-pg/machinery/pkg/fileutils"
	"github.com/cloudnative-pg/machinery/pkg/log"
)

// ErrorNonExistentFile is returned when the spool tried to work
// on a file which doesn't exist
var ErrorNonExistentFile = fs.ErrNotExist

const (
	// tempSuffix is appended to files that are being downloaded.
	// Files with this suffix are not yet complete and should not be moved.
	tempSuffix = ".tmp"
)

// WALSpool is a way to keep track of which WAL files were processes from the parallel
// feature and not by PostgreSQL request.
// It works using a directory, under which we create an empty file carrying the name
// of the WAL we archived
type WALSpool struct {
	spoolDirectory string
	renameFn       func(oldpath, newpath string) error
}

// New create new WAL spool
func New(spoolDirectory string) (*WALSpool, error) {
	if err := fileutils.EnsureDirectoryExists(spoolDirectory); err != nil {
		log.Warning("Cannot create the spool directory", "spoolDirectory", spoolDirectory)
		return nil, fmt.Errorf("while creating spool directory: %w", err)
	}

	return &WALSpool{
		spoolDirectory: spoolDirectory,
	}, nil
}

// Contains checks if a certain file is in the spool or not
func (spool *WALSpool) Contains(walFile string) (bool, error) {
	walFile = path.Base(walFile)
	return fileutils.FileExists(path.Join(spool.spoolDirectory, walFile))
}

// Remove removes a WAL file from the spool. If the WAL file doesn't
// exist an error is returned
func (spool *WALSpool) Remove(walFile string) error {
	walFile = path.Base(walFile)

	err := os.Remove(path.Join(spool.spoolDirectory, walFile))
	if err != nil && os.IsNotExist(err) {
		return ErrorNonExistentFile
	}
	return err
}

// RemoveByPrefix removes every file in the spool whose name starts with the
// given prefix. It is not an error if no file matches.
func (spool *WALSpool) RemoveByPrefix(prefix string) error {
	entries, err := os.ReadDir(spool.spoolDirectory)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		if err := os.Remove(path.Join(spool.spoolDirectory, entry.Name())); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Touch ensure that a certain WAL file is included into the spool as an empty file
func (spool *WALSpool) Touch(walFile string) (err error) {
	var f *os.File

	walFile = path.Base(walFile)
	fileName := path.Join(spool.spoolDirectory, walFile)
	if f, err = os.Create(filepath.Clean(fileName)); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		log.Warning("Cannot close empty file, error skipped", "fileName", fileName, "err", err)
	}
	return nil
}

// MoveOut moves out a file from the spool to the destination file.
// It tries an atomic rename first and falls back to copy-and-remove
// only on cross-device link errors (EXDEV).
func (spool *WALSpool) MoveOut(walName, destination string) error {
	sourcePath := path.Join(spool.spoolDirectory, walName)
	rename := spool.renameFn
	if rename == nil {
		rename = os.Rename
	}

	err := rename(sourcePath, destination)
	if err != nil && errors.Is(err, syscall.EXDEV) {
		err = fileutils.MoveFile(sourcePath, destination)
	}
	if err != nil && errors.Is(err, fs.ErrNotExist) {
		if _, statErr := os.Stat(filepath.Dir(destination)); errors.Is(statErr, fs.ErrNotExist) {
			return err
		}
		return ErrorNonExistentFile
	}
	return err
}

// FileName gets the name of the file for the given WAL inside the spool
func (spool *WALSpool) FileName(walName string) string {
	return path.Join(spool.spoolDirectory, walName)
}

// TempFileName gets the temporary file path for a WAL being downloaded.
// Files should be written here first, then committed with Commit() to
// ensure atomic visibility to MoveOut and Contains.
func (spool *WALSpool) TempFileName(walName string) string {
	return path.Join(spool.spoolDirectory, walName+tempSuffix)
}

// Commit atomically moves a completed download from its temp path to the final path.
// This should be called after a successful download to make the file visible to MoveOut.
// The rename is atomic on POSIX systems when both paths are on the same filesystem.
func (spool *WALSpool) Commit(walName string) error {
	tempPath := path.Join(spool.spoolDirectory, walName+tempSuffix)
	finalPath := path.Join(spool.spoolDirectory, walName)

	if err := os.Rename(tempPath, finalPath); err != nil {
		// Clean up the temp file on failure
		_ = os.Remove(tempPath)
		return fmt.Errorf("failed to commit WAL file %s: %w", walName, err)
	}
	return nil
}

// CleanupTemp removes a temporary file if it exists.
// This should be called when a download fails to avoid leaving partial files.
func (spool *WALSpool) CleanupTemp(walName string) {
	tempPath := path.Join(spool.spoolDirectory, walName+tempSuffix)
	_ = os.Remove(tempPath)
}
