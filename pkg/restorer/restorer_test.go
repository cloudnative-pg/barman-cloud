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
	"os"
	"path/filepath"
	"runtime"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SetEndOfWALStreamFromResults", func() {
	var (
		spoolDirectory string
		restorer       *WALRestorer
	)

	BeforeEach(func() {
		spoolDirectory = GinkgoT().TempDir()
		var err error
		restorer, err = New(context.Background(), nil, spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
	})

	It("sets a timeline-scoped marker for missing regular WAL restore results", func() {
		contains, err := restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "000000010000000000000002", Err: ErrWALNotFound},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())

		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream-00000001")).To(BeAnExistingFile())
	})

	It("is idempotent when setting a timeline marker", func() {
		for range 2 {
			contains, err := restorer.SetEndOfWALStreamFromResults([]Result{
				{WalName: "000000010000000000000002", Err: ErrWALNotFound},
			})
			Expect(err).ToNot(HaveOccurred())
			Expect(contains).To(BeTrue())
		}

		entries, err := os.ReadDir(spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
		Expect(entries).To(HaveLen(1))
		Expect(entries[0].Name()).To(Equal("end-of-wal-stream-00000001"))
	})

	It("does not set markers for missing non-WAL restore results", func() {
		contains, err := restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "00000002.history", Err: ErrWALNotFound},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeFalse())

		entries, err := os.ReadDir(spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
		Expect(entries).To(BeEmpty())
	})

	// Restore wraps the sentinels. Only a missing WAL sets a marker.
	It("sets markers only for missing WAL files, as reported by Restore", func() {
		contains, err := restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "000000010000000000000002", Err: errorForExitCode(2, "000000010000000000000002")},
			{WalName: "000000020000000000000002", Err: errorForExitCode(4, "000000020000000000000002")},
			{WalName: "0000000A0000000000000002", Err: errorForExitCode(1, "0000000A0000000000000002")},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())

		entries, err := os.ReadDir(spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
		Expect(entries).To(HaveLen(1))
		Expect(entries[0].Name()).To(Equal("end-of-wal-stream-0000000A"))
	})
})

var _ = Describe("ConsumeEndOfWALStreamForWAL", func() {
	var (
		spoolDirectory string
		restorer       *WALRestorer
	)

	BeforeEach(func() {
		spoolDirectory = GinkgoT().TempDir()
		var err error
		restorer, err = New(context.Background(), nil, spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
	})

	It("consumes only the requested WAL timeline marker", func() {
		contains, err := restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "000000010000000000000002", Err: ErrWALNotFound},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())

		contains, err = restorer.ConsumeEndOfWALStreamForWAL("000000020000000000000003")
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeFalse())
		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream-00000001")).To(BeAnExistingFile())

		contains, err = restorer.ConsumeEndOfWALStreamForWAL("000000010000000000000003")
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())
		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream-00000001")).ToNot(BeAnExistingFile())
	})

	It("removes legacy global markers without treating them as authoritative", func() {
		Expect(restorer.SetEndOfWALStream()).To(Succeed())
		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream")).To(BeAnExistingFile())

		contains, err := restorer.ConsumeEndOfWALStreamForWAL("000000010000000000000003")
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeFalse())
		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream")).ToNot(BeAnExistingFile())
	})

	It("consumes markers for WAL names but not non-WAL names", func() {
		contains, err := restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "000000010000000000000002", Err: ErrWALNotFound},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())

		contains, err = restorer.ConsumeEndOfWALStreamForWAL("00000002.history")
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeFalse())
		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream-00000001")).To(BeAnExistingFile())

		contains, err = restorer.ConsumeEndOfWALStreamForWAL("000000010000000000000003")
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())
		Expect(filepath.Join(spoolDirectory, "end-of-wal-stream-00000001")).ToNot(BeAnExistingFile())
	})
})

