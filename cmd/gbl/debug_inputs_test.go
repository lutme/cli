// Copyright 2026-present lutme. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDebugDirectoryAndManifest(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "home"} {
		t.Setenv(k, home)
	}
	root := filepath.Join(home, "sample app")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("GOFLAGS", "-trimpath")
	flags := []string{"-modfile", "local.mod"}
	before := slices.Clone(flags)
	if _, err := prepareDebugDirectory("missing-dir", flags, []byte("-modfile=default.mod")); err == nil || os.Getenv("GOFLAGS") != "-trimpath" || !slices.Equal(flags, before) {
		t.Error("failed launch changed caller flags")
	}
	flags = slices.Clone(before)
	defaults, err := prepareDebugDirectory(home, flags, []byte("-modfile=default.mod"))
	if err != nil {
		t.Fatal(err)
	}
	words, err := goWords(string(defaults))
	if err != nil || len(words) != 1 || words[0] != "-modfile="+filepath.Join(root, "default.mod") || flags[1] != filepath.Join(root, "local.mod") {
		t.Fatalf("modfile paths: %q %q %v", words, flags, err)
	}
	src := []byte("package main\n")
	if err := prepareIDE(src, true); err != nil {
		t.Fatal(err)
	}
	manifest, err := debugManifest(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(manifest); err != nil || !strings.HasPrefix(manifest, home+string(os.PathSeparator)) {
		t.Fatal(manifest, err)
	}
	got, err := debugFlags("-trimpath", manifest)
	if err != nil {
		t.Fatal(err)
	}
	words, err = goWords(got)
	if err != nil || !slices.Equal(words, []string{"-trimpath", "-overlay=" + filepath.ToSlash(manifest)}) {
		t.Fatal(got, err)
	}
	if err := printDebugFlags(src, "-trimpath", nil); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"one\ntwo", "a 'b\" c"} {
		if _, err := quoteGoFlag(bad); err == nil {
			t.Error("accepted invalid GOFLAGS")
		}
	}
}
