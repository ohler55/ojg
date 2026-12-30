// Copyright (c) 2020, Peter Ohler, All rights reserved.

package main

import (
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func senParse(b *testing.B) {
	j, _ := os.ReadFile(filename)
	var sample []byte
	if data, err := (&oj.Parser{}).Parse(j); err == nil {
		sample = []byte(sen.String(data, &sen.Options{Indent: 2}))
	} else {
		panic(err)
	}
	b.ResetTimer()
	p := &sen.Parser{}
	for n := 0; n < b.N; n++ {
		if _, err := p.Parse(sample); err != nil {
			panic(err)
		}
	}
}

func senParseReuse(b *testing.B) {
	j, _ := os.ReadFile(filename)
	var sample []byte
	if data, err := (&oj.Parser{}).Parse(j); err == nil {
		sample = []byte(sen.String(data, &sen.Options{Indent: 2}))
	} else {
		panic(err)
	}
	b.ResetTimer()
	p := &sen.Parser{Reuse: true}
	for n := 0; n < b.N; n++ {
		if _, err := p.Parse(sample); err != nil {
			panic(err)
		}
	}
}

func senTokenize(b *testing.B) {
	sample, _ := os.ReadFile(senFilename)
	b.ResetTimer()
	h := oj.ZeroHandler{}
	t := sen.Tokenizer{}
	for n := 0; n < b.N; n++ {
		if err := t.Parse(sample, &h); err != nil {
			panic(err)
		}
	}
}

func senTokenizeLoad(b *testing.B) {
	t := sen.Tokenizer{}
	h := oj.ZeroHandler{}
	f, err := os.Open(senFilename)
	if err != nil {
		log.Fatalf("Failed to read %s. %s\n", filename, err)
	}
	defer func() { _ = f.Close() }()
	for n := 0; n < b.N; n++ {
		_, _ = f.Seek(0, 0)
		if err := t.Load(f, &h); err != nil {
			panic(err)
		}
	}
}

func senParseReader(b *testing.B) {
	var p sen.Parser
	f, err := os.Open(senFilename)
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

func senParseReaderReuse(b *testing.B) {
	p := sen.Parser{Reuse: true}
	f, err := os.Open(senFilename)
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

func senUnmarshalPatient(b *testing.B) {
	sample, _ := os.ReadFile(patSenFilename)
	p := sen.Parser{Reuse: true}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		var out Patient
		if err := p.Unmarshal(sample, &out); err != nil {
			panic(err)
		}
	}
}

func senUnmarshalCatalog(b *testing.B) {
	sample, _ := os.ReadFile(catFilename)
	p := sen.Parser{Reuse: true}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		var out Catalog
		if err := p.Unmarshal(sample, &out); err != nil {
			panic(err)
		}
	}
}

func senParseChan(b *testing.B) {
	j, _ := os.ReadFile(filename)
	var sample []byte
	if data, err := (&oj.Parser{}).Parse(j); err == nil {
		sample = []byte(sen.String(data, &sen.Options{Indent: 2}))
	} else {
		panic(err)
	}
	rc := make(chan any, b.N)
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
	var p sen.Parser
	for n := 0; n < b.N; n++ {
		if _, err := p.Parse(sample, rc); err != nil {
			panic(err)
		}
	}
	rc <- nil
}

func senSEN(b *testing.B) {
	data := loadSample()
	wr := sen.Writer{Options: ojg.Options{OmitNil: true}}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = wr.MustSEN(data)
	}
}

func senSENIndent(b *testing.B) {
	data := loadSample()
	b.ResetTimer()
	wr := sen.Writer{Options: ojg.Options{OmitNil: true, Indent: 2}}
	for n := 0; n < b.N; n++ {
		_ = wr.MustSEN(data)
	}
}

func senSENSort(b *testing.B) {
	data := loadSample()
	wr := sen.Writer{Options: ojg.Options{OmitNil: true, Indent: 2, Sort: true}}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = wr.MustSEN(data)
	}
}

func senWriteIndent(b *testing.B) {
	data := loadSample()
	var w noWriter
	b.ResetTimer()
	wr := sen.Writer{Options: ojg.Options{OmitNil: true, Indent: 2}}
	for n := 0; n < b.N; n++ {
		wr.MustWrite(w, data)
	}
}

func senParseMany(b *testing.B) {
	f := openPatientsSenFile()
	defer func() { _ = f.Close() }()

	rc := make(chan any, 100)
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
		p   sen.Parser
		err error
	)
	for n := 0; n < b.N; n++ {
		_, _ = f.Seek(0, 0)
		if _, err = p.ParseReader(f, rc); err != nil {
			fmt.Printf("sen parse failed. %s\n", err)
			b.FailNow()
		}
	}
	rc <- nil
}

func senScan(b *testing.B) {
	f := openPatientsSenFile()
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
		sen.Scan(f, 3, '\x1e', rc)
	}
	rc <- nil
}
