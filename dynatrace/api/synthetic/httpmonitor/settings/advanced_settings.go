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
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// AdvancedSettings are the timeouts and size limits of the monitor.
type AdvancedSettings struct {
	ConnectTimeout                  *int32 `json:"connectTimeout,omitempty"`                  // Connect timeout per request in ms
	DNSQueryTimeout                 *int32 `json:"dnsQueryTimeout,omitempty"`                 // DNS query timeout in ms
	MaxCustomScriptSize             *int32 `json:"maxCustomScriptSize,omitempty"`             // Maximum size of each pre- or post-execution script in bytes
	MaxHeaderSize                   *int32 `json:"maxHeaderSize,omitempty"`                   // Maximum size of each request header in bytes
	MaxRequestBodySize              *int32 `json:"maxRequestBodySize,omitempty"`              // Maximum request body size in bytes
	MaxResponseBodyReadByScriptSize *int32 `json:"maxResponseBodyReadByScriptSize,omitempty"` // Maximum size of the response body read by the post-execution script in bytes
	MaxResponseBodySize             *int32 `json:"maxResponseBodySize,omitempty"`             // Maximum response body size in bytes
	MonitorExecutionTimeout         *int32 `json:"monitorExecutionTimeout,omitempty"`         // Monitor execution timeout in ms
	RequestTimeout                  *int32 `json:"requestTimeout,omitempty"`                  // Request timeout in ms
	ScriptExecutionTimeout          *int32 `json:"scriptExecutionTimeout,omitempty"`          // Pre- or post-execution script timeout in ms
}

func (me *AdvancedSettings) Schema() map[string]*schema.Schema {
	optionalInt := func(description string) *schema.Schema {
		return &schema.Schema{Type: schema.TypeInt, Description: description, Optional: true}
	}
	return map[string]*schema.Schema{
		"connect_timeout":                       optionalInt("Connect timeout per request in ms"),
		"dns_query_timeout":                     optionalInt("DNS query timeout in ms"),
		"max_custom_script_size":                optionalInt("Maximum size of each pre- or post-execution script in bytes"),
		"max_header_size":                       optionalInt("Maximum size of each request header in bytes"),
		"max_request_body_size":                 optionalInt("Maximum request body size in bytes"),
		"max_response_body_read_by_script_size": optionalInt("Maximum size of the response body read by the post-execution script in bytes"),
		"max_response_body_size":                optionalInt("Maximum response body size in bytes"),
		"monitor_execution_timeout":             optionalInt("Monitor execution timeout in ms"),
		"request_timeout":                       optionalInt("Request timeout in ms"),
		"script_execution_timeout":              optionalInt("Pre- or post-execution script timeout in ms"),
	}
}

func (me *AdvancedSettings) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"connect_timeout":                       me.ConnectTimeout,
		"dns_query_timeout":                     me.DNSQueryTimeout,
		"max_custom_script_size":                me.MaxCustomScriptSize,
		"max_header_size":                       me.MaxHeaderSize,
		"max_request_body_size":                 me.MaxRequestBodySize,
		"max_response_body_read_by_script_size": me.MaxResponseBodyReadByScriptSize,
		"max_response_body_size":                me.MaxResponseBodySize,
		"monitor_execution_timeout":             me.MonitorExecutionTimeout,
		"request_timeout":                       me.RequestTimeout,
		"script_execution_timeout":              me.ScriptExecutionTimeout,
	})
}

func (me *AdvancedSettings) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"connect_timeout":                       &me.ConnectTimeout,
		"dns_query_timeout":                     &me.DNSQueryTimeout,
		"max_custom_script_size":                &me.MaxCustomScriptSize,
		"max_header_size":                       &me.MaxHeaderSize,
		"max_request_body_size":                 &me.MaxRequestBodySize,
		"max_response_body_read_by_script_size": &me.MaxResponseBodyReadByScriptSize,
		"max_response_body_size":                &me.MaxResponseBodySize,
		"monitor_execution_timeout":             &me.MonitorExecutionTimeout,
		"request_timeout":                       &me.RequestTimeout,
		"script_execution_timeout":              &me.ScriptExecutionTimeout,
	})
}
