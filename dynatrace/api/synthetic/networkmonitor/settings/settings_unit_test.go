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
	"encoding/json"
	"testing"

	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func rawSettings() map[string]any {
	return map[string]any{
		"name":          "my monitor",
		"enabled":       true,
		"description":   "desc",
		"external_id":   "ext-1",
		"frequency_min": 5,
		"locations":     []any{"SYNTHETIC_LOCATION-1"},
		"steps": []any{map[string]any{
			"step": []any{map[string]any{
				"name":         "ping",
				"request_type": "ICMP",
				"target_list":  []any{"example.com"},
				"properties":   map[string]any{"count": "3"},
				"constraints": []any{map[string]any{
					"constraint": []any{map[string]any{
						"type":       "SUCCESS_RATE",
						"properties": map[string]any{"threshold": "100"},
					}},
				}},
			}},
		}},
	}
}

func TestSettings_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(monitor.Settings).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestSettings_UnmarshalHCL(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(monitor.Settings).Schema(), rawSettings())

	var settings monitor.Settings
	require.NoError(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))

	assert.Equal(t, monitor.MonitorTypes.NetworkAvailability, settings.Type)
	assert.True(t, settings.Enabled)
	assert.Equal(t, "my monitor", settings.Name)
	assert.Equal(t, "desc", *settings.Description)
	assert.Equal(t, "ext-1", *settings.ExternalID)
	assert.EqualValues(t, 5, *settings.FrequencyMin)
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-1"}, settings.Locations)

	require.Len(t, settings.Steps, 1)
	step := settings.Steps[0]
	assert.Equal(t, "ping", step.Name)
	assert.Equal(t, monitor.RequestTypes.ICMP, step.RequestType)
	assert.Equal(t, []string{"example.com"}, step.TargetList)
	assert.Equal(t, map[string]string{"count": "3"}, step.Properties)
	require.Len(t, step.Constraints, 1)
	assert.Equal(t, "SUCCESS_RATE", step.Constraints[0].Type)
	assert.Equal(t, map[string]string{"threshold": "100"}, step.Constraints[0].Properties)
}

func TestSettings_JSONUsesAPIFieldNames(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(monitor.Settings).Schema(), rawSettings())
	var settings monitor.Settings
	require.NoError(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))

	data, err := json.Marshal(&settings)
	require.NoError(t, err)

	var result map[string]any
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, "NETWORK_AVAILABILITY", result["type"])
	assert.Equal(t, "ext-1", result["externalId"])
	assert.EqualValues(t, 5, result["frequencyMin"])
	assert.Equal(t, []any{"SYNTHETIC_LOCATION-1"}, result["locations"])
	assert.NotContains(t, result, "outageHandling")
	steps := result["steps"].([]any)
	require.Len(t, steps, 1)
	assert.Equal(t, "ICMP", steps[0].(map[string]any)["requestType"])
}

func TestSettings_MarshalHCL(t *testing.T) {
	settings := &monitor.Settings{
		Enabled:   true,
		Name:      "my monitor",
		Type:      monitor.MonitorTypes.NetworkAvailability,
		Locations: []string{"SYNTHETIC_LOCATION-1"},
		Steps: monitor.Steps{{
			Name:        "ping",
			RequestType: monitor.RequestTypes.ICMP,
			TargetList:  []string{"example.com"},
		}},
	}

	properties := hcl.Properties{}
	require.NoError(t, settings.MarshalHCL(properties))

	assert.Equal(t, "my monitor", properties["name"])
	assert.Equal(t, true, properties["enabled"])
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-1"}, properties["locations"])
	assert.NotContains(t, properties, "type")
	assert.Contains(t, properties, "steps")
}

func TestStep_MarshalHCL(t *testing.T) {
	withConstraint := monitor.Constraints{{Type: "SUCCESS_RATE", Properties: map[string]string{"threshold": "100"}}}

	cases := []struct {
		name                  string
		requestConfigurations monitor.RequestConfigurations
		expectEmitted         bool
	}{
		{"none", nil, false},
		{"single without constraints is dropped", monitor.RequestConfigurations{{}}, false},
		{"single with constraints is kept", monitor.RequestConfigurations{{Constraints: withConstraint}}, true},
		{"multiple are kept", monitor.RequestConfigurations{{}, {Constraints: withConstraint}}, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			step := monitor.Step{Name: "s", RequestType: monitor.RequestTypes.TCP, RequestConfigurations: c.requestConfigurations}

			properties := hcl.Properties{}
			require.NoError(t, step.MarshalHCL(properties))

			if c.expectEmitted {
				assert.NotEmpty(t, properties["request_configurations"])
			} else {
				assert.Empty(t, properties["request_configurations"])
			}
		})
	}
}

func TestStep_UnmarshalHCL_DefaultsToSingleEmptyRequestConfiguration(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(monitor.Step).Schema(), map[string]any{
		"name":         "s",
		"request_type": "DNS",
		"target_list":  []any{"example.com"},
		"properties":   map[string]any{},
		"constraints":  []any{map[string]any{"constraint": []any{map[string]any{"type": "t", "properties": map[string]any{}}}}},
	})

	var step monitor.Step
	require.NoError(t, step.UnmarshalHCL(hcl.DecoderFrom(d)))

	require.Len(t, step.RequestConfigurations, 1)
	assert.Empty(t, step.RequestConfigurations[0].Constraints)
}

func TestConstraint_MarshalHCL(t *testing.T) {
	properties := hcl.Properties{}
	require.NoError(t, monitor.Constraint{Type: "SUCCESS_RATE", Properties: map[string]string{"threshold": "100"}}.MarshalHCL(properties))

	assert.Equal(t, "SUCCESS_RATE", properties["type"])
	assert.Equal(t, map[string]string{"threshold": "100"}, properties["properties"])
}

func TestRequestConfigurations_MarshalHCL(t *testing.T) {
	t.Run("empty is not emitted", func(t *testing.T) {
		properties := hcl.Properties{}
		require.NoError(t, monitor.RequestConfigurations{}.MarshalHCL(properties))
		assert.Empty(t, properties)
	})

	t.Run("entries are emitted as request_configuration", func(t *testing.T) {
		properties := hcl.Properties{}
		configurations := monitor.RequestConfigurations{{Constraints: monitor.Constraints{{Type: "t", Properties: map[string]string{}}}}}
		require.NoError(t, configurations.MarshalHCL(properties))
		assert.Len(t, properties["request_configuration"], 1)
	})
}

func TestEnums(t *testing.T) {
	assert.Equal(t, monitor.MonitorType("NETWORK_AVAILABILITY"), monitor.MonitorTypes.NetworkAvailability)
	assert.Equal(t, []monitor.RequestType{"ICMP", "TCP", "DNS", "TRACEROUTE"},
		[]monitor.RequestType{monitor.RequestTypes.ICMP, monitor.RequestTypes.TCP, monitor.RequestTypes.DNS, monitor.RequestTypes.Traceroute})
}
