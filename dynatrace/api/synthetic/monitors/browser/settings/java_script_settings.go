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

type JavaScriptSettings struct {
	CustomProperties           *string                     `json:"customProperties,omitempty"`           // Custom configuration properties
	ExperimentalValues         bool                        `json:"experimentalValues"`                   // Experimental values support
	FetchRequests              bool                        `json:"fetchRequests"`                        // Capture fetch() requests
	JavaScriptErrors           bool                        `json:"javaScriptErrors"`                     // Monitor JavaScript errors
	JavaScriptFrameworkSupport *JavaScriptFrameworkSupport `json:"javaScriptFrameworkSupport,omitempty"` // JavaScript framework support
	TimedActions               bool                        `json:"timedActions"`                         // Detect actions that trigger XHRs via setTimeout
	TimeoutSettings            *TimeoutSettings            `json:"timeoutSettings,omitempty"`            // Timeout settings
	VisuallyCompleteOptions    *VisuallyCompleteOptions    `json:"visuallyCompleteOptions,omitempty"`    // Visually Complete options
	XMLHTTPRequests            bool                        `json:"xmlHttpRequests"`                      // Capture XML HTTP requests (XHR)
}

func (me *JavaScriptSettings) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"custom_properties": {
			Type:        schema.TypeString,
			Description: "Custom configuration properties",
			Optional:    true,
		},
		"experimental_values": {
			Type:        schema.TypeBool,
			Description: "Experimental values support",
			Optional:    true,
			Default:     false,
		},
		"fetch_requests": {
			Type:        schema.TypeBool,
			Description: "Capture `fetch()` requests",
			Optional:    true,
			Default:     true,
		},
		"java_script_errors": {
			Type:        schema.TypeBool,
			Description: "Monitor JavaScript errors. The `window.onError` handler is used for capturing JavaScript errors",
			Optional:    true,
			Default:     true,
		},
		"java_script_framework_support": {
			Type:        schema.TypeList,
			Description: "JavaScript framework support",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(JavaScriptFrameworkSupport).Schema()},
		},
		"timed_actions": {
			Type:        schema.TypeBool,
			Description: "Within JavaScript frameworks, XHRs are often sent via `setTimeout` methods. Enable this setting to detect actions that trigger such XHRs",
			Optional:    true,
			Default:     true,
		},
		"timeout_settings": {
			Type:        schema.TypeList,
			Description: "Timeout settings",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(TimeoutSettings).Schema()},
		},
		"visually_complete_options": {
			Type:        schema.TypeList,
			Description: "Visually Complete options",
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(VisuallyCompleteOptions).Schema()},
		},
		"xml_http_requests": {
			Type:        schema.TypeBool,
			Description: "Capture XML HTTP requests (XHR)",
			Optional:    true,
			Default:     true,
		},
	}
}

func (me *JavaScriptSettings) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"custom_properties":             me.CustomProperties,
		"experimental_values":           me.ExperimentalValues,
		"fetch_requests":                me.FetchRequests,
		"java_script_errors":            me.JavaScriptErrors,
		"java_script_framework_support": me.JavaScriptFrameworkSupport,
		"timed_actions":                 me.TimedActions,
		"timeout_settings":              me.TimeoutSettings,
		"visually_complete_options":     me.VisuallyCompleteOptions,
		"xml_http_requests":             me.XMLHTTPRequests,
	})
}

func (me *JavaScriptSettings) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"custom_properties":             &me.CustomProperties,
		"experimental_values":           &me.ExperimentalValues,
		"fetch_requests":                &me.FetchRequests,
		"java_script_errors":            &me.JavaScriptErrors,
		"java_script_framework_support": &me.JavaScriptFrameworkSupport,
		"timed_actions":                 &me.TimedActions,
		"timeout_settings":              &me.TimeoutSettings,
		"visually_complete_options":     &me.VisuallyCompleteOptions,
		"xml_http_requests":             &me.XMLHTTPRequests,
	})
}

type JavaScriptFrameworkSupport struct {
	ActiveXObject bool `json:"activeXObject"` // activeXObject support
	Angular       bool `json:"angular"`       // Angular support
	Dojo          bool `json:"dojo"`          // Dojo support
	ExtJS         bool `json:"extJs"`         // extJs support
	Icefaces      bool `json:"icefaces"`      // icefaces support
	JQuery        bool `json:"jQuery"`        // jQuery support
	MooTools      bool `json:"mooTools"`      // mooTools support
	Prototype     bool `json:"prototype"`     // prototype support
}

