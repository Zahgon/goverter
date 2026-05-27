// CommentToString is a modified version of ast.CommentGroup.Text() that doesn't skip directives.
// https://github.com/golang/go/blob/b70244ff7a043786c211775b68259de6104ff91c/src/go/ast/ast.go#L97
//
// Copyright 2009 The Go Authors.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//    * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//    * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//    * Neither the name of Google LLC nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package parse

import (
	"go/ast"
)

func CommentToString(g *ast.CommentGroup) string { _ = "STUB: not implemented"; return "" }

// most comments are less than 10 lines

// Remove comment markers.
// The parser has given us exactly the comment text.

//-style comment (no newline at the end)

// empty line

// strip first space - required for Example tests

// This is where [*ast.CommentGroup.Text] detects and skips directives.

/*-style comment */

// Split on newlines.

// Walk lines, stripping trailing white space and adding to list.

// Remove leading blank lines; convert runs of
// interior blank lines to a single blank line.

// Add final "" entry to get trailing newline from Join.

func isWhitespace(ch byte) bool { _ = "STUB: not implemented"; return false }

func stripTrailingWhitespace(s string) string { _ = "STUB: not implemented"; return "" }
