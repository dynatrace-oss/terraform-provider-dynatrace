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
	"fmt"
	"strconv"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

type BrowserPermissions struct {
	Camera        bool `json:"camera"`        // Camera permission
	Location      bool `json:"location"`      // Location permission
	Microphone    bool `json:"microphone"`    // Microphone permission
	Notifications bool `json:"notifications"` // Notifications permission
}

func (me *BrowserPermissions) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"camera": {
			Type:        schema.TypeBool,
			Description: "Camera permission",
			Optional:    true,
			Default:     false,
		},
		"location": {
			Type:        schema.TypeBool,
			Description: "Location permission",
			Optional:    true,
			Default:     false,
		},
		"microphone": {
			Type:        schema.TypeBool,
			Description: "Microphone permission",
			Optional:    true,
			Default:     false,
		},
		"notifications": {
			Type:        schema.TypeBool,
			Description: "Notifications permission",
			Optional:    true,
			Default:     false,
		},
	}
}

func (me *BrowserPermissions) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"camera":        me.Camera,
		"location":      me.Location,
		"microphone":    me.Microphone,
		"notifications": me.Notifications,
	})
}

func (me *BrowserPermissions) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"camera":        &me.Camera,
		"location":      &me.Location,
		"microphone":    &me.Microphone,
		"notifications": &me.Notifications,
	})
}

type ChromiumStartupFlags struct {
	AutoplayPolicy             *string         `json:"autoplay-policy,omitempty"`               // autoplay-policy type
	DisableFeatures            map[string]bool `json:"disable-features,omitempty"`              // disable-features map
	DisableSiteIsolationTrials *bool           `json:"disable-site-isolation-trials,omitempty"` // disable-site-isolation-trials flag
	DisableWebSecurity         bool            `json:"disable-web-security"`                    // disable-web-security flag
	HostResolverRules          *string         `json:"host-resolver-rules,omitempty"`           // host-resolver-rules
	IgnoreCertificateErrors    *bool           `json:"ignore-certificate-errors,omitempty"`     // ignore-certificate-errors flag
	SSLVersionMax              *string         `json:"ssl-version-max,omitempty"`               // ssl-version-max
	SSLVersionMin              *string         `json:"ssl-version-min,omitempty"`               // ssl-version-min
	TestType                   *bool           `json:"test-type,omitempty"`                     // test-type flag
}

func (me *ChromiumStartupFlags) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"autoplay_policy": {
			Type:        schema.TypeString,
			Description: "The `autoplay-policy` flag. Possible values are `no-user-gesture-required` and `document-user-activation-required`",
			Optional:    true,
		},
		"disable_features": {
			Type:        schema.TypeMap,
			Description: "The `disable-features` flag as a map of feature names to `true` or `false`",
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"disable_site_isolation_trials": {
			Type:        schema.TypeBool,
			Description: "The `disable-site-isolation-trials` flag",
			Optional:    true,
		},
		"disable_web_security": {
			Type:        schema.TypeBool,
			Description: "The `disable-web-security` flag",
			Optional:    true,
			Default:     false,
		},
		"host_resolver_rules": {
			Type:        schema.TypeString,
			Description: "The `host-resolver-rules` flag",
			Optional:    true,
		},
		"ignore_certificate_errors": {
			Type:        schema.TypeBool,
			Description: "The `ignore-certificate-errors` flag",
			Optional:    true,
		},
		"ssl_version_max": {
			Type:        schema.TypeString,
			Description: "The `ssl-version-max` flag",
			Optional:    true,
		},
		"ssl_version_min": {
			Type:        schema.TypeString,
			Description: "The `ssl-version-min` flag",
			Optional:    true,
		},
		"test_type": {
			Type:        schema.TypeBool,
			Description: "The `test-type` flag",
			Optional:    true,
		},
	}
}

