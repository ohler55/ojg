// Copyright (c) 2026, Peter Ohler, All rights reserved.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ohler55/ojg"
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
	chdir(t, dir)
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
			senOut, showRoot, planDef = false, false, ""
			plan, options, root = nil, nil, map[string]any{}

			if out := runOj(t, d.conf, d.args...); out != d.expect {
				t.Errorf("expected %q, got %q", d.expect, out)
			}
		})
	}
}

func TestConfigColors(t *testing.T) {
	const (
		all = `{
  conv: rfc3339
  html: {syntax:"<s>" key:"<k>" null:"<n>" bool:"<b>" number:"<i>" string:"<q>" time:"<t>" no-color:"</>"}
}`
		allInput = `[{"a":null},true,1,"x","2026-12-25T00:00:00Z"]`
		allJSON  = `<s>[</><s>{</><k>"a"</><s>:</><n>null</><s>}</><s>,</><b>true</><s>,</><i>1</><s>,</>` +
			`<q>"x"</><s>,</><t>"2026-12-25T00:00:00Z"</><s>]</>` + "\n"
		input = `{"a":true}`
		docs  = `<span>{</span><span style="color:#44f">a</span><span>:</span> <span style="color:#a40">true</span><span>}</span>` + "\n"
	)
	// The config of -help-config and the sample file must be readable.
	_, help, _ := strings.Cut(capture(t, displayConf), "comments) is:\n")
	sample, err := os.ReadFile("oj-config.sen")
	if err != nil {
		t.Fatal(err)
	}
	chdir(t, t.TempDir())
	dopt, bopt, hopt := ojg.DefaultOptions, ojg.BrightOptions, ojg.HTMLOptions
	for _, d := range []struct {
		name   string
		conf   string
		args   []string
		expect string
	}{
		{name: "html json", conf: all, args: []string{"-html", "-c", allInput}, expect: allJSON},
		{name: "html json bright", conf: all, args: []string{"-html", "-b", allInput}, expect: allJSON},
		{name: "html sen", conf: all, args: []string{"-html", "-sen", allInput},
			expect: `<s>[</><s>{</><k>a</><s>:</><n>null</><s>}</> <b>true</> <i>1</> <q>x</> <t>"2026-12-25T00:00:00Z"</><s>]</>` + "\n"},
		{name: "html null", conf: "{html: {key: null}}", args: []string{"-html", "-c", input},
			expect: `<span>{</span><span style="color:#44f">"a"</span><span>:</span><span style="color:#a40">true</span><span>}</span>` + "\n"},
		{name: "color", conf: "{color: true colors: {key: red}}", args: []string{input},
			expect: "\x1b[m{\x1b[31m\"a\"\x1b[m:\x1b[33mtrue\x1b[m}\n"},
		{name: "bright", conf: "{bright: true colors: {key: red}}", args: []string{input},
			expect: "\x1b[m{\x1b[31m\"a\"\x1b[m:\x1b[93mtrue\x1b[m}\n"},
		{name: "help", conf: help, args: []string{"-html", input}, expect: docs},
		{name: "sample", conf: string(sample), args: []string{"-html", input}, expect: docs},
	} {
		t.Run(d.name, func(t *testing.T) {
			reset := func() {
				ojg.DefaultOptions, ojg.BrightOptions, ojg.HTMLOptions = dopt, bopt, hopt
				bright, color, html, lazy, senOut, prettyOn = false, false, false, false, false, false
				prettyOpt, convName, planDef = "", "", ""
				conv, options, plan = nil, nil, nil
			}
			reset()
			defer reset()
			if out := runOj(t, d.conf, d.args...); out != d.expect {
				t.Errorf("expected %q, got %q", d.expect, out)
			}
		})
	}
}

func TestConfigFile(t *testing.T) {
	const input = `{"a":true}`
	file := filepath.Join(t.TempDir(), "my.sen")
	if err := os.WriteFile(file, []byte("{sen: true}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, d := range []struct {
		name   string
		file   string
		folder string // name of a config file in the current directory
		home   string
		args   []string
		expect string
	}{
		{name: "file and home", file: file, home: "{sen: false}", args: []string{input}, expect: "{a:true}\n"},
		{name: "file and home format", file: file, home: "{sen: true format: {width: 80}}", args: []string{input},
			expect: "{a:true}\n"},
		{name: "file and folder sen", file: file, folder: ".oj-config.sen", args: []string{input}, expect: "{a:true}\n"},
		{name: "file and folder json", file: file, folder: ".oj-config.json", args: []string{input}, expect: "{a:true}\n"},
		{name: "file and option", file: file, args: []string{"-sen=false", input}, expect: "{\"a\":true}\n"},
		{name: "home", home: "{sen: true}", args: []string{input}, expect: "{a:true}\n"},
		{name: "no file", file: "-", home: "{sen: true}", args: []string{input}, expect: "{\"a\":true}\n"},
	} {
		t.Run(d.name, func(t *testing.T) {
			reset := func() {
				confFile, senOut, prettyOn, options, plan, planDef = "", false, false, nil, nil, ""
			}
			reset()
			defer reset()
			dir := t.TempDir()
			chdir(t, dir)
			if 0 < len(d.folder) {
				if err := os.WriteFile(filepath.Join(dir, d.folder), []byte("{sen: false}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			confFile = d.file // main parses the options before it calls run
			if out := runOj(t, d.home, d.args...); out != d.expect {
				t.Errorf("expected %q, got %q", d.expect, out)
			}
		})
	}
}

func chdir(t *testing.T, dir string) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

// runOj calls run with conf as the config file and returns the output.
func runOj(t *testing.T, conf string, args ...string) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, ".oj-config.sen"), []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	osArgs := os.Args
	defer func() { os.Args = osArgs }()
	os.Args = append([]string{"oj", "-i", "0"}, args...)
	return capture(t, func() {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestBlankInput(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{"a.json": "1\n", "empty.json": "", "blank.json": " \n\t\n", "b.json": "2\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	chdir(t, dir)
	stdin := os.Stdin
	defer func() { os.Stdin = stdin }()
	var err error
	if os.Stdin, err = os.Open("empty.json"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Stdin.Close() }()

	for _, d := range []struct {
		name   string
		args   []string
		expect string
	}{
		{name: "empty file", args: []string{"empty.json"}},
		{name: "blank file", args: []string{"blank.json"}},
		{name: "empty stdin"},
		{name: "empty between", args: []string{"a.json", "empty.json", "b.json"}, expect: "1\n2\n"},
		{name: "lazy", args: []string{"-z", "a.json", "empty.json", "b.json"}, expect: "1\n2\n"},
		{name: "mongo", args: []string{"-mongo", "a.json", "empty.json", "b.json"}, expect: "1\n2\n"},
		{name: "sen output", args: []string{"-sen", "a.json", "empty.json", "b.json"}, expect: "1\n2\n"},
	} {
		t.Run(d.name, func(t *testing.T) {
			lazy, mongo, senOut = false, false, false
			conv, options, plan = nil, nil, nil

			if out := runOj(t, "", d.args...); out != d.expect {
				t.Errorf("expected %q, got %q", d.expect, out)
			}
		})
	}
	lazy, mongo, senOut, conv = false, false, false, nil
}

// capture returns what f writes to stdout.
func capture(t *testing.T, f func()) string {
	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	defer func() {
		os.Stdout = stdout
		_ = out.Close()
	}()
	os.Stdout = out
	f()
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
