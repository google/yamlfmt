// Copyright 2024 Google LLC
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

package command

import (
	"testing"

	"github.com/google/yamlfmt"
	"github.com/google/yamlfmt/formatters/basic"
	"github.com/google/yamlfmt/internal/assert"
)

// This test asserts the proper behaviour for `line_ending` settings specified
// in formatter settings overriding the global configuration.
func TestLineEndingFormatterVsGlobal(t *testing.T) {
	c := &Command{
		Config: &Config{
			LineEnding: "lf",
			FormatterConfig: &FormatterConfig{
				FormatterSettings: map[string]any{
					"line_ending": yamlfmt.LineBreakStyleLF,
				},
			},
		},
		Registry: yamlfmt.NewFormatterRegistry(&basic.BasicFormatterFactory{}),
	}

	f, err := c.getFormatter()
	assert.NilErr(t, err)
	configMap, err := f.ConfigMap()
	assert.NilErr(t, err)
	formatterLineEnding := configMap["line_ending"].(yamlfmt.LineBreakStyle)
	assert.Assert(t, formatterLineEnding == yamlfmt.LineBreakStyleLF, "expected formatter's line ending to be lf")
}

func TestStdinFilename(t *testing.T) {
	for _, tc := range []struct {
		name             string
		mode             yamlfmt.MatchType
		include, exclude []string
		filename         string
		want             bool
	}{
		{"unsaved module", yamlfmt.MatchTypeStandard, []string{"deploy"}, nil, "deploy/app.yaml", true},
		{"excluded tree", yamlfmt.MatchTypeStandard, nil, []string{"build"}, "build/app.yaml", false},
		{"sibling", yamlfmt.MatchTypeStandard, nil, []string{"build"}, "builder/app.yaml", true},
		{"outside include", yamlfmt.MatchTypeDoublestar, []string{"ci/**/*.yaml"}, nil, "deploy/job.yaml", false},
		{"excluded basename", yamlfmt.MatchTypeDoublestar, nil, []string{"**/skip.yaml"}, "skip.yaml", false},
		{"nested workflow", yamlfmt.MatchTypeDoublestar, []string{"ci/**/*.yaml"}, nil, "ci/tasks/job.yaml", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Command{StdinFilename: tc.filename, Config: &Config{MatchType: tc.mode, Include: tc.include, Exclude: tc.exclude, Extensions: []string{"yaml"}}}
			got, err := c.matchStdin()
			if err != nil || got != tc.want {
				t.Fatalf("matchStdin() = %v, %v, want %v, nil", got, err, tc.want)
			}
		})
	}
}
