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
	"os"
	"path"
	"syscall"

	"github.com/cloudnative-pg/machinery/pkg/fileutils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Spool", func() {
	var tmpDir string
	var tmpDir2 string
	var spool *WALSpool

	_ = BeforeEach(func() {
		var err error
		tmpDir, err = os.MkdirTemp("", "spool-test-")
		Expect(err).NotTo(HaveOccurred())

		tmpDir2, err = os.MkdirTemp("", "spool-test-tmp-")
		Expect(err).NotTo(HaveOccurred())

		spool, err = New(tmpDir)
		Expect(err).NotTo(HaveOccurred())
	})

	_ = AfterEach(func() {
		Expect(os.RemoveAll(tmpDir)).To(Succeed())
		Expect(os.RemoveAll(tmpDir2)).To(Succeed())
	})

	It("create and removes files from/into the spool", func() {
		var err error
		const walFile = "000000020000068A00000002"

		// This WAL file doesn't exist
		Expect(spool.Contains(walFile)).To(BeFalse())

		// If I try to remove a WAL file that doesn't exist, I obtain an error
		err = spool.Remove(walFile)
		Expect(err).To(Equal(ErrorNonExistentFile))

		// I add it into the spool
		err = spool.Touch(walFile)
		Expect(err).NotTo(HaveOccurred())

		// Now the file exists
		Expect(spool.Contains(walFile)).To(BeTrue())

		// I can now remove it
		err = spool.Remove(walFile)
		Expect(err).NotTo(HaveOccurred())

		// And now it doesn't exist again
		Expect(spool.Contains(walFile)).To(BeFalse())
	})

	It("can move out files from the spool preserving inode on the same filesystem", func() {
		const walFile = "000000020000068A00000003"

		Expect(os.WriteFile(spool.FileName(walFile), []byte("wal-bytes"), 0o600)).To(Succeed())

		statBefore, err := os.Stat(spool.FileName(walFile))
		Expect(err).ToNot(HaveOccurred())
		inoBefore := statBefore.Sys().(*syscall.Stat_t).Ino

		destinationPath := path.Join(tmpDir2, "testFile")
		Expect(spool.MoveOut(walFile, destinationPath)).To(Succeed())
		Expect(spool.Contains(walFile)).To(BeFalse())
		Expect(fileutils.FileExists(destinationPath)).To(BeTrue())

		statAfter, err := os.Stat(destinationPath)
		Expect(err).ToNot(HaveOccurred())
		Expect(statAfter.Sys().(*syscall.Stat_t).Ino).To(Equal(inoBefore))

		content, err := os.ReadFile(destinationPath) // #nosec G304
		Expect(err).ToNot(HaveOccurred())
		Expect(string(content)).To(Equal("wal-bytes"))
	})

	It("returns ErrorNonExistentFile when moving out a missing WAL file", func() {
		const walFile = "000000020000068A0000000C"

		destinationPath := path.Join(tmpDir2, "testFile")
		err := spool.MoveOut(walFile, destinationPath)
		Expect(err).To(Equal(ErrorNonExistentFile))
		Expect(fileutils.FileExists(destinationPath)).To(BeFalse())

		// Simulate a concurrent Commit creating the source right after rename
		// returned ENOENT: with an existing destination parent, MoveOut must
		// still report ErrorNonExistentFile rather than a hard error.
		Expect(spool.Touch(walFile)).To(Succeed())
		spool.renameFn = func(oldpath, newpath string) error {
			return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.ENOENT}
		}
		err = spool.MoveOut(walFile, destinationPath)
		Expect(err).To(Equal(ErrorNonExistentFile))
	})

	It("returns the rename error directly when destination parent is missing or a dangling symlink", func() {
		const walFile = "000000020000068A0000000D"

		Expect(spool.Touch(walFile)).To(Succeed())

		destinationPath := path.Join(tmpDir2, "missing-parent", "testFile")
		err := spool.MoveOut(walFile, destinationPath)
		Expect(err).To(HaveOccurred())
		Expect(err).ToNot(Equal(ErrorNonExistentFile))
		Expect(spool.Contains(walFile)).To(BeTrue())

		// Dangling pg_wal symlink (e.g. walStorage target missing) must also
		// return the rename error rather than masking it as ErrorNonExistentFile.
		danglingDir := path.Join(tmpDir2, "dangling-wal")
		Expect(os.Symlink(path.Join(tmpDir2, "nonexistent-target"), danglingDir)).To(Succeed())
		err = spool.MoveOut(walFile, path.Join(danglingDir, "testFile"))
		Expect(err).To(HaveOccurred())
		Expect(err).ToNot(Equal(ErrorNonExistentFile))
		Expect(spool.Contains(walFile)).To(BeTrue())
	})

	It("returns non-EXDEV rename errors directly without falling back", func() {
		const walFile = "000000020000068A0000000E"

		Expect(os.WriteFile(spool.FileName(walFile), []byte("wal-bytes"), 0o600)).To(Succeed())

		// Real OS ENOTDIR (works even as root): destination parent is a regular file.
		notADir := path.Join(tmpDir2, "regular-file")
		Expect(os.WriteFile(notADir, nil, 0o600)).To(Succeed())
		err := spool.MoveOut(walFile, path.Join(notADir, "dest"))
		Expect(err).To(MatchError(syscall.ENOTDIR))
		Expect(spool.Contains(walFile)).To(BeTrue())

		// Injected EACCES against a writable destination: falling back to
		// MoveFile would succeed, so this proves MoveOut does not fall back.
		spool.renameFn = func(oldpath, newpath string) error {
			return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.EACCES}
		}
		destinationPath := path.Join(tmpDir2, "should-not-exist")
		err = spool.MoveOut(walFile, destinationPath)
		Expect(err).To(MatchError(syscall.EACCES))
		Expect(spool.Contains(walFile)).To(BeTrue())
		Expect(fileutils.FileExists(destinationPath)).To(BeFalse())
	})

	It("falls back to MoveFile on EXDEV and still maps missing source to ErrorNonExistentFile", func() {
		const walFile = "000000020000068A0000000F"
		const missingWal = "000000020000068A00000010"

		spool.renameFn = func(oldpath, newpath string) error {
			return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.EXDEV}
		}

		Expect(os.WriteFile(spool.FileName(walFile), []byte("cross-fs-wal"), 0o600)).To(Succeed())
		destinationPath := path.Join(tmpDir2, "movedFile")
		Expect(spool.MoveOut(walFile, destinationPath)).To(Succeed())
		Expect(spool.Contains(walFile)).To(BeFalse())

		content, err := os.ReadFile(destinationPath) // #nosec G304
		Expect(err).ToNot(HaveOccurred())
		Expect(string(content)).To(Equal("cross-fs-wal"))

		// Cross-device rename on Linux can return EXDEV before checking source existence.
		err = spool.MoveOut(missingWal, path.Join(tmpDir2, "missingDest"))
		Expect(err).To(Equal(ErrorNonExistentFile))
	})

	It("can determine names for each WAL files", func() {
		const walFile = "000000020000068A00000004"
		Expect(spool.FileName(walFile)).To(Equal(path.Join(tmpDir, walFile)))
	})

	It("returns temp file path with .tmp suffix", func() {
		const walFile = "000000020000068A00000005"
		tempPath := spool.TempFileName(walFile)
		Expect(tempPath).To(Equal(path.Join(tmpDir, walFile+".tmp")))
	})

	It("commits a temp file to its final location", func() {
		const walFile = "000000020000068A00000006"

		// Create a temp file with some content
		tempPath := spool.TempFileName(walFile)
		err := os.WriteFile(tempPath, []byte("test content"), 0o600)
		Expect(err).ToNot(HaveOccurred())

		// Temp file exists, final file does not
		Expect(fileutils.FileExists(tempPath)).To(BeTrue())
		Expect(spool.Contains(walFile)).To(BeFalse())

		// Commit the file
		err = spool.Commit(walFile)
		Expect(err).ToNot(HaveOccurred())

		// Now final file exists, temp file does not
		Expect(spool.Contains(walFile)).To(BeTrue())
		tempExists, _ := fileutils.FileExists(tempPath)
		Expect(tempExists).To(BeFalse())

		// Verify content was preserved
		content, err := os.ReadFile(spool.FileName(walFile))
		Expect(err).ToNot(HaveOccurred())
		Expect(string(content)).To(Equal("test content"))
	})

	It("returns error when committing non-existent temp file", func() {
		const walFile = "000000020000068A00000007"

		err := spool.Commit(walFile)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("failed to commit WAL file"))
	})

	It("cleans up temp files", func() {
		const walFile = "000000020000068A00000008"

		// Create a temp file
		tempPath := spool.TempFileName(walFile)
		err := os.WriteFile(tempPath, []byte("test content"), 0o600)
		Expect(err).ToNot(HaveOccurred())
		Expect(fileutils.FileExists(tempPath)).To(BeTrue())

		// Clean it up
		spool.CleanupTemp(walFile)

		// Temp file should be gone
		tempExists, _ := fileutils.FileExists(tempPath)
		Expect(tempExists).To(BeFalse())
	})

	It("cleanup is safe on non-existent temp file", func() {
		const walFile = "000000020000068A00000009"

		// This should not panic or error
		spool.CleanupTemp(walFile)
	})

	// These two tests verify the race condition fix:
	// temp files (.tmp) must be invisible to Contains and MoveOut

	It("Contains does NOT see temp files", func() {
		const walFile = "000000020000068A0000000A"

		// Create a temp file (simulating an in-progress download)
		tempPath := spool.TempFileName(walFile)
		err := os.WriteFile(tempPath, []byte("partial content"), 0o600)
		Expect(err).ToNot(HaveOccurred())

		// Contains should return false - temp files are invisible
		Expect(spool.Contains(walFile)).To(BeFalse())

		// Clean up
		spool.CleanupTemp(walFile)
	})

	It("MoveOut does NOT see temp files", func() {
		const walFile = "000000020000068A0000000B"

		// Create a temp file (simulating an in-progress download)
		tempPath := spool.TempFileName(walFile)
		err := os.WriteFile(tempPath, []byte("partial content"), 0o600)
		Expect(err).ToNot(HaveOccurred())

		// MoveOut should fail with ErrorNonExistentFile - temp files are invisible
		destinationPath := path.Join(tmpDir2, "testFile")
		err = spool.MoveOut(walFile, destinationPath)
		Expect(err).To(Equal(ErrorNonExistentFile))

		// Destination should not exist
		destExists, _ := fileutils.FileExists(destinationPath)
		Expect(destExists).To(BeFalse())

		// Clean up
		spool.CleanupTemp(walFile)
	})
})
