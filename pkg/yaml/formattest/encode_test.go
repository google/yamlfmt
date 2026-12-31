// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package formattest

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/yamlfmt/pkg/yaml"
)

func TestExplicitDocumentStart(t *testing.T) {
	formatTestCase{
		name:             "explicit document start",
		folder:           "document_start",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetExplicitDocumentStart(true)
		},
	}.Run(t)
}

func TestIndentless(t *testing.T) {
	formatTestCase{
		name:             "indentless array",
		folder:           "indentless",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetIndentlessBlockSequence(true)
		},
	}.Run(t)
}

func TestIndentedToIndentless(t *testing.T) {
	formatTestCase{
		name:             "indented to indentless array",
		folder:           "indented_to_indentless",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetIndentlessBlockSequence(true)
		},
	}.Run(t)
}

func TestBlockScalar(t *testing.T) {
	formatTestCase{
		name:   "block scalar decoding and encoding",
		folder: "block_scalar",
		configureDecoder: func(dec *yaml.Decoder) {
			dec.SetScanBlockScalarAsLiteral(true)
		},
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetAssumeBlockAsLiteral(true)
		},
	}.Run(t)
}

func TestDropMergeTag(t *testing.T) {
	formatTestCase{
		name:             "drop merge tag",
		folder:           "drop_merge_tag",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetDropMergeTag(true)
		},
	}.Run(t)
}

func TestPadLineComments(t *testing.T) {
	formatTestCase{
		name:             "pad line comments",
		folder:           "pad_line_comments",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetPadLineComments(2)
		},
	}.Run(t)
}

func TestAltArrayIndent(t *testing.T) {
	formatTestCase{
		name:             "alternate array indent",
		folder:           "alt_array_indent",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetIndent(4)
			enc.SetArrayIndent(1)
		},
	}.Run(t)
}

func TestAltArrayIndentRoot(t *testing.T) {
	formatTestCase{
		name:             "alternate array indent (root)",
		folder:           "alt_array_indent_root",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetIndent(4)
			enc.SetArrayIndent(2)
			enc.SetIndentRootArray(true)
		},
	}.Run(t)
}

func TestFrontMatter(t *testing.T) {
	formatTestCase{
		name:             "frontmatter",
		folder:           "frontmatter_comments",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetExplicitDocumentStart(true)
		},
	}.Run(t)
}

func TestImplicitDocumentStartComments(t *testing.T) {
	formatTestCase{
		name:             "comment implicit document start",
		folder:           "comment_implicit_document_start",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetExplicitDocumentStart(false)
		},
	}.Run(t)
}

func TestAliasKey(t *testing.T) {
	formatTestCase{
		name:             "alias_key",
		folder:           "alias_key",
		configureDecoder: noopDecoder,
		configureEncoder: func(enc *yaml.Encoder) {
			enc.SetCorrectAliasKeys(true)
		},
	}.Run(t)
}

func TestMaxLineLengthWrapping(t *testing.T) {
	testCases := []struct {
		name      string
		width     int
		indent    int
		lineBreak yaml.LineBreakStyle
		input     string
		expected  string
	}{
		{"plain wraps before overflowing word", 20, 2, 0, "foo: hello world something longer here\n", "foo: hello world\n  something longer\n  here\n"},
		{"plain exact width stays on one line", 20, 2, 0, "a: 12345 12345 12345\n", "a: 12345 12345 12345\n"},
		{"plain one char over wraps before last word", 20, 2, 0, "a: 12345 12345 123456\n", "a: 12345 12345\n  123456\n"},
		{"plain keeps consecutive spaces together", 10, 2, 0, "x: a bb  ccc\n", "x: a\n  bb  ccc\n"},
		{"plain wraps with indent 4", 20, 4, 0, "foo: alpha beta gamma delta\n", "foo: alpha beta\n    gamma delta\n"},
		{"plain list item wraps cleanly", 20, 2, 0, "- alpha beta gamma delta\n", "- alpha beta gamma\n  delta\n"},
		{"plain unicode NBSP avoids blank continuation", 8, 2, 0, "a: alpha \u00a0 bravo\n", "a: alpha \u00a0\n  bravo\n"},
		{"utf8 runes not bytes exact width 14", 14, 2, 0, "a: café résumé\n", "a: café résumé\n"},
		{"utf8 runes wrap at width 13", 13, 2, 0, "a: café résumé\n", "a: café\n  résumé\n"},
		{"long single word wraps around cleanly", 15, 2, 0, "a: hi supercalifragilistic end\n", "a: hi\n  supercalifragilistic\n  end\n"},
		{"crlf line endings wrap identically", 20, 2, yaml.LineBreakStyleCRLF, "foo: alpha beta gamma delta\r\n", "foo: alpha beta\r\n  gamma delta\r\n"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encode := func(src string) string {
				var doc yaml.Node
				if err := yaml.NewDecoder(strings.NewReader(src)).Decode(&doc); err != nil {
					t.Fatalf("Decode failed: %v", err)
				}
				var buf bytes.Buffer
				enc := yaml.NewEncoder(&buf)
				enc.SetIndent(tc.indent)
				enc.SetWidth(tc.width)
				if tc.lineBreak != 0 {
					enc.SetLineBreakStyle(tc.lineBreak)
				}
				if err := enc.Encode(&doc); err != nil {
					t.Fatalf("Encode failed: %v", err)
				}
				return buf.String()
			}

			got := encode(tc.input)
			if diff := cmp.Diff(tc.expected, got); diff != "" {
				t.Fatalf("Encode() result differs (-want/+got):\n%s", diff)
			}
			var wantVal, gotVal any
			if err := yaml.Unmarshal([]byte(tc.input), &wantVal); err != nil {
				t.Fatalf("Unmarshal input failed: %v", err)
			}
			if err := yaml.Unmarshal([]byte(got), &gotVal); err != nil {
				t.Fatalf("Unmarshal output failed: %v", err)
			}
			if diff := cmp.Diff(wantVal, gotVal); diff != "" {
				t.Fatalf("decoded value changed (-want/+got):\n%s", diff)
			}
			if diff := cmp.Diff(got, encode(got)); diff != "" {
				t.Fatalf("second Encode() was not idempotent (-first/+second):\n%s", diff)
			}
		})
	}
}