func (me *JavaScriptFrameworkSupport) Schema() map[string]*schema.Schema {
	flag := func(description string) *schema.Schema {
		return &schema.Schema{
			Type:        schema.TypeBool,
			Description: description,
			Optional:    true,
			Default:     false,
		}
	}
	return map[string]*schema.Schema{
		"active_x_object": flag("activeXObject support"),
		"angular":         flag("Angular support"),
		"dojo":            flag("Dojo support"),
		"ext_js":          flag("extJs support"),
		"icefaces":        flag("icefaces support"),
		"jquery":          flag("jQuery support"),
		"moo_tools":       flag("mooTools support"),
		"prototype":       flag("prototype support"),
	}
}

func (me *JavaScriptFrameworkSupport) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"active_x_object": me.ActiveXObject,
		"angular":         me.Angular,
		"dojo":            me.Dojo,
		"ext_js":          me.ExtJS,
		"icefaces":        me.Icefaces,
		"jquery":          me.JQuery,
		"moo_tools":       me.MooTools,
		"prototype":       me.Prototype,
	})
}

func (me *JavaScriptFrameworkSupport) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"active_x_object": &me.ActiveXObject,
		"angular":         &me.Angular,
		"dojo":            &me.Dojo,
		"ext_js":          &me.ExtJS,
		"icefaces":        &me.Icefaces,
		"jquery":          &me.JQuery,
		"moo_tools":       &me.MooTools,
		"prototype":       &me.Prototype,
	})
}

type TimeoutSettings struct {
	TemporaryActionLimit        int32 `json:"temporaryActionLimit"`        // Cascading setTimeout calls number limit
	TemporaryActionTotalTimeout int32 `json:"temporaryActionTotalTimeout"` // No additional timeout actions are created once this time limit is reached
}

func (me *TimeoutSettings) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"temporary_action_limit": {
			Type:        schema.TypeInt,
			Description: "Cascading `setTimeout` calls number limit",
			Optional:    true,
			Default:     1,
		},
		"temporary_action_total_timeout": {
			Type:        schema.TypeInt,
			Description: "No additional timeout actions are created once this time limit (in ms) is reached. Must be higher than `0`",
			Optional:    true,
			Default:     100,
		},
	}
}

func (me *TimeoutSettings) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"temporary_action_limit":         me.TemporaryActionLimit,
		"temporary_action_total_timeout": me.TemporaryActionTotalTimeout,
	})
}

func (me *TimeoutSettings) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"temporary_action_limit":         &me.TemporaryActionLimit,
		"temporary_action_total_timeout": &me.TemporaryActionTotalTimeout,
	})
}

type VisuallyCompleteOptions struct {
	ExcludedElements   []string `json:"excludedElements,omitempty"` // CSS selectors of mutation nodes to ignore in Visually Complete and Speed Index calculation
	ExcludedURLs       []string `json:"excludedUrls,omitempty"`     // Regular expressions of URLs of images and iFrames to exclude from detection
	ImageSizeThreshold int32    `json:"imageSizeThreshold"`         // Minimum visible area per element (in pixels) to be counted towards Visually Complete and Speed Index
	InactivityTimeout  int32    `json:"inactivityTimeout"`          // Time the module waits for inactivity and no further mutations after the load action
	MutationTimeout    int32    `json:"mutationTimeout"`            // Time the module waits after an XHR or custom action closes to start the calculation
}

func (me *VisuallyCompleteOptions) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"excluded_elements": {
			Type:        schema.TypeSet,
			Description: "Query CSS selectors to specify mutation nodes (elements that change) to ignore in Visually Complete and Speed Index calculation",
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"excluded_urls": {
			Type:        schema.TypeSet,
			Description: "Regular expressions defining URLs of images and iFrames to exclude from detection by the Visually Complete module",
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"image_size_threshold": {
			Type:        schema.TypeInt,
			Description: "Minimum visible area per element (in pixels) for an element to be counted towards Visually Complete and Speed Index",
			Optional:    true,
			Default:     50,
		},
		"inactivity_timeout": {
			Type:        schema.TypeInt,
			Description: "Time (in ms) the Visually Complete module waits for inactivity and no further mutations on the page after the load action",
			Optional:    true,
			Default:     1000,
		},
		"mutation_timeout": {
			Type:        schema.TypeInt,
			Description: "Time (in ms) the Visually Complete module waits after an XHR or custom action closes to start the calculation",
			Optional:    true,
			Default:     50,
		},
	}
}

func (me *VisuallyCompleteOptions) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"excluded_elements":    me.ExcludedElements,
		"excluded_urls":        me.ExcludedURLs,
		"image_size_threshold": me.ImageSizeThreshold,
		"inactivity_timeout":   me.InactivityTimeout,
		"mutation_timeout":     me.MutationTimeout,
	})
}

func (me *VisuallyCompleteOptions) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"excluded_elements":    &me.ExcludedElements,
		"excluded_urls":        &me.ExcludedURLs,
		"image_size_threshold": &me.ImageSizeThreshold,
		"inactivity_timeout":   &me.InactivityTimeout,
		"mutation_timeout":     &me.MutationTimeout,
	})
}
