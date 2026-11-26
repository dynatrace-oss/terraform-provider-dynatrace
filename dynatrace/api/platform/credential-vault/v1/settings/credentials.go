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

package vault

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/platform/credential-vault/v1/settings/externalvault"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/export/sensitive"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Credentials struct {
	Name                     string                `json:"name"`                               // The name of the credentials set.
	Description              *string               `json:"description,omitempty"`              // A short description of the credentials set..
	OwnerAccessOnly          bool                  `json:"ownerAccessOnly"`                    // The credentials set is available to every user (`false`) or to owner only (`true`).
	Scopes                   []Scope               `json:"scopes,omitempty"`                   // The set of scopes of the credentials set.
	Type                     CredentialsType       `json:"type"`                               // Defines the actual set of fields depending on the value. See one of the following objects: \n\n* `CERTIFICATE` -> CertificateCredentials \n* `PUBLIC_CERTIFICATE` -> PublicCertificateCredentials \n* `USERNAME_PASSWORD` -> UserPasswordCredentials \n* `TOKEN` -> TokenCredentials \n
	Token                    *string               `json:"token,omitempty"`                    // Token in the string format.
	Password                 *string               `json:"password,omitempty"`                 // The password of the credential (Base64 encoded).
	Username                 *string               `json:"user,omitempty"`                     // The username of the credentials set.
	Certificate              *string               `json:"certificate,omitempty"`              // The certificate in the string (Base64) format.
	CertificateFormat        *CertificateFormat    `json:"certificateFormat,omitempty"`        // The certificate format.
	ExternalVault            *externalvault.Config `json:"externalVault,omitempty"`            // Configuration for external vault synchronization
	AllowContextlessRequests *bool                 `json:"allowContextlessRequests,omitempty"` // Allow ad-hoc functions to access the credential details (requires the APP_ENGINE scope).
	AllowedEntities          AllowedEntities       `json:"allowedEntities,omitempty"`          // The set of entities allowed to use the credential.
	Owner                    string                `json:"owner,omitempty"`                    // The owner of the credential, assigned by the API.
}

func (me *Credentials) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type:        schema.TypeString,
			Description: "The name of the credentials set",
			Required:    true,
		},
		"description": {
			Type:        schema.TypeString,
			Description: "A short description of the credentials set",
			Optional:    true,
		},
		"owner_access_only": {
			Type:        schema.TypeBool,
			Description: "The credentials set is available to every user (`false`) or to owner only (`true`)",
			Optional:    true,
		},
		"public": {
			Type:          schema.TypeBool,
			Description:   "For certificate authentication specifies whether it's public certificate auth (`true`) or not (`false`).",
			ConflictsWith: []string{"username", "token"},
			Optional:      true,
		},
		"scopes": {
			Type:        schema.TypeSet,
			Description: "The set of scopes of the credentials set. Possible values are `APP_ENGINE`, `EXTENSION`, `EXTENSION_AUTHENTICATION` and `SYNTHETIC`",
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"token": {
			Type:          schema.TypeString,
			Description:   "Token in the string format. Specifying a token implies `Token Authentication`.",
			ConflictsWith: []string{"username", "password", "certificate", "format", "public"},
			Sensitive:     true,
			Optional:      true,
		},
		"username": {
			Type:          schema.TypeString,
			Description:   "The username of the credentials set.",
			ConflictsWith: []string{"token", "public", "certificate"},
			RequiredWith:  []string{"password"},
			Sensitive:     true,
			Optional:      true,
		},
		"password": {
			Type:          schema.TypeString,
			Description:   "The password of the credential. Note: Terraform treats an empty string for a value as if the attribute was absent. If you want to set an empty password, use the value `--empty--`.",
			ConflictsWith: []string{"token"},
			Sensitive:     true,
			Optional:      true,
		},
		"certificate": {
			Type:          schema.TypeString,
			Description:   "The certificate in the string format.",
			ConflictsWith: []string{"token", "username"},
			RequiredWith:  []string{"format"},
			Sensitive:     true,
			Optional:      true,
		},
		"format": {
			Type:          schema.TypeString,
			Description:   "The certificate format. Possible values are `PEM`, `PKCS12` and `UNKNOWN`.",
			ConflictsWith: []string{"token", "username"},
			RequiredWith:  []string{"certificate"},
			Sensitive:     true,
			Optional:      true,
		},
		"external": {
			Type:        schema.TypeList,
			Description: "External Vault Configuration",
			Optional:    true,
			MaxItems:    1,
			Elem:        &schema.Resource{Schema: new(externalvault.Config).Schema()},
		},
		"allow_contextless_requests": {
			Type:        schema.TypeBool,
			Description: "Allow ad-hoc functions to access the credential details (requires the APP_ENGINE scope).",
			Optional:    true,
		},
		"allowed_entities": {
			Type:        schema.TypeList,
			Description: "The set of entities allowed to use the credential.",
			Optional:    true,
			Elem:        &schema.Resource{Schema: new(AllowedEntities).Schema()},
			MinItems:    1,
			MaxItems:    1,
		},
		"owner": {
			Type:        schema.TypeString,
			Description: "The owner of the credential",
			Computed:    true,
		},
	}
}

