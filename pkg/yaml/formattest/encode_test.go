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
	"strings"
	"testing"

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

func TestBlockCollectionComments(t *testing.T) {
	for name, input := range map[string]string{
		"anchored mapping": `items:
  - first: 1
  # group
  - &entry
    # field
    name: example
  - *entry
`,
		"tagged mapping": `items:
  # group
  - !!map
    name: example
`,
		"anchored sequence": `items:
  # group
  - &list
    - first
    - second
`,
		"between and after groups": `items:
  # group one
  - name: first
    value: 1
  # end one

  # group two
  - name: second
    value: 2
  # end two
`,
		"before next key": `items:
  - name: value
  # end
next: 1
`,
		"dedented mapping footer": `outer:
  inner:
    name: example
  # end inner
next: 1
`,
		"nested groups": `items:
  - nested:
      - name: example
      # end nested
  # end items
`,
		"empty items with CRLF": "# first\r\n-\r\n# second\r\n-\r\n",
		"empty items": `items:
  # empty
  -
  # anchored
  - &blank # inline anchored
  # alias
  - *blank
  # tagged
  - !!null # inline tagged
  # final
  -
`,
		"scalar and flow items": `items:
  # scalar
  - &text plain
  # flow
  - &flow {name: example}
`,
	} {
		t.Run(name, func(t *testing.T) {
			var node yaml.Node
			if err := yaml.Unmarshal([]byte(input), &node); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			enc := yaml.NewEncoder(&out)
			enc.SetIndent(2)
			if err := enc.Encode(&node); err != nil {
				t.Fatal(err)
			}
			want := strings.ReplaceAll(input, "\r\n", "\n")
			if got := out.String(); got != want {
				t.Errorf("expected:\n%s\ngot:\n%s", want, got)
			}
		})
	}
}
