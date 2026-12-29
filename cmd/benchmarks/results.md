
Parse string/[]byte
  Parse a string/[]byte. The reuse option reuses maps. The SEN parsers
  parse a SEN version of the JSON.
       json.Unmarshal           18787 ns/op    17812 B/op    389 allocs/op
         oj.Parse                7771 ns/op    17336 B/op    432 allocs/op
   oj-reuse.Parse                6377 ns/op     5688 B/op    364 allocs/op
        gen.Parse                7905 ns/op    17336 B/op    432 allocs/op
  gen-reuse.Parse                6401 ns/op     5688 B/op    364 allocs/op
        sen.Parse                8573 ns/op    17336 B/op    434 allocs/op
  sen-reuse.Parse                7218 ns/op     5672 B/op    366 allocs/op

   oj-reuse.Parse        ████████████████████▌ 2.95
  gen-reuse.Parse        ████████████████████▌ 2.94
  sen-reuse.Parse        ██████████████████▏ 2.60
         oj.Parse        ████████████████▉ 2.42
        gen.Parse        ████████████████▋ 2.38
        sen.Parse        ███████████████▎ 2.19
       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00

Unmarshal []byte to type
  Unmarshal into a struct. The SEN parsers parse a SEN version of the JSON.
       json.Unmarshal           10986 ns/op     3626 B/op     46 allocs/op
         oj.Unmarshal           17467 ns/op    10250 B/op    486 allocs/op
        sen.Unmarshal           17735 ns/op    10262 B/op    494 allocs/op

       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00
         oj.Unmarshal    ████▍ 0.63
        sen.Unmarshal    ████▎ 0.62

Tokenize
  Tokenize JSON []bytes. The SEN parsers parse a SEN version of the same JSON.
       json.Decode               7536 ns/op     9944 B/op    338 allocs/op
         oj.Tokenize             4205 ns/op     1976 B/op    156 allocs/op
        sen.Tokenize             4382 ns/op     1976 B/op    158 allocs/op

         oj.Tokenize     ████████████▌ 1.79
        sen.Tokenize     ████████████  1.72
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse io.Reader
  Parse from a file. The reuse option reuses maps. The SEN parsers parse
  a SEN version of the same file.
       json.Decode              24955 ns/op    26384 B/op    401 allocs/op
         oj.ParseReader          9133 ns/op    21432 B/op    433 allocs/op
   oj-reuse.ParseReader          7590 ns/op     9784 B/op    365 allocs/op
        gen.ParseReader          9143 ns/op    21432 B/op    433 allocs/op
  gen-reuse.ParseReader          7592 ns/op     9784 B/op    365 allocs/op
        sen.ParseReader          9314 ns/op    21336 B/op    429 allocs/op
  sen-reuse.ParseReader          7853 ns/op     9688 B/op    361 allocs/op
         oj.TokenizeLoad         5280 ns/op     6072 B/op    157 allocs/op
        sen.TokenizeLoad         5465 ns/op     6072 B/op    159 allocs/op

         oj.TokenizeLoad █████████████████████████████████  4.73
        sen.TokenizeLoad ███████████████████████████████▉ 4.57
   oj-reuse.ParseReader  ███████████████████████  3.29
  gen-reuse.ParseReader  ███████████████████████  3.29
  sen-reuse.ParseReader  ██████████████████████▏ 3.18
         oj.ParseReader  ███████████████████▏ 2.73
        gen.ParseReader  ███████████████████  2.73
        sen.ParseReader  ██████████████████▊ 2.68
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse chan any
  Parse []byte and place on a chan.
       json.Parse-chan          26009 ns/op    17835 B/op    390 allocs/op
         oj.Parse               11417 ns/op    17336 B/op    432 allocs/op
        gen.Parse               11338 ns/op    17336 B/op    432 allocs/op
        sen.Parse               12320 ns/op    17352 B/op    434 allocs/op

        gen.Parse        ████████████████  2.29
         oj.Parse        ███████████████▉ 2.28
        sen.Parse        ██████████████▊ 2.11
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Scan/Parse delimited file
  Parse a file with multiple JSONs with each JSON on a single line with
  each separated by a newline character. Results are placed on a chan. The SEN
  file uses \x1e as a separator since some fields include newline characters.
       json.Parse-chan       29263392 ns/op 18205279 B/op 388432 allocs/op
         oj.Parse            11438923 ns/op 17340042 B/op 432001 allocs/op
        sen.Parse            11804695 ns/op 17349984 B/op 434001 allocs/op
        gen.Parse            11459092 ns/op 17340034 B/op 432001 allocs/op
         oj.Scan              2609924 ns/op 17067945 B/op   6406 allocs/op
        sen.Scan              2331054 ns/op 16913533 B/op   1065 allocs/op
        gen.Scan              2691596 ns/op 17068210 B/op   6414 allocs/op

        sen.Scan         ███████████████████████████████████████████████████████████████████████████████████████▉ 12.55
         oj.Scan         ██████████████████████████████████████████████████████████████████████████████▍ 11.21
        gen.Scan         ████████████████████████████████████████████████████████████████████████████  10.87
         oj.Parse        █████████████████▉ 2.56
        gen.Parse        █████████████████▉ 2.55
        sen.Parse        █████████████████▎ 2.48
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Validate string/[]byte
  Validate a string.
       json.Valid                2100 ns/op        0 B/op      0 allocs/op
         oj.Valdate              2508 ns/op        0 B/op      0 allocs/op

       json.Valid        ▓▓▓▓▓▓▓ 1.00
         oj.Valdate      █████▊ 0.84

