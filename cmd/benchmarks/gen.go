// Copyright (c) 2020, Peter Ohler, All rights reserved.

package main

import (
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/sen"
)

func genParse(b *testing.B) {
	sample, _ := os.ReadFile(filename)
	b.ResetTimer()
	p := &gen.Parser{}
	for n := 0; n < b.N; n++ {
		if _, err := p.Parse(sample); err != nil {
			panic(err)
		}
	}
}

func genParseReuse(b *testing.B) {
	sample, _ := os.ReadFile(filename)
	b.ResetTimer()
	p := &gen.Parser{Reuse: true}
	for n := 0; n < b.N; n++ {
		if _, err := p.Parse(sample); err != nil {
			panic(err)
		}
	}
}

func genParseReader(b *testing.B) {
	var p gen.Parser
	f, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Failed to read %s. %s\n", filename, err)
	}
	defer func() { _ = f.Close() }()
	for n := 0; n < b.N; n++ {
		_, _ = f.Seek(0, 0)
		if _, err = p.ParseReader(f); err != nil {
			panic(err)
		}
	}
}

func genParseReaderReuse(b *testing.B) {
	p := gen.Parser{Reuse: true}
	f, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Failed to read %s. %s\n", filename, err)
	}
	defer func() { _ = f.Close() }()
	for n := 0; n < b.N; n++ {
		_, _ = f.Seek(0, 0)
		if _, err = p.ParseReader(f); err != nil {
			panic(err)
		}
	}
}

func genParseChan(b *testing.B) {
	sample, _ := os.ReadFile(filename)
	rc := make(chan gen.Node, b.N)
	ready := make(chan bool)
	go func() {
		ready <- true
		for {
			if v := <-rc; v == nil {
				break
			}
		}
	}()
	<-ready
	b.ResetTimer()
	var p gen.Parser
	for n := 0; n < b.N; n++ {
		if _, err := p.Parse(sample, rc); err != nil {
			panic(err)
		}
	}
	rc <- nil
}

func genParseMany(b *testing.B) {
	f := openPatientsFile()
	defer func() { _ = f.Close() }()

	rc := make(chan gen.Node, 100)
	ready := make(chan bool)
	go func() {
		ready <- true
		for {
			if v := <-rc; v == nil {
				break
			}
		}
	}()
	<-ready
	b.ResetTimer()

	var (
		p   gen.Parser
		err error
	)
	for n := 0; n < b.N; n++ {
		_, _ = f.Seek(0, 0)
		if _, err = p.ParseReader(f, rc); err != nil {
			fmt.Printf("gen parse failed. %s\n", err)
			b.FailNow()
		}
	}
	rc <- nil
}

func genScan(b *testing.B) {
	f := openPatientsFile()
	defer func() { _ = f.Close() }()

	rc := make(chan any, 100)
	ready := make(chan bool)
	go func() {
		ready <- true
		var cnt int
		for {
			if v := <-rc; v == nil {
				break
			} else {
				cnt++
			}
		}
	}()
	<-ready
	b.ResetTimer()

	for n := 0; n < b.N; n++ {
		_, _ = f.Seek(0, 0)
		sen.Scan(f, 3, '\n', rc)
	}
	rc <- nil
}
