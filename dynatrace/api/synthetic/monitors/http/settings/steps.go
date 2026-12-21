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
	Authentication *Authentication    `json:"authentication,omitempty"` // The authentication of the step
	Configuration  *StepConfiguration `json:"configuration,omitempty"`  // The configuration of the step
	Constraints    common.Constraints `json:"constraints"`              // The list of constraints
	MethodType     MethodType         `json:"methodType"`               // Method type
	Name           string             `json:"name"`                     // Step name
	PostScript     *string            `json:"postScript,omitempty"`     // Script executed after the request
	PreScript      *string            `json:"preScript,omitempty"`      // Script executed before the request
	RequestBody    *string            `json:"requestBody,omitempty"`    // Request body
	RequestTimeout *int64             `json:"requestTimeout,omitempty"` // Request timeout in seconds
	URL            string             `json:"url"`                      // Step URL
}

func (me *Step) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"authentication": {
			Type:        schema.TypeList,
			Description: "The authentication of the step",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Authentication).Schema()},
		},
		"configuration": {
			Type:        schema.TypeList,
			Description: "The configuration of the step",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(StepConfiguration).Schema()},
		},
		"constraints": {
			Type:        schema.TypeList,
			Description: "The list of constraints. The supported constraint types are `HTTP_STATUSES`, `HTTP_RESPONSE_PATTERN`, and `HTTP_RESPONSE_REGEX`",
			Required:    true,
			Elem:        &schema.Resource{Schema: new(common.Constraints).Schema()},
		},
		"method_type": {
			Type:        schema.TypeString,
			Description: "Method type. Possible values are `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, and `PATCH`",
			Required:    true,
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Step name",
			Required:    true,
		},
		"post_script": {
			Type:        schema.TypeString,
			Description: "Script executed after the request",
			Optional:    true,
		},
		"pre_script": {
			Type:        schema.TypeString,
			Description: "Script executed before the request",
			Optional:    true,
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
		"url": {
			Type:        schema.TypeString,
			Description: "Step URL",
			Required:    true,
		},
	}
}

func (me Step) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"authentication":  me.Authentication,
		"configuration":   me.Configuration,
		"constraints":     me.Constraints,
		"method_type":     me.MethodType,
		"name":            me.Name,
		"post_script":     me.PostScript,
		"pre_script":      me.PreScript,
		"request_body":    me.RequestBody,
		"request_timeout": me.RequestTimeout,
		"url":             me.URL,
	})
}

func (me *Step) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"authentication":  &me.Authentication,
		"configuration":   &me.Configuration,
		"constraints":     &me.Constraints,
		"method_type":     &me.MethodType,
		"name":            &me.Name,
		"post_script":     &me.PostScript,
		"pre_script":      &me.PreScript,
		"request_body":    &me.RequestBody,
		"request_timeout": &me.RequestTimeout,
		"url":             &me.URL,
	})
}
