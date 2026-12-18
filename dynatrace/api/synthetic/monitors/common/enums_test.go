//go:build unit

/**
* @license
* Copyright 2026 Dynatrace LLC
*
* Licensed under the Apache License, Version 2.0 (the "License");
* you may not use this file except in compliance with the License.
* You may obtain a copy of the License at
*
*     http://www.apache.org/licenses/LICENSE-2.0
*
* Unless required by applicable law or agreed to in writing, software
* distributed under the License is distributed on an "AS IS" BASIS,
* WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
* See the License for the specific language governing permissions and
* limitations under the License.
 */

package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilterUserTags(t *testing.T) {
	user := &TagWithSourceInfo{Key: "user", Source: &TagSources.User}
	withoutSource := &TagWithSourceInfo{Key: "no-source"}
	ruleBased := &TagWithSourceInfo{Key: "rule", Source: &TagSources.RuleBased}
	auto := &TagWithSourceInfo{Key: "auto", Source: &TagSources.Auto}

	filtered := FilterUserTags(TagsWithSourceInfo{user, ruleBased, withoutSource, auto})

	assert.Equal(t, TagsWithSourceInfo{user, withoutSource}, filtered)
}

func TestFilterUserTags_Empty(t *testing.T) {
	assert.Empty(t, FilterUserTags(nil))
	assert.Empty(t, FilterUserTags(TagsWithSourceInfo{}))
}
