// Copyright 2026-present lutme. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package overlay

import (
	"strings"
	"testing"
)

func TestCoverToolWrapperBoundaries(t *testing.T) {
	c := Coverage{Wrapper: []string{"tool name", "-v"}}
	flag, err := c.flag("manifest name")
	if err != nil || !strings.Contains(flag, `"manifest name" "2" "tool name" "-v"`) {
		t.Fatal(flag, err)
	}
	c.Wrapper = []string{"space ' and \""}
	if _, err := c.flag("manifest"); err == nil {
		t.Fatal("unrepresentable wrapper accepted")
	}
	for _, args := range [][]string{nil, {"manifest", "1", "wrapper"}, {"manifest", "-1", "tool"}, {"manifest", "invalid", "tool"}} {
		if CoverTool(args) == nil {
			t.Fatal("invalid invocation", args)
		}
	}
}
