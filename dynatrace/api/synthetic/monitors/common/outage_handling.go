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

package common

import (
	"errors"
	"fmt"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var consecutiveOutageCounts = []int{1, 2, 3, 5}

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
			Type:         schema.TypeInt,
			Description:  "Number of consecutive failures for all locations. Required if `global_outages` is `true`. Possible values are `1`, `2`, `3`, and `5`",
			Optional:     true,
			ValidateFunc: validation.IntInSlice(consecutiveOutageCounts),
		},
		"global_outages": {
			Type:        schema.TypeBool,
			Description: "Generate a problem and send an alert when the monitor is unavailable at all configured locations",
			Optional:    true,
		},
		"local_consecutive_outage_count_threshold": {
			Type:         schema.TypeInt,
			Description:  "Number of consecutive failures. Required if `local_outages` is `true`. Possible values are `1`, `2`, `3`, and `5`",
			Optional:     true,
			ValidateFunc: validation.IntInSlice(consecutiveOutageCounts),
		},
		"local_location_outage_count_threshold": {
			Type:         schema.TypeInt,
			Description:  "Number of failing locations. Required if `local_outages` is `true`",
			Optional:     true,
			ValidateFunc: validation.IntAtLeast(0),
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
			Computed:    true,
		},
	}
}

func (me *OutageHandling) HandlePreconditions() error {
	if !me.LocalOutages && me.LocalLocationOutageCountThreshold != nil {
		return fmt.Errorf("'local_location_outage_count_threshold' must not be specified unless 'local_outages' is set to 'true'; got 'local_outages'='%v'", me.LocalOutages)
	}

	if !me.LocalOutages && me.LocalConsecutiveOutageCountThreshold != nil {
		return fmt.Errorf("'local_consecutive_outage_count_threshold' must not be specified unless 'local_outages' is set to 'true'; got 'local_outages'='%v'", me.LocalOutages)
	}

	if !me.GlobalOutages && me.GlobalConsecutiveOutageCountThreshold != nil {
		return fmt.Errorf("'global_consecutive_outage_count_threshold' must not be specified unless 'global_outages' is set to 'true'; got 'global_outages'='%v'", me.GlobalOutages)
	}

	if me.GlobalOutages && me.GlobalConsecutiveOutageCountThreshold == nil {
		return errors.New("'global_consecutive_outage_count_threshold' must be specified if 'global_outages' is set to 'true'; possible values are 1, 2, 3 and 5")
	}

	if me.LocalOutages && me.LocalConsecutiveOutageCountThreshold == nil {
		return errors.New("'local_consecutive_outage_count_threshold' must be specified if 'local_outages' is set to 'true'; possible values are 1, 2, 3 and 5")
	}

	if me.LocalOutages && me.LocalLocationOutageCountThreshold == nil {
		return errors.New("'local_location_outage_count_threshold' must be specified if 'local_outages' is set to 'true'")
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
	DecodeOptionalBool(decoder, "retry_on_error", &me.RetryOnError)
	return decoder.DecodeAll(map[string]any{
		"global_consecutive_outage_count_threshold": &me.GlobalConsecutiveOutageCountThreshold,
		"global_outages": &me.GlobalOutages,
		"local_consecutive_outage_count_threshold": &me.LocalConsecutiveOutageCountThreshold,
		"local_location_outage_count_threshold":    &me.LocalLocationOutageCountThreshold,
		"local_outages":                            &me.LocalOutages,
		"origin":                                   &me.Origin,
	})
}
