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
	"fmt"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type CapturingStepList []*CapturingStep

func (me *CapturingStepList) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"capturing_step": {
			Type:        schema.TypeList,
			Required:    true,
			MinItems:    1,
			Description: "",
			Elem:        &schema.Resource{Schema: new(CapturingStep).Schema()},
		},
	}
}

func (me CapturingStepList) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("capturing_step", me)
}

func (me *CapturingStepList) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("capturing_step", me)
}

type CapturingStep struct {
	CaptureType  CapturingSteps `json:"captureType"`            // Capturing type. Possible values: `COOKIE_ACCESSOR`, `DOM_ATTRIBUTE_ACCESSOR`, `JSON_PARSER`, `PROPERTY_ACCESSOR`, `QUERY_SELECTOR`
	CaptureValue *string        `json:"captureValue,omitempty"` // Value to capture
}

func (me *CapturingStep) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"capture_type": {
			Type:        schema.TypeString,
			Description: "Capturing type. Possible values: `COOKIE_ACCESSOR`, `DOM_ATTRIBUTE_ACCESSOR`, `JSON_PARSER`, `PROPERTY_ACCESSOR`, `QUERY_SELECTOR`",
			Required:    true,
		},
		"capture_value": {
			Type:        schema.TypeString,
			Description: "Value to capture",
			Optional:    true, // precondition
		},
	}
}

func (me *CapturingStep) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"capture_type":  me.CaptureType,
		"capture_value": me.CaptureValue,
	})
}

func (me *CapturingStep) HandlePreconditions() error {
	if (me.CaptureValue == nil) && (string(me.CaptureType) != "JSON_PARSER") {
		me.CaptureValue = new("")
	}
	if (me.CaptureValue != nil) && (string(me.CaptureType) == "JSON_PARSER") {
		return fmt.Errorf("'capture_value' must not be specified unless 'capture_type' is not set to 'JSON_PARSER'; got 'capture_type'='%v'", me.CaptureType)
	}
	return nil
}

func (me *CapturingStep) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"capture_type":  &me.CaptureType,
		"capture_value": &me.CaptureValue,
	})
}
