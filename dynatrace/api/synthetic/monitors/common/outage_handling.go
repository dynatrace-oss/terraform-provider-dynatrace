/**
* @license
* Copyright 2020 Dynatrace LLC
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

package common

import (
	"fmt"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type OutageHandling struct {
	GlobalConsecutiveOutageCountThreshold *int    `json:"globalConsecutiveOutageCountThreshold,omitempty"` // Number of consecutive failures for all locations
	GlobalOutages                         bool    `json:"globalOutages"`                                   // Generate a problem and send an alert when the monitor is unavailable at all configured locations
	LocalConsecutiveOutageCountThreshold  *int    `json:"localConsecutiveOutageCountThreshold,omitempty"`  // Number of consecutive failures
	LocalLocationOutageCountThreshold     *int    `json:"localLocationOutageCountThreshold,omitempty"`     // Number of failing locations
	LocalOutages                          bool    `json:"localOutages"`                                    // Generate a problem and send an alert when the monitor is unavailable for one or more consecutive runs at any location
	Origin                                *string `json:"origin,omitempty"`                                // Indicates the origin of these settings
	RetryOnError                          *bool   `json:"retryOnError,omitempty"`                          // Only Browser Monitor property. If set to true, execution retry will take place in case the monitor fails
}

func (me *OutageHandling) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"global_consecutive_outage_count_threshold": {
			Type:        schema.TypeInt,
			Description: "Number of consecutive failures for all locations. If omitted while `global_outages` is `true`, the API sets a value itself",
			Optional:    true,
			Computed:    true,
		},
		"global_outages": {
			Type:        schema.TypeBool,
			Description: "Generate a problem and send an alert when the monitor is unavailable at all configured locations",
			Optional:    true,
			Default:     true,
		},
		"local_consecutive_outage_count_threshold": {
			Type:        schema.TypeInt,
			Description: "Number of consecutive failures",
			Optional:    true,
		},
		"local_location_outage_count_threshold": {
			Type:        schema.TypeInt,
			Description: "Number of failing locations",
			Optional:    true,
		},
		"local_outages": {
			Type:        schema.TypeBool,
			Description: "Generate a problem and send an alert when the monitor is unavailable for one or more consecutive runs at any location",
			Optional:    true,
		},
		"origin": {
			Type:        schema.TypeString,
			Description: "Indicates the origin of these settings. Possible values are `MONITOR`, `TENANT`, `DEFAULT` and `UNKNOWN`",
			Optional:    true,
			Computed:    true,
		},
		"retry_on_error": {
			Type:        schema.TypeBool,
			Description: "Only Browser Monitor property. If set to `true`, execution retry will take place in case the monitor fails",
			Optional:    true,
		},
	}
}

const defaultGlobalConsecutiveOutageCountThreshold = 1


func (me *OutageHandling) HandlePreconditions() error {
	if me.GlobalOutages && me.GlobalConsecutiveOutageCountThreshold == nil {
		me.GlobalConsecutiveOutageCountThreshold = new(defaultGlobalConsecutiveOutageCountThreshold) // 0 is invalid
	}

	if !me.LocalOutages && me.LocalLocationOutageCountThreshold != nil {
		return fmt.Errorf("'local_location_outage_count_threshold' must not be specified unless 'local_outages' is set to 'true'; got 'local_outages'='%v'", me.LocalOutages)
	}

	if !me.LocalOutages && me.LocalConsecutiveOutageCountThreshold != nil {
		return fmt.Errorf("'local_consecutive_outage_count_threshold' must not be specified unless 'local_outages' is set to 'true'; got 'local_outages'='%v'", me.LocalOutages)
	}

	if !me.GlobalOutages && me.GlobalConsecutiveOutageCountThreshold != nil {
		return fmt.Errorf("'global_consecutive_outage_count_threshold' must not be specified unless 'global_outages' is set to 'true'; got 'global_outages'='%v'", me.GlobalOutages)
	}

	return nil
}

func (me *OutageHandling) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"global_consecutive_outage_count_threshold": me.GlobalConsecutiveOutageCountThreshold,
		"global_outages": me.GlobalOutages,
		"local_consecutive_outage_count_threshold": me.LocalConsecutiveOutageCountThreshold,
		"local_location_outage_count_threshold":    me.LocalLocationOutageCountThreshold,
		"local_outages":                            me.LocalOutages,
		"origin":                                   me.Origin,
		"retry_on_error":                           me.RetryOnError,
	})
}

func (me *OutageHandling) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"global_consecutive_outage_count_threshold": &me.GlobalConsecutiveOutageCountThreshold,
		"global_outages": &me.GlobalOutages,
		"local_consecutive_outage_count_threshold": &me.LocalConsecutiveOutageCountThreshold,
		"local_location_outage_count_threshold":    &me.LocalLocationOutageCountThreshold,
		"local_outages":                            &me.LocalOutages,
		"origin":                                   &me.Origin,
		"retry_on_error":                           &me.RetryOnError,
	})
}
