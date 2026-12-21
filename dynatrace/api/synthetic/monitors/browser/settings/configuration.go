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

type Configuration struct {
	BlockedRequests          []string               `json:"blockedRequests,omitempty"`          // Requests matching these patterns are blocked during the execution of the monitor
	BrowserPermissions       *BrowserPermissions    `json:"browserPermissions,omitempty"`       // Permissions settings for the browser
	BypassCSP                bool                   `json:"bypassCSP"`                          // Bypass the Content Security Policy for monitored pages
	ChromiumStartupFlags     *ChromiumStartupFlags  `json:"chromiumStartupFlags,omitempty"`     // Chromium startup flags
	ClientCertificates       ClientCertificates     `json:"clientCertificates,omitempty"`       // Client certificates
	Cookies                  common.Cookies         `json:"cookies,omitempty"`                  // Cookies
	Device                   *Device                `json:"device"`                             // Test device
	Enablement               *Enablement            `json:"enablement,omitempty"`               // Enablement settings for 3rd gen
	ExperimentalProperties   ExperimentalProperties `json:"experimentalProperties,omitempty"`   // Experimental properties
	FilteredRequests         *FilteredRequests      `json:"filteredRequests,omitempty"`         // Filtered requests
	IgnoredErrorCodes        *IgnoredErrorCodes     `json:"ignoredErrorCodes,omitempty"`        // Ignored error codes
	JavaScriptSettings       *JavaScriptSettings    `json:"javaScriptSettings,omitempty"`       // JavaScript agent settings
	MonitorCrossOriginFrames *bool                  `json:"monitorCrossOriginFrames,omitempty"` // Capture performance metrics for pages loaded in cross origin frames
	MonitorFrames            bool                   `json:"monitorFrames"`                      // Capture performance metrics for pages loaded in frames
	NetworkThrottling        *NetworkThrottling     `json:"networkThrottling,omitempty"`        // Network throttling
	Proxy                    *Proxy                 `json:"proxy,omitempty"`                    // Proxy
	RequestHeaderOptions     *RequestHeaderOptions  `json:"requestHeaderOptions,omitempty"`     // Header options
	TrustedEvents            *bool                  `json:"trustedEvents,omitempty"`            // Trusted events
	UseIESupportedAgent      bool                   `json:"useIESupportedAgent"`                // Use the agent which supports Internet Explorer
	UserAgent                *string                `json:"userAgent,omitempty"`                // User agent
}

