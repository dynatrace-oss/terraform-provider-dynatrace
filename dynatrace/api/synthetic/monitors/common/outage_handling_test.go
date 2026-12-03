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

func TestOutageHandling_HandlePreconditions_ValidConfigurations(t *testing.T) {
	cases := []struct {
		name string
		oh   OutageHandling
	}{
		{name: "no outages", oh: OutageHandling{}},
		{name: "global", oh: OutageHandling{GlobalOutages: true, GlobalConsecutiveOutageCountThreshold: new(1)}},
		{name: "local", oh: OutageHandling{LocalOutages: true, LocalConsecutiveOutageCountThreshold: new(3), LocalLocationOutageCountThreshold: new(1)}},
		{name: "global and local", oh: OutageHandling{
			GlobalOutages:                         true,
			GlobalConsecutiveOutageCountThreshold: new(2),
			LocalOutages:                          true,
			LocalConsecutiveOutageCountThreshold:  new(5),
			LocalLocationOutageCountThreshold:     new(0),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.NoError(t, tc.oh.HandlePreconditions())
		})
	}
}

func TestOutageHandling_HandlePreconditions_DoesNotSetDefaults(t *testing.T) {
	oh := OutageHandling{}

	assert.NoError(t, oh.HandlePreconditions())
	assert.Nil(t, oh.GlobalConsecutiveOutageCountThreshold)
	assert.Nil(t, oh.LocalConsecutiveOutageCountThreshold)
	assert.Nil(t, oh.LocalLocationOutageCountThreshold)
}

func TestOutageHandling_HandlePreconditions_ThresholdWithoutOutages_Error(t *testing.T) {
	cases := []struct {
		name string
		oh   OutageHandling
	}{
		{name: "global", oh: OutageHandling{GlobalConsecutiveOutageCountThreshold: new(3)}},
		{name: "local consecutive", oh: OutageHandling{LocalConsecutiveOutageCountThreshold: new(3)}},
		{name: "local location", oh: OutageHandling{LocalLocationOutageCountThreshold: new(3)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorContains(t, tc.oh.HandlePreconditions(), "must not be specified unless")
		})
	}
}

func TestOutageHandling_HandlePreconditions_OutagesWithoutThreshold_Error(t *testing.T) {
	cases := []struct {
		name     string
		oh       OutageHandling
		expected string
	}{
		{name: "global", oh: OutageHandling{GlobalOutages: true}, expected: "'global_consecutive_outage_count_threshold' must be specified"},
		{name: "local consecutive", oh: OutageHandling{LocalOutages: true, LocalLocationOutageCountThreshold: new(1)}, expected: "'local_consecutive_outage_count_threshold' must be specified"},
		{name: "local location", oh: OutageHandling{LocalOutages: true, LocalConsecutiveOutageCountThreshold: new(3)}, expected: "'local_location_outage_count_threshold' must be specified"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorContains(t, tc.oh.HandlePreconditions(), tc.expected)
		})
	}
}

func TestOutageHandling_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(OutageHandling).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestOutageHandling_Schema_ConsecutiveThresholdValidation(t *testing.T) {
	s := new(OutageHandling).Schema()

	for _, key := range []string{"global_consecutive_outage_count_threshold", "local_consecutive_outage_count_threshold"} {
		for _, valid := range []int{1, 2, 3, 5} {
			_, errs := s[key].ValidateFunc(valid, key)
			assert.Empty(t, errs, "%s=%d", key, valid)
		}
		for _, invalid := range []int{-1, 0, 4, 100} {
			_, errs := s[key].ValidateFunc(invalid, key)
			assert.NotEmpty(t, errs, "%s=%d", key, invalid)
		}
	}
}

func TestOutageHandling_Schema_LocalLocationThresholdValidation(t *testing.T) {
	validate := new(OutageHandling).Schema()["local_location_outage_count_threshold"].ValidateFunc

	for _, valid := range []int{0, 1, 100} {
		_, errs := validate(valid, "local_location_outage_count_threshold")
		assert.Empty(t, errs, "value=%d", valid)
	}
	_, errs := validate(-1, "local_location_outage_count_threshold")
	assert.NotEmpty(t, errs)
}

func TestOutageHandling_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(OutageHandling).Schema(), map[string]any{
		"global_outages": true,
		"global_consecutive_outage_count_threshold": 2,
		"local_outages": true,
		"local_consecutive_outage_count_threshold": 3,
		"local_location_outage_count_threshold":    1,
		"retry_on_error":                           true,
	})

	var oh OutageHandling
	require.NoError(t, oh.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.True(t, oh.GlobalOutages)
	assert.Equal(t, 2, *oh.GlobalConsecutiveOutageCountThreshold)
	assert.True(t, oh.LocalOutages)
	assert.Equal(t, 3, *oh.LocalConsecutiveOutageCountThreshold)
	assert.Equal(t, 1, *oh.LocalLocationOutageCountThreshold)
	assert.True(t, *oh.RetryOnError)
}

func TestOutageHandling_MarshalHCL(t *testing.T) {
	oh := &OutageHandling{
		GlobalOutages:                         true,
		GlobalConsecutiveOutageCountThreshold: new(1),
		Origin:                                new("MONITOR"),
	}

	properties := hcl.Properties{}
	require.NoError(t, oh.MarshalHCL(properties))

	assert.Equal(t, true, properties["global_outages"])
	assert.Equal(t, 1, properties["global_consecutive_outage_count_threshold"])
	assert.Equal(t, "MONITOR", properties["origin"])
	assert.Equal(t, false, properties["local_outages"])
}
