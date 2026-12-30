
Parse string/[]byte
  Parse a string/[]byte. The reuse option reuses maps. The SEN parsers
  parse a SEN version of the JSON.
       json.Unmarshal           18691 ns/op    17812 B/op    389 allocs/op
         oj.Parse                7672 ns/op    17336 B/op    432 allocs/op
   oj-reuse.Parse                6271 ns/op     5688 B/op    364 allocs/op
        gen.Parse                7774 ns/op    17336 B/op    432 allocs/op
  gen-reuse.Parse                6365 ns/op     5688 B/op    364 allocs/op
        sen.Parse                8521 ns/op    17368 B/op    434 allocs/op
  sen-reuse.Parse                7232 ns/op     5672 B/op    366 allocs/op

   oj-reuse.Parse        ████████████████████▊ 2.98
  gen-reuse.Parse        ████████████████████▌ 2.94
  sen-reuse.Parse        ██████████████████  2.58
         oj.Parse        █████████████████  2.44
        gen.Parse        ████████████████▊ 2.40
        sen.Parse        ███████████████▎ 2.19
       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00

Unmarshal []byte to type
  Unmarshal into a struct. The SEN parsers parse a SEN version of the JSON.
       json.Unmarshal           10884 ns/op     3627 B/op     46 allocs/op
         oj.Unmarshal           17345 ns/op    10246 B/op    486 allocs/op
        sen.Unmarshal           17512 ns/op    10268 B/op    494 allocs/op

       json.Unmarshal    ▓▓▓▓▓▓▓ 1.00
         oj.Unmarshal    ████▍ 0.63
        sen.Unmarshal    ████▎ 0.62

Tokenize
  Tokenize JSON []bytes. The SEN parsers parse a SEN version of the same JSON.
       json.Decode               7539 ns/op     9944 B/op    338 allocs/op
         oj.Tokenize             4152 ns/op     1976 B/op    156 allocs/op
        sen.Tokenize             4329 ns/op     1976 B/op    158 allocs/op

         oj.Tokenize     ████████████▋ 1.82
        sen.Tokenize     ████████████▏ 1.74
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse io.Reader
  Parse from a file. The reuse option reuses maps. The SEN parsers parse
  a SEN version of the same file.
       json.Decode              24903 ns/op    26380 B/op    401 allocs/op
         oj.ParseReader          9043 ns/op    21432 B/op    433 allocs/op
   oj-reuse.ParseReader          7542 ns/op     9784 B/op    365 allocs/op
        gen.ParseReader          9127 ns/op    21432 B/op    433 allocs/op
  gen-reuse.ParseReader          7538 ns/op     9784 B/op    365 allocs/op
        sen.ParseReader          9254 ns/op    21336 B/op    429 allocs/op
  sen-reuse.ParseReader          7812 ns/op     9688 B/op    361 allocs/op
         oj.TokenizeLoad         5201 ns/op     6072 B/op    157 allocs/op
        sen.TokenizeLoad         5414 ns/op     6072 B/op    159 allocs/op

         oj.TokenizeLoad █████████████████████████████████▌ 4.79
        sen.TokenizeLoad ████████████████████████████████▏ 4.60
  gen-reuse.ParseReader  ███████████████████████▏ 3.30
   oj-reuse.ParseReader  ███████████████████████  3.30
  sen-reuse.ParseReader  ██████████████████████▎ 3.19
         oj.ParseReader  ███████████████████▎ 2.75
        gen.ParseReader  ███████████████████  2.73
        sen.ParseReader  ██████████████████▊ 2.69
       json.Decode       ▓▓▓▓▓▓▓ 1.00

Parse chan any
  Parse []byte and place on a chan.
       json.Parse-chan          25964 ns/op    17833 B/op    390 allocs/op
         oj.Parse               11279 ns/op    17336 B/op    432 allocs/op
        gen.Parse               11456 ns/op    17336 B/op    432 allocs/op
        sen.Parse               12363 ns/op    17352 B/op    434 allocs/op

         oj.Parse        ████████████████  2.30
        gen.Parse        ███████████████▊ 2.27
        sen.Parse        ██████████████▋ 2.10
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Scan/Parse delimited file
  Parse a file with multiple JSONs with each JSON on a single line with
  each separated by a newline character. Results are placed on a chan. The SEN
  file uses \x1e as a separator since some fields include newline characters.
       json.Parse-chan       29351228 ns/op 18205544 B/op 388436 allocs/op
         oj.Parse            11399483 ns/op 17340011 B/op 432001 allocs/op
        sen.Parse            11508829 ns/op 17334113 B/op 434001 allocs/op
        gen.Parse            11351242 ns/op 17340025 B/op 432001 allocs/op
         oj.Scan              5690016 ns/op 20420733 B/op 433037 allocs/op
        sen.Scan              5775254 ns/op 20030923 B/op 435036 allocs/op
        gen.Scan              6014229 ns/op 20430706 B/op 435036 allocs/op

         oj.Scan         ████████████████████████████████████  5.16
        sen.Scan         ███████████████████████████████████▌ 5.08
        gen.Scan         ██████████████████████████████████▏ 4.88
        gen.Parse        ██████████████████  2.59
         oj.Parse        ██████████████████  2.57
        sen.Parse        █████████████████▊ 2.55
       json.Parse-chan   ▓▓▓▓▓▓▓ 1.00

