// Copyright (c) 2027, Peter Ohler, All rights reserved.

package sen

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
		case func(any) bool, func(any), chan any, ojg.NumConvMethod:
			// ok
		default:
			panic(fmt.Errorf("a %T is not a valid option type", a))
		}
	}
	var wg sync.WaitGroup
	for i := uint(0); i < parserCount; i++ {
		go func() {
			p := &Parser{
				stack:  make([]any, 0, stackInitSize),
				tmp:    make([]byte, 0, tmpInitSize),
				starts: make([]int, 0, 16),
				maps:   make([]map[string]any, 0, 16),
				mode:   valueMap,
			}
			p.noff = -1
			p.line = 1
			p.num.Conv = ojg.DefaultNumConvMethod
			for _, a := range args {
				switch ta := a.(type) {
				case func(any) bool:
					p.cb = func(x any) { _ = ta(x) }
				case func(any):
					p.cb = ta
				case chan any:
					p.resultChan = ta
				case ojg.NumConvMethod:
					p.num.Conv = ta
				}
			}
			wg.Add(1)
			defer wg.Done()
			for {
				if block, active := <-pchan; active {
					if err := p.parseBuffer(block, true); err != nil {
						// Convert the error to a String and post the result.
						if p.cb != nil {
							p.cb(err)
						}
						if p.resultChan != nil {
							p.resultChan <- err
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
	)
	for {
		block, err = sr.ReadBytes(delim)
		if err == nil {
			pchan <- block[:len(block)-1]
		} else {
			if errors.Is(err, io.EOF) {
				pchan <- block
			} else {
				panic(err)
			}
			break
		}
	}
	close(pchan)
	wg.Wait()
}