func (me *ChromiumStartupFlags) MarshalHCL(properties hcl.Properties) error {
	var disableFeatures map[string]string
	if len(me.DisableFeatures) > 0 {
		disableFeatures = make(map[string]string, len(me.DisableFeatures))
		for feature, disabled := range me.DisableFeatures {
			disableFeatures[feature] = strconv.FormatBool(disabled)
		}
	}
	return properties.EncodeAll(map[string]any{
		"autoplay_policy":               me.AutoplayPolicy,
		"disable_features":              disableFeatures,
		"disable_site_isolation_trials": me.DisableSiteIsolationTrials,
		"disable_web_security":          me.DisableWebSecurity,
		"host_resolver_rules":           me.HostResolverRules,
		"ignore_certificate_errors":     me.IgnoreCertificateErrors,
		"ssl_version_max":               me.SSLVersionMax,
		"ssl_version_min":               me.SSLVersionMin,
		"test_type":                     me.TestType,
	})
}

func (me *ChromiumStartupFlags) UnmarshalHCL(decoder hcl.Decoder) error {
	common.DecodeOptionalBool(decoder, "disable_site_isolation_trials", &me.DisableSiteIsolationTrials)
	common.DecodeOptionalBool(decoder, "ignore_certificate_errors", &me.IgnoreCertificateErrors)
	common.DecodeOptionalBool(decoder, "test_type", &me.TestType)
	var disableFeatures map[string]string
	if err := decoder.DecodeAll(map[string]any{
		"autoplay_policy":      &me.AutoplayPolicy,
		"disable_features":     &disableFeatures,
		"disable_web_security": &me.DisableWebSecurity,
		"host_resolver_rules":  &me.HostResolverRules,
		"ssl_version_max":      &me.SSLVersionMax,
		"ssl_version_min":      &me.SSLVersionMin,
	}); err != nil {
		return err
	}
	for feature, value := range disableFeatures {
		disabled, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("'disable_features' entry '%s' must be 'true' or 'false': %w", feature, err)
		}
		if me.DisableFeatures == nil {
			me.DisableFeatures = map[string]bool{}
		}
		me.DisableFeatures[feature] = disabled
	}
	return nil
}

type ClientCertificates []*ClientCertificate

func (me *ClientCertificates) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"client_certificate": {
			Type:        schema.TypeSet,
			Description: "A client certificate",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(ClientCertificate).Schema()},
		},
	}
}

func (me ClientCertificates) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("client_certificate", me)
}

func (me *ClientCertificates) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("client_certificate", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, ClientCertificate{})
	return nil
}

type ClientCertificate struct {
	CredentialID string `json:"credentialId"` // Credential vault identifier of the certificate
	Domain       string `json:"domain"`       // Domain the certificate is applied to
}

func (me *ClientCertificate) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"credential_id": {
			Type:        schema.TypeString,
			Description: "Credential vault identifier of the certificate",
			Required:    true,
		},
		"domain": {
			Type:        schema.TypeString,
			Description: "Domain the certificate is applied to",
			Required:    true,
		},
	}
}

func (me ClientCertificate) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"credential_id": me.CredentialID,
		"domain":        me.Domain,
	})
}

func (me *ClientCertificate) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"credential_id": &me.CredentialID,
		"domain":        &me.Domain,
	})
}

type Device struct {
	Height       int32  `json:"height"`       // Device height in px
	Mobile       bool   `json:"mobile"`       // Device is mobile
	Name         string `json:"name"`         // Device name
	TouchEnabled bool   `json:"touchEnabled"` // Device is touch enabled
	Width        int32  `json:"width"`        // Device width in px
}

func (me *Device) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"height": {
			Type:         schema.TypeInt,
			Description:  "Device height in px",
			Required:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		"mobile": {
			Type:        schema.TypeBool,
			Description: "Device is mobile",
			Optional:    true,
			Default:     false,
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Device name",
			Required:    true,
		},
		"touch_enabled": {
			Type:        schema.TypeBool,
			Description: "Device is touch enabled",
			Optional:    true,
			Default:     false,
		},
		"width": {
			Type:         schema.TypeInt,
			Description:  "Device width in px",
			Required:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
	}
}

func (me *Device) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"height":        me.Height,
		"mobile":        me.Mobile,
		"name":          me.Name,
		"touch_enabled": me.TouchEnabled,
		"width":         me.Width,
	})
}

func (me *Device) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"height":        &me.Height,
		"mobile":        &me.Mobile,
		"name":          &me.Name,
		"touch_enabled": &me.TouchEnabled,
		"width":         &me.Width,
	})
}

