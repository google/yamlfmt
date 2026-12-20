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
	"os"
	"path/filepath"
	"testing"

	"github.com/google/yamlfmt"
	"github.com/google/yamlfmt/engine"
	"github.com/google/yamlfmt/formatters/basic"
	"github.com/google/yamlfmt/formatters/kyaml"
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

func TestFormatterSettingsLineEndingPrecedence(t *testing.T) {
	t.Run("unset global leaves line_ending absent", func(t *testing.T) {
		c := &Command{
			Config: &Config{
				FormatterConfig: NewFormatterConfig(),
			},
		}
		settings := c.formatterSettings()
		_, ok := settings["line_ending"]
		assert.Assert(t, !ok, "expected unset global line_ending not to populate formatter settings")
	})

	t.Run("explicit global propagates when formatter omits line_ending", func(t *testing.T) {
		c := &Command{
			Config: &Config{
				LineEnding:      yamlfmt.LineBreakStyleCRLF,
				FormatterConfig: NewFormatterConfig(),
			},
		}
		settings := c.formatterSettings()
		assert.Assert(t, settings["line_ending"] == yamlfmt.LineBreakStyleCRLF, "expected global line_ending to propagate")
	})

	t.Run("formatter line_ending overrides global", func(t *testing.T) {
		c := &Command{
			Config: &Config{
				LineEnding: yamlfmt.LineBreakStyleCRLF,
				FormatterConfig: &FormatterConfig{
					FormatterSettings: map[string]any{
						"line_ending": yamlfmt.LineBreakStyleLF,
					},
				},
			},
		}
		settings := c.formatterSettings()
		assert.Assert(t, settings["line_ending"] == yamlfmt.LineBreakStyleLF, "expected formatter line_ending to win")
	})
}

func TestCommandRunPerFileEditorConfig(t *testing.T) {
	dir := t.TempDir()
	subDir := filepath.Join(dir, "sub")
	assert.NilErr(t, os.MkdirAll(subDir, 0755))

	rootEC := "root = true\n\n[*.yaml]\nindent_size = 3\nend_of_line = crlf\n\n[*.yml]\nindent_size = 4\nend_of_line = lf\n"
	subEC := "[*.yaml]\nindent_size = 5\n"
	assert.NilErr(t, os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte(rootEC), 0644))
	assert.NilErr(t, os.WriteFile(filepath.Join(subDir, ".editorconfig"), []byte(subEC), 0644))

	input := []byte("root:\n  child: value\n")
	pathYAML := filepath.Join(dir, "a.yaml")
	pathYML := filepath.Join(dir, "b.yml")
	pathSubYAML := filepath.Join(subDir, "c.yaml")
	assert.NilErr(t, os.WriteFile(pathYAML, input, 0644))
	assert.NilErr(t, os.WriteFile(pathYML, input, 0644))
	assert.NilErr(t, os.WriteFile(pathSubYAML, input, 0644))

	c := &Command{
		Operation: yamlfmt.OperationFormat,
		Registry:  yamlfmt.NewFormatterRegistry(&basic.BasicFormatterFactory{}),
		Config: &Config{
			Include:         []string{dir},
			Extensions:      []string{"yaml", "yml"},
			FormatterConfig: NewFormatterConfig(),
			OutputFormat:    engine.EngineOutputDefault,
		},
	}
	assert.NilErr(t, c.Run())

	gotYAML, err := os.ReadFile(pathYAML)
	assert.NilErr(t, err)
	assert.Assert(t, string(gotYAML) == "root:\r\n   child: value\r\n", "unexpected a.yaml: %q", string(gotYAML))

	gotYML, err := os.ReadFile(pathYML)
	assert.NilErr(t, err)
	assert.Assert(t, string(gotYML) == "root:\n    child: value\n", "unexpected b.yml: %q", string(gotYML))

	gotSubYAML, err := os.ReadFile(pathSubYAML)
	assert.NilErr(t, err)
	assert.Assert(t, string(gotSubYAML) == "root:\r\n     child: value\r\n", "unexpected sub/c.yaml: %q", string(gotSubYAML))
}

func TestCommandRunEditorConfigSkippedForKYAML(t *testing.T) {
	dir := t.TempDir()
	// Invalid .editorconfig would error if consulted, proving non-supporting factories skip it.
	assert.NilErr(t, os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte("[unclosed\n"), 0644))
	path := filepath.Join(dir, "a.yaml")
	assert.NilErr(t, os.WriteFile(path, []byte("a: 1\n"), 0644))

	registry := yamlfmt.NewFormatterRegistry(&basic.BasicFormatterFactory{})
	registry.Add(&kyaml.KYAMLFormatterFactory{})

	c := &Command{
		Operation: yamlfmt.OperationFormat,
		Registry:  registry,
		Config: &Config{
			Include:    []string{path},
			Extensions: []string{"yaml"},
			FormatterConfig: &FormatterConfig{
				Type:              kyaml.KYAMLFormatterType,
				FormatterSettings: map[string]any{},
			},
			OutputFormat: engine.EngineOutputDefault,
		},
	}
	assert.NilErr(t, c.Run())
}
