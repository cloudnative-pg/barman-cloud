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

package backup

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	barmanApi "github.com/cloudnative-pg/barman-cloud/pkg/api"
	"github.com/cloudnative-pg/barman-cloud/pkg/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Command.Take exit code handling", func() {
	installFakeBackupBinary := func(script string) {
		GinkgoHelper()
		binDir := GinkgoT().TempDir()
		binPath := filepath.Join(binDir, utils.BarmanCloudBackup)
		Expect(os.WriteFile(binPath, []byte(script), 0o700)).To(Succeed()) // #nosec G306
		GinkgoT().Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}

	newCmd := func() *Command {
		return NewBackupCommand(&barmanApi.BarmanObjectStoreConfiguration{
			DestinationPath: "s3://bucket-name/",
		})
	}

	It("returns a descriptive invalid-arguments error wrapping ExitError on exit code 3", func(ctx SpecContext) {
		installFakeBackupBinary("#!/bin/sh\nexit 3\n")

		err := newCmd().Take(ctx, "test-backup", "test-cluster", os.Environ(), GinkgoT().TempDir())
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("invalid arguments for barman-cloud-backup"))
		var exitError *exec.ExitError
		Expect(errors.As(err, &exitError)).To(BeTrue())
		Expect(exitError.ExitCode()).To(Equal(3))
	})

	It("propagates non-3 exit codes without mislabeling them as invalid arguments", func(ctx SpecContext) {
		installFakeBackupBinary("#!/bin/sh\nexit 4\n")

		err := newCmd().Take(ctx, "test-backup", "test-cluster", os.Environ(), GinkgoT().TempDir())
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).ToNot(ContainSubstring("invalid arguments for barman-cloud-backup"))
		var exitError *exec.ExitError
		Expect(errors.As(err, &exitError)).To(BeTrue())
		Expect(exitError.ExitCode()).To(Equal(4))
	})

	It("propagates non-ExitError failures when the backup binary is missing", func(ctx SpecContext) {
		GinkgoT().Setenv("PATH", GinkgoT().TempDir())

		err := newCmd().Take(ctx, "test-backup", "test-cluster", os.Environ(), GinkgoT().TempDir())
		Expect(err).To(HaveOccurred())
		Expect(errors.Is(err, exec.ErrNotFound)).To(BeTrue())
		Expect(err.Error()).ToNot(ContainSubstring("invalid arguments for barman-cloud-backup"))
	})
})
