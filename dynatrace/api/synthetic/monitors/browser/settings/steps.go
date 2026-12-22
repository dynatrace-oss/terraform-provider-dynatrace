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
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Steps []*Step

func (me *Steps) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"step": {
			Type:        schema.TypeList,
			Description: "The step of a browser monitor",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(Step).Schema()},
		},
	}
}

func (me Steps) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("step", me)
}

func (me *Steps) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("step", me)
}

// Step covers all step types of the API, the attributes that apply depend on the `type`
type Step struct {
	Authentication    *Authentication `json:"authentication,omitempty"`    // Authentication, only for `NAVIGATE`
	Button            *string         `json:"button,omitempty"`            // Mouse button, only for `CLICK` and `TAP`
	Cookies           common.Cookies  `json:"cookies,omitempty"`           // Cookies, only for `COOKIE`
	Input             *Input          `json:"input,omitempty"`             // Input, only for `KEYSTROKES`
	JavaScript        *string         `json:"javaScript,omitempty"`        // Script, only for `JAVASCRIPT`
	Name              string          `json:"name"`                        // The name of the step
	Selections        Selections      `json:"selections,omitempty"`        // Option selections, only for `SELECT_OPTION`
	SimulateBlurEvent *bool           `json:"simulateBlurEvent,omitempty"` // If true, a blur event is simulated, only for `KEYSTROKES`
	SimulateReturnKey *bool           `json:"simulateReturnKey,omitempty"` // If true, the return key is simulated, only for `KEYSTROKES`
	Target            *Target         `json:"target,omitempty"`            // Target of the step
	Type              StepType        `json:"type"`                        // The type of the step
	URL               *string         `json:"url,omitempty"`               // URL to navigate to, only for `NAVIGATE`
	ValidationRules   ValidationRules `json:"validationRules,omitempty"`   // Validation rules, not for `COOKIE` and `JAVASCRIPT`
	WaitCondition     *WaitCondition  `json:"waitCondition,omitempty"`     // Wait condition, not for `COOKIE`
}

func (me *Step) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"authentication": {
			Type:        schema.TypeList,
			Description: "Authentication of the step. Only applicable for the `NAVIGATE` type",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Authentication).Schema()},
		},
		"button": {
			Type:        schema.TypeString,
			Description: "Mouse button. Possible values are `MOUSE_LEFT`, `MOUSE_MIDDLE`, and `MOUSE_RIGHT`. Required for the `CLICK` and `TAP` types",
			Optional:    true,
		},
		"cookies": {
			Type:        schema.TypeList,
			Description: "Cookies to set. Required for the `COOKIE` type",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.Cookies).Schema()},
		},
		"input": {
			Type:        schema.TypeList,
			Description: "Input of the step. Required for the `KEYSTROKES` type",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Input).Schema()},
		},
		"java_script": {
			Type:        schema.TypeString,
			Description: "Script in JavaScript. Required for the `JAVASCRIPT` type",
			Optional:    true,
		},
		"name": {
			Type:        schema.TypeString,
			Description: "The name of the step",
			Required:    true,
		},
		"selections": {
			Type:        schema.TypeList,
			Description: "Option selections. Required for the `SELECT_OPTION` type",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Selections).Schema()},
		},
		"simulate_blur_event": {
			Type:        schema.TypeBool,
			Description: "If `true`, a blur event is simulated. Only applicable for the `KEYSTROKES` type",
			Optional:    true,
			Computed:    true,
		},
		"simulate_return_key": {
			Type:        schema.TypeBool,
			Description: "If `true`, the return key is simulated. Only applicable for the `KEYSTROKES` type",
			Optional:    true,
		},
		"target": {
			Type:        schema.TypeList,
			Description: "Target of the step. Applicable for all types but `COOKIE`",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Target).Schema()},
		},
		"type": {
			Type:        schema.TypeString,
			Description: "The type of the step. Possible values are `CLICK`, `COOKIE`, `JAVASCRIPT`, `KEYSTROKES`, `NAVIGATE`, `SELECT_OPTION`, and `TAP`",
			Required:    true,
		},
		"url": {
			Type:        schema.TypeString,
			Description: "URL the monitor navigates to. Required for the `NAVIGATE` type",
			Optional:    true,
		},
		"validation_rules": {
			Type:        schema.TypeList,
			Description: "Validation rules the step performs. Applicable for the `NAVIGATE`, `CLICK`, `TAP`, `KEYSTROKES`, and `SELECT_OPTION` types",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(ValidationRules).Schema()},
		},
		"wait_condition": {
			Type:        schema.TypeList,
			Description: "Wait condition of the step. Applicable for all types but `COOKIE`",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(WaitCondition).Schema()},
		},
	}
}

func (me Step) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"authentication":      me.Authentication,
		"button":              me.Button,
		"cookies":             me.Cookies,
		"input":               me.Input,
		"java_script":         me.JavaScript,
		"name":                me.Name,
		"selections":          me.Selections,
		"simulate_blur_event": me.SimulateBlurEvent,
		"simulate_return_key": me.SimulateReturnKey,
		"target":              me.Target,
		"type":                me.Type,
		"url":                 me.URL,
		"validation_rules":    me.ValidationRules,
		"wait_condition":      me.WaitCondition,
	})
}

func (me *Step) UnmarshalHCL(decoder hcl.Decoder) error {
	// Only keystroke steps accept the flags, the API defaults the blur event to `true`, so an explicit `false` must be sent
	if decoder.Get("type") == string(StepTypes.Keystrokes) {
		common.DecodeOptionalBool(decoder, "simulate_blur_event", &me.SimulateBlurEvent)
		common.DecodeOptionalBool(decoder, "simulate_return_key", &me.SimulateReturnKey)
	}
	return decoder.DecodeAll(map[string]any{
		"authentication":   &me.Authentication,
		"button":           &me.Button,
		"cookies":          &me.Cookies,
		"input":            &me.Input,
		"java_script":      &me.JavaScript,
		"name":             &me.Name,
		"selections":       &me.Selections,
		"target":           &me.Target,
		"type":             &me.Type,
		"url":              &me.URL,
		"validation_rules": &me.ValidationRules,
		"wait_condition":   &me.WaitCondition,
	})
}
