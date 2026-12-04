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

package configuration

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configuration holds the tenant-wide synthetic configuration.
type Configuration struct {
	BmMonitorTimeout                           int64 `json:"bmMonitorTimeout"`                           // Browser monitor execution timeout (ms)
	BmStepTimeout                              int64 `json:"bmStepTimeout"`                              // Browser monitor single step execution timeout (ms)
	MaintenanceWindowsExcludedFromAvailability bool  `json:"maintenanceWindowsExcludedFromAvailability"` // Whether periods with maintenance windows are excluded from the availability calculation
}

func (me *Configuration) Name() string {
	return "synthetic_v2_configuration"
}

func (me *Configuration) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"bm_monitor_timeout": {
			Type:        schema.TypeInt,
			Description: "Browser monitor execution timeout (ms). Allowed range is 60000 to 900000. If not set, the value of the environment is kept.",
			Required:    true,
		},
		"bm_step_timeout": {
			Type:        schema.TypeInt,
			Description: "Browser monitor single step execution timeout (ms). Allowed range is 10000 to 180000. If not set, the value of the environment is kept.",
			Required:    true,
		},
		"maintenance_windows_excluded_from_availability": {
			Type:        schema.TypeBool,
			Description: "Whether periods with maintenance windows are excluded from the availability calculation. If not set, the value of the environment is kept.",
			Required:    true,
		},
	}
}

func (me *Configuration) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"bm_monitor_timeout": me.BmMonitorTimeout,
		"bm_step_timeout":    me.BmStepTimeout,
		"maintenance_windows_excluded_from_availability": me.MaintenanceWindowsExcludedFromAvailability,
	})
}

func (me *Configuration) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"bm_monitor_timeout": &me.BmMonitorTimeout,
		"bm_step_timeout":    &me.BmStepTimeout,
		"maintenance_windows_excluded_from_availability": &me.MaintenanceWindowsExcludedFromAvailability,
	})
}
