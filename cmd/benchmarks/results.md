
Parse string/[]byte
  Parse a string/[]byte. The reuse option reuses maps. The SEN parsers
  parse a SEN version of the JSON.
       json.Unmarshal           18554 ns/op    17812 B/op    389 allocs/op
         oj.Parse                7729 ns/op    17336 B/op    432 allocs/op
   oj-reuse.Parse                6251 ns/op     5688 B/op    364 allocs/op
        gen.Parse                7690 ns/op    17336 B/op    432 allocs/op
  gen-reuse.Parse                6217 ns/op     5688 B/op    364 allocs/op
        sen.Parse                8511 ns/op    17336 B/op    434 allocs/op
  sen-reuse.Parse                7052 ns/op     5688 B/op    366 allocs/op

  gen-reuse.Parse        ████████████████████▉ 2.98
   oj-reuse.Parse        ████████████████████▊ 2.97
  sen-reuse.Parse        ██████████████████▍ 2.63
        gen.Parse        ████████████████▉ 2.41
         oj.Parse        ████████████████▊ 2.40
        sen.Parse        ███████████████▎ 2.18
       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00

Unmarshal []byte to type
  Unmarshal into a struct. The SEN parsers parse a SEN version of the JSON.
       json.Unmarshal           10758 ns/op     3626 B/op     46 allocs/op
         oj.Unmarshal           17198 ns/op    10254 B/op    486 allocs/op
        sen.Unmarshal           17302 ns/op    10273 B/op    494 allocs/op

       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00
         oj.Unmarshal    ████▍ 0.63
        sen.Unmarshal    ████▎ 0.62

Tokenize
  Tokenize JSON []bytes. The SEN parsers parse a SEN version of the same JSON.
       json.Decode               7561 ns/op     9944 B/op    338 allocs/op
         oj.Tokenize             4067 ns/op     1976 B/op    156 allocs/op
        sen.Tokenize             4233 ns/op     1976 B/op    158 allocs/op

         oj.Tokenize     █████████████  1.86
        sen.Tokenize     ████████████▌ 1.79
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse io.Reader
  Parse from a file. The reuse option reuses maps. The SEN parsers parse
  a SEN version of the same file.
       json.Decode              24614 ns/op    26380 B/op    401 allocs/op
         oj.ParseReader          9081 ns/op    21432 B/op    433 allocs/op
   oj-reuse.ParseReader          7486 ns/op     9784 B/op    365 allocs/op
        gen.ParseReader          9011 ns/op    21432 B/op    433 allocs/op
  gen-reuse.ParseReader          7433 ns/op     9784 B/op    365 allocs/op
        sen.ParseReader          9278 ns/op    21336 B/op    429 allocs/op
  sen-reuse.ParseReader          7702 ns/op     9688 B/op    361 allocs/op
         oj.TokenizeLoad         5149 ns/op     6072 B/op    157 allocs/op
        sen.TokenizeLoad         5355 ns/op     6072 B/op    159 allocs/op

         oj.TokenizeLoad █████████████████████████████████▍ 4.78
        sen.TokenizeLoad ████████████████████████████████▏ 4.60
  gen-reuse.ParseReader  ███████████████████████▏ 3.31
   oj-reuse.ParseReader  ███████████████████████  3.29
  sen-reuse.ParseReader  ██████████████████████▎ 3.20
        gen.ParseReader  ███████████████████  2.73
         oj.ParseReader  ██████████████████▉ 2.71
        sen.ParseReader  ██████████████████▌ 2.65
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse chan any
  Parse []byte and place on a chan.
       json.Parse-chan          25939 ns/op    17833 B/op    390 allocs/op
         oj.Parse               11465 ns/op    17336 B/op    432 allocs/op
        gen.Parse               11398 ns/op    17336 B/op    432 allocs/op
        sen.Parse               12355 ns/op    17368 B/op    434 allocs/op

        gen.Parse        ███████████████▉ 2.28
         oj.Parse        ███████████████▊ 2.26
        sen.Parse        ██████████████▋ 2.10
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Scan/Parse delimited file
  Parse a file with multiple JSONs with each JSON on a single line with
  each separated by a newline character. Results are placed on a chan. The SEN
  file uses \x1e as a separator since some fields include newline characters.
       json.Parse-chan       29161418 ns/op 18202829 B/op 388406 allocs/op
         oj.Parse            11353481 ns/op 17340059 B/op 432001 allocs/op
        sen.Parse            11485395 ns/op 17334098 B/op 434001 allocs/op
        gen.Parse            11304408 ns/op 17340007 B/op 432001 allocs/op
         oj.Scan              4899769 ns/op 17673503 B/op 432148 allocs/op
        sen.Scan              5050997 ns/op 17627764 B/op 434148 allocs/op
        gen.Scan              4999052 ns/op 17673582 B/op 432152 allocs/op

         oj.Scan         █████████████████████████████████████████▋ 5.95
        gen.Scan         ████████████████████████████████████████▊ 5.83
        sen.Scan         ████████████████████████████████████████▍ 5.77
        gen.Parse        ██████████████████  2.58
         oj.Parse        █████████████████▉ 2.57
        sen.Parse        █████████████████▊ 2.54
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Validate string/[]byte
  Validate a string.
       json.Valid                2069 ns/op        0 B/op      0 allocs/op
         oj.Valdate              2572 ns/op        0 B/op      0 allocs/op

       json.Valid        ▓▓▓▓▓▓▓ 1.00
         oj.Valdate      █████▋ 0.80

