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

	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/browser/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func target() []any {
	return []any{map[string]any{
		"window": "ruxitWin[0]",
		"locators": []any{map[string]any{
			"locator": []any{map[string]any{"type": "CSS", "value": "<a>[id='link']"}},
		}},
	}}
}

func rawSettings() map[string]any {
	return map[string]any{
		"name":      "my monitor",
		"locations": []any{"SYNTHETIC_LOCATION-1"},
		"configuration": []any{map[string]any{
			"device": []any{map[string]any{"name": "Desktop", "height": 768, "width": 1024}},
			"chromium_startup_flags": []any{map[string]any{
				"disable_features": map[string]any{"Foo": "true", "Bar": "false"},
			}},
			"request_header_options": []any{map[string]any{
				"matching_patterns": []any{"*"},
				"request_headers": []any{map[string]any{
					"header": []any{map[string]any{"name": "x-test", "value": "1"}},
				}},
			}},
		}},
		"steps": []any{map[string]any{
			"step": []any{
				map[string]any{
					"name": "open",
					"type": "NAVIGATE",
					"url":  "https://example.com",
					"validation_rules": []any{map[string]any{
						"validation_rule": []any{map[string]any{"type": "TEXT_MATCH", "matching_pattern": "Example"}},
					}},
					"wait_condition": []any{map[string]any{"type": "TIME", "milliseconds": 500}},
				},
				map[string]any{
					"name":   "click",
					"type":   "CLICK",
					"button": "MOUSE_LEFT",
					"target": target(),
				},
				map[string]any{
					"name": "type",
					"type": "KEYSTROKES",
					"input": []any{map[string]any{
						"type":             "SECURE",
						"credential_id":    "CREDENTIALS_VAULT-1",
						"credential_field": "PASSWORD",
					}},
					"simulate_return_key": true,
					"target":              target(),
				},
			},
		}},
	}
}

func unmarshalSettings(t *testing.T) monitor.Settings {
	t.Helper()
	d := schema.TestResourceDataRaw(t, new(monitor.Settings).Schema(), rawSettings())
	var settings monitor.Settings
	require.NoError(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))
	return settings
}

func TestSettings_SchemaIsValid(t *testing.T) {
	res := &schema.Resource{Schema: new(monitor.Settings).Schema()}
	assert.NoError(t, res.InternalValidate(nil, true))
}

func TestSettings_UnmarshalHCL(t *testing.T) {
	settings := unmarshalSettings(t)

	assert.Equal(t, monitor.MonitorTypes.Browser, settings.Type)
	assert.True(t, settings.Enabled)
	assert.EqualValues(t, 15, *settings.FrequencyMin)

	require.NotNil(t, settings.Configuration)
	require.NotNil(t, settings.Configuration.Device)
	assert.Equal(t, "Desktop", settings.Configuration.Device.Name)
	assert.EqualValues(t, 1024, settings.Configuration.Device.Width)
	require.NotNil(t, settings.Configuration.ChromiumStartupFlags)
	assert.Equal(t, map[string]bool{"Foo": true, "Bar": false}, settings.Configuration.ChromiumStartupFlags.DisableFeatures)
	require.NotNil(t, settings.Configuration.RequestHeaderOptions)
	assert.Equal(t, []string{"*"}, settings.Configuration.RequestHeaderOptions.MatchingPatterns)
	require.Len(t, settings.Configuration.RequestHeaderOptions.RequestHeaders, 1)

	require.Len(t, settings.Steps, 3)
	navigate := settings.Steps[0]
	assert.Equal(t, monitor.StepTypes.Navigate, navigate.Type)
	assert.Equal(t, "https://example.com", *navigate.URL)
	require.Len(t, navigate.ValidationRules, 1)
	assert.Equal(t, "TEXT_MATCH", navigate.ValidationRules[0].Type)
	require.NotNil(t, navigate.WaitCondition)
	assert.EqualValues(t, 500, *navigate.WaitCondition.Milliseconds)

	click := settings.Steps[1]
	assert.Equal(t, "MOUSE_LEFT", *click.Button)
	require.NotNil(t, click.Target)
	assert.Equal(t, "ruxitWin[0]", click.Target.Window)
	require.Len(t, click.Target.Locators, 1)
	assert.Equal(t, "CSS", click.Target.Locators[0].Type)

	keystrokes := settings.Steps[2]
	require.NotNil(t, keystrokes.Input)
	assert.Equal(t, "SECURE", keystrokes.Input.Type)
	assert.Equal(t, "PASSWORD", *keystrokes.Input.CredentialField)
	assert.True(t, *keystrokes.SimulateReturnKey)
}

