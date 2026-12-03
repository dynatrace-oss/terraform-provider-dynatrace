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

func TestPerformanceThresholds_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(PerformanceThresholds).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestPerformanceThresholds_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(PerformanceThresholds).Schema(), map[string]any{
		"enabled": false,
		"thresholds": []any{map[string]any{
			"threshold": []any{map[string]any{"threshold": 100.0}},
		}},
	})

	var performanceThresholds PerformanceThresholds
	require.NoError(t, performanceThresholds.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.False(t, performanceThresholds.Enabled)
	require.Len(t, performanceThresholds.Thresholds, 1)
	assert.Equal(t, 100.0, *performanceThresholds.Thresholds[0].Threshold)
}

func TestPerformanceThresholds_UnmarshalHCL_EnabledByDefault(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(PerformanceThresholds).Schema(), map[string]any{})

	var performanceThresholds PerformanceThresholds
	require.NoError(t, performanceThresholds.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.True(t, performanceThresholds.Enabled)
	assert.Empty(t, performanceThresholds.Thresholds)
}

func TestPerformanceThresholds_MarshalHCL(t *testing.T) {
	performanceThresholds := &PerformanceThresholds{
		Enabled:    true,
		Thresholds: Thresholds{{Threshold: new(100.0)}},
	}

	properties := hcl.Properties{}
	require.NoError(t, performanceThresholds.MarshalHCL(properties))

	assert.Equal(t, true, properties["enabled"])
	assert.Contains(t, properties, "thresholds")
}
