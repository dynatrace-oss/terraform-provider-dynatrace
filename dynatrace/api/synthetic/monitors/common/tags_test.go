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

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

// The SDK adds a zero-valued element to a TypeSet that has a diff - https://github.com/hashicorp/terraform-plugin-sdk/issues/895.
// Such an element carries no key, so it must not reach the API.
// `source` and `context` aren't configurable, the API only supports `USER` and `CONTEXTLESS`.
func TestTagsWithSourceInfo_UnmarshalHCL_DropsPhantomEmptyTagAndSetsSourceAndContext(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(TagsWithSourceInfo).Schema(), map[string]any{
		"tag": []any{
			map[string]any{"key": "protocol", "value": "TCP"},
			map[string]any{"key": "", "value": ""},
		},
	})

	var tags TagsWithSourceInfo
	err := tags.UnmarshalHCL(hcl.DecoderFrom(d))

	assert.NoError(t, err)
	assert.Equal(t, TagsWithSourceInfo{
		{Source: &defaultTagSource, Context: &defaultTagContext, Key: "protocol", Value: new("TCP")},
	}, tags)
}
