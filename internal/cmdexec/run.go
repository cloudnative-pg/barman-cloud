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
	"os/exec"

	"github.com/cloudnative-pg/machinery/pkg/execlog"
)

// RunStreamingContext starts cmd in its own process group, streams its stdout
// and stderr through execlog, kills the whole process group when ctx ends, and
// waits until the process is reaped. It avoids exec.CommandContext because
// execlog waits on os.Process directly instead of cmd.Wait.
func RunStreamingContext(ctx context.Context, cmd *exec.Cmd, cmdName string) (int, error) {
	if err := ctx.Err(); err != nil {
		return -1, err
	}

	configureProcessGroup(cmd)

	streamingCmd, err := execlog.RunStreamingNoWait(cmd, cmdName)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return -1, ctxErr
		}
		return -1, err
	}

	var stop func() bool
	var cancelDone chan struct{}
	if ctx.Done() != nil {
		cancelDone = make(chan struct{})
		stop = context.AfterFunc(ctx, func() {
			defer close(cancelDone)
			killProcessGroup(cmd.Process)
		})
	}

	if stop != nil && waitUntilExitedNoReap(cmd.Process) {
		if !stop() {
			<-cancelDone
		}
		stop = nil
	}

	err = streamingCmd.Wait()
	if stop != nil && !stop() {
		<-cancelDone
	}
	if err == nil {
		return 0, nil
	}

	exitCode := -1
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		exitCode = exitError.ExitCode()
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		return exitCode, ctxErr
	}

	return exitCode, err
}