Validate string/[]byte
  Validate a string.
       json.Valid                2151 ns/op        0 B/op      0 allocs/op
         oj.Valdate              2428 ns/op        0 B/op      0 allocs/op

       json.Valid        ▓▓▓▓▓▓▓ 1.00
         oj.Valdate      ██████▏ 0.89

Validate io.Reader
  Validate a JSON file. The go json uses a Decoder.
       json.Decode              25587 ns/op    26384 B/op    401 allocs/op
         oj.Valdate              3533 ns/op     4096 B/op      1 allocs/op

         oj.Valdate      ██████████████████████████████████████████████████▋ 7.24
       json.Decode       ▓▓▓▓▓▓▓ 1.00

to JSON
  Encode a struct as flat, no indentation, JSON or SEN.
       json.Marshal              6811 ns/op     3574 B/op     34 allocs/op
         oj.JSON                 4146 ns/op        0 B/op      0 allocs/op
        sen.SEN                  4876 ns/op        0 B/op      0 allocs/op

         oj.JSON         ███████████▍ 1.64
        sen.SEN          █████████▊ 1.40
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

to JSON with indentation
  Encode a struct as indented JSON or SEN.
       json.Marshal             10696 ns/op     7676 B/op     35 allocs/op
         oj.JSON                 4464 ns/op        0 B/op      0 allocs/op
        sen.Bytes                5018 ns/op        0 B/op      0 allocs/op
     pretty.JSON                12492 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 12097 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ████████████████▊ 2.40
        sen.Bytes        ██████████████▉ 2.13
       json.Marshal      ▓▓▓▓▓▓▓ 1.00
     pretty.SEN          ██████▏ 0.88
     pretty.JSON         █████▉ 0.86

to JSON with indentation and sorted keys
  encoding/json does not support sorted keys so only oj, sen, and pretty
  are benchmarked.
         oj.JSON                 5853 ns/op     1040 B/op     11 allocs/op
        sen.Bytes                6363 ns/op     1040 B/op     11 allocs/op
     pretty.JSON                12418 ns/op    32888 B/op    393 allocs/op
     pretty.SEN                 11987 ns/op    26912 B/op    344 allocs/op

         oj.JSON         ▓▓▓▓▓▓▓ 1.00
        sen.Bytes        ██████▍ 0.92
     pretty.SEN          ███▍ 0.49
     pretty.JSON         ███▎ 0.47

Write indented JSON
  Write simple data.
       json.Encode              10914 ns/op    10773 B/op     35 allocs/op
         oj.Write                4604 ns/op        0 B/op      0 allocs/op
        sen.Write                4977 ns/op        0 B/op      0 allocs/op
     pretty.WriteJSON           11432 ns/op    21624 B/op    390 allocs/op
     pretty.WriteSEN            11443 ns/op    18720 B/op    341 allocs/op

         oj.Write        ████████████████▌ 2.37
        sen.Write        ███████████████▎ 2.19
       json.Encode       ▓▓▓▓▓▓▓ 1.00
     pretty.WriteJSON    ██████▋ 0.95
     pretty.WriteSEN     ██████▋ 0.95

Marshal Struct
  Marshal a patient struct into a []byte.
       json.Marshal              5259 ns/op     3458 B/op      1 allocs/op
         oj.Marshal              4140 ns/op     5172 B/op     45 allocs/op

         oj.Marshal      ████████▉ 1.27
       json.Marshal      ▓▓▓▓▓▓▓ 1.00

Convert or Alter
        alt.Generify              432 ns/op     1664 B/op     25 allocs/op
        alt.Alter                 355 ns/op      944 B/op     21 allocs/op

        alt.Alter        ████████▌ 1.22
        alt.Generify     ▓▓▓▓▓▓▓ 1.00

JSONPath Get $..a[2].c
         jp.Get                121816 ns/op    19416 B/op   2227 allocs/op

         jp.Get          ▓▓▓▓▓▓▓ 1.00

JSONPath First  $..a[2].c
         jp.First                 498 ns/op     1328 B/op     23 allocs/op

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

