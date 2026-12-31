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
	"sort"
	"testing"

	"github.com/google/yamlfmt/internal/assert"
	"github.com/google/yamlfmt/internal/gitlab"
)

func TestByPathSortKeepsFindingsPaired(t *testing.T) {
	t.Parallel()

	// Paths are in reverse order so sort.Sort must swap the findings.
	findings := []gitlab.CodeQuality{
		{
			Fingerprint: "fingerprint-of-zeta",
			Location: gitlab.Location{
				Path:  "zeta.yaml",
				Lines: &gitlab.Lines{Begin: 2},
			},
		},
		{
			Fingerprint: "fingerprint-of-alpha",
			Location: gitlab.Location{
				Path:  "alpha.yaml",
				Lines: &gitlab.Lines{Begin: 3},
			},
		},
	}

	sort.Sort(byPath(findings))

	assert.Equal(t, "alpha.yaml", findings[0].Location.Path)
	assert.Equal(t, "fingerprint-of-alpha", findings[0].Fingerprint)
	assert.Equal(t, 3, findings[0].Location.Lines.Begin)
	assert.Equal(t, "zeta.yaml", findings[1].Location.Path)
	assert.Equal(t, "fingerprint-of-zeta", findings[1].Fingerprint)
	assert.Equal(t, 2, findings[1].Location.Lines.Begin)
}
