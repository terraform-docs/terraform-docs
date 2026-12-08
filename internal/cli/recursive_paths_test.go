/*
Copyright 2021 The terraform-docs Authors.

Licensed under the MIT license (the "License"); you may not
use this file except in compliance with the License.

You may obtain a copy of the License at the LICENSE file in
the root directory of this source tree.
*/

package cli

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/terraform-docs/terraform-docs/print"
)

func writeModule(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(path, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(path, "main.tf"), []byte(""), 0644))
}

func moduleDirs(modules []module) []string {
	dirs := make([]string, 0, len(modules))
	for _, m := range modules {
		dirs = append(dirs, m.rootDir)
	}
	sort.Strings(dirs)
	return dirs
}

func TestFindSubmodulesMultiplePaths(t *testing.T) {
	root := t.TempDir()
	writeModule(t, filepath.Join(root, "modules", "alpha"))
	writeModule(t, filepath.Join(root, "modules", "beta"))
	writeModule(t, filepath.Join(root, "examples", "gamma"))

	config := print.DefaultConfig()
	config.File = ".terraform-docs.yml"
	config.Recursive.Enabled = true
	config.Recursive.Paths = []string{"modules", "examples"}

	runtime := &Runtime{rootDir: root, config: config}
	modules, err := runtime.findSubmodules()
	require.NoError(t, err)

	assert.Equal(t, []string{
		filepath.Join(root, "examples", "gamma"),
		filepath.Join(root, "modules", "alpha"),
		filepath.Join(root, "modules", "beta"),
	}, moduleDirs(modules))
}

func TestFindSubmodulesOverlappingPathsDeduplicated(t *testing.T) {
	root := t.TempDir()
	writeModule(t, filepath.Join(root, "modules", "alpha"))

	config := print.DefaultConfig()
	config.File = ".terraform-docs.yml"
	config.Recursive.Enabled = true
	config.Recursive.Paths = []string{"modules", "modules/alpha"}

	runtime := &Runtime{rootDir: root, config: config}
	modules, err := runtime.findSubmodules()
	require.NoError(t, err)

	assert.Equal(t, []string{filepath.Join(root, "modules", "alpha")}, moduleDirs(modules))
}

func TestFindSubmodulesLegacySinglePath(t *testing.T) {
	root := t.TempDir()
	writeModule(t, filepath.Join(root, "modules", "alpha"))
	writeModule(t, filepath.Join(root, "examples", "gamma"))

	config := print.DefaultConfig()
	config.File = ".terraform-docs.yml"
	config.Recursive.Enabled = true
	config.Recursive.Path = "modules"
	config.Recursive.Paths = []string{}

	runtime := &Runtime{rootDir: root, config: config}
	modules, err := runtime.findSubmodules()
	require.NoError(t, err)

	assert.Equal(t, []string{filepath.Join(root, "modules", "alpha")}, moduleDirs(modules))
}

func TestFindSubmodulesSkipsMissingPathWhenMultiple(t *testing.T) {
	root := t.TempDir()
	writeModule(t, filepath.Join(root, "examples", "gamma"))

	config := print.DefaultConfig()
	config.File = ".terraform-docs.yml"
	config.Recursive.Enabled = true
	config.Recursive.Paths = []string{"does-not-exist", "examples"}

	runtime := &Runtime{rootDir: root, config: config}
	modules, err := runtime.findSubmodules()
	require.NoError(t, err)

	assert.Equal(t, []string{filepath.Join(root, "examples", "gamma")}, moduleDirs(modules))
}

func TestFindSubmodulesSingleMissingPathStillErrors(t *testing.T) {
	root := t.TempDir()

	config := print.DefaultConfig()
	config.File = ".terraform-docs.yml"
	config.Recursive.Enabled = true
	config.Recursive.Path = "modules"
	config.Recursive.Paths = []string{}

	runtime := &Runtime{rootDir: root, config: config}
	_, err := runtime.findSubmodules()
	assert.Error(t, err)
}
