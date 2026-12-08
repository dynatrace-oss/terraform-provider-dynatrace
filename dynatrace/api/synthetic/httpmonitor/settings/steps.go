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
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

type Steps []*Step

func (me *Steps) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"step": {
			Type:        schema.TypeList,
			Description: "The step of an HTTP monitor",
			Required:    true,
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

type Step struct {
	ID             string             `json:"id,omitempty"`             // ID of the step, assigned by the API. It is sent back on updates to keep it stable
	Name           string             `json:"name"`                     // Step name
	URL            string             `json:"url"`                      // Step URL
	MethodType     MethodType         `json:"methodType"`               // Method type, possible values `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `PATCH`
	RequestBody    *string            `json:"requestBody,omitempty"`    // Request body
	RequestTimeout *int64             `json:"requestTimeout,omitempty"` // Request timeout in seconds
	PreScript      *string            `json:"preScript,omitempty"`      // Script executed before the request
	PostScript     *string            `json:"postScript,omitempty"`     // Script executed after the request
	Authentication *Authentication    `json:"authentication,omitempty"` // Authentication of the step
	Configuration  *Configuration     `json:"configuration,omitempty"`  // Configuration of the step
	Constraints    common.Constraints `json:"constraints"`              // The constraints of the step
}

func (me *Step) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Type:        schema.TypeString,
			Description: "ID of the step, assigned by the API. It stays stable across updates",
			Computed:    true,
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Step name",
			Required:    true,
		},
		"url": {
			Type:        schema.TypeString,
			Description: "Step URL",
			Required:    true,
		},
		"method_type": {
			Type:             schema.TypeString,
			Description:      "Method type, possible values `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `PATCH`",
			Required:         true,
			ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{"GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "PATCH"}, false)),
		},
		"request_body": {
			Type:        schema.TypeString,
			Description: "Request body",
			Optional:    true,
		},
		"request_timeout": {
			Type:        schema.TypeInt,
			Description: "Request timeout in seconds",
			Optional:    true,
		},
		"pre_script": {
			Type:        schema.TypeString,
			Description: "Script executed before the request",
			Optional:    true,
		},
		"post_script": {
			Type:        schema.TypeString,
			Description: "Script executed after the request",
			Optional:    true,
		},
		"authentication": {
			Type:        schema.TypeList,
			Description: "Authentication of the step",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Authentication).Schema()},
		},
		"configuration": {
			Type:             schema.TypeList,
			Description:      "Configuration of the step",
			Optional:         true,
			MaxItems:         1,
			Elem:             &schema.Resource{Schema: new(Configuration).Schema()},
			DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool { return newValue == "0" },
		},
		"constraints": {
			Type:        schema.TypeList,
			Description: "The constraints of the step. Possible constraint types are `HTTP_STATUSES`, `HTTP_RESPONSE_PATTERN` and `HTTP_RESPONSE_REGEX`",
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.Constraints).Schema()},
		},
	}
}

func (me Step) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"id":              me.ID,
		"name":            me.Name,
		"url":             me.URL,
		"method_type":     me.MethodType,
		"request_body":    me.RequestBody,
		"request_timeout": me.RequestTimeout,
		"pre_script":      me.PreScript,
		"post_script":     me.PostScript,
		"authentication":  me.Authentication,
		"configuration":   me.Configuration,
		"constraints":     me.Constraints,
	})
}

func (me *Step) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"id":              &me.ID,
		"name":            &me.Name,
		"url":             &me.URL,
		"method_type":     &me.MethodType,
		"request_body":    &me.RequestBody,
		"request_timeout": &me.RequestTimeout,
		"pre_script":      &me.PreScript,
		"post_script":     &me.PostScript,
		"authentication":  &me.Authentication,
		"configuration":   &me.Configuration,
		"constraints":     &me.Constraints,
	})
}
