# Third-party notices for DBridge code intelligence

The GoTreeSitter runtime and the selected grammar tables listed below are
distributed under the MIT License. Only the selected standalone
grammar packages are imported; DBridge does not import the aggregate grammar
registry.

- GoTreeSitter v0.58.0: https://github.com/odvcencio/gotreesitter
- Java grammar (e10607b45ff7): https://github.com/tree-sitter/tree-sitter-java
- JavaScript grammar (58404d8cf191): https://github.com/tree-sitter/tree-sitter-javascript
- TypeScript and TSX grammars (75b3874edb2d): https://github.com/tree-sitter/tree-sitter-typescript
- Bash grammar (a06c2e4415e9): https://github.com/tree-sitter/tree-sitter-bash
- PowerShell grammar (b03e6b0e3969): https://github.com/airbus-cert/tree-sitter-powershell
- Python grammar (26855eabccb1): https://github.com/tree-sitter/tree-sitter-python
- SQL grammar (587f30d184b0): https://github.com/m-novikov/tree-sitter-sql

MIT License

Copyright (c) 2026 Oscar Villavicencio
Copyright (c) 2017 Ayman Nadeem
Copyright (c) 2014 Max Brunsfeld
Copyright (c) 2017 Max Brunsfeld
Copyright (c) 2023 Airbus CERT
Copyright (c) 2016 Max Brunsfeld
Copyright (c) 2021 Maksim Novikov

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

DBridge enables the grammar adapters only with the upstream
`gotreesitter_no_copyleft` build tag, which excludes the unrelated copyleft
scanner implementations. Builds without that tag do not link GoTreeSitter.

## Oracle PL/SQL

- [Bytebase parser](https://github.com/bytebase/parser) at `57b6ef7a2640`:
  [BSD 3-Clause license](licenses/codeintel/bytebase-parser.txt).
- PL/SQL lexer and parser grammar: copyright 2009–2011 Alexandre Porcelli,
  2015–2019 Ivan Kochurkin (Positive Technologies), and 2017–2018 Mark Adams.
  [Apache License 2.0](licenses/codeintel/apache-2.0.txt).
- [ANTLR Go runtime](https://github.com/antlr4-go/antlr) v4.13.1:
  [license](licenses/codeintel/antlr-go.txt).
- [Go experimental packages](https://go.googlesource.com/exp) at `9bf2ced13842`:
  [license](licenses/codeintel/golang-x-exp.txt) and
  [patent grant](licenses/codeintel/golang-x-exp-patents.txt).
