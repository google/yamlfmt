// Copyright 2022 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package basic_test

import (
	"testing"

	"github.com/editorconfig/editorconfig-core-go/v2"
	"github.com/google/yamlfmt"
	"github.com/google/yamlfmt/formatters/basic"
)

func TestNewWithConfigRetainsDefaultValues(t *testing.T) {
	testCases := []struct {
		name           string
		configMap      map[string]interface{}
		expectedConfig basic.Config
	}{
		{
			name: "only indent specified",
			configMap: map[string]interface{}{
				"indent": 4,
			},
			expectedConfig: basic.Config{
				Indent:               4,
				IncludeDocumentStart: false,
				LineEnding:           yamlfmt.LineBreakStyleLF,
				PadLineComments:      1,
			},
		},
		{
			name: "only include_document_start specified",
			configMap: map[string]interface{}{
				"include_document_start": true,
			},
			expectedConfig: basic.Config{
				Indent:               2,
				IncludeDocumentStart: true,
				LineEnding:           yamlfmt.LineBreakStyleLF,
				PadLineComments:      1,
			},
		},
		{
			name: "only line_ending style specified",
			configMap: map[string]interface{}{
				"line_ending": "crlf",
			},
			expectedConfig: basic.Config{
				Indent:               2,
				IncludeDocumentStart: false,
				LineEnding:           yamlfmt.LineBreakStyleCRLF,
				PadLineComments:      1,
			},
		},
		{
			name: "only pad_line_comments specified",
			configMap: map[string]interface{}{
				"pad_line_comments": 2,
			},
			expectedConfig: basic.Config{
				Indent:               2,
				IncludeDocumentStart: false,
				LineEnding:           yamlfmt.LineBreakStyleLF,
				PadLineComments:      2,
			},
		},
		{
			name: "only indentless_arrays specified",
			configMap: map[string]interface{}{
				"indentless_arrays": true,
			},
			expectedConfig: basic.Config{
				Indent:           2,
				LineEnding:       yamlfmt.LineBreakStyleLF,
				PadLineComments:  1,
				IndentlessArrays: true,
			},
		},
		{
			name: "all specified",
			configMap: map[string]interface{}{
				"indent":                 4,
				"line_ending":            "crlf",
				"include_document_start": true,
				"pad_line_comments":      2,
			},
			expectedConfig: basic.Config{
				Indent:               4,
				IncludeDocumentStart: true,
				LineEnding:           yamlfmt.LineBreakStyleCRLF,
				PadLineComments:      2,
			},
		},
	}

	factory := basic.BasicFormatterFactory{}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			formatter, err := factory.NewFormatter(tc.configMap)
			if err != nil {
				t.Fatalf("expected factory to create config, got error: %v", err)
			}
			basicFormatter, ok := formatter.(*basic.BasicFormatter)
			if !ok {
				t.Fatal("should have been able to cast to basic formatter")
			}
			if *basicFormatter.Config != tc.expectedConfig {
				t.Fatalf("configs differed:\nexpected: %v\ngot: %v", *basicFormatter.Config, tc.expectedConfig)
			}
		})
	}
}

func TestNewFormatterWithEditorConfig(t *testing.T) {
	boolPtr := func(b bool) *bool { return &b }

	testCases := []struct {
		name           string
		configMap      map[string]any
		ec             *editorconfig.Definition
		expectedConfig basic.Config
	}{
		{
			name: "applies supported editorconfig properties",
			ec: &editorconfig.Definition{
				IndentSize:             "4",
				EndOfLine:              editorconfig.EndOfLineCrLf,
				TrimTrailingWhitespace: boolPtr(true),
				InsertFinalNewline:     boolPtr(true),
			},
			expectedConfig: basic.Config{
				Indent:                 4,
				LineEnding:             yamlfmt.LineBreakStyleCRLF,
				PadLineComments:        1,
				TrimTrailingWhitespace: true,
				EOFNewline:             true,
			},
		},
		{
			name: "ignores unsupported values",
			ec: &editorconfig.Definition{
				IndentStyle: editorconfig.IndentStyleTab,
				IndentSize:  "tab",
				EndOfLine:   editorconfig.EndOfLineCr,
			},
			expectedConfig: *basic.DefaultConfig(),
		},
		{
			name: "explicit config overrides editorconfig including false booleans",
			configMap: map[string]any{
				"indent":                   2,
				"line_ending":              yamlfmt.LineBreakStyleLF,
				"trim_trailing_whitespace": false,
				"eof_newline":              false,
			},
			ec: &editorconfig.Definition{
				IndentSize:             "4",
				EndOfLine:              editorconfig.EndOfLineCrLf,
				TrimTrailingWhitespace: boolPtr(true),
				InsertFinalNewline:     boolPtr(true),
			},
			expectedConfig: basic.Config{
				Indent:                 2,
				LineEnding:             yamlfmt.LineBreakStyleLF,
				PadLineComments:        1,
				TrimTrailingWhitespace: false,
				EOFNewline:             false,
			},
		},
	}

	factory := basic.BasicFormatterFactory{}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			formatter, err := factory.NewFormatterWithEditorConfig(tc.configMap, tc.ec)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			basicFormatter, ok := formatter.(*basic.BasicFormatter)
			if !ok {
				t.Fatal("expected *basic.BasicFormatter")
			}
			if *basicFormatter.Config != tc.expectedConfig {
				t.Fatalf("configs differed:\nexpected: %+v\ngot: %+v", tc.expectedConfig, *basicFormatter.Config)
			}
		})
	}
}
