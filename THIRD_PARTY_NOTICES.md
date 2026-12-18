# Third-party notices for DBridge code intelligence

The GoTreeSitter runtime and packaged Java and JavaScript grammar tables used
by DBridge are distributed under the MIT License. Only the selected standalone
grammar packages are imported; DBridge does not import the aggregate grammar
registry.

- GoTreeSitter v0.58.0: https://github.com/odvcencio/gotreesitter
- Java grammar (e10607b45ff7): https://github.com/tree-sitter/tree-sitter-java
- JavaScript grammar (58404d8cf191): https://github.com/tree-sitter/tree-sitter-javascript

MIT License

Copyright (c) 2026 Oscar Villavicencio
Copyright (c) 2017 Ayman Nadeem
Copyright (c) 2014 Max Brunsfeld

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
