// Copyright 2026-present lutme. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package launcher

import (
	"errors"
	"net"
	"os/exec"
	"slices"
	"testing"
)

func TestOverlayTestRootAndSocketTables(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if inTestRoot("") || inTestRoot(t.TempDir()) || !inTestRoot(".") {
		t.Fatal("root identity")
	}
	t.Setenv("GBL_TEST_ROOT", root)
	sentinel := errors.New("handled")
	err := RunGo([]string{"test", "-v", "./..."}, func(cmd string, args []string) error {
		if cmd != "test" || !slices.Equal(args, []string{"-v", "./..."}) {
			t.Fatal(cmd, args)
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "version")
	cancelDebugGenerator(cmd)
	if cmd.Cancel == nil {
		t.Fatal("no cancellation hook")
	}
	for _, tc := range []struct{ ip, table, want string }{{"127.0.0.1", dapTCP, "0100007F:1234"}, {"::1", "tcp6", "00000000000000000000000001000000:1234"}} {
		addr := &net.TCPAddr{IP: net.ParseIP(tc.ip), Port: 0x1234}
		if got := dapTCPAddress(addr, tc.table); got != tc.want {
			t.Fatal(got)
		}
	}
}
