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

package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/yamlfmt"
	"github.com/google/yamlfmt/internal/assert"
)

type stubFormatter struct {
	output []byte
}

func (s stubFormatter) Type() string                       { return "stub" }
func (s stubFormatter) Format([]byte) ([]byte, error)      { return s.output, nil }
func (s stubFormatter) ConfigMap() (map[string]any, error) { return map[string]any{}, nil }

func TestConsecutiveEngineFormatterForPath(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "a.yaml")
	pathB := filepath.Join(dir, "b.yaml")
	assert.NilErr(t, os.WriteFile(pathA, []byte("a: 1\n"), 0644))
	assert.NilErr(t, os.WriteFile(pathB, []byte("b: 2\n"), 0644))

	eng := &ConsecutiveEngine{
		LineSepCharacter: "\n",
		Formatter:        stubFormatter{output: []byte("default\n")},
		FormatterForPath: func(path string) (yamlfmt.Formatter, string, error) {
			if path == pathB {
				return stubFormatter{output: []byte("b: 2\r\n")}, "\r\n", nil
			}
			return stubFormatter{output: []byte("a: 1\n")}, "", nil
		},
	}

	diffs, errs := eng.formatAll([]string{pathA, pathB})
	assert.Assert(t, len(errs) == 0, "expected no format errors")
	assert.Assert(t, diffs[pathA].Diff.LineSep == "\n", "expected empty resolved separator to fall back to default")
	assert.Assert(t, diffs[pathB].Diff.LineSep == "\r\n", "expected per-file line separator")
	assert.Assert(t, string(diffs[pathB].Diff.Formatted) == "b: 2\r\n", "expected per-file formatter output")
}

func TestConsecutiveEngineFormatterForPathError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.yaml")
	assert.NilErr(t, os.WriteFile(path, []byte("a: 1\n"), 0644))

	eng := &ConsecutiveEngine{
		LineSepCharacter: "\n",
		FormatterForPath: func(string) (yamlfmt.Formatter, string, error) {
			return nil, "", errors.New("boom")
		},
	}

	_, errs := eng.formatAll([]string{path})
	assert.Assert(t, len(errs) == 1, "expected format error from FormatterForPath")
}