// The deprecated API must keep touching only the legacy marker.
var _ = Describe("legacy end-of-wal-stream marker", func() {
	It("is set, checked and reset independently of the timeline markers", func() {
		restorer, err := New(context.Background(), nil, GinkgoT().TempDir())
		Expect(err).ToNot(HaveOccurred())
		_, err = restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "000000010000000000000002", Err: ErrWALNotFound},
		})
		Expect(err).ToNot(HaveOccurred())

		contains, err := restorer.IsEndOfWALStream()
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeFalse())

		Expect(restorer.SetEndOfWALStream()).To(Succeed())
		contains, err = restorer.IsEndOfWALStream()
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue())

		Expect(restorer.ResetEndOfWalStream()).To(Succeed())
		contains, err = restorer.IsEndOfWALStream()
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeFalse())

		contains, err = restorer.ConsumeEndOfWALStreamForWAL("000000010000000000000003")
		Expect(err).ToNot(HaveOccurred())
		Expect(contains).To(BeTrue(), "the timeline marker survives the legacy reset")
	})
})

var _ = Describe("ClearEndOfWALStream", func() {
	var (
		spoolDirectory string
		restorer       *WALRestorer
	)

	BeforeEach(func() {
		spoolDirectory = GinkgoT().TempDir()
		var err error
		restorer, err = New(context.Background(), nil, spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
	})

	It("removes the legacy and every timeline marker, and nothing else", func() {
		Expect(restorer.SetEndOfWALStream()).To(Succeed())
		_, err := restorer.SetEndOfWALStreamFromResults([]Result{
			{WalName: "000000010000000000000002", Err: ErrWALNotFound},
			{WalName: "000000020000000000000002", Err: ErrWALNotFound},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(spoolDirectory, "000000010000000000000003"), nil, 0o600)).To(Succeed())

		Expect(restorer.ClearEndOfWALStream()).To(Succeed())

		entries, err := os.ReadDir(spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
		Expect(entries).To(HaveLen(1))
		Expect(entries[0].Name()).To(Equal("000000010000000000000003"))
	})

	It("succeeds when there is no marker", func() {
		Expect(restorer.ClearEndOfWALStream()).To(Succeed())
	})
})

var _ = Describe("errorForExitCode", func() {
	const walName = "000000010000000000000001"

	DescribeTable(
		"wraps the expected sentinel and remains identifiable via errors.Is",
		func(exitCode int, expectedSentinel error) {
			err := errorForExitCode(exitCode, walName)
			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, expectedSentinel)).
				To(BeTrue(), "expected errors.Is to find %v in %q", expectedSentinel, err)
		},
		// Exit codes match the barman documentation referenced in
		// errorForExitCode; the per-Entry text labels each one.
		Entry("exit 1 -> ErrWALNotFound", 1, ErrWALNotFound),
		Entry("exit 2 -> ErrConnectivity", 2, ErrConnectivity),
		Entry("exit 3 -> ErrCLIError", 3, ErrCLIError),
		Entry("exit 4 -> ErrGeneric", 4, ErrGeneric),
		Entry("unrecognized exit code -> ErrUnrecognizedExitCode", 99, ErrUnrecognizedExitCode),
	)

	It("includes the WAL name in the messages that mention it", func() {
		// The two branches that interpolate walName must keep doing so;
		// the others reference the command name instead.
		Expect(errorForExitCode(1, walName).Error()).To(ContainSubstring(walName))
		Expect(errorForExitCode(3, walName).Error()).To(ContainSubstring(walName))
	})

	It("survives further wrapping via fmt.Errorf %w", func() {
		// Downstream callers (operator, plugins) often wrap the restorer's
		// error with additional context. errors.Is must still resolve the
		// original sentinel through any number of wraps.
		base := errorForExitCode(2, walName)
		outer := fmt.Errorf("outer context: %w", base)
		Expect(errors.Is(outer, ErrConnectivity)).To(BeTrue())
	})
})

