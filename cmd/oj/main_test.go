// Copyright (c) 2026, Peter Ohler, All rights reserved.

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAssemble(t *testing.T) {
	const (
		pdef  = `[[set $.asm $.src.a]]`
		input = `{"a":[1,2]}`
	)
	dir := t.TempDir()
	planFile := filepath.Join(dir, "plan.sen")
	if err := os.WriteFile(planFile, []byte(pdef), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "@at.sen"), []byte(pdef), 0600); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	for _, d := range []struct {
		name   string
		conf   string
		args   []string
		expect string
	}{
		{name: "json", args: []string{"-a", pdef, input}, expect: "[1,2]\n"},
		{name: "sen", args: []string{"-sen", "-a", pdef, input}, expect: "[1 2]\n"},
		{name: "sen root", args: []string{"-sen", "-r", "-a", pdef, input}, expect: "[1 2]\n{}\n"},
		{name: "sen config", conf: "{sen: true}", args: []string{"-a", pdef, input}, expect: "[1 2]\n"},
		{name: "sen no plan", args: []string{"-sen", input}, expect: "{a:[1 2]}\n"},
		{name: "file", args: []string{"-a", planFile, input}, expect: "[1,2]\n"},
		{name: "@file", args: []string{"-a", "@" + planFile, input}, expect: "[1,2]\n"},
		{name: "file named @", args: []string{"-a", "@at.sen", input}, expect: "[1,2]\n"},
	} {
		t.Run(d.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			if err := os.WriteFile(filepath.Join(home, ".oj-config.sen"), []byte(d.conf), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := os.Create(filepath.Join(home, "out"))
			if err != nil {
				t.Fatal(err)
			}
			args, stdout := os.Args, os.Stdout
			defer func() {
				os.Args, os.Stdout = args, stdout
				_ = out.Close()
			}()
			os.Args = append([]string{"oj", "-i", "0"}, d.args...)
			os.Stdout = out
			senOut, showRoot, planDef = false, false, ""
			plan, options, root = nil, nil, map[string]any{}

			if err = run(); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(out.Name())
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != d.expect {
				t.Errorf("expected %q, got %q", d.expect, b)
			}
		})
	}
}
