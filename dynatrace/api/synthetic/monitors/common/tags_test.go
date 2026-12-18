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
func TestTagsWithSourceInfo_UnmarshalHCL_DropsPhantomEmptyTag(t *testing.T) {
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
		{Key: "protocol", Value: new("TCP")},
	}, tags)
}

func TestTagsWithSourceInfo_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(TagsWithSourceInfo).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestTagsWithSourceInfo_MarshalHCL(t *testing.T) {
	tags := TagsWithSourceInfo{{Key: "protocol", Value: new("TCP")}}

	properties := hcl.Properties{}
	assert.NoError(t, tags.MarshalHCL(properties))

	assert.Contains(t, properties, "tag")
}

func TestTagWithSourceInfo_MarshalHCL_OmitsSourceAndContext(t *testing.T) {
	tag := TagWithSourceInfo{Key: "protocol", Value: new("TCP"), Source: &TagSources.User, Context: new("CONTEXTLESS")}

	properties := hcl.Properties{}
	assert.NoError(t, tag.MarshalHCL(properties))

	assert.Equal(t, "protocol", properties["key"])
	assert.NotContains(t, properties, "source")
	assert.NotContains(t, properties, "context")
}