var _ = Describe("isValidWALName", func() {
	DescribeTable(
		"matches the PostgreSQL/Barman WAL filename grammar",
		func(walName string, expected bool) {
			Expect(isValidWALName(walName)).To(Equal(expected))
		},
		Entry("24-hex WAL segment (uppercase)", "000000010000000000000001", true),
		Entry("24-hex WAL segment (uppercase A-F)", "0000000A0000ABFF000000C1", true),
		Entry("24-hex WAL segment (lowercase a-f)", "0000000a0000abff000000c1", true),
		Entry("24-hex WAL segment (mixed case)", "0000000a0000ABff000000C1", true),
		Entry("partial WAL segment", "00000001000000000000000A.partial", true),
		Entry("partial WAL segment (lowercase hex)", "00000001000000000000000a.partial", true),
		Entry("backup label file", "00000001000000000000000A.00000028.backup", true),
		Entry("backup label file (lowercase hex)", "00000001000000000000000a.000000ab.backup", true),
		Entry("history file", "00000002.history", true),
		Entry("history file (lowercase hex)", "0000000a.history", true),
		Entry("empty string", "", false),
		Entry("dot", ".", false),
		Entry("dot-dot", "..", false),
		Entry("path traversal with valid basename", "../000000010000000000000001", false),
		Entry("path traversal", "../etc/passwd", false),
		Entry("relative directory prefix", "pg_wal/000000010000000000000001", false),
		Entry("absolute path", "/000000010000000000000001", false),
		Entry("garbage", "not_a_valid_wal_name", false),
		Entry("flag-like argument", "--help", false),
		Entry("too short (23 hex chars)", "00000000000000000000000", false),
		Entry("too long (25 hex chars)", "0000000000000000000000000", false),
		Entry("non-hex character", "000000000000G00000000000", false),
		Entry("backup missing offset", "00000001000000000000000A.backup", false),
		Entry("partial with offset", "00000001000000000000000A.00000028.partial", false),
		Entry("24-hex history file", "00000001000000000000000A.history", false),
		Entry("8-hex partial file", "00000001.partial", false),
		Entry("gzip compression suffix", "000000010000000000000001.gz", false),
		Entry("lz4 compression suffix", "000000010000000000000001.lz4", false),
		Entry("uppercase suffix", "00000002.HISTORY", false),
		Entry("trailing newline", "000000010000000000000001\n", false),
	)
})

