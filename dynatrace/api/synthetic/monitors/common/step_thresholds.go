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
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// StepPerformanceThresholds are the thresholds of HTTP and browser monitors, which only support a threshold per step.
type StepPerformanceThresholds struct {
	Enabled    bool           `json:"enabled"`              // Performance threshold is enabled (true) or disabled (false)
	Thresholds StepThresholds `json:"thresholds,omitempty"` // The list of performance threshold rules
}

func (me *StepPerformanceThresholds) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"enabled": {
			Type:        schema.TypeBool,
			Description: "Performance threshold is enabled (`true`) or disabled (`false`)",
			Optional:    true,
			Default:     true,
		},
		"thresholds": {
			Type:        schema.TypeList,
			Description: "The list of performance threshold rules",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(StepThresholds).Schema()},
			MinItems:    1,
			MaxItems:    1,
		},
	}
}

func (me *StepPerformanceThresholds) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"enabled":    me.Enabled,
		"thresholds": me.Thresholds,
	})
}

func (me *StepPerformanceThresholds) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"enabled":    &me.Enabled,
		"thresholds": &me.Thresholds,
	})
}

type StepThresholds []*StepThreshold

func (me *StepThresholds) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"threshold": {
			Type:        schema.TypeSet,
			Description: "The list of performance threshold rules",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(StepThreshold).Schema()},
		},
	}
}

func (me StepThresholds) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("threshold", me)
}

func (me *StepThresholds) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("threshold", me)
}

type StepThreshold struct {
	StepIndex int32    `json:"stepIndex"`           // Index of the step the threshold applies to, starting at 1
	Threshold *float64 `json:"threshold,omitempty"` // Notify if a step takes longer than X seconds to execute
}

func (me *StepThreshold) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"step_index": {
			Type:        schema.TypeInt,
			Description: "Index of the step the threshold applies to, starting at `1`",
			Optional:    true,
			Default:     1,
		},
		"threshold": {
			Type:        schema.TypeFloat,
			Description: "Notify if a step takes longer than X seconds to execute",
			Required:    true,
		},
	}
}

func (me *StepThreshold) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"step_index": me.StepIndex,
		"threshold":  me.Threshold,
	})
}

func (me *StepThreshold) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"step_index": &me.StepIndex,
		"threshold":  &me.Threshold,
	})
}
