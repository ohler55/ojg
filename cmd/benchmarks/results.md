
Parse string/[]byte
  Parse a string/[]byte. The reuse option reuses maps. The SEN parsers
  parse a SEN version of the JSON.
       json.Unmarshal           18822 ns/op    17812 B/op    389 allocs/op
         oj.Parse                7734 ns/op    17336 B/op    432 allocs/op
   oj-reuse.Parse                6446 ns/op     5688 B/op    364 allocs/op
        gen.Parse                7807 ns/op    17336 B/op    432 allocs/op
  gen-reuse.Parse                6351 ns/op     5688 B/op    364 allocs/op
        sen.Parse                8515 ns/op    17352 B/op    434 allocs/op
  sen-reuse.Parse                7188 ns/op     5672 B/op    366 allocs/op

  gen-reuse.Parse        ████████████████████▋ 2.96
   oj-reuse.Parse        ████████████████████▍ 2.92
  sen-reuse.Parse        ██████████████████▎ 2.62
         oj.Parse        █████████████████  2.43
        gen.Parse        ████████████████▉ 2.41
        sen.Parse        ███████████████▍ 2.21
       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00

Unmarshal []byte to type
  Unmarshal into a struct. The SEN parsers parse a SEN version of the JSON.
       json.Unmarshal           10810 ns/op     3626 B/op     46 allocs/op
         oj.Unmarshal           17832 ns/op    10254 B/op    486 allocs/op
        sen.Unmarshal           17864 ns/op    10275 B/op    494 allocs/op

       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00
         oj.Unmarshal    ████▏ 0.61
        sen.Unmarshal    ████▏ 0.61

Tokenize
  Tokenize JSON []bytes. The SEN parsers parse a SEN version of the same JSON.
       json.Decode               7578 ns/op     9944 B/op    338 allocs/op
         oj.Tokenize             4187 ns/op     1976 B/op    156 allocs/op
        sen.Tokenize             4313 ns/op     1976 B/op    158 allocs/op

         oj.Tokenize     ████████████▋ 1.81
        sen.Tokenize     ████████████▎ 1.76
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse io.Reader
  Parse from a file. The reuse option reuses maps. The SEN parsers parse
  a SEN version of the same file.
       json.Decode              25182 ns/op    26381 B/op    401 allocs/op
         oj.ParseReader          9130 ns/op    21432 B/op    433 allocs/op
   oj-reuse.ParseReader          7517 ns/op     9784 B/op    365 allocs/op
        gen.ParseReader          9160 ns/op    21432 B/op    433 allocs/op
  gen-reuse.ParseReader          7706 ns/op     9784 B/op    365 allocs/op
        sen.ParseReader          9483 ns/op    21336 B/op    429 allocs/op
  sen-reuse.ParseReader          7937 ns/op     9688 B/op    361 allocs/op
         oj.TokenizeLoad         5326 ns/op     6072 B/op    157 allocs/op
        sen.TokenizeLoad         5447 ns/op     6072 B/op    159 allocs/op

         oj.TokenizeLoad █████████████████████████████████  4.73
        sen.TokenizeLoad ████████████████████████████████▎ 4.62
   oj-reuse.ParseReader  ███████████████████████▍ 3.35
  gen-reuse.ParseReader  ██████████████████████▊ 3.27
  sen-reuse.ParseReader  ██████████████████████▏ 3.17
         oj.ParseReader  ███████████████████▎ 2.76
        gen.ParseReader  ███████████████████▏ 2.75
        sen.ParseReader  ██████████████████▌ 2.66
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse chan any
  Parse []byte and place on a chan.
       json.Parse-chan          26284 ns/op    17835 B/op    390 allocs/op
         oj.Parse               11365 ns/op    17336 B/op    432 allocs/op
        gen.Parse               11435 ns/op    17336 B/op    432 allocs/op
        sen.Parse               12438 ns/op    17368 B/op    434 allocs/op

         oj.Parse        ████████████████▏ 2.31
        gen.Parse        ████████████████  2.30
        sen.Parse        ██████████████▊ 2.11
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Scan/Parse delimited file
  Parse a file with multiple JSONs with each JSON on a single line with
  each separated by a newline character. Results are placed on a chan. The SEN
  file uses \x1e as a separator since some fields include newline characters.
       json.Parse-chan       29481690 ns/op 18205489 B/op 388434 allocs/op
         oj.Parse            11651899 ns/op 17340016 B/op 432001 allocs/op
        sen.Parse            11728929 ns/op 17334123 B/op 434001 allocs/op
        gen.Parse            11488920 ns/op 17340030 B/op 432001 allocs/op
         oj.Scan              5760816 ns/op 20423310 B/op 433042 allocs/op
        sen.Scan              5846912 ns/op 20033456 B/op 435042 allocs/op
        gen.Scan              6131783 ns/op 20433187 B/op 435042 allocs/op

         oj.Scan         ███████████████████████████████████▊ 5.12
        sen.Scan         ███████████████████████████████████▎ 5.04
        gen.Scan         █████████████████████████████████▋ 4.81
        gen.Parse        █████████████████▉ 2.57
         oj.Parse        █████████████████▋ 2.53
        sen.Parse        █████████████████▌ 2.51
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Validate string/[]byte
  Validate a string.
       json.Valid                2120 ns/op        0 B/op      0 allocs/op
         oj.Valdate              2482 ns/op        0 B/op      0 allocs/op

       json.Valid        ▓▓▓▓▓▓▓ 1.00
         oj.Valdate      █████▉ 0.85