var _ = Describe("RestoreContext", func() {
	It("returns ctx.Err() before mapping exit codes when canceled or timed out", func() {
		if runtime.GOOS == "windows" {
			Skip("POSIX shell subprocess test")
		}
		binDir := GinkgoT().TempDir()
		scriptPath := filepath.Join(binDir, "barman-cloud-wal-restore")
		Expect(os.WriteFile(scriptPath, []byte("#!/bin/sh\nsleep 30\n"), 0o700)).To(Succeed()) // #nosec G306

		origPath := os.Getenv("PATH")
		Expect(os.Setenv("PATH", binDir+string(os.PathListSeparator)+origPath)).To(Succeed())
		DeferCleanup(func() {
			_ = os.Setenv("PATH", origPath)
		})

		rest, err := New(context.Background(), os.Environ(), GinkgoT().TempDir())
		Expect(err).ToNot(HaveOccurred())

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		restoreErr := rest.RestoreContext(
			ctx,
			"000000010000000000000001",
			filepath.Join(GinkgoT().TempDir(), "wal"),
			nil,
		)
		Expect(errors.Is(restoreErr, context.DeadlineExceeded)).To(BeTrue())
		Expect(errors.Is(restoreErr, ErrWALNotFound)).To(BeFalse())
		Expect(errors.Is(restoreErr, ErrUnrecognizedExitCode)).To(BeFalse())
	})

	DescribeTable(
		"rejects invalid WAL names with ErrInvalidWALName without spawning a subprocess",
		func(walName string) {
			if runtime.GOOS == "windows" {
				Skip("POSIX shell subprocess test")
			}
			binDir := GinkgoT().TempDir()
			markerPath := filepath.Join(GinkgoT().TempDir(), "invoked")
			scriptPath := filepath.Join(binDir, "barman-cloud-wal-restore")
			script := fmt.Sprintf("#!/bin/sh\ntouch %q\nexit 0\n", markerPath)
			Expect(os.WriteFile(scriptPath, []byte(script), 0o700)).To(Succeed()) // #nosec G306
			GinkgoT().Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

			rest, err := New(context.Background(), os.Environ(), GinkgoT().TempDir())
			Expect(err).ToNot(HaveOccurred())

			destPath := filepath.Join(GinkgoT().TempDir(), "wal")
			restoreErr := rest.RestoreContext(context.Background(), walName, destPath, nil)
			Expect(errors.Is(restoreErr, ErrInvalidWALName)).To(BeTrue())
			Expect(errors.Is(restoreErr, ErrCLIError)).To(BeFalse())
			Expect(markerPath).ToNot(BeAnExistingFile())
		},
		Entry("empty", ""),
		Entry("path traversal with valid basename", "../000000010000000000000001"),
		Entry("path traversal", "../etc/passwd"),
		Entry("garbage", "not_a_valid_wal_name"),
		Entry("wrong hex length", "00000000000000000000000"),
	)

	DescribeTable(
		"returns ErrCLIError instead of ErrInvalidWALName when barman exits 3 for a valid WAL name",
		func(walName string) {
			if runtime.GOOS == "windows" {
				Skip("POSIX shell subprocess test")
			}
			binDir := GinkgoT().TempDir()
			scriptPath := filepath.Join(binDir, "barman-cloud-wal-restore")
			Expect(os.WriteFile(scriptPath, []byte("#!/bin/sh\nexit 3\n"), 0o700)).To(Succeed()) // #nosec G306
			GinkgoT().Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

			rest, err := New(context.Background(), os.Environ(), GinkgoT().TempDir())
			Expect(err).ToNot(HaveOccurred())

			destPath := filepath.Join(GinkgoT().TempDir(), "wal")
			restoreErr := rest.RestoreContext(context.Background(), walName, destPath, nil)
			Expect(errors.Is(restoreErr, ErrCLIError)).To(BeTrue())
			Expect(errors.Is(restoreErr, ErrInvalidWALName)).To(BeFalse())
		},
		Entry("24-hex WAL segment", "000000010000000000000001"),
		Entry("lowercase 24-hex WAL segment", "0000000a00000000000000ff"),
		Entry("partial WAL segment", "00000001000000000000000A.partial"),
		Entry("backup label file", "00000001000000000000000A.00000028.backup"),
		Entry("history file", "00000002.history"),
	)

	It("does not delete outside the spool via CleanupTemp when RestoreList rejects a traversal WAL name", func() {
		if runtime.GOOS == "windows" {
			Skip("POSIX shell subprocess test")
		}
		binDir := GinkgoT().TempDir()
		scriptPath := filepath.Join(binDir, "barman-cloud-wal-restore")
		script := "#!/bin/sh\nprintf 'wal-bytes' > \"$2\"\nexit 0\n"
		Expect(os.WriteFile(scriptPath, []byte(script), 0o700)).To(Succeed()) // #nosec G306
		GinkgoT().Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

		spoolParent := GinkgoT().TempDir()
		spoolDir := filepath.Join(spoolParent, "spool")
		escapeTarget := filepath.Join(spoolParent, "escape.tmp")
		Expect(os.WriteFile(escapeTarget, []byte("keep"), 0o600)).To(Succeed())

		rest, err := New(context.Background(), os.Environ(), spoolDir)
		Expect(err).ToNot(HaveOccurred())

		destPath := filepath.Join(GinkgoT().TempDir(), "000000010000000000000001")
		results := rest.RestoreList(
			context.Background(),
			[]string{"000000010000000000000001", "../escape"},
			destPath,
			nil,
		)
		Expect(results).To(HaveLen(2))
		Expect(results[0].Err).ToNot(HaveOccurred())
		Expect(errors.Is(results[1].Err, ErrInvalidWALName)).To(BeTrue())
		Expect(escapeTarget).To(BeAnExistingFile())
	})
})
