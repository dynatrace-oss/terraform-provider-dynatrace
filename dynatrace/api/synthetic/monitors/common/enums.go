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

type TagSource string

var TagSources = struct {
	Auto      TagSource
	RuleBased TagSource
	User      TagSource
}{
	"AUTO",       // can't be set via PUT/POST. This is set externally, e.g., auto-tagging-rules.
	"RULE_BASED", // can't be set via PUT/POST. This is set externally, e.g., auto-tagging-rules.
	"USER",
}

type Aggregation string

var Aggregations = struct {
	Avg Aggregation
	Max Aggregation
	Min Aggregation
}{
	"AVG",
	"MAX",
	"MIN",
}

// FilterUserTags drops tags coming from auto-tagging-rules and other sources, as only USER tags can be modified.
func FilterUserTags(tags TagsWithSourceInfo) TagsWithSourceInfo {
	if len(tags) == 0 {
		return tags
	}
	filtered := make(TagsWithSourceInfo, 0, len(tags))
	for _, t := range tags {
		if t.Source == nil || *t.Source == TagSources.User {
			filtered = append(filtered, t)
		}
	}
	return filtered
}
