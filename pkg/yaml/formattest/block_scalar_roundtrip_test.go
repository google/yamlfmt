// Copyright 2026 Google LLC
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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/yamlfmt/pkg/yaml"
)

func encodeBlockScalar(t *testing.T, value string, style yaml.Style, width int, assumeLiteral bool) string {
	t.Helper()
	doc := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "k"},
		{Kind: yaml.ScalarNode, Value: value, Style: style},
	}}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetWidth(width)
	enc.SetAssumeBlockAsLiteral(assumeLiteral)
	if err := enc.Encode(doc); err != nil {
		t.Fatalf("Encode(%q) failed: %v", value, err)
	}
	return buf.String()
}

func decodeBlockScalar(t *testing.T, data string, assumeLiteral bool) *yaml.Node {
	t.Helper()
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewBufferString(data))
	dec.SetScanBlockScalarAsLiteral(assumeLiteral)
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("Decode(%q) failed: %v", data, err)
	}
	return doc.Content[0].Content[1]
}

func TestBlockScalarRoundTrip(t *testing.T) {
	testCases := []struct {
		name          string
		value         string
		style         yaml.Style
		width         int
		assumeLiteral bool
		expect        string
	}{
		{
			name:   "literal with trailing space on a line",
			value:  "b \nc\n",
			style:  yaml.LiteralStyle,
			width:  -1,
			expect: "k: |\n    b \n    c\n",
		},
		{
			name:   "literal with whitespace-only line",
			value:  "a\n  \nb\n",
			style:  yaml.LiteralStyle,
			width:  -1,
			expect: "k: |\n    a\n      \n    b\n",
		},
		{
			name:   "literal starting with a tab",
			value:  "\ta\nb\n",
			style:  yaml.LiteralStyle,
			width:  -1,
			expect: "k: |4\n    \ta\n    b\n",
		},
		{
			name:   "folded with trailing space on a line",
			value:  "b \nc\n",
			style:  yaml.FoldedStyle,
			width:  -1,
			expect: "k: >\n    b \n\n    c\n",
		},
		{
			name:   "folded with trailing space at the width limit",
			value:  "aaaaaaaaa \nb\n",
			style:  yaml.FoldedStyle,
			width:  10,
			expect: "k: >\n    aaaaaaaaa \n\n    b\n",
		},
		{
			name:   "folded does not fold a more-indented line",
			value:  " aaaaaaaaa b\n",
			style:  yaml.FoldedStyle,
			width:  10,
			expect: "k: >4\n     aaaaaaaaa b\n",
		},
		{
			name:          "folded scanned as literal is not folded",
			value:         "aaaaaaaaa b\n",
			style:         yaml.FoldedStyle,
			width:         10,
			assumeLiteral: true,
			expect:        "k: >\n    aaaaaaaaa b\n",
		},
		{
			name:   "folded with first line followed by more-indented line",
			value:  "[\n  This is not YAML\n]\n",
			style:  yaml.FoldedStyle,
			width:  -1,
			expect: "k: >\n    [\n      This is not YAML\n    ]\n",
		},
		{
			name:   "folded with trailing blank lines",
			value:  "a\n\n",
			style:  yaml.FoldedStyle,
			width:  -1,
			expect: "k: >+\n    a\n\n",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := encodeBlockScalar(t, tc.value, tc.style, tc.width, tc.assumeLiteral)
			if diff := cmp.Diff(tc.expect, got); diff != "" {
				t.Fatalf("Encode() result differs (-want/+got):\n%s", diff)
			}
			node := decodeBlockScalar(t, got, tc.assumeLiteral)
			if node.Value != tc.value {
				t.Fatalf("value changed by round trip: want %q, got %q", tc.value, node.Value)
			}
			if node.Style != tc.style {
				t.Fatalf("style changed by round trip: want %v, got %v", tc.style, node.Style)
			}
			again := encodeBlockScalar(t, node.Value, node.Style, tc.width, tc.assumeLiteral)
			if diff := cmp.Diff(got, again); diff != "" {
				t.Fatalf("second Encode() differs (-first/+second):\n%s", diff)
			}
		})
	}
}
