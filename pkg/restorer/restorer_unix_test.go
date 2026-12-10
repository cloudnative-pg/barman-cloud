//go:build unix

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
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/cloudnative-pg/barman-cloud/pkg/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RestoreList context cancellation", func() {
	var (
		spoolDirectory string
		restorer       *WALRestorer
	)

	installFakeRestoreBinary := func(script string) {
		binDir := GinkgoT().TempDir()
		binPath := filepath.Join(binDir, utils.BarmanCloudWalRestore)
		Expect(os.WriteFile(binPath, []byte(script), 0o700)).To(Succeed()) // #nosec G306
		GinkgoT().Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}

	BeforeEach(func() {
		spoolDirectory = GinkgoT().TempDir()
		var err error
		restorer, err = New(context.Background(), nil, spoolDirectory)
		Expect(err).ToNot(HaveOccurred())
	})

	const hangingRestoreScript = `#!/bin/sh
pid_dir="$1"
wal_name="$2"
sleep 30 &
child_pid=$!
printf '%s %s\n' "$$" "$child_pid" > "${pid_dir}/${wal_name}.pids.tmp"
mv "${pid_dir}/${wal_name}.pids.tmp" "${pid_dir}/${wal_name}.pids"
wait "$child_pid"
`

	assertRecordedPIDsDead := func(pidFile string, requireFile bool) {
		rawPIDs, err := os.ReadFile(pidFile) // #nosec G304
		if !requireFile && errors.Is(err, os.ErrNotExist) {
			return
		}
		Expect(err).ToNot(HaveOccurred())
		fields := strings.Fields(string(rawPIDs))
		Expect(fields).To(HaveLen(2))
		for _, rawPID := range fields {
			pid, convErr := strconv.Atoi(rawPID)
			Expect(convErr).ToNot(HaveOccurred())
			Eventually(func() error {
				return syscall.Kill(pid, 0)
			}, time.Second, 20*time.Millisecond).Should(MatchError(syscall.ESRCH))
		}
	}

	DescribeTable("terminates hanging subprocesses and their children when ctx ends",
		func(makeCtx func() (context.Context, context.CancelFunc), triggerCancel bool, expectedErr error) {
			pidDir := GinkgoT().TempDir()
			installFakeRestoreBinary(hangingRestoreScript)

			fetchList := []string{
				"000000010000000000000001",
				"000000010000000000000002",
			}
			destinationPath := filepath.Join(GinkgoT().TempDir(), fetchList[0])

			ctx, cancel := makeCtx()
			defer cancel()

			done := make(chan []Result, 1)
			go func() {
				done <- restorer.RestoreList(ctx, fetchList, destinationPath, []string{pidDir})
			}()

			if triggerCancel {
				for _, walName := range fetchList {
					Eventually(filepath.Join, 10*time.Second, 20*time.Millisecond).
						WithArguments(pidDir, walName+".pids").
						Should(BeAnExistingFile())
				}
				cancel()
			}

			var results []Result
			Eventually(done, 2*time.Second).Should(Receive(&results))

			Expect(results).To(HaveLen(len(fetchList)))
			for idx, res := range results {
				Expect(res.WalName).To(Equal(fetchList[idx]))
				Expect(errors.Is(res.Err, expectedErr)).
					To(BeTrue(), "expected %v for %s, got %v", expectedErr, res.WalName, res.Err)
				Expect(errors.Is(res.Err, ErrUnrecognizedExitCode)).To(BeFalse())
				assertRecordedPIDsDead(filepath.Join(pidDir, res.WalName+".pids"), triggerCancel)
			}

			entries, err := os.ReadDir(spoolDirectory)
			Expect(err).ToNot(HaveOccurred())
			Expect(entries).To(BeEmpty())
		},
		Entry("when canceled while running",
			func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			true,
			context.Canceled,
		),
		Entry("when the context deadline expires",
			func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 200*time.Millisecond)
			},
			false,
			context.DeadlineExceeded,
		),
	)

	It("does not launch subprocesses when the context is already canceled", func() {
		markerDir := GinkgoT().TempDir()
		installFakeRestoreBinary(`#!/bin/sh
touch "$1/invoked"
`)

		fetchList := []string{
			"000000010000000000000001",
			"000000010000000000000002",
		}
		destinationPath := filepath.Join(GinkgoT().TempDir(), fetchList[0])

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		results := restorer.RestoreList(ctx, fetchList, destinationPath, []string{markerDir})

		Expect(results).To(HaveLen(len(fetchList)))
		for idx, res := range results {
			Expect(res.WalName).To(Equal(fetchList[idx]))
			Expect(errors.Is(res.Err, context.Canceled)).
				To(BeTrue(), "expected context.Canceled for %s, got %v", res.WalName, res.Err)
		}
		Expect(filepath.Join(markerDir, "invoked")).ToNot(BeAnExistingFile())
	})

	It("preserves normal restore and exit-code mapping when the context stays active", func() {
		installFakeRestoreBinary(`#!/bin/sh
wal_name="$1"
dest_path="$2"
printf 'restoring %s\n' "$wal_name"
printf 'diagnostic line\n' >&2
case "$wal_name" in
	*0001)
		printf 'wal-bytes' > "$dest_path"
		exit 0
		;;
	*)
		exit 1
		;;
esac
`)

		fetchList := []string{
			"000000010000000000000001",
			"000000010000000000000002",
		}
		destinationPath := filepath.Join(GinkgoT().TempDir(), fetchList[0])

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		results := restorer.RestoreList(ctx, fetchList, destinationPath, nil)
		Expect(results).To(HaveLen(2))
		Expect(results[0].Err).ToNot(HaveOccurred())
		Expect(destinationPath).To(BeAnExistingFile())
		Expect(errors.Is(results[1].Err, ErrWALNotFound)).To(BeTrue())

		directDest := filepath.Join(GinkgoT().TempDir(), "direct")
		Expect(restorer.Restore(fetchList[0], directDest, nil)).To(Succeed())
		Expect(directDest).To(BeAnExistingFile())
	})

	It("does not leak goroutines across repeated completed and canceled restores", func() {
		installFakeRestoreBinary(`#!/bin/sh
mode="$1"
dest_path="$3"
if [ "$mode" = "hang" ]; then
	exec sleep 30
fi
printf 'wal-bytes' > "$dest_path"
`)

		const walName = "000000010000000000000001"
		destinationPath := filepath.Join(GinkgoT().TempDir(), walName)

		// Warm up one call so any one-time runtime/logger goroutines are already counted.
		warmCtx, warmCancel := context.WithTimeout(context.Background(), 5*time.Second)
		Expect(restorer.RestoreContext(warmCtx, walName, destinationPath, []string{"ok"})).To(Succeed())
		warmCancel()

		runtime.GC()
		baseline := runtime.NumGoroutine()

		for range 8 {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			Expect(restorer.RestoreContext(ctx, walName, destinationPath, []string{"ok"})).To(Succeed())
			cancel()

			cancelCtx, cancelTimeout := context.WithTimeout(context.Background(), 50*time.Millisecond)
			err := restorer.RestoreContext(cancelCtx, walName, destinationPath, []string{"hang"})
			cancelTimeout()
			Expect(errors.Is(err, context.DeadlineExceeded)).To(BeTrue())
		}

		Eventually(func() int {
			runtime.GC()
			return runtime.NumGoroutine()
		}, 2*time.Second, 20*time.Millisecond).Should(BeNumerically("<=", baseline+2))
	})
})
