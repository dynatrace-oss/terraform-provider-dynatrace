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

type AllowedApiReportedProperties []*AllowedApiReportedProperty

func (me *AllowedApiReportedProperties) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"allowed_api_reported_property": {
			Type:        schema.TypeList,
			Required:    true,
			MinItems:    1,
			Description: "",
			Elem:        &schema.Resource{Schema: new(AllowedApiReportedProperty).Schema()},
		},
	}
}

func (me AllowedApiReportedProperties) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("allowed_api_reported_property", me)
}

func (me *AllowedApiReportedProperties) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeSlice("allowed_api_reported_property", me)
}

type AllowedApiReportedProperty struct {
	CaseInsensitivePropertyKey bool   `json:"caseInsensitivePropertyKey"` // Property key validation should be case-insensitive.
	PropertyKey                string `json:"propertyKey"`                // Property key
}

func (me *AllowedApiReportedProperty) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"case_insensitive_property_key": {
			Type:        schema.TypeBool,
			Description: "Property key validation should be case-insensitive.",
			Required:    true,
		},
		"property_key": {
			Type:        schema.TypeString,
			Description: "Property key",
			Required:    true,
		},
	}
}

func (me *AllowedApiReportedProperty) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"case_insensitive_property_key": me.CaseInsensitivePropertyKey,
		"property_key":                  me.PropertyKey,
	})
}

func (me *AllowedApiReportedProperty) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"case_insensitive_property_key": &me.CaseInsensitivePropertyKey,
		"property_key":                  &me.PropertyKey,
	})
}
