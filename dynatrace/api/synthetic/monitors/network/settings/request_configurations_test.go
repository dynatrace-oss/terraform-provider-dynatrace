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

package settings_test

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	"testing"

	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/network/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestConfigurations_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(monitor.RequestConfigurations).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestRequestConfigurations_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(monitor.RequestConfigurations).Schema(), map[string]any{
		"request_configuration": []any{map[string]any{
			"constraints": []any{map[string]any{
				"constraint": []any{map[string]any{
					"type":       "ICMP_SUCCESS_RATE_PERCENT",
					"properties": map[string]any{"operator": ">=", "value": "100"},
				}},
			}},
		}},
	})

	var configurations monitor.RequestConfigurations
	require.NoError(t, configurations.UnmarshalHCL(hcl.DecoderFrom(d)))

	require.Len(t, configurations, 1)
	require.Len(t, configurations[0].Constraints, 1)
	assert.Equal(t, "ICMP_SUCCESS_RATE_PERCENT", configurations[0].Constraints[0].Type)
	assert.Equal(t, map[string]string{"operator": ">=", "value": "100"}, configurations[0].Constraints[0].Properties)
}

func TestRequestConfiguration_UnmarshalHCL_WithoutConstraints(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(monitor.RequestConfiguration).Schema(), map[string]any{})

	var configuration monitor.RequestConfiguration
	require.NoError(t, configuration.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.Empty(t, configuration.Constraints)
}

func TestConstraints_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(common.Constraints).Schema(), map[string]any{
		"constraint": []any{
			map[string]any{"type": "SUCCESS_RATE_PERCENT", "properties": map[string]any{"operator": ">=", "value": "90"}},
			map[string]any{"type": "DNS_STATUS_CODE", "properties": map[string]any{"status": "NOERROR"}},
		},
	})

	var constraints common.Constraints
	require.NoError(t, constraints.UnmarshalHCL(hcl.DecoderFrom(d)))

	require.Len(t, constraints, 2)
	types := []string{constraints[0].Type, constraints[1].Type}
	assert.ElementsMatch(t, []string{"SUCCESS_RATE_PERCENT", "DNS_STATUS_CODE"}, types)
}
