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

type Settings struct {
	AllowedApiReportedProperties AllowedApiReportedProperties `json:"allowedApiReportedProperties,omitempty"` // Allowed API-reported properties
	ApplicationID                string                       `json:"-" scope:"applicationId"`                // The scope of this settings. If the settings should cover the whole environment, just don't specify any scope.
	CapturedEventProperties      CapturedEventProperties      `json:"capturedEventProperties,omitempty"`      // Captured event properties
}

func (me *Settings) Name() string {
	return me.ApplicationID
}

func (me *Settings) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"allowed_api_reported_properties": {
			Type:        schema.TypeList,
			Description: "Allowed API-reported properties",
			Optional:    true, // minobjects == 0
			Elem:        &schema.Resource{Schema: new(AllowedApiReportedProperties).Schema()},
			MinItems:    1,
			MaxItems:    1,
		},
		"application_id": {
			Type:        schema.TypeString,
			Description: "The scope of this settings. If the settings should cover the whole environment, just don't specify any scope.",
			ForceNew:    true,
			Required:    true,
		},
		"captured_event_properties": {
			Type:        schema.TypeList,
			Description: "Captured event properties",
			Optional:    true, // minobjects == 0
			Elem:        &schema.Resource{Schema: new(CapturedEventProperties).Schema()},
			MinItems:    1,
			MaxItems:    1,
		},
	}
}

func (me *Settings) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"allowed_api_reported_properties": me.AllowedApiReportedProperties,
		"application_id":                  me.ApplicationID,
		"captured_event_properties":       me.CapturedEventProperties,
	})
}

func (me *Settings) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"allowed_api_reported_properties": &me.AllowedApiReportedProperties,
		"application_id":                  &me.ApplicationID,
		"captured_event_properties":       &me.CapturedEventProperties,
	})
}
