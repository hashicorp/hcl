// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package hclsyntax

import (
	"reflect"
	"testing"

	"github.com/hashicorp/hcl/v2"
)

func init() {
	// see the documentation of this variable for more information
	tracePeekerNewlinesStack = true
}

func TestPeeker(t *testing.T) {
	tokens := Tokens{
		{
			Type: TokenIdent,
		},
		{
			Type: TokenComment,
		},
		{
			Type: TokenIdent,
		},
		{
			Type: TokenComment,
		},
		{
			Type: TokenIdent,
		},
		{
			Type: TokenNewline,
		},
		{
			Type: TokenIdent,
		},
		{
			Type: TokenNewline,
		},
		{
			Type: TokenIdent,
		},
		{
			Type: TokenNewline,
		},
		{
			Type: TokenEOF,
		},
	}

	{
		peeker := newPeeker(tokens, true, hcl.Range{})

		wantTypes := []TokenType{
			TokenIdent,
			TokenComment,
			TokenIdent,
			TokenComment,
			TokenIdent,
			TokenNewline,
			TokenIdent,
			TokenNewline,
			TokenIdent,
			TokenNewline,
			TokenEOF,
		}
		var gotTypes []TokenType

		for {
			peeked := peeker.Peek()
			read := peeker.Read()
			if peeked.Type != read.Type {
				t.Errorf("mismatched Peek %s and Read %s", peeked, read)
			}

			gotTypes = append(gotTypes, read.Type)

			if read.Type == TokenEOF {
				break
			}
		}

		if !reflect.DeepEqual(gotTypes, wantTypes) {
			t.Errorf("wrong types\ngot:  %#v\nwant: %#v", gotTypes, wantTypes)
		}
	}

	{
		peeker := newPeeker(tokens, false, hcl.Range{})

		wantTypes := []TokenType{
			TokenIdent,
			TokenIdent,
			TokenIdent,
			TokenNewline,
			TokenIdent,
			TokenNewline,
			TokenIdent,
			TokenNewline,
			TokenEOF,
		}
		var gotTypes []TokenType

		for {
			peeked := peeker.Peek()
			read := peeker.Read()
			if peeked.Type != read.Type {
				t.Errorf("mismatched Peek %s and Read %s", peeked, read)
			}

			gotTypes = append(gotTypes, read.Type)

			if read.Type == TokenEOF {
				break
			}
		}

		if !reflect.DeepEqual(gotTypes, wantTypes) {
			t.Errorf("wrong types\ngot:  %#v\nwant: %#v", gotTypes, wantTypes)
		}
	}

	{
		peeker := newPeeker(tokens, false, hcl.Range{})

		peeker.PushIncludeNewlines(false)

		wantTypes := []TokenType{
			TokenIdent,
			TokenIdent,
			TokenIdent,
			TokenIdent,
			TokenIdent,
			TokenNewline, // we'll pop off the PushIncludeNewlines before we get here
			TokenEOF,
		}
		var gotTypes []TokenType

		idx := 0
		for {
			peeked := peeker.Peek()
			read := peeker.Read()
			if peeked.Type != read.Type {
				t.Errorf("mismatched Peek %s and Read %s", peeked, read)
			}

			gotTypes = append(gotTypes, read.Type)

			if read.Type == TokenEOF {
				break
			}

			if idx == 4 {
				peeker.PopIncludeNewlines()
			}

			idx++
		}

		if !reflect.DeepEqual(gotTypes, wantTypes) {
			t.Errorf("wrong types\ngot:  %#v\nwant: %#v", gotTypes, wantTypes)
		}
	}
}

func TestPeeker_PrevRangeBeforeRead(t *testing.T) {
	startRange := hcl.Range{
		Filename: "main.tf",
		Start:    hcl.InitialPos,
		End:      hcl.InitialPos,
	}
	tokens := Tokens{
		{
			Type:  TokenComment,
			Bytes: []byte("/* header */"),
			Range: hcl.Range{
				Filename: "main.tf",
				Start:    hcl.Pos{Line: 1, Column: 1, Byte: 0},
				End:      hcl.Pos{Line: 1, Column: 13, Byte: 12},
			},
		},
		{
			Type:  TokenNewline,
			Bytes: []byte("\n"),
			Range: hcl.Range{
				Filename: "main.tf",
				Start:    hcl.Pos{Line: 1, Column: 13, Byte: 12},
				End:      hcl.Pos{Line: 2, Column: 1, Byte: 13},
			},
		},
		{
			Type: TokenEOF,
			Range: hcl.Range{
				Filename: "main.tf",
				Start:    hcl.Pos{Line: 2, Column: 1, Byte: 13},
				End:      hcl.Pos{Line: 2, Column: 1, Byte: 13},
			},
		},
	}

	p := newPeeker(tokens, false, startRange)
	if got := p.PrevRange(); got != startRange {
		t.Errorf("wrong PrevRange before first Read\ngot:  %#v\nwant: %#v", got, startRange)
	}

	// After reading past the skipped comment into the newline token, PrevRange
	// should return the consumed token's range.
	readTok := p.Read()
	if got := p.PrevRange(); got != readTok.Range {
		t.Errorf("wrong PrevRange after first Read\ngot:  %#v\nwant: %#v", got, readTok.Range)
	}
}
