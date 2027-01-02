// Copyright 2026-present lutme. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package launcher

import "testing"

func TestForwardGoVersion(t *testing.T) {
	t.Setenv("GBL_TEST_ROOT", ".")
	if err := RunGo([]string{"version"}, func(string, []string) error { t.Fatal("non-test command received overlay"); return nil }); err != nil {
		t.Fatal(err)
	}
}
