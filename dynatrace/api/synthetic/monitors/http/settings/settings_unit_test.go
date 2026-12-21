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

	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/http/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func rawSettings() map[string]any {
	return map[string]any{
		"name":      "my monitor",
		"locations": []any{"SYNTHETIC_LOCATION-1"},
		"advanced_settings": []any{map[string]any{
			"request_timeout": 30000,
		}},
		"cookies": []any{map[string]any{
			"cookie": []any{map[string]any{"domain": "example.com", "name": "session", "value": "abc"}},
		}},
		"steps": []any{map[string]any{
			"step": []any{map[string]any{
				"name":        "page",
				"method_type": "POST",
				"url":         "https://example.com",
				"authentication": []any{map[string]any{
					"type":        "BASIC_AUTHENTICATION",
					"credentials": "CREDENTIALS_VAULT-1",
				}},
				"configuration": []any{map[string]any{
					"follow_redirects": true,
					"headers": []any{map[string]any{
						"header": []any{map[string]any{"name": "user-agent", "value": "terraform"}},
					}},
				}},
				"constraints": []any{map[string]any{
					"constraint": []any{map[string]any{
						"type":       "HTTP_STATUSES",
						"properties": map[string]any{"operator": "<", "value": "400"},
					}},
				}},
				"request_body":    "{}",
				"request_timeout": 30,
			}},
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

	assert.Equal(t, monitor.MonitorTypes.Http, settings.Type)
	assert.True(t, settings.Enabled)
	assert.Equal(t, "my monitor", settings.Name)
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-1"}, settings.Locations)
	require.NotNil(t, settings.AdvancedSettings)
	assert.EqualValues(t, 30000, *settings.AdvancedSettings.RequestTimeout)
	require.Len(t, settings.Cookies, 1)
	assert.Equal(t, "session", settings.Cookies[0].Name)

	require.Len(t, settings.Steps, 1)
	step := settings.Steps[0]
	assert.Equal(t, monitor.MethodTypes.Post, step.MethodType)
	assert.Equal(t, "https://example.com", step.URL)
	assert.EqualValues(t, 30, *step.RequestTimeout)
	assert.Equal(t, "{}", *step.RequestBody)
	require.NotNil(t, step.Authentication)
	assert.Equal(t, monitor.AuthenticationTypes.BasicAuthentication, step.Authentication.Type)
	require.NotNil(t, step.Configuration)
	assert.True(t, step.Configuration.FollowRedirects)
	require.Len(t, step.Configuration.Headers, 1)
	assert.Equal(t, "user-agent", step.Configuration.Headers[0].Name)
	require.Len(t, step.Constraints, 1)
	assert.Equal(t, "HTTP_STATUSES", step.Constraints[0].Type)
	assert.Equal(t, map[string]string{"operator": "<", "value": "400"}, step.Constraints[0].Properties)
}

func TestSettings_JSONUsesAPIFieldNames(t *testing.T) {
	settings := unmarshalSettings(t)

	data, err := json.Marshal(&settings)
	require.NoError(t, err)

	var result map[string]any
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, "HTTP", result["type"])
	assert.Contains(t, result, "advancedSettings")
	assert.NotContains(t, result, "outageHandling")
	step := result["steps"].([]any)[0].(map[string]any)
	assert.Equal(t, "POST", step["methodType"])
	assert.Equal(t, "{}", step["requestBody"])
	assert.NotContains(t, step, "preScript")
	assert.Equal(t, "BASIC_AUTHENTICATION", step["authentication"].(map[string]any)["type"])
	assert.Equal(t, true, step["configuration"].(map[string]any)["followRedirects"])
}

func TestSettings_MarshalHCL(t *testing.T) {
	settings := unmarshalSettings(t)

	properties := hcl.Properties{}
	require.NoError(t, settings.MarshalHCL(properties))

	assert.Equal(t, "my monitor", properties["name"])
	assert.Equal(t, true, properties["enabled"])
	steps := properties["steps"].([]any)
	require.Len(t, steps, 1)
	stepEntries := steps[0].(hcl.Properties)["step"].([]any)
	require.Len(t, stepEntries, 1)
	step := stepEntries[0].(hcl.Properties)
	assert.Equal(t, "https://example.com", step["url"])
	assert.Equal(t, "POST", step["method_type"])
	assert.NotNil(t, step["authentication"])
	assert.NotNil(t, step["configuration"])
}
