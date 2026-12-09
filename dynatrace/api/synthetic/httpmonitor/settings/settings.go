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

// Settings is an HTTP monitor of the Synthetic platform API.
type Settings struct {
	Enabled                  bool                          `json:"enabled"`                            // If true, the monitor is enabled
	Name                     string                        `json:"name"`                               // Name of the monitor
	Type                     MonitorType                   `json:"type"`                               // Always `HTTP`, not exposed in the schema
	Description              *string                       `json:"description,omitempty"`              // Description of the monitor
	ExternalID               *string                       `json:"externalId,omitempty"`               // Stable identifier used by configuration-as-code tools
	Tags                     common.TagsWithSourceInfo     `json:"tags,omitempty"`                     // A set of tags assigned to the monitor
	PrimaryGrailTags         common.PrimaryGrailTags       `json:"primaryGrailTags,omitempty"`         // Primary Grail tags, up to 20
	SecurityContext          []string                      `json:"securityContext,omitempty"`          // Security context, up to 10 values
	ManuallyAssignedEntities []string                      `json:"manuallyAssignedEntities,omitempty"` // Manually assigned entities
	Steps                    Steps                         `json:"steps"`                              // The steps of the monitor
	Cookies                  Cookies                       `json:"cookies,omitempty"`                  // The cookies of the monitor
	AdvancedSettings         *AdvancedSettings             `json:"advancedSettings,omitempty"`         // Timeouts and size limits
	FrequencyMin             *int64                        `json:"frequencyMin,omitempty"`             // Frequency of the monitor, in minutes
	Locations                []string                      `json:"locations"`                          // The locations to which the monitor is assigned
	OutageHandling           *common.OutageHandling        `json:"outageHandling,omitempty"`           // Outage handling configuration
	PerformanceThresholds    *common.PerformanceThresholds `json:"performanceThresholds,omitempty"`    // Performance thresholds configuration
}

func (me *Settings) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"enabled": {
			Type:        schema.TypeBool,
			Description: "If true, the monitor is enabled",
			Optional:    true,
			Default:     true,
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Name of the monitor",
			Required:    true,
		},
		"description": {
			Type:        schema.TypeString,
			Description: "Description of the monitor",
			Optional:    true,
		},
		"external_id": {
			Type:        schema.TypeString,
			Description: "Stable identifier used by configuration-as-code tools to manage this monitor across environments. Unique per environment",
			Optional:    true,
		},
		"tags": {
			Type:        schema.TypeList,
			Description: "A set of tags assigned to the monitor. Only tags with the source `USER` are managed, tags set by rules are ignored",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.TagsWithSourceInfo).Schema()},
		},
		"primary_grail_tags": {
			Type:        schema.TypeList,
			Description: "Primary Grail tags as key-value pairs. Up to 20 tags. Only available for SaaS",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.PrimaryGrailTags).Schema()},
		},
		"security_context": {
			Type:        schema.TypeSet,
			Description: "Security context as a set of strings. Up to 10 values, max 200 characters per value. Only available for SaaS",
			Optional:    true,
			MaxItems:    10,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"manually_assigned_entities": {
			Type:        schema.TypeSet,
			Description: "The IDs of the entities that are manually assigned to the monitor",
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"steps": {
			Type:        schema.TypeList,
			Description: "The steps of the monitor",
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Steps).Schema()},
		},
		"cookies": {
			Type:        schema.TypeList,
			Description: "The cookies of the monitor",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Cookies).Schema()},
		},
		"advanced_settings": {
			Type:             schema.TypeList,
			Description:      "Timeouts and size limits of the monitor. Values that are not set use the defaults of the API",
			Optional:         true,
			MaxItems:         1,
			Elem:             &schema.Resource{Schema: new(AdvancedSettings).Schema()},
			DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool { return newValue == "0" },
		},
		"frequency_min": {
			Type:        schema.TypeInt,
			Description: "Frequency of the monitor, in minutes",
			Optional:    true,
		},
		"locations": {
			Type:        schema.TypeSet,
			Description: "The locations to which the monitor is assigned",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"outage_handling": {
			Type:             schema.TypeList,
			Description:      "Outage handling configuration",
			Optional:         true,
			Elem:             &schema.Resource{Schema: new(common.OutageHandling).Schema()},
			MinItems:         1,
			MaxItems:         1,
			DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool { return newValue == "0" },
		},
		"performance_thresholds": {
			Type:             schema.TypeList,
			Description:      "Performance thresholds configuration. In contrast to network availability monitors, the thresholds of HTTP monitors are defined in **seconds**",
			Optional:         true,
			Elem:             &schema.Resource{Schema: performanceThresholdsSchema()},
			MinItems:         1,
			MaxItems:         1,
			DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool { return newValue == "0" },
		},
	}
}

// performanceThresholdsSchema is the shared schema of the performance thresholds with the unit of the threshold adapted:
// the threshold of an HTTP monitor is in seconds, whereas the one of a network availability monitor is in milliseconds.
func performanceThresholdsSchema() map[string]*schema.Schema {
	s := new(common.PerformanceThresholds).Schema()
	thresholds := s["thresholds"].Elem.(*schema.Resource).Schema["threshold"].Elem.(*schema.Resource).Schema["threshold"]
	thresholds.Description = "Notify if a request takes longer than X seconds to execute"
	thresholds.Default = 10.0
	return s
}

func (me *Settings) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"enabled":                    me.Enabled,
		"name":                       me.Name,
		"description":                me.Description,
		"external_id":                me.ExternalID,
		"tags":                       me.Tags,
		"primary_grail_tags":         me.PrimaryGrailTags,
		"security_context":           me.SecurityContext,
		"manually_assigned_entities": me.ManuallyAssignedEntities,
		"steps":                      me.Steps,
		"cookies":                    me.Cookies,
		"advanced_settings":          me.AdvancedSettings,
		"frequency_min":              me.FrequencyMin,
		"locations":                  me.Locations,
		"outage_handling":            me.OutageHandling,
		"performance_thresholds":     me.PerformanceThresholds,
	})
}

func (me *Settings) UnmarshalHCL(decoder hcl.Decoder) error {
	me.Type = MonitorTypes.HTTP
	return decoder.DecodeAll(map[string]any{
		"enabled":                    &me.Enabled,
		"name":                       &me.Name,
		"description":                &me.Description,
		"external_id":                &me.ExternalID,
		"tags":                       &me.Tags,
		"primary_grail_tags":         &me.PrimaryGrailTags,
		"security_context":           &me.SecurityContext,
		"manually_assigned_entities": &me.ManuallyAssignedEntities,
		"steps":                      &me.Steps,
		"cookies":                    &me.Cookies,
		"advanced_settings":          &me.AdvancedSettings,
		"frequency_min":              &me.FrequencyMin,
		"locations":                  &me.Locations,
		"outage_handling":            &me.OutageHandling,
		"performance_thresholds":     &me.PerformanceThresholds,
	})
}
