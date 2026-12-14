/*
Copyright 2021 The terraform-docs Authors.

Licensed under the MIT license (the "License"); you may not
use this file except in compliance with the License.

You may obtain a copy of the License at the LICENSE file in
the root directory of this source tree.
*/

package plugin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindPluginsSkipsNonPluginEntries(t *testing.T) {
	assert := assert.New(t)

	dir := t.TempDir()
	assert.Nil(os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme"), 0o600))
	assert.Nil(os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte{}, 0o600))
	assert.Nil(os.Mkdir(filepath.Join(dir, "docs"), 0o750))

	list, err := findPlugins(dir)

	if !assert.Nil(err) || !assert.NotNil(list) {
		return
	}
	assert.Empty(list.All())
}
