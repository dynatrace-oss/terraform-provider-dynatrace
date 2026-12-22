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

type Authentication struct {
	AuthServerAllowlist *string `json:"authServerAllowlist,omitempty"` // Allowed servers of `KERBEROS` authentication
	CredentialID        *string `json:"credentialId,omitempty"`        // Credential vault identifier, used for the `SECURE` input type
	Domain              *string `json:"domain,omitempty"`              // `KERBEROS` authentication domain
	InputType           string  `json:"inputType"`                     // Input type, possible values `PLAIN` and `SECURE`
	Password            *string `json:"password,omitempty"`            // Password, used for the `PLAIN` input type
	Type                string  `json:"type"`                          // Authentication type
	Username            *string `json:"username,omitempty"`            // Username, used for the `PLAIN` input type
}

func (me *Authentication) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"auth_server_allowlist": {
			Type:        schema.TypeString,
			Description: "Allowed servers of `KERBEROS` authentication. Can only be defined for the `KERBEROS` authentication type",
			Optional:    true,
		},
		"credential_id": {
			Type:        schema.TypeString,
			Description: "Credential vault identifier of the username and password credential. Required for the `SECURE` input type",
			Optional:    true,
		},
		"domain": {
			Type:        schema.TypeString,
			Description: "`KERBEROS` authentication domain. Can only be defined for the `KERBEROS` authentication type",
			Optional:    true,
		},
		"input_type": {
			Type:        schema.TypeString,
			Description: "Input type of the authentication. Possible values are `PLAIN` and `SECURE`",
			Required:    true,
		},
		"password": {
			Type:        schema.TypeString,
			Description: "Password. Required for the `PLAIN` input type",
			Optional:    true,
			Sensitive:   true,
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Authentication type. Possible values are `HTTP_AUTHENTICATION`, `KERBEROS`, and `WEBFORM`",
			Required:    true,
		},
		"username": {
			Type:        schema.TypeString,
			Description: "Username. Required for the `PLAIN` input type",
			Optional:    true,
		},
	}
}

func (me *Authentication) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"auth_server_allowlist": me.AuthServerAllowlist,
		"credential_id":         me.CredentialID,
		"domain":                me.Domain,
		"input_type":            me.InputType,
		"password":              me.Password,
		"type":                  me.Type,
		"username":              me.Username,
	})
}

func (me *Authentication) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"auth_server_allowlist": &me.AuthServerAllowlist,
		"credential_id":         &me.CredentialID,
		"domain":                &me.Domain,
		"input_type":            &me.InputType,
		"password":              &me.Password,
		"type":                  &me.Type,
		"username":              &me.Username,
	})
}

type Target struct {
	Locators Locators `json:"locators"` // List of locators
	Window   string   `json:"window"`   // Target window
}

func (me *Target) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"locators": {
			Type:        schema.TypeList,
			Description: "List of locators",
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Locators).Schema()},
		},
		"window": {
			Type:        schema.TypeString,
			Description: "Target window",
			Required:    true,
		},
	}
}

func (me *Target) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"locators": me.Locators,
		"window":   me.Window,
	})
}

func (me *Target) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"locators": &me.Locators,
		"window":   &me.Window,
	})
}

type Locators []*Locator

func (me *Locators) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"locator": {
			Type:        schema.TypeList,
			Description: "A locator of the target",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(Locator).Schema()},
		},
	}
}

func (me Locators) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("locator", me)
}

func (me *Locators) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("locator", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, Locator{})
	return nil
}

type Locator struct {
	Type  string `json:"type"`  // Locator type
	Value string `json:"value"` // Value of the locator
}

func (me *Locator) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"type": {
			Type:        schema.TypeString,
			Description: "Locator type. Possible values are `CSS` and `DOM`",
			Required:    true,
		},
		"value": {
			Type:        schema.TypeString,
			Description: "Value of the locator",
			Required:    true,
		},
	}
}

func (me Locator) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"type":  me.Type,
		"value": me.Value,
	})
}

func (me *Locator) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"type":  &me.Type,
		"value": &me.Value,
	})
}

type ValidationRules []*ValidationRule

func (me *ValidationRules) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"validation_rule": {
			Type:        schema.TypeList,
			Description: "A validation rule of the step",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(ValidationRule).Schema()},
		},
	}
}

func (me ValidationRules) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("validation_rule", me)
}

func (me *ValidationRules) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("validation_rule", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, ValidationRule{})
	return nil
}

type ValidationRule struct {
	FailIfFound     bool    `json:"failIfFound"`      // If true, the step fails if the pattern is found
	MatchingPattern string  `json:"matchingPattern"`  // Text pattern that should match on the website
	Regex           bool    `json:"regex"`            // If true, the matching pattern is a regular expression
	Target          *Target `json:"target,omitempty"` // Target of the validation
	Type            string  `json:"type"`             // Type of validation
}

func (me *ValidationRule) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"fail_if_found": {
			Type:        schema.TypeBool,
			Description: "If `true`, the step fails if the pattern is found",
			Optional:    true,
			Default:     false,
		},
		"matching_pattern": {
			Type:        schema.TypeString,
			Description: "Text pattern that should match on the website",
			Required:    true,
		},
		"regex": {
			Type:        schema.TypeBool,
			Description: "If `true`, the `matching_pattern` is a regular expression",
			Optional:    true,
			Default:     false,
		},
		"target": {
			Type:        schema.TypeList,
			Description: "Target of the validation",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Target).Schema()},
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Type of validation. Possible values are `TEXT_MATCH`, `CONTENT_MATCH`, and `ELEMENT_MATCH`",
			Required:    true,
		},
	}
}

