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

const stepThresholdType = "STEP"

type PerformanceThresholds struct {
	Enabled    bool       `json:"enabled"`              // Performance threshold is enabled (true) or disabled (false)
	Thresholds Thresholds `json:"thresholds,omitempty"` // The list of performance threshold rules
}

func (me *PerformanceThresholds) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"enabled": {
			Type:        schema.TypeBool,
			Description: "Performance threshold is enabled (true) or disabled (false)",
			Optional:    true,
			Default:     true,
		},
		"thresholds": {
			Type:        schema.TypeList,
			Description: "The list of performance threshold rules",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(Thresholds).Schema()},
			MinItems:    1,
			MaxItems:    1,
		},
	}
}

func (me *PerformanceThresholds) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"enabled":    me.Enabled,
		"thresholds": me.Thresholds,
	})
}

func (me *PerformanceThresholds) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"enabled":    &me.Enabled,
		"thresholds": &me.Thresholds,
	})
}

type Thresholds []*Threshold

func (me *Thresholds) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"threshold": {
			Type:        schema.TypeSet,
			Description: "The list of performance threshold rules",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(Threshold).Schema()},
		},
	}
}

func (me Thresholds) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("threshold", me)
}

func (me *Thresholds) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("threshold", me)
}

// Threshold is a performance threshold of an HTTP monitor. Unlike for network availability monitors, the API only supports the threshold itself and the step it applies to.
type Threshold struct {
	StepIndex int32    `json:"stepIndex"`           // Index of the step to which the threshold applies, starting at 1
	Threshold *float64 `json:"threshold,omitempty"` // Notify if a request takes longer than X seconds to execute
	Type      string   `json:"type"`                // Always `STEP`, not exposed in the schema
}

func (me *Threshold) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"step_index": {
			Type:        schema.TypeInt,
			Description: "Index of the step to which the threshold applies, starting at 1",
			Optional:    true,
			Default:     1,
		},
		"threshold": {
			Type:        schema.TypeFloat,
			Description: "Notify if a request takes longer than X seconds to execute",
			Optional:    true,
			Default:     10,
		},
	}
}

func (me *Threshold) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"step_index": me.StepIndex,
		"threshold":  me.Threshold,
	})
}

func (me *Threshold) UnmarshalHCL(decoder hcl.Decoder) error {
	me.Type = stepThresholdType
	return decoder.DecodeAll(map[string]any{
		"step_index": &me.StepIndex,
		"threshold":  &me.Threshold,
	})
}
