//go:build unix

/*
Copyright 2021 The terraform-docs Authors.

Licensed under the MIT license (the "License"); you may not
use this file except in compliance with the License.

You may obtain a copy of the License at the LICENSE file in
the root directory of this source tree.
*/

package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	pluginsdk "github.com/terraform-docs/terraform-docs/plugin"
)

func TestMain(m *testing.M) {
	if os.Getenv("TFDOCS_TEST_PLUGIN") == "1" {
		pluginsdk.Serve(&pluginsdk.ServeOpts{})
		return
	}
	os.Exit(m.Run())
}

func TestFindPluginsCleansUpOnError(t *testing.T) {
	assert := assert.New(t)
	t.Setenv("TFDOCS_LOG", "off")

	dir := t.TempDir()
	bin, err := os.Executable()
	assert.Nil(err)

	pidFile := filepath.Join(dir, "plugin.pid")
	valid := filepath.Join(dir, namePrefix+"aaa")
	script := fmt.Sprintf("#!/bin/sh\necho $$ > %q\nTFDOCS_TEST_PLUGIN=1 exec %q\n", pidFile, bin)
	assert.Nil(os.WriteFile(valid, []byte(script), 0o755))

	broken := filepath.Join(dir, namePrefix+"zzz")
	assert.Nil(os.WriteFile(broken, []byte("#!/bin/sh\nexit 1\n"), 0o755))

	list, err := findPlugins(dir)
	assert.Nil(list)
	assert.NotNil(err)

	pidData, err := os.ReadFile(pidFile)
	assert.Nil(err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(pidData)))
	assert.Nil(err)
	t.Cleanup(func() {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	})

	assert.Eventually(func() bool {
		return syscall.Kill(pid, 0) == syscall.ESRCH
	}, 5*time.Second, 50*time.Millisecond)
}
