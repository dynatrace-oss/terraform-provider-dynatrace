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
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type KeyPerformanceMetrics struct {
	LoadActionKPM *string `json:"loadActionKpm,omitempty"` // Load action key performance metric
	XHRActionKPM  *string `json:"xhrActionKpm,omitempty"`  // XHR action key performance metric
}

func (me *KeyPerformanceMetrics) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"load_action_kpm": {
			Type:        schema.TypeString,
			Description: "Load action key performance metric. Possible values are `USER_ACTION_DURATION`, `VISUALLY_COMPLETE`, `SPEED_INDEX`, `DOM_INTERACTIVE`, `LOAD_EVENT_START`, `LOAD_EVENT_END`, `RESPONSE_START`, `RESPONSE_END`, `LARGEST_CONTENTFUL_PAINT`, and `CUMULATIVE_LAYOUT_SHIFT`",
			Optional:    true,
			Computed:    true,
		},
		"xhr_action_kpm": {
			Type:        schema.TypeString,
			Description: "XHR action key performance metric. Possible values are `USER_ACTION_DURATION`, `VISUALLY_COMPLETE`, `RESPONSE_START`, and `RESPONSE_END`",
			Optional:    true,
			Computed:    true,
		},
	}
}

func (me *KeyPerformanceMetrics) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"load_action_kpm": me.LoadActionKPM,
		"xhr_action_kpm":  me.XHRActionKPM,
	})
}

func (me *KeyPerformanceMetrics) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"load_action_kpm": &me.LoadActionKPM,
		"xhr_action_kpm":  &me.XHRActionKPM,
	})
}
