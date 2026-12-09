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

package captureproperties

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type CapturedEventProperties []*CapturedEventProperty

func (me *CapturedEventProperties) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"captured_event_property": {
			Type:        schema.TypeList,
			Required:    true,
			MinItems:    1,
			Description: "",
			Elem:        &schema.Resource{Schema: new(CapturedEventProperty).Schema()},
		},
	}
}

func (me CapturedEventProperties) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("captured_event_property", me)
}

func (me *CapturedEventProperties) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("captured_event_property", me)
}

type CapturedEventProperty struct {
	CapturingSteps CapturingStepList `json:"capturingSteps,omitempty"` // Capturing steps
	PropertyKey    string            `json:"propertyKey"`              // Property key
}

func (me *CapturedEventProperty) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"capturing_steps": {
			Type:        schema.TypeList,
			Description: "Capturing steps",
			Optional:    true, // minobjects == 0
			Elem:        &schema.Resource{Schema: new(CapturingStepList).Schema()},
			MinItems:    1,
			MaxItems:    1,
		},
		"property_key": {
			Type:        schema.TypeString,
			Description: "Property key",
			Required:    true,
		},
	}
}

func (me *CapturedEventProperty) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"capturing_steps": me.CapturingSteps,
		"property_key":    me.PropertyKey,
	})
}

func (me *CapturedEventProperty) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"capturing_steps": &me.CapturingSteps,
		"property_key":    &me.PropertyKey,
	})
}