func (me *ValidationRule) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"fail_if_found":    me.FailIfFound,
		"matching_pattern": me.MatchingPattern,
		"regex":            me.Regex,
		"target":           me.Target,
		"type":             me.Type,
	})
}

func (me *ValidationRule) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"fail_if_found":    &me.FailIfFound,
		"matching_pattern": &me.MatchingPattern,
		"regex":            &me.Regex,
		"target":           &me.Target,
		"type":             &me.Type,
	})
}

type WaitCondition struct {
	Milliseconds          *int32          `json:"milliseconds,omitempty"`          // Wait time in milliseconds, used for the `TIME` type
	TimeoutInMilliseconds *int32          `json:"timeoutInMilliseconds,omitempty"` // Validation timeout in milliseconds, used for the `VALIDATION` type
	Type                  string          `json:"type"`                            // Wait condition type
	ValidationRule        *ValidationRule `json:"validationRule,omitempty"`        // Validation rule, used for the `VALIDATION` type
}

func (me *WaitCondition) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"milliseconds": {
			Type:        schema.TypeInt,
			Description: "Wait time in milliseconds. Required for the `TIME` type",
			Optional:    true,
		},
		"timeout_in_milliseconds": {
			Type:        schema.TypeInt,
			Description: "Validation timeout in milliseconds. Required for the `VALIDATION` type",
			Optional:    true,
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Wait condition type. Possible values are `NETWORK`, `NEXT_EVENT`, `PAGE_COMPLETE`, `TIME`, `USER_ACTIONS`, and `VALIDATION`",
			Required:    true,
		},
		"validation_rule": {
			Type:        schema.TypeList,
			Description: "Validation rule. Required for the `VALIDATION` type",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(ValidationRule).Schema()},
		},
	}
}

func (me *WaitCondition) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"milliseconds":            me.Milliseconds,
		"timeout_in_milliseconds": me.TimeoutInMilliseconds,
		"type":                    me.Type,
		"validation_rule":         me.ValidationRule,
	})
}

func (me *WaitCondition) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"milliseconds":            &me.Milliseconds,
		"timeout_in_milliseconds": &me.TimeoutInMilliseconds,
		"type":                    &me.Type,
		"validation_rule":         &me.ValidationRule,
	})
}

type Input struct {
	CredentialField *string `json:"credentialField,omitempty"` // Credential field, used for the `SECURE` type
	CredentialID    *string `json:"credentialId,omitempty"`    // Credential vault identifier, used for the `SECURE` type
	Masked          *bool   `json:"masked,omitempty"`          // If true, the text value is encoded by the recorder and decoded on execution
	TextValue       *string `json:"textValue,omitempty"`       // Text value, used for the `PLAIN` type
	Type            string  `json:"type"`                      // Input type
}

func (me *Input) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"credential_field": {
			Type:        schema.TypeString,
			Description: "Credential field. Possible values are `USERNAME`, `PASSWORD`, and `TOKEN`. Required for the `SECURE` type",
			Optional:    true,
		},
		"credential_id": {
			Type:        schema.TypeString,
			Description: "Credential vault identifier. Required for the `SECURE` type",
			Optional:    true,
		},
		"masked": {
			Type:        schema.TypeBool,
			Description: "If `true`, the `text_value` is encoded by the recorder and is decoded on execution. Only applicable for the `PLAIN` type",
			Optional:    true,
		},
		"text_value": {
			Type:        schema.TypeString,
			Description: "Text value. Required for the `PLAIN` type",
			Optional:    true,
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Input type. Possible values are `PLAIN` and `SECURE`",
			Required:    true,
		},
	}
}

func (me *Input) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"credential_field": me.CredentialField,
		"credential_id":    me.CredentialID,
		"masked":           me.Masked,
		"text_value":       me.TextValue,
		"type":             me.Type,
	})
}

func (me *Input) UnmarshalHCL(decoder hcl.Decoder) error {
	if decoder.Get("type") == "PLAIN" {
		common.DecodeOptionalBool(decoder, "masked", &me.Masked)
	}
	return decoder.DecodeAll(map[string]any{
		"credential_field": &me.CredentialField,
		"credential_id":    &me.CredentialID,
		"text_value":       &me.TextValue,
		"type":             &me.Type,
	})
}

type Selections []*Selection

func (me *Selections) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"selection": {
			Type:        schema.TypeSet,
			Description: "An option selection",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(Selection).Schema()},
		},
	}
}

func (me Selections) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("selection", me)
}

func (me *Selections) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("selection", me)
}

type Selection struct {
	Index int32  `json:"index"` // Selection index
	Value string `json:"value"` // Selection value
}

func (me *Selection) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"index": {
			Type:        schema.TypeInt,
			Description: "Selection index",
			Required:    true,
		},
		"value": {
			Type:        schema.TypeString,
			Description: "Selection value",
			Required:    true,
		},
	}
}

func (me Selection) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"index": me.Index,
		"value": me.Value,
	})
}

func (me *Selection) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"index": &me.Index,
		"value": &me.Value,
	})
}