type Enablement struct {
	EnableOnGrail           bool    `json:"enableOnGrail"`                     // Enable 3rd gen JS agent reporting
	Origin                  *string `json:"origin,omitempty"`                  // Indicates the origin of these settings
	PerformanceMetricSource *string `json:"performanceMetricSource,omitempty"` // Source of the metrics used for performance alerting
}

func (me *Enablement) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"enable_on_grail": {
			Type:        schema.TypeBool,
			Description: "Enable 3rd gen JS agent reporting. Relevant only for Grail-enabled SaaS environments",
			Required:    true,
		},
		"origin": {
			Type:        schema.TypeString,
			Description: "Indicates the origin of these settings. Possible values are `MONITOR`, `TENANT`, `DEFAULT` and `UNKNOWN`",
			Optional:    true,
			Computed:    true,
		},
		"performance_metric_source": {
			Type:        schema.TypeString,
			Description: "Source of the metrics used for performance alerting of the browser monitor. Possible values are `CLASSIC` and `THE_LATEST_DYNATRACE`. `THE_LATEST_DYNATRACE` requires 3rd gen JS agent reporting",
			Optional:    true,
			Computed:    true,
		},
	}
}

func (me *Enablement) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"enable_on_grail":           me.EnableOnGrail,
		"origin":                    me.Origin,
		"performance_metric_source": me.PerformanceMetricSource,
	})
}

func (me *Enablement) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"enable_on_grail":           &me.EnableOnGrail,
		"origin":                    &me.Origin,
		"performance_metric_source": &me.PerformanceMetricSource,
	})
}

type ExperimentalProperties []*ExperimentalProperty

func (me *ExperimentalProperties) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"property": {
			Type:        schema.TypeSet,
			Description: "An experimental property",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(ExperimentalProperty).Schema()},
		},
	}
}

const apiAddedExperimentalProperty = "report3rdGenData"

func (me ExperimentalProperties) withoutAPIAdded() ExperimentalProperties {
	var result ExperimentalProperties
	for _, property := range me {
		if property.Name == apiAddedExperimentalProperty && property.Value == "true" {
			continue
		}
		result = append(result, property)
	}
	return result
}

func (me ExperimentalProperties) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("property", me)
}

func (me *ExperimentalProperties) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("property", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, ExperimentalProperty{})
	return nil
}

type ExperimentalProperty struct {
	Name  string `json:"name"`  // Property name
	Value string `json:"value"` // Property value
}

func (me *ExperimentalProperty) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type:        schema.TypeString,
			Description: "Property name",
			Required:    true,
		},
		"value": {
			Type:        schema.TypeString,
			Description: "Property value",
			Required:    true,
		},
	}
}

func (me ExperimentalProperty) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"name":  me.Name,
		"value": me.Value,
	})
}

func (me *ExperimentalProperty) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"name":  &me.Name,
		"value": &me.Value,
	})
}

type FilteredRequests struct {
	Mode     string         `json:"mode"`     // Filter mode for filtered requests
	Requests RequestFilters `json:"requests"` // Requests to be filtered
}

func (me *FilteredRequests) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"mode": {
			Type:        schema.TypeString,
			Description: "Filter mode for filtered requests. Possible values are `BLOCK` and `ALLOW`",
			Required:    true,
		},
		"requests": {
			Type:        schema.TypeList,
			Description: "Requests to be filtered",
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(RequestFilters).Schema()},
		},
	}
}

func (me *FilteredRequests) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"mode":     me.Mode,
		"requests": me.Requests,
	})
}

func (me *FilteredRequests) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"mode":     &me.Mode,
		"requests": &me.Requests,
	})
}

type RequestFilters []*RequestFilter

func (me *RequestFilters) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"request": {
			Type:        schema.TypeSet,
			Description: "A request filter",
			Required:    true,
			MinItems:    1,
			Elem:        &schema.Resource{Schema: new(RequestFilter).Schema()},
		},
	}
}

func (me RequestFilters) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeSlice("request", me)
}

func (me *RequestFilters) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeSlice("request", me); err != nil {
		return err
	}
	*me = hcl.FilterEmpty(*me, RequestFilter{})
	return nil
}

type RequestFilter struct {
	MatchingPattern string `json:"matchingPattern"` // Pattern of the requests the filter is applied to
	Type            string `json:"type"`            // Filter type
}