Validate io.Reader
  Validate a JSON file. The go json uses a Decoder.
       json.Decode              25978 ns/op    26378 B/op    401 allocs/op
         oj.Valdate              3568 ns/op     4096 B/op      1 allocs/op

         oj.Valdate      ██████████████████████████████████████████████████▉ 7.28
       json.Decode       ▓▓▓▓▓▓▓ 1.00

to JSON
  Encode a struct as flat, no indentation, JSON or SEN.
       json.Marshal              6949 ns/op     3573 B/op     34 allocs/op
         oj.JSON                 4122 ns/op        0 B/op      0 allocs/op
        sen.SEN                  4733 ns/op        0 B/op      0 allocs/op

         oj.JSON         ███████████▊ 1.69
        sen.SEN          ██████████▎ 1.47
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

to JSON with indentation
  Encode a struct as indented JSON or SEN.
       json.Marshal             10790 ns/op     7677 B/op     35 allocs/op
         oj.JSON                 4558 ns/op        0 B/op      0 allocs/op
        sen.Bytes                5019 ns/op        0 B/op      0 allocs/op
     pretty.JSON                12552 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12102 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ████████████████▌ 2.37
        sen.Bytes        ███████████████  2.15
       json.Marshal      ▓▓▓▓▓▓▓ 1.00
     pretty.SEN          ██████▏ 0.89
     pretty.JSON         ██████  0.86

to JSON with indentation and sorted keys
  encoding/json does not support sorted keys so only oj, sen, and pretty
  are benchmarked.
         oj.JSON                 5841 ns/op     1040 B/op     11 allocs/op
        sen.Bytes                6364 ns/op     1040 B/op     11 allocs/op
     pretty.JSON                12659 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12146 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ▓▓▓▓▓▓▓ 1.00
        sen.Bytes        ██████▍ 0.92
     pretty.SEN          ███▎ 0.48
     pretty.JSON         ███▏ 0.46

Write indented JSON
  Write simple data.
       json.Encode              10994 ns/op    10767 B/op     35 allocs/op
         oj.Write                4625 ns/op        0 B/op      0 allocs/op
        sen.Write                5120 ns/op        0 B/op      0 allocs/op
     pretty.WriteJSON           11638 ns/op    21624 B/op    390 allocs/op
     pretty.WriteSEN            11422 ns/op    18720 B/op    341 allocs/op

         oj.Write        ████████████████▋ 2.38
        sen.Write        ███████████████  2.15
       json.Encode       ▓▓▓▓▓▓▓ 1.00
     pretty.WriteSEN     ██████▋ 0.96
     pretty.WriteJSON    ██████▌ 0.94

Marshal Struct
  Marshal a patient struct into a []byte.
       json.Marshal              5291 ns/op     3458 B/op      1 allocs/op
         oj.Marshal              4127 ns/op     5172 B/op     45 allocs/op

         oj.Marshal      ████████▉ 1.28
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

Convert or Alter
        alt.Generify              434 ns/op     1664 B/op     25 allocs/op
        alt.Alter                 359 ns/op      944 B/op     21 allocs/op

        alt.Alter        ████████▍ 1.21
        alt.Generify     ▓▓▓▓▓▓▓ 1.00

JSONPath Get $..a[2].c
         jp.Get                125610 ns/op    19416 B/op   2227 allocs/op

         jp.Get          ▓▓▓▓▓▓▓ 1.00

JSONPath First  $..a[2].c
         jp.First                 501 ns/op     1328 B/op     23 allocs/op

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

