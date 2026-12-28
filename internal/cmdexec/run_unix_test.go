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

package cmdexec

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RunStreamingContext", func() {
	const hangingScript = `#!/bin/sh
pid_file="$1"
sleep 30 &
child_pid=$!
printf '%s %s\n' "$$" "$child_pid" > "${pid_file}.tmp"
mv "${pid_file}.tmp" "${pid_file}"
wait "$child_pid"
`

	writeScript := func(name, content string) string {
		scriptPath := filepath.Join(GinkgoT().TempDir(), name)
		Expect(os.WriteFile(scriptPath, []byte(content), 0o700)).To(Succeed()) // #nosec G306
		return scriptPath
	}

	DescribeTable("kills the process group including children when ctx ends",
		func(makeCtx func() (context.Context, context.CancelFunc), triggerCancel bool, wantErr error) {
			scriptPath := writeScript("hang.sh", hangingScript)
			pidFile := filepath.Join(GinkgoT().TempDir(), "pids")

			ctx, cancel := makeCtx()
			defer cancel()

			type runResult struct {
				exitCode int
				err      error
			}
			done := make(chan runResult, 1)
			go func() {
				cmd := exec.Command(scriptPath, pidFile) // #nosec G204
				code, err := RunStreamingContext(ctx, cmd, "hang.sh")
				done <- runResult{exitCode: code, err: err}
			}()

			if triggerCancel {
				Eventually(pidFile, 10*time.Second, 20*time.Millisecond).Should(BeAnExistingFile())
				cancel()
			}

			var res runResult
			Eventually(done, 5*time.Second).Should(Receive(&res))
			Expect(errors.Is(res.err, wantErr)).To(BeTrue(), "expected %v, got %v", wantErr, res.err)

			rawPIDs, readErr := os.ReadFile(pidFile) // #nosec G304
			if !triggerCancel && errors.Is(readErr, os.ErrNotExist) {
				return
			}
			Expect(readErr).ToNot(HaveOccurred())
			fields := strings.Fields(string(rawPIDs))
			Expect(fields).To(HaveLen(2))
			for _, rawPID := range fields {
				pid, convErr := strconv.Atoi(rawPID)
				Expect(convErr).ToNot(HaveOccurred())
				Eventually(func() error {
					return syscall.Kill(pid, 0)
				}, time.Second, 20*time.Millisecond).Should(MatchError(syscall.ESRCH))
			}
		},
		Entry("canceled while running",
			func() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) },
			true,
			context.Canceled,
		),
		Entry("deadline exceeded while running",
			func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), time.Second)
			},
			false,
			context.DeadlineExceeded,
		),
	)

	It("does not start the subprocess when ctx is already canceled", func() {
		markerPath := filepath.Join(GinkgoT().TempDir(), "started")
		scriptPath := writeScript("touch.sh", "#!/bin/sh\ntouch \"$1\"\n")

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		cmd := exec.Command(scriptPath, markerPath) // #nosec G204
		exitCode, err := RunStreamingContext(ctx, cmd, "touch.sh")
		Expect(exitCode).To(Equal(-1))
		Expect(errors.Is(err, context.Canceled)).To(BeTrue())
		Expect(markerPath).ToNot(BeAnExistingFile())
	})

	It("returns real exit codes on success and non-zero failure", func() {
		scriptPath := writeScript("exit.sh", "#!/bin/sh\nexit \"$1\"\n")

		code, err := RunStreamingContext(context.Background(), exec.Command(scriptPath, "0"), "exit.sh") // #nosec G204
		Expect(err).ToNot(HaveOccurred())
		Expect(code).To(Equal(0))

		code, err = RunStreamingContext(context.Background(), exec.Command(scriptPath, "4"), "exit.sh") // #nosec G204
		Expect(err).To(HaveOccurred())
		Expect(code).To(Equal(4))
	})

	It("does not leak goroutines across repeated completed and timed-out runs", func() {
		scriptPath := writeScript("mode.sh", `#!/bin/sh
if [ "$1" = "hang" ]; then
	exec sleep 30
fi
printf 'ok\n'
`)

		warmCtx, warmCancel := context.WithTimeout(context.Background(), 5*time.Second)
		code, err := RunStreamingContext(warmCtx, exec.Command(scriptPath, "ok"), "mode.sh") // #nosec G204
		warmCancel()
		Expect(err).ToNot(HaveOccurred())
		Expect(code).To(Equal(0))

		runtime.GC()
		baseline := runtime.NumGoroutine()

		for range 8 {
			okCtx, okCancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, err = RunStreamingContext(okCtx, exec.Command(scriptPath, "ok"), "mode.sh") // #nosec G204
			okCancel()
			Expect(err).ToNot(HaveOccurred())

			hangCtx, hangCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			_, err = RunStreamingContext(hangCtx, exec.Command(scriptPath, "hang"), "mode.sh") // #nosec G204
			hangCancel()
			Expect(errors.Is(err, context.DeadlineExceeded)).To(BeTrue())
		}

		Eventually(func() int {
			runtime.GC()
			return runtime.NumGoroutine()
		}, 2*time.Second, 20*time.Millisecond).Should(BeNumerically("<=", baseline+2))
	})
})
