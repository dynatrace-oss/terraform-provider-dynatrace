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

// Configuration is the configuration of a step.
type Configuration struct {
	AcceptAnyCertificate                bool    `json:"acceptAnyCertificate"`                          // If true, any certificate is accepted
	ClientCertificateID                 *string `json:"clientCertificateId,omitempty"`                 // Identifier of the stored client certificate
	DoNotPersistSensitiveData           bool    `json:"doNotPersistSensitiveData"`                     // If true, the data of the step isn't stored and displayed
	FollowRedirects                     bool    `json:"followRedirects"`                               // If true, redirects are followed
	Headers                             Headers `json:"headers,omitempty"`                             // The headers of the request
	SSLCertificateExpirationDaysToAlert *int32  `json:"sslCertificateExpirationDaysToAlert,omitempty"` // Number of days before the SSL certificate expires to alert
}

func (me *Configuration) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"accept_any_certificate": {
			Type:        schema.TypeBool,
			Description: "If true, any certificate is accepted",
			Optional:    true,
			Default:     true,
		},
		"client_certificate_id": {
			Type:        schema.TypeString,
			Description: "Identifier of the stored client certificate",
			Optional:    true,
		},
		"do_not_persist_sensitive_data": {
			Type:        schema.TypeBool,
			Description: "If true, the data of the step isn't stored and displayed",
			Optional:    true,
			Default:     false,
		},
		"follow_redirects": {
			Type:        schema.TypeBool,
			Description: "If true, redirects are followed",
			Optional:    true,
			Default:     false,
		},
		"headers": {
			Type:        schema.TypeList,
			Description: "The headers of the request",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(Headers).Schema()},
		},
		"ssl_certificate_expiration_days_to_alert": {
			Type:        schema.TypeInt,
			Description: "Number of days before the SSL certificate expires to alert",
			Optional:    true,
		},
	}
}

func (me *Configuration) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"accept_any_certificate":                   me.AcceptAnyCertificate,
		"client_certificate_id":                    me.ClientCertificateID,
		"do_not_persist_sensitive_data":            me.DoNotPersistSensitiveData,
		"follow_redirects":                         me.FollowRedirects,
		"headers":                                  me.Headers,
		"ssl_certificate_expiration_days_to_alert": me.SSLCertificateExpirationDaysToAlert,
	})
}

func (me *Configuration) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"accept_any_certificate":                   &me.AcceptAnyCertificate,
		"client_certificate_id":                    &me.ClientCertificateID,
		"do_not_persist_sensitive_data":            &me.DoNotPersistSensitiveData,
		"follow_redirects":                         &me.FollowRedirects,
		"headers":                                  &me.Headers,
		"ssl_certificate_expiration_days_to_alert": &me.SSLCertificateExpirationDaysToAlert,
	})
}