func (me *Credentials) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"name":                       me.Name,
		"description":                me.Description,
		"owner_access_only":          me.OwnerAccessOnly,
		"scopes":                     me.Scopes,
		"token":                      sensitive.SecretValue,
		"password":                   sensitive.SecretValue,
		"username":                   sensitive.SecretValue,
		"certificate":                sensitive.SecretValue,
		"format":                     sensitive.SecretValue,
		"external":                   me.ExternalVault,
		"public":                     me.Type == CredentialsTypes.PublicCertificate,
		"allow_contextless_requests": me.AllowContextlessRequests,
		"allowed_entities":           me.AllowedEntities,
		"owner":                      me.Owner,
	})
}

func (me *Credentials) UnmarshalHCL(decoder hcl.Decoder) error {
	me.AllowedEntities = AllowedEntities{}
	if err := decoder.DecodeAll(map[string]any{
		"name":                       &me.Name,
		"description":                &me.Description,
		"owner_access_only":          &me.OwnerAccessOnly,
		"scopes":                     &me.Scopes,
		"token":                      &me.Token,
		"password":                   &me.Password,
		"username":                   &me.Username,
		"certificate":                &me.Certificate,
		"format":                     &me.CertificateFormat,
		"external":                   &me.ExternalVault,
		"allow_contextless_requests": &me.AllowContextlessRequests,
		"allowed_entities":           &me.AllowedEntities,
	}); err != nil {
		return err
	}
	if me.Password != nil && *me.Password == "--empty--" {
		me.Password = new("")
	}

	if me.Username != nil {
		me.Type = CredentialsTypes.UsernamePassword
	} else if me.Token != nil {
		me.Type = CredentialsTypes.Token
	} else if me.Certificate != nil || me.CertificateFormat != nil {
		if me.Password == nil {
			me.Password = new("")
		}
		if value, ok := decoder.GetOk("public"); ok && value.(bool) {
			me.Type = CredentialsTypes.PublicCertificate
		} else {
			me.Type = CredentialsTypes.Certificate
		}
	} else if me.ExternalVault != nil {
		if me.ExternalVault.TokenSecretName != nil {
			me.Type = CredentialsTypes.Token
		} else {
			me.Type = CredentialsTypes.UsernamePassword
		}
	}
	return nil
}

const credsNotProvided = "REST API didn't provide credential data"

func (me *Credentials) FillDemoValues() []string {
	switch me.Type {
	case CredentialsTypes.Certificate, CredentialsTypes.PublicCertificate:
		me.Certificate = new("################")
		me.CertificateFormat = CertificateFormats.Pkcs12.Ref()
		me.Password = new("################")
		return []string{credsNotProvided}
	case CredentialsTypes.Token:
		me.Token = new("################")
		return []string{credsNotProvided}
	case CredentialsTypes.UsernamePassword:
		me.Username = new("################")
		me.Password = new("################")
		return []string{credsNotProvided}
	}
	return nil
}
