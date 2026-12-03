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

func TestThresholds_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(Thresholds).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestThreshold_Schema_ThresholdIsRequired(t *testing.T) {
	s := new(Threshold).Schema()

	assert.True(t, s["threshold"].Required)
	assert.Nil(t, s["threshold"].Default)
}

func TestThreshold_UnmarshalHCL_AppliesSchemaDefaults(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(Threshold).Schema(), map[string]any{"threshold": 250.0})

	var threshold Threshold
	require.NoError(t, threshold.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.Equal(t, 250.0, *threshold.Threshold)
	assert.Equal(t, Aggregations.Avg, *threshold.Aggregation)
	assert.EqualValues(t, 5, *threshold.Samples)
	assert.EqualValues(t, 3, *threshold.ViolatingSamples)
	assert.EqualValues(t, 5, *threshold.DealertingSamples)
	assert.EqualValues(t, 0, threshold.StepIndex)
}

func TestThresholds_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(Thresholds).Schema(), map[string]any{
		"threshold": []any{
			map[string]any{"threshold": 100.0, "step_index": 0, "aggregation": "MAX"},
			map[string]any{"threshold": 200.0, "step_index": 1, "samples": 7},
		},
	})

	var thresholds Thresholds
	require.NoError(t, thresholds.UnmarshalHCL(hcl.DecoderFrom(d)))

	require.Len(t, thresholds, 2)
	byStep := map[int32]*Threshold{}
	for _, threshold := range thresholds {
		byStep[threshold.StepIndex] = threshold
	}
	assert.Equal(t, Aggregations.Max, *byStep[0].Aggregation)
	assert.Equal(t, 200.0, *byStep[1].Threshold)
	assert.EqualValues(t, 7, *byStep[1].Samples)
}

func TestThreshold_MarshalHCL(t *testing.T) {
	threshold := &Threshold{
		Aggregation:       &Aggregations.Min,
		DealertingSamples: new(int32(4)),
		Samples:           new(int32(6)),
		StepIndex:         2,
		Threshold:         new(300.0),
		ViolatingSamples:  new(int32(2)),
	}

	properties := hcl.Properties{}
	require.NoError(t, threshold.MarshalHCL(properties))

	assert.Equal(t, 300.0, properties["threshold"])
	assert.EqualValues(t, 2, properties["step_index"])
	assert.EqualValues(t, 6, properties["samples"])
	assert.EqualValues(t, 2, properties["violating_samples"])
	assert.EqualValues(t, 4, properties["dealerting_samples"])
	assert.Contains(t, properties, "aggregation")
}

func TestThresholds_MarshalHCL(t *testing.T) {
	thresholds := Thresholds{{Threshold: new(100.0)}, {Threshold: new(200.0), StepIndex: 1}}

	properties := hcl.Properties{}
	require.NoError(t, thresholds.MarshalHCL(properties))

	assert.Contains(t, properties, "threshold")
}
