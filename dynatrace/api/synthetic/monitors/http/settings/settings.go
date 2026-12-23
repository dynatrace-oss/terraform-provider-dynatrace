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
	AdvancedSettings         *AdvancedSettings                 `json:"advancedSettings,omitempty"`         // Advanced settings of the monitor
	Cookies                  common.Cookies                    `json:"cookies,omitempty"`                  // The cookies of the monitor
	Description              *string                           `json:"description,omitempty"`              // Description of the monitor
	Enabled                  bool                              `json:"enabled"`                            // If true, the monitor is enabled
	FrequencyMin             *int64                            `json:"frequencyMin,omitempty"`             // Frequency of the monitor, in minutes
	Locations                []string                          `json:"locations"`                          // The locations to which the monitor is assigned
	ManuallyAssignedEntities []string                          `json:"manuallyAssignedEntities,omitempty"` // Manually assigned entities
	Name                     string                            `json:"name"`                               // Name of the monitor
	OutageHandling           *common.OutageHandling            `json:"outageHandling,omitempty"`           // Outage handling configuration
	PerformanceThresholds    *common.StepPerformanceThresholds `json:"performanceThresholds,omitempty"`    // Performance thresholds configuration
	PrimaryGrailTags         common.PrimaryGrailTags           `json:"primaryGrailTags,omitempty"`         // Primary Grail tags, up to 20
	SecurityContext          []string                          `json:"securityContext,omitempty"`          // Security context, up to 10 values
	Steps                    Steps                             `json:"steps"`                              // The steps of the monitor
	Tags                     common.TagsWithSourceInfo         `json:"tags,omitempty"`                     // A set of tags assigned to the monitor
	Type                     MonitorType                       `json:"type"`                               // Always `HTTP`, not exposed in the schema
}

func (me *Settings) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"advanced_settings": {
			Type:        schema.TypeList,
			Description: "Advanced settings of the monitor",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(AdvancedSettings).Schema()},
		},
		"cookies": {
			Type:        schema.TypeList,
			Description: "The cookies of the monitor",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.Cookies).Schema()},
		},
		"description": {
			Type:        schema.TypeString,
			Description: "Description of the monitor",
			Optional:    true,
		},
		"enabled": {
			Type:        schema.TypeBool,
			Description: "If true, the monitor is enabled",
			Optional:    true,
			Default:     true,
		},
		"frequency_min": {
			Type:        schema.TypeInt,
			Description: "Frequency of the monitor, in minutes",
			Optional:    true,
			Default:     1,
		},
		"locations": {
			Type:        schema.TypeSet,
			Description: "The locations to which the monitor is assigned",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"manually_assigned_entities": {
			Type:        schema.TypeSet,
			Description: "Manually assigned entities",
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Name of the monitor",
			Required:    true,
		},
		"outage_handling": {
			Type:        schema.TypeList,
			Description: "Outage handling configuration",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(common.OutageHandling).Schema()},
			MinItems:    1,
			MaxItems:    1,
			Computed:    true,
		},
		"performance_thresholds": {
			Type:        schema.TypeList,
			Description: "Performance thresholds configuration",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(common.StepPerformanceThresholds).Schema()},
			MinItems:    1,
			MaxItems:    1,
			Computed:    true,
		},
		"primary_grail_tags": {
			Type:        schema.TypeList,
			Description: "Primary Grail tags as key-value pairs. Up to 20 tags",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.PrimaryGrailTags).Schema()},
		},
		"security_context": {
			Type:        schema.TypeSet,
			Description: "Security context as a set of strings. Up to 10 values, max 200 characters per value.",
			Optional:    true,
			MaxItems:    10,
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
		"tags": {
			Type:        schema.TypeList,
			Description: "A set of tags assigned to the monitor. Only tags with the source `USER` are managed, tags set by rules are ignored",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.TagsWithSourceInfo).Schema()},
		},
	}
}

func (me *Settings) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"advanced_settings":          me.AdvancedSettings,
		"cookies":                    me.Cookies,
		"description":                me.Description,
		"enabled":                    me.Enabled,
		"frequency_min":              me.FrequencyMin,
		"locations":                  me.Locations,
		"manually_assigned_entities": me.ManuallyAssignedEntities,
		"name":                       me.Name,
		"outage_handling":            me.OutageHandling,
		"performance_thresholds":     me.PerformanceThresholds,
		"primary_grail_tags":         me.PrimaryGrailTags,
		"security_context":           me.SecurityContext,
		"steps":                      me.Steps,
		"tags":                       me.Tags,
	})
}

func (me *Settings) UnmarshalHCL(decoder hcl.Decoder) error {
	me.Type = MonitorTypes.Http
	return decoder.DecodeAll(map[string]any{
		"advanced_settings":          &me.AdvancedSettings,
		"cookies":                    &me.Cookies,
		"description":                &me.Description,
		"enabled":                    &me.Enabled,
		"frequency_min":              &me.FrequencyMin,
		"locations":                  &me.Locations,
		"manually_assigned_entities": &me.ManuallyAssignedEntities,
		"name":                       &me.Name,
		"outage_handling":            &me.OutageHandling,
		"performance_thresholds":     &me.PerformanceThresholds,
		"primary_grail_tags":         &me.PrimaryGrailTags,
		"security_context":           &me.SecurityContext,
		"steps":                      &me.Steps,
		"tags":                       &me.Tags,
	})
}
