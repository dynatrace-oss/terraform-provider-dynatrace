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

type Authentication struct {
	Credentials string             `json:"credentials"`         // Credential vault identifier
	KDCIP       *string            `json:"kdcIp,omitempty"`     // KDC IP in case KERBEROS auth type is selected
	RealmName   *string            `json:"realmName,omitempty"` // Realm name in case KERBEROS type is selected
	Type        AuthenticationType `json:"type"`                // Authentication type
}

func (me *Authentication) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"credentials": {
			Type:        schema.TypeString,
			Description: "Credential vault identifier",
			Required:    true,
		},
		"kdc_ip": {
			Type:        schema.TypeString,
			Description: "KDC IP in case `KERBEROS` authentication type is selected",
			Optional:    true,
		},
		"realm_name": {
			Type:        schema.TypeString,
			Description: "Realm name in case `KERBEROS` authentication type is selected",
			Optional:    true,
		},
		"type": {
			Type:        schema.TypeString,
			Description: "Authentication type. Possible values are `BASIC_AUTHENTICATION`, `NTLM`, and `KERBEROS`",
			Required:    true,
		},
	}
}

func (me *Authentication) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"credentials": me.Credentials,
		"kdc_ip":      me.KDCIP,
		"realm_name":  me.RealmName,
		"type":        me.Type,
	})
}

func (me *Authentication) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"credentials": &me.Credentials,
		"kdc_ip":      &me.KDCIP,
		"realm_name":  &me.RealmName,
		"type":        &me.Type,
	})
}

type StepConfiguration struct {
	AcceptAnyCertificate                bool           `json:"acceptAnyCertificate"`                          // If true, any certificate is accepted
	ClientCertificateID                 *string        `json:"clientCertificateId,omitempty"`                 // Identifier of the stored client certificate
	DoNotPersistSensitiveData           bool           `json:"doNotPersistSensitiveData"`                     // If true, the data of the step isn't stored and displayed
	FollowRedirects                     bool           `json:"followRedirects"`                               // If true, redirects are followed
	Headers                             common.Headers `json:"headers,omitempty"`                             // The headers of the request
	SSLCertificateExpirationDaysToAlert *int32         `json:"sslCertificateExpirationDaysToAlert,omitempty"` // Number of days before the SSL certificate expires to alert
}

func (me *StepConfiguration) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"accept_any_certificate": {
			Type:        schema.TypeBool,
			Description: "If `true`, any certificate is accepted",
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
			Description: "If `true`, the data of the step isn't stored and displayed",
			Optional:    true,
			Default:     false,
		},
		"follow_redirects": {
			Type:        schema.TypeBool,
			Description: "If `true`, redirects are followed",
			Optional:    true,
			Default:     false,
		},
		"headers": {
			Type:        schema.TypeList,
			Description: "The headers of the request",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(common.Headers).Schema()},
		},
		"ssl_certificate_expiration_days_to_alert": {
			Type:        schema.TypeInt,
			Description: "Number of days before the SSL certificate expires to alert",
			Optional:    true,
		},
	}
}

func (me *StepConfiguration) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"accept_any_certificate":                   me.AcceptAnyCertificate,
		"client_certificate_id":                    me.ClientCertificateID,
		"do_not_persist_sensitive_data":            me.DoNotPersistSensitiveData,
		"follow_redirects":                         me.FollowRedirects,
		"headers":                                  me.Headers,
		"ssl_certificate_expiration_days_to_alert": me.SSLCertificateExpirationDaysToAlert,
	})
}

func (me *StepConfiguration) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"accept_any_certificate":                   &me.AcceptAnyCertificate,
		"client_certificate_id":                    &me.ClientCertificateID,
		"do_not_persist_sensitive_data":            &me.DoNotPersistSensitiveData,
		"follow_redirects":                         &me.FollowRedirects,
		"headers":                                  &me.Headers,
		"ssl_certificate_expiration_days_to_alert": &me.SSLCertificateExpirationDaysToAlert,
	})
}