Validate io.Reader
  Validate a JSON file. The go json uses a Decoder.
       json.Decode              25169 ns/op    26380 B/op    401 allocs/op
         oj.Valdate              3678 ns/op     4096 B/op      1 allocs/op

         oj.Valdate      ███████████████████████████████████████████████▉ 6.84
       json.Decode       ▓▓▓▓▓▓▓ 1.00

to JSON
  Encode a struct as flat, no indentation, JSON or SEN.
       json.Marshal              6820 ns/op     3573 B/op     34 allocs/op
         oj.JSON                 4070 ns/op        0 B/op      0 allocs/op
        sen.SEN                  4616 ns/op        0 B/op      0 allocs/op

         oj.JSON         ███████████▋ 1.68
        sen.SEN          ██████████▎ 1.48
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

to JSON with indentation
  Encode a struct as indented JSON or SEN.
       json.Marshal             10494 ns/op     7677 B/op     35 allocs/op
         oj.JSON                 4471 ns/op        0 B/op      0 allocs/op
        sen.Bytes                4877 ns/op        0 B/op      0 allocs/op
     pretty.JSON                12400 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12065 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ████████████████▍ 2.35
        sen.Bytes        ███████████████  2.15
       json.Marshal      ▓▓▓▓▓▓▓ 1.00
     pretty.SEN          ██████  0.87
     pretty.JSON         █████▉ 0.85

to JSON with indentation and sorted keys
  encoding/json does not support sorted keys so only oj, sen, and pretty
  are benchmarked.
         oj.JSON                 5759 ns/op     1040 B/op     11 allocs/op
        sen.Bytes                6253 ns/op     1040 B/op     11 allocs/op
     pretty.JSON                12410 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12017 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ▓▓▓▓▓▓▓ 1.00
        sen.Bytes        ██████▍ 0.92
     pretty.SEN          ███▎ 0.48
     pretty.JSON         ███▏ 0.46

Write indented JSON
  Write simple data.
       json.Encode              10772 ns/op    10767 B/op     35 allocs/op
         oj.Write                4515 ns/op        0 B/op      0 allocs/op
        sen.Write                4963 ns/op        0 B/op      0 allocs/op
     pretty.WriteJSON           11373 ns/op    21624 B/op    390 allocs/op
     pretty.WriteSEN            11365 ns/op    18720 B/op    341 allocs/op

         oj.Write        ████████████████▋ 2.39
        sen.Write        ███████████████▏ 2.17
       json.Encode       ▓▓▓▓▓▓▓ 1.00
     pretty.WriteSEN     ██████▋ 0.95
     pretty.WriteJSON    ██████▋ 0.95

Marshal Struct
  Marshal a patient struct into a []byte.
       json.Marshal              5327 ns/op     3458 B/op      1 allocs/op
         oj.Marshal              4114 ns/op     5171 B/op     45 allocs/op

         oj.Marshal      █████████  1.29
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

Convert or Alter
        alt.Generify              428 ns/op     1664 B/op     25 allocs/op
        alt.Alter                 351 ns/op      944 B/op     21 allocs/op

        alt.Alter        ████████▌ 1.22
        alt.Generify     ▓▓▓▓▓▓▓ 1.00

JSONPath Get $..a[2].c
         jp.Get                123806 ns/op    19416 B/op   2227 allocs/op

         jp.Get          ▓▓▓▓▓▓▓ 1.00

JSONPath First  $..a[2].c
         jp.First                 508 ns/op     1328 B/op     23 allocs/op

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
