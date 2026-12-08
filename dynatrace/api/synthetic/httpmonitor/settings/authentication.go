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
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// Authentication is the authentication of a step. The secrets are stored in the credential vault, only their ID is referenced.
type Authentication struct {
	Type        string  `json:"type"`                // Authentication type, possible values `BASIC_AUTHENTICATION`, `NTLM`, `KERBEROS`
	Credentials string  `json:"credentials"`         // Credential vault identifier
	KdcIP       *string `json:"kdcIp,omitempty"`     // KDC IP, only for `KERBEROS`
	RealmName   *string `json:"realmName,omitempty"` // Realm name, only for `KERBEROS`
}

func (me *Authentication) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"type": {
			Type:             schema.TypeString,
			Description:      "Authentication type, possible values `BASIC_AUTHENTICATION`, `NTLM`, `KERBEROS`",
			Required:         true,
			ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{"BASIC_AUTHENTICATION", "NTLM", "KERBEROS"}, false)),
		},
		"credentials": {
			Type:        schema.TypeString,
			Description: "Credential vault identifier",
			Required:    true,
		},
		"kdc_ip": {
			Type:        schema.TypeString,
			Description: "KDC IP, only applicable for the type `KERBEROS`",
			Optional:    true,
		},
		"realm_name": {
			Type:        schema.TypeString,
			Description: "Realm name, only applicable for the type `KERBEROS`",
			Optional:    true,
		},
	}
}

func (me *Authentication) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"type":        me.Type,
		"credentials": me.Credentials,
		"kdc_ip":      me.KdcIP,
		"realm_name":  me.RealmName,
	})
}

func (me *Authentication) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"type":        &me.Type,
		"credentials": &me.Credentials,
		"kdc_ip":      &me.KdcIP,
		"realm_name":  &me.RealmName,
	})
}
