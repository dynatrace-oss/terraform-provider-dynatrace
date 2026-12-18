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

// The API doesn't support `type` for network availability monitors and never returns it, so it is not part of the schema
type Threshold struct {
	Aggregation       *Aggregation `json:"aggregation,omitempty"`       // Aggregation type, possible values: `AVG`, `MAX`, `MIN`
	DealertingSamples *int32       `json:"dealertingSamples,omitempty"` // Number of most recent non-violating request executions that closes the problem
	Samples           *int32       `json:"samples,omitempty"`           // Number of request executions in analyzed sliding window (sliding window size)
	StepIndex         int32        `json:"stepIndex"`                   // Specify the step's index to which a threshold applies
	Threshold         *float64     `json:"threshold,omitempty"`         // Notify if monitor request takes longer than X time units to execute. The time unit depends on the monitor type
	ViolatingSamples  *int32       `json:"violatingSamples,omitempty"`  // Number of violating request executions in analyzed sliding window
}

func (me *Threshold) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"aggregation": {
			Type:        schema.TypeString,
			Description: "Aggregation type. Possible values are `AVG`, `MAX`, and `MIN`",
			Optional:    true,
			Default:     "AVG",
		},
		"dealerting_samples": {
			Type:        schema.TypeInt,
			Description: "Number of most recent non-violating request executions that closes the problem",
			Optional:    true,
			Default:     5,
		},
		"samples": {
			Type:        schema.TypeInt,
			Description: "Number of request executions in analyzed sliding window (sliding window size)",
			Optional:    true,
			Default:     5,
		},
		"step_index": {
			Type:        schema.TypeInt,
			Description: "Specify the step's index to which a threshold applies",
			Optional:    true,
			Default:     0,
		},
		"threshold": {
			Type:        schema.TypeFloat,
			Description: "Notify if monitor request takes longer than X time units to execute. The time unit depends on the monitor type",
			Required:    true,
		},
		"violating_samples": {
			Type:        schema.TypeInt,
			Description: "Number of violating request executions in analyzed sliding window",
			Optional:    true,
			Default:     3,
		},
	}
}

func (me *Threshold) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"aggregation":        me.Aggregation,
		"dealerting_samples": me.DealertingSamples,
		"samples":            me.Samples,
		"step_index":         me.StepIndex,
		"threshold":          me.Threshold,
		"violating_samples":  me.ViolatingSamples,
	})
}

func (me *Threshold) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"aggregation":        &me.Aggregation,
		"dealerting_samples": &me.DealertingSamples,
		"samples":            &me.Samples,
		"step_index":         &me.StepIndex,
		"threshold":          &me.Threshold,
		"violating_samples":  &me.ViolatingSamples,
	})
}
