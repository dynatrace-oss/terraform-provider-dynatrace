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

package settings

import (
	"encoding/json"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchemaIsValid(t *testing.T) {
	resource := &schema.Resource{Schema: new(Settings).Schema()}
	assert.NoError(t, resource.InternalValidate(nil, true))
}

func TestPerformanceThresholdUnitIsSeconds(t *testing.T) {
	thresholds := new(PerformanceThresholds).Schema()["thresholds"].Elem.(*schema.Resource).Schema["threshold"].Elem.(*schema.Resource).Schema["threshold"]
	assert.Contains(t, thresholds.Description, "seconds")
}

func TestSettingsRoundTrip(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(Settings).Schema(), map[string]any{
		"name":      "monitor",
		"locations": []any{"SYNTHETIC_LOCATION-1"},
		"cookies": []any{map[string]any{"cookie": []any{
			map[string]any{"domain": "example.com", "name": "c", "value": "v"},
		}}},
		"steps": []any{map[string]any{"step": []any{map[string]any{
			"name":        "step",
			"url":         "https://example.com",
			"method_type": "POST",
			"configuration": []any{map[string]any{
				"headers": []any{map[string]any{"header": []any{
					map[string]any{"name": "User-Agent", "value": "ua"},
				}}},
			}},
			"constraints": []any{map[string]any{"constraint": []any{
				map[string]any{"type": "HTTP_STATUSES", "properties": map[string]any{"operator": "<", "value": "400"}},
			}}},
		}}}},
	})

	var settings Settings
	require.NoError(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))
	assert.Equal(t, MonitorTypes.HTTP, settings.Type)

	payload, err := json.Marshal(&settings)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"enabled": true,
		"name": "monitor",
		"type": "HTTP",
		"locations": ["SYNTHETIC_LOCATION-1"],
		"cookies": [{"domain": "example.com", "name": "c", "value": "v"}],
		"steps": [{
			"name": "step",
			"url": "https://example.com",
			"methodType": "POST",
			"configuration": {"acceptAnyCertificate": true, "doNotPersistSensitiveData": false, "followRedirects": false, "headers": [{"name": "User-Agent", "value": "ua"}]},
			"constraints": [{"type": "HTTP_STATUSES", "properties": {"operator": "<", "value": "400"}}]
		}]
	}`, string(payload))
}

func TestPerformanceThresholdsOnlySendSupportedFields(t *testing.T) {
	d := schema.TestResourceDataRaw(t, new(Settings).Schema(), map[string]any{
		"performance_thresholds": []any{map[string]any{
			"thresholds": []any{map[string]any{"threshold": []any{map[string]any{"threshold": 5.0}}}},
		}},
	})

	var settings Settings
	require.NoError(t, settings.UnmarshalHCL(hcl.DecoderFrom(d)))

	payload, err := json.Marshal(settings.PerformanceThresholds)
	require.NoError(t, err)
	assert.JSONEq(t, `{"enabled": true, "thresholds": [{"stepIndex": 1, "threshold": 5, "type": "STEP"}]}`, string(payload))
}