Validate io.Reader
  Validate a JSON file. The go json uses a Decoder.
       json.Decode              25838 ns/op    26378 B/op    401 allocs/op
         oj.Valdate              3577 ns/op     4096 B/op      1 allocs/op

         oj.Valdate      ██████████████████████████████████████████████████▌ 7.22
       json.Decode       ▓▓▓▓▓▓▓ 1.00

to JSON
  Encode a struct as flat, no indentation, JSON or SEN.
       json.Marshal              6854 ns/op     3574 B/op     34 allocs/op
         oj.JSON                 4136 ns/op        0 B/op      0 allocs/op
        sen.SEN                  4799 ns/op        0 B/op      0 allocs/op

         oj.JSON         ███████████▌ 1.66
        sen.SEN          █████████▉ 1.43
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

to JSON with indentation
  Encode a struct as indented JSON or SEN.
       json.Marshal             10772 ns/op     7677 B/op     35 allocs/op
         oj.JSON                 4549 ns/op        0 B/op      0 allocs/op
        sen.Bytes                5096 ns/op        0 B/op      0 allocs/op
     pretty.JSON                12879 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12225 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ████████████████▌ 2.37
        sen.Bytes        ██████████████▊ 2.11
       json.Marshal      ▓▓▓▓▓▓▓ 1.00
     pretty.SEN          ██████▏ 0.88
     pretty.JSON         █████▊ 0.84

to JSON with indentation and sorted keys
  encoding/json does not support sorted keys so only oj, sen, and pretty
  are benchmarked.
         oj.JSON                 5925 ns/op     1040 B/op     11 allocs/op
        sen.Bytes                6518 ns/op     1040 B/op     11 allocs/op
     pretty.JSON                12653 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12256 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ▓▓▓▓▓▓▓ 1.00
        sen.Bytes        ██████▎ 0.91
     pretty.SEN          ███▍ 0.48
     pretty.JSON         ███▎ 0.47

Write indented JSON
  Write simple data.
       json.Encode              10956 ns/op    10774 B/op     35 allocs/op
         oj.Write                4610 ns/op        0 B/op      0 allocs/op
        sen.Write                5137 ns/op        0 B/op      0 allocs/op
     pretty.WriteJSON           11712 ns/op    21624 B/op    390 allocs/op
     pretty.WriteSEN            11694 ns/op    18720 B/op    341 allocs/op

         oj.Write        ████████████████▋ 2.38
        sen.Write        ██████████████▉ 2.13
       json.Encode       ▓▓▓▓▓▓▓ 1.00
     pretty.WriteSEN     ██████▌ 0.94
     pretty.WriteJSON    ██████▌ 0.94

Marshal Struct
  Marshal a patient struct into a []byte.
       json.Marshal              5427 ns/op     3458 B/op      1 allocs/op
         oj.Marshal              4199 ns/op     5172 B/op     45 allocs/op

         oj.Marshal      █████████  1.29
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

Convert or Alter
        alt.Generify              440 ns/op     1664 B/op     25 allocs/op
        alt.Alter                 363 ns/op      944 B/op     21 allocs/op

        alt.Alter        ████████▍ 1.21
        alt.Generify     ▓▓▓▓▓▓▓ 1.00

JSONPath Get $..a[2].c
         jp.Get                126671 ns/op    19416 B/op   2227 allocs/op

         jp.Get          ▓▓▓▓▓▓▓ 1.00

JSONPath First  $..a[2].c
         jp.First                 513 ns/op     1328 B/op     23 allocs/op

         jp.First        ▓▓▓▓▓▓▓ 1.00

 Higher values (longer bars) are better in all cases. The bar graph compares the
 parsing performance. The lighter colored bar is the reference, usually the go
 json package.

 The Benchmarks reflect a use case where JSON is either provided as a string or
 read from a file (io.Reader) then parsed into simple go types of nil, bool, int64
 float64, string, []any, or map[string]any. When supported, an
 io.Writer benchmark is also included along with some miscellaneous operations.

Tests run on:
 Machine:         Mac16,5
 OS:              macOS 27.2.1
 Processor:       
 Cores:           proc 16:0:12:4
 Processor Speed: 

