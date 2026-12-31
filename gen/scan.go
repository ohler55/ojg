// Copyright (c) 2027, Peter Ohler, All rights reserved.

package gen

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/ohler55/ojg"
)

const maxParsers = 20

// Scan makes use of multiple parsers to process a file or stream that uses a
// delimiter to separate JSON documents. If a parserCount is greater than 1
// the order that JSON documents are parsed may not be in the same order as
// they appear in the file being scanned.
func Scan(r io.Reader, parserCount uint, delim byte, args ...any) {
	sr := bufio.NewReader(r)
	pchan := make(chan []byte, 100)
	switch {
	case parserCount == 0:
		parserCount = 1
	case maxParsers < parserCount:
		parserCount = maxParsers
	}
	for _, a := range args {
		switch a.(type) {
		case func(Node) bool, func(Node), chan Node, ojg.NumConvMethod:
			// ok
		default:
			panic(fmt.Errorf("a %T is not a valid option type", a))
		}
	}
	var wg sync.WaitGroup
	for i := uint(0); i < parserCount; i++ {
		wg.Add(1)
		go func() {
			p := &Parser{
				stack:  make([]Node, 0, stackInitSize),
				tmp:    make([]byte, 0, tmpInitSize),
				starts: make([]int, 0, 16),
				maps:   make([]Object, 0, 16),
				mode:   valueMap,
			}
			p.OnlyOne = true
			p.num.Conv = ojg.DefaultNumConvMethod
			for _, a := range args {
				switch ta := a.(type) {
				case func(Node) bool:
					p.cb = func(x Node) { _ = ta(x) }
				case func(Node):
					p.cb = ta
				case chan Node:
					p.resultChan = ta
				case ojg.NumConvMethod:
					p.num.Conv = ta
				}
			}
			defer wg.Done()
			for {
				if block, active := <-pchan; active {
					// Reset the parser
					p.stack = p.stack[:0]
					p.tmp = p.tmp[:0]
					p.starts = p.starts[:0]
					p.hi = 0
					p.result = nil
					p.noff = -1
					p.line = 1
					p.started = false
					p.mi = 0
					p.mode = valueMap
					p.num.Reset()
					if err := p.parseBuffer(block, true); err != nil {
						// Convert the error to a String and post the result.
						if p.cb != nil {
							p.cb(String(err.Error()))
						}
						if p.resultChan != nil {
							p.resultChan <- String(err.Error())
						}
					}
				} else {
					break
				}
			}
		}()
	}

	var (
		block []byte
		err   error
		first = true
	)
	for {
		block, err = sr.ReadBytes(delim)
		if err == nil {
			block = block[:len(block)-1]
		} else if !errors.Is(err, io.EOF) {
			close(pchan)
			panic(err)
		}
		if first {
			// A byte order mark is not part of the first document.
			block = bytes.TrimPrefix(block, []byte("\xef\xbb\xbf"))
			first = false
		}
		// A blank block, such as the one after a final delimiter, holds no
		// document.
		if 0 <= bytes.IndexFunc(block, func(r rune) bool { return ' ' < r }) {
			pchan <- block
		}
		if err != nil {
			break
		}
	}
	close(pchan)
	wg.Wait()
}