func (me *RequestFilter) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"matching_pattern": {
			Type:        schema.TypeString,
			Description: "Pattern of the requests the filter is applied to",
			Required:    true,
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Filter type. Possible values are `STARTS_WITH`, `ENDS_WITH`, `CONTAINS`, `EQUALS`, and `REGEX`",
			Required:    true,
		},
	}
}

func (me RequestFilter) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"matching_pattern": me.MatchingPattern,
		"type":             me.Type,
	})
}

func (me *RequestFilter) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"matching_pattern": &me.MatchingPattern,
		"type":             &me.Type,
	})
}

type IgnoredErrorCodes struct {
	MatchingDocumentRequests *string `json:"matchingDocumentRequests,omitempty"` // Ignoring status codes is applied to requests matching this pattern
	StatusCodes              *string `json:"statusCodes,omitempty"`              // Status codes to be ignored
}

func (me *IgnoredErrorCodes) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"matching_document_requests": {
			Type:        schema.TypeString,
			Description: "Ignoring status codes is applied to requests matching this pattern",
			Optional:    true,
		},
		"status_codes": {
			Type:        schema.TypeString,
			Description: "Status codes to be ignored",
			Optional:    true,
		},
	}
}

func (me *IgnoredErrorCodes) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"matching_document_requests": me.MatchingDocumentRequests,
		"status_codes":               me.StatusCodes,
	})
}

func (me *IgnoredErrorCodes) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"matching_document_requests": &me.MatchingDocumentRequests,
		"status_codes":               &me.StatusCodes,
	})
}

type NetworkThrottling struct {
	Download *int32  `json:"download,omitempty"` // Download throughput
	Latency  *int32  `json:"latency,omitempty"`  // Latency
	Name     *string `json:"name,omitempty"`     // Predefined network type
	Upload   *int32  `json:"upload,omitempty"`   // Upload throughput
}

func (me *NetworkThrottling) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"download": {
			Type:         schema.TypeInt,
			Description:  "Download throughput. Defaults to `-1` (no throttling)",
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtMost(100000000),
		},
		"latency": {
			Type:         schema.TypeInt,
			Description:  "Latency. Defaults to `0`",
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtMost(1000),
		},
		"name": {
			Type:        schema.TypeString,
			Description: "Predefined network type",
			Optional:    true,
			Computed:    true,
		},
		"upload": {
			Type:         schema.TypeInt,
			Description:  "Upload throughput. Defaults to `-1` (no throttling)",
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtMost(50000000),
		},
	}
}

func (me *NetworkThrottling) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"download": me.Download,
		"latency":  me.Latency,
		"name":     me.Name,
		"upload":   me.Upload,
	})
}

func (me *NetworkThrottling) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"download": &me.Download,
		"latency":  &me.Latency,
		"name":     &me.Name,
		"upload":   &me.Upload,
	})
}

type Proxy struct {
	PacURL string `json:"pacUrl"` // URL of the Proxy Auto-Configuration (PAC) file
}

func (me *Proxy) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"pac_url": {
			Type:        schema.TypeString,
			Description: "URL of the Proxy Auto-Configuration (PAC) file",
			Required:    true,
		},
	}
}

func (me *Proxy) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"pac_url": me.PacURL,
	})
}

func (me *Proxy) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"pac_url": &me.PacURL,
	})
}

type RequestHeaderOptions struct {
	MatchingPatterns []string       `json:"matchingPatterns"` // Apply the headers to requests matching these patterns
	RequestHeaders   common.Headers `json:"requestHeaders"`   // Request headers
}

func (me *RequestHeaderOptions) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"matching_patterns": {
			Type:        schema.TypeSet,
			Description: "Apply the headers to requests matching these patterns. Up to 500 patterns",
			Required:    true,
			MaxItems:    500,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"request_headers": {
			Type:        schema.TypeList,
			Description: "Request headers",
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.Headers).Schema()},
		},
	}
}

func (me *RequestHeaderOptions) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"matching_patterns": me.MatchingPatterns,
		"request_headers":   me.RequestHeaders,
	})
}

func (me *RequestHeaderOptions) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"matching_patterns": &me.MatchingPatterns,
		"request_headers":   &me.RequestHeaders,
	})
}
