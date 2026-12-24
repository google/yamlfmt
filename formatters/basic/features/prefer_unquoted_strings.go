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

package features

import "github.com/google/yamlfmt/pkg/yaml"

// FeaturePreferUnquotedStrings removes quotes only when the string can be
// represented as an equivalent plain scalar in its surrounding YAML context.
func FeaturePreferUnquotedStrings(n yaml.Node) error {
	preferUnquotedStrings(&n, false)
	return nil
}

func preferUnquotedStrings(n *yaml.Node, flow bool) {
	flow = flow || n.Style&yaml.FlowStyle != 0
	if n.Kind == yaml.ScalarNode &&
		n.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0 &&
		n.Style&yaml.TaggedStyle == 0 &&
		n.ShortTag() == "!!str" &&
		yaml.CanUsePlainString(n.Value, flow) {
		n.Style &^= yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle
	}
	for _, child := range n.Content {
		preferUnquotedStrings(child, flow)
	}
}