func TestSettings_UnmarshalHCL_InvalidDisableFeatures(t *testing.T) {
	raw := rawSettings()
	raw["configuration"].([]any)[0].(map[string]any)["chromium_startup_flags"] = []any{map[string]any{
		"disable_features": map[string]any{"Foo": "maybe"},
	}}
	d := schema.TestResourceDataRaw(t, new(monitor.Settings).Schema(), raw)

	var settings monitor.Settings
	require.Error(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))
}

func TestSettings_JSONUsesAPIFieldNames(t *testing.T) {
	settings := unmarshalSettings(t)

	data, err := json.Marshal(&settings)
	require.NoError(t, err)

	var result map[string]any
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, "BROWSER", result["type"])
	configuration := result["configuration"].(map[string]any)
	assert.Equal(t, map[string]any{"Foo": true, "Bar": false}, configuration["chromiumStartupFlags"].(map[string]any)["disable-features"])
	assert.Contains(t, configuration, "bypassCSP")

	steps := result["steps"].([]any)
	require.Len(t, steps, 3)
	navigate := steps[0].(map[string]any)
	assert.Equal(t, "NAVIGATE", navigate["type"])
	assert.Equal(t, "TIME", navigate["waitCondition"].(map[string]any)["type"])
	assert.NotContains(t, navigate, "button")
	assert.NotContains(t, navigate, "input")
	keystrokes := steps[2].(map[string]any)
	assert.Equal(t, true, keystrokes["simulateReturnKey"])
	assert.NotContains(t, keystrokes, "simulateBlurEvent")
	assert.Equal(t, "PASSWORD", keystrokes["input"].(map[string]any)["credentialField"])
}

func TestSettings_MarshalHCL(t *testing.T) {
	settings := unmarshalSettings(t)

	properties := hcl.Properties{}
	require.NoError(t, settings.MarshalHCL(properties))

	configuration := properties["configuration"].([]any)[0].(hcl.Properties)
	flags := configuration["chromium_startup_flags"].([]any)[0].(hcl.Properties)
	assert.Equal(t, map[string]string{"Foo": "true", "Bar": "false"}, flags["disable_features"])
	device := configuration["device"].([]any)[0].(hcl.Properties)
	assert.Equal(t, "Desktop", device["name"])
}

func TestSettings_UnmarshalHCL_ExplicitFalse(t *testing.T) {
	raw := rawSettings()
	raw["outage_handling"] = []any{map[string]any{
		"global_outages": true, "global_consecutive_outage_count_threshold": 1, "retry_on_error": false,
	}}
	configuration := raw["configuration"].([]any)[0].(map[string]any)
	configuration["monitor_cross_origin_frames"] = false
	configuration["chromium_startup_flags"] = []any{map[string]any{
		"ignore_certificate_errors":     false,
		"disable_site_isolation_trials": false,
		"test_type":                     false,
	}}
	keystrokes := raw["steps"].([]any)[0].(map[string]any)["step"].([]any)[2].(map[string]any)
	keystrokes["simulate_return_key"] = false
	keystrokes["simulate_blur_event"] = false
	keystrokes["input"] = []any{map[string]any{"type": "PLAIN", "text_value": "x", "masked": false}}

	var settings monitor.Settings
	d := schema.TestResourceDataRaw(t, new(monitor.Settings).Schema(), raw)
	require.NoError(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))

	data, err := json.Marshal(&settings)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(data, &payload))

	assert.Equal(t, false, payload["outageHandling"].(map[string]any)["retryOnError"])
	configurationJSON := payload["configuration"].(map[string]any)
	assert.Equal(t, false, configurationJSON["monitorCrossOriginFrames"])
	flags := configurationJSON["chromiumStartupFlags"].(map[string]any)
	assert.Equal(t, false, flags["ignore-certificate-errors"])
	assert.Equal(t, false, flags["disable-site-isolation-trials"])
	assert.Equal(t, false, flags["test-type"])
	step := payload["steps"].([]any)[2].(map[string]any)
	assert.Equal(t, false, step["simulateReturnKey"])
	assert.Equal(t, false, step["simulateBlurEvent"])
	assert.Equal(t, false, step["input"].(map[string]any)["masked"])

	for _, other := range payload["steps"].([]any)[:2] {
		assert.NotContains(t, other, "simulateBlurEvent")
		assert.NotContains(t, other, "simulateReturnKey")
	}
}