func (me *Configuration) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"blocked_requests": {
			Type:        schema.TypeSet,
			Description: "All requests matching the specified patterns are blocked during the execution of the monitor. Up to 500 patterns",
			Optional:    true,
			MaxItems:    500,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"browser_permissions": {
			Type:        schema.TypeList,
			Description: "Permissions settings for the browser",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(BrowserPermissions).Schema()},
		},
		"bypass_csp": {
			Type:        schema.TypeBool,
			Description: "Bypass the Content Security Policy for monitored pages",
			Optional:    true,
			Default:     false,
		},
		"chromium_startup_flags": {
			Type:        schema.TypeList,
			Description: "Chromium startup flags",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(ChromiumStartupFlags).Schema()},
		},
		"client_certificates": {
			Type:        schema.TypeList,
			Description: "Client certificates",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(ClientCertificates).Schema()},
		},
		"cookies": {
			Type:        schema.TypeList,
			Description: "Cookies",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.Cookies).Schema()},
		},
		"device": {
			Type:        schema.TypeList,
			Description: "Test device",
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Device).Schema()},
		},
		"enablement": {
			Type:        schema.TypeList,
			Description: "Enablement settings for 3rd gen",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Enablement).Schema()},
		},
		"experimental_properties": {
			Type:        schema.TypeList,
			Description: "Experimental properties. The API always adds `report3rdGenData` with the value `true`, which is omitted here",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(ExperimentalProperties).Schema()},
		},
		"filtered_requests": {
			Type:        schema.TypeList,
			Description: "Filtered requests",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(FilteredRequests).Schema()},
		},
		"ignored_error_codes": {
			Type:        schema.TypeList,
			Description: "Ignored error codes",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(IgnoredErrorCodes).Schema()},
		},
		"java_script_settings": {
			Type:        schema.TypeList,
			Description: "JavaScript agent settings",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(JavaScriptSettings).Schema()},
		},
		"monitor_cross_origin_frames": {
			Type:        schema.TypeBool,
			Description: "Capture performance metrics for pages loaded in cross origin frames. Falls back to `monitor_frames` if not set",
			Optional:    true,
			Computed:    true,
		},
		"monitor_frames": {
			Type:        schema.TypeBool,
			Description: "Capture performance metrics for pages loaded in frames",
			Optional:    true,
			Default:     true,
		},
		"network_throttling": {
			Type:        schema.TypeList,
			Description: "Network throttling",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(NetworkThrottling).Schema()},
		},
		"proxy": {
			Type:        schema.TypeList,
			Description: "Proxy",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Proxy).Schema()},
		},
		"request_header_options": {
			Type:        schema.TypeList,
			Description: "Header options",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(RequestHeaderOptions).Schema()},
		},
		"trusted_events": {
			Type:        schema.TypeBool,
			Description: "If `true`, events are dispatched as trusted events",
			Optional:    true,
			Computed:    true,
		},
		"use_ie_supported_agent": {
			Type:        schema.TypeBool,
			Description: "Use the agent which supports Internet Explorer",
			Optional:    true,
			Default:     false,
		},
		"user_agent": {
			Type:        schema.TypeString,
			Description: "User agent",
			Optional:    true,
		},
	}
}

func (me *Configuration) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"blocked_requests":            me.BlockedRequests,
		"browser_permissions":         me.BrowserPermissions,
		"bypass_csp":                  me.BypassCSP,
		"chromium_startup_flags":      me.ChromiumStartupFlags,
		"client_certificates":         me.ClientCertificates,
		"cookies":                     me.Cookies,
		"device":                      me.Device,
		"enablement":                  me.Enablement,
		"experimental_properties":     me.ExperimentalProperties.withoutAPIAdded(),
		"filtered_requests":           me.FilteredRequests,
		"ignored_error_codes":         me.IgnoredErrorCodes,
		"java_script_settings":        me.JavaScriptSettings,
		"monitor_cross_origin_frames": me.MonitorCrossOriginFrames,
		"monitor_frames":              me.MonitorFrames,
		"network_throttling":          me.NetworkThrottling,
		"proxy":                       me.Proxy,
		"request_header_options":      me.RequestHeaderOptions,
		"trusted_events":              me.TrustedEvents,
		"use_ie_supported_agent":      me.UseIESupportedAgent,
		"user_agent":                  me.UserAgent,
	})
}

func (me *Configuration) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"blocked_requests":            &me.BlockedRequests,
		"browser_permissions":         &me.BrowserPermissions,
		"bypass_csp":                  &me.BypassCSP,
		"chromium_startup_flags":      &me.ChromiumStartupFlags,
		"client_certificates":         &me.ClientCertificates,
		"cookies":                     &me.Cookies,
		"device":                      &me.Device,
		"enablement":                  &me.Enablement,
		"experimental_properties":     &me.ExperimentalProperties,
		"filtered_requests":           &me.FilteredRequests,
		"ignored_error_codes":         &me.IgnoredErrorCodes,
		"java_script_settings":        &me.JavaScriptSettings,
		"monitor_cross_origin_frames": &me.MonitorCrossOriginFrames,
		"monitor_frames":              &me.MonitorFrames,
		"network_throttling":          &me.NetworkThrottling,
		"proxy":                       &me.Proxy,
		"request_header_options":      &me.RequestHeaderOptions,
		"trusted_events":              &me.TrustedEvents,
		"use_ie_supported_agent":      &me.UseIESupportedAgent,
		"user_agent":                  &me.UserAgent,
	})
}
