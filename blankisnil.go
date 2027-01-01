// Copyright (c) 2027, Peter Ohler, All rights reserved.

package ojg

type BlankIsNilType struct{}

// BlankIsNil is an option for the Parse, ParseReader, and Scan functions of
// the oj, sen, and gen packages. With it input that holds only white space or
// control characters is not an error. Parse returns nil and nil, and there is
// no call to a callback and nothing is sent on a channel.
var BlankIsNil = BlankIsNilType{}
