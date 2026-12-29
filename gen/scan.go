// Copyright (c) 2027, Peter Ohler, All rights reserved.

package gen

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/ohler55/ojg"
)

const maxParsers = 20

func Scan(r io.Reader, parserCount uint, delim byte, args ...any) {
	sr := bufio.NewReader(r)
	pchan := make(chan []byte, 100)
	if maxParsers < parserCount {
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
		go func() {
			p := &Parser{
				stack:  make([]Node, 0, stackInitSize),
				tmp:    make([]byte, 0, tmpInitSize),
				starts: make([]int, 0, 16),
				maps:   make([]Object, 0, 16),
				mode:   valueMap,
			}
			p.noff = -1
			p.line = 1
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
			wg.Add(1)
			defer wg.Done()
			for {
				if block, active := <-pchan; active {
					p.parseBuffer(block, true)
				} else {
					break
				}
			}
		}()
	}

	var (
		block []byte
		err   error
	)
	for {
		block, err = sr.ReadBytes(delim)
		if err == nil || 0 < len(block) {
			pchan <- block
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				panic(err)
			}
			break
		}
	}
	close(pchan)
	wg.Wait()
}
