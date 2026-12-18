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
	"github.com/stretchr/testify/require"
)

func TestPrimaryGrailTags_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(PrimaryGrailTags).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestPrimaryGrailTags_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(PrimaryGrailTags).Schema(), map[string]any{
		"tag": []any{
			map[string]any{"key": "team", "value": "synthetic"},
			map[string]any{"key": "env", "value": "test"},
		},
	})

	var tags PrimaryGrailTags
	require.NoError(t, tags.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.ElementsMatch(t, PrimaryGrailTags{
		{Key: "team", Value: "synthetic"},
		{Key: "env", Value: "test"},
	}, tags)
}

// The SDK adds a zero-valued element to a TypeSet that has a diff - https://github.com/hashicorp/terraform-plugin-sdk/issues/895.
func TestPrimaryGrailTags_UnmarshalHCL_DropsPhantomEmptyTag(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(PrimaryGrailTags).Schema(), map[string]any{
		"tag": []any{
			map[string]any{"key": "team", "value": "synthetic"},
			map[string]any{"key": "", "value": ""},
		},
	})

	var tags PrimaryGrailTags
	require.NoError(t, tags.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.Equal(t, PrimaryGrailTags{{Key: "team", Value: "synthetic"}}, tags)
}

func TestPrimaryGrailTags_MarshalHCL(t *testing.T) {
	tags := PrimaryGrailTags{{Key: "team", Value: "synthetic"}}

	properties := hcl.Properties{}
	require.NoError(t, tags.MarshalHCL(properties))

	assert.Contains(t, properties, "tag")
}

func TestPrimaryGrailTag_MarshalHCL(t *testing.T) {
	properties := hcl.Properties{}
	require.NoError(t, PrimaryGrailTag{Key: "team", Value: "synthetic"}.MarshalHCL(properties))

	assert.Equal(t, "team", properties["key"])
	assert.Equal(t, "synthetic", properties["value"])
}
