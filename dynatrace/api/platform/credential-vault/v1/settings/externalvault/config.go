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

package externalvault

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/export/sensitive"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Config struct {
	SourceAuthMethod                          SourceAuthMethod `json:"sourceAuthMethod"` // Defines the actual set of fields depending on the value. See one of the following objects: \n\n* `HASHICORP_VAULT_APPROLE` -> HashicorpApproleConfig \n* `HASHICORP_VAULT_CERTIFICATE` -> HashicorpCertificateConfig \n* `AZURE_KEY_VAULT_CLIENT_SECRET` -> AzureClientSecretConfig \n
	VaultURL                                  *string          `json:"vaultUrl,omitempty"`
	UsernameSecretName                        *string          `json:"usernameSecretName,omitempty"`
	PasswordSecretName                        *string          `json:"passwordSecretName,omitempty"`
	TokenSecretName                           *string          `json:"tokenSecretName,omitempty"`
	CredentialsUsedForExternalSynchronization []string         `json:"credentialsUsedForExternalSynchronization,omitempty"`

	// HashicorpApproleConfig
	PathtoCredentials *string `json:"pathToCredentials,omitempty"`
	RoleID            *string `json:"roleId,omitempty"`
	SecretID          *string `json:"secretId,omitempty"` // The ID of Credentials within the Credentials Vault holding the secret id
	VaultNameSpace    *string `json:"vaultNamespace,omitempty"`

	// HashicorpCertificateConfig, CyberarkVaultUsernamePassword and CyberarkVaultAllowedLocation
	Certificate *string `json:"certificate,omitempty"` // The ID of Credentials within the Credentials Vault holding the certificate

	// AzureClientSecret
	TenantID     *string `json:"tenantId,omitempty"`     // Tenant (directory) ID of Azure application in Azure Active Directory which has permission to access secrets in Azure Key Vault
	ClientID     *string `json:"clientId,omitempty"`     // Client (application) ID of Azure application in Azure Active Directory which has permission to access secrets in Azure Key Vault
	ClientSecret *string `json:"clientSecret,omitempty"` // Client secret generated for Azure application in Azure Active Directory used for proving identity when requesting a token used later for accessing secrets in Azure Key Vault

	//CyberarkVaultUsernamePassword
	UsernamePasswordForCPM *string `json:"usernamePasswordForCPM,omitempty"` // No documentation available

	// CyberarkVaultAllowedLocation and CyberarkVaultUsernamePassword
	ApplicationID                *string `json:"applicationId,omitempty"`
	SafeName                     *string `json:"safeName,omitempty"`
	FolderName                   *string `json:"folderName,omitempty"`
	AccountName                  *string `json:"accountName,omitempty"`
	LocationForSynchronizationId *string `json:"locationForSynchronizationId,omitempty"`
}

func (me *Config) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"client_secret": {
			Type:             schema.TypeString,
			Description:      "Required for Azure Client Secret. No further documentation available",
			Optional:         true,
			DiffSuppressFunc: suppressEquivalentCredentialIDs,
		},
		"clientid": {
			Type:             schema.TypeString,
			Description:      "Required for Azure Client Secret. No further documentation available",
			Optional:         true,
			DiffSuppressFunc: suppressEquivalentCredentialIDs,
		},
		"tenantid": {
			Type:        schema.TypeString,
			Description: "Required for Azure Client Secret. No further documentation available",
			Optional:    true,
		},
		"certificate": {
			Type:             schema.TypeString,
			Description:      "Required for Hashicorp Certificate, CyberArk username and password authentication, and CyberArk host-based authentication. The ID of Credentials within the Credentials Vault holding the certificate.",
			Optional:         true,
			DiffSuppressFunc: suppressEquivalentCredentialIDs,
		},
		"vault_namespace": {
			Type:        schema.TypeString,
			Description: "Required for Hashicorp App Role. No further documentation available",
			Optional:    true,
		},
		"secretid": {
			Type:             schema.TypeString,
			Description:      "Required for Hashicorp App Role. The ID of Credentials within the Certificate Vault holding the secret id",
			Optional:         true,
			DiffSuppressFunc: suppressEquivalentCredentialIDs,
		},
		"roleid": {
			Type:        schema.TypeString,
			Description: "Required for Hashicorp App Role. No further documentation available",
			Optional:    true,
		},
		"path_to_credentials": {
			Type:        schema.TypeString,
			Description: "Required for Hashicorp App Role or Hashicorp Certificate. No further documentation available",
			Optional:    true,
		},
		"vault_url": {
			Type:        schema.TypeString,
			Description: "No documentation available",
			Optional:    true,
		},
		"username_secret_name": {
			Type:        schema.TypeString,
			Description: "No documentation available",
			Optional:    true,
		},
		"password_secret_name": {
			Type:        schema.TypeString,
			Description: "No documentation available",
			Optional:    true,
		},
		"token_secret_name": {
			Type:        schema.TypeString,
			Description: "No documentation available",
			Optional:    true,
		},
		"credentials_used_for_external_synchronization": {
			Type:        schema.TypeSet,
			Description: "No documentation available",
			Elem:        &schema.Schema{Type: schema.TypeString},
			Computed:    true,
		},
		"username_password_for_cpm": {
			Type:             schema.TypeString,
			Description:      "Dynatrace credential ID of the username-password pair used for authentication to the CyberArk Central Credential Provider",
			Optional:         true,
			DiffSuppressFunc: suppressEquivalentCredentialIDs,
		},
		"application_id": {
			Type:        schema.TypeString,
			Description: "The application ID defined in CyberArk Vault",
			Optional:    true,
		},
		"safe_name": {
			Type:        schema.TypeString,
			Description: "Safe name connected to CyberArk Vault",
			Optional:    true,
		},
		"folder_name": {
			Type:        schema.TypeString,
			Description: "The name of the folder where the credentials are stored in CyberArk Vault; the default folder name is `Root`.",
			Optional:    true,
		},
		"account_name": {
			Type:        schema.TypeString,
			Description: "The name of the object that stores the username and password to retrieve and synchronize with the Dynatrace credential vault; this is not the name of the account logged into CyberArk Central Credential Provider.",
			Optional:    true,
		},
		"location_for_synchronization_id": {
			Type:        schema.TypeString,
			Description: "Id of a location used by the synchronizing monitor",
			Optional:    true,
			// The API doesn't support returning and updating this field
			// Background: The credentials API creates a Synthetic HTTP monitor with the location specified here.
			// "It won't push updates to the created HTTP monitor"
			ForceNew: true,
		},
	}
}

func (me *Config) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"tenantid":                        me.TenantID,
		"clientid":                        me.ClientID,
		"client_secret":                   me.ClientSecret,
		"path_to_credentials":             me.PathtoCredentials,
		"roleid":                          me.RoleID,
		"secretid":                        me.SecretID,
		"vault_namespace":                 me.VaultNameSpace,
		"certificate":                     me.Certificate,
		"vault_url":                       me.VaultURL,
		"username_secret_name":            me.UsernameSecretName,
		"password_secret_name":            me.PasswordSecretName,
		"token_secret_name":               me.TokenSecretName,
		"username_password_for_cpm":       me.UsernamePasswordForCPM,
		"application_id":                  me.ApplicationID,
		"safe_name":                       me.SafeName,
		"folder_name":                     me.FolderName,
		"account_name":                    me.AccountName,
		"location_for_synchronization_id": sensitive.SecretValue,
	})
}

func (me *Config) UnmarshalHCL(decoder hcl.Decoder) error {
	if err := decoder.DecodeAll(map[string]any{
		"tenantid":                        &me.TenantID,
		"clientid":                        &me.ClientID,
		"client_secret":                   &me.ClientSecret,
		"path_to_credentials":             &me.PathtoCredentials,
		"roleid":                          &me.RoleID,
		"secretid":                        &me.SecretID,
		"vault_namespace":                 &me.VaultNameSpace,
		"certificate":                     &me.Certificate,
		"vault_url":                       &me.VaultURL,
		"username_secret_name":            &me.UsernameSecretName,
		"password_secret_name":            &me.PasswordSecretName,
		"token_secret_name":               &me.TokenSecretName,
		"username_password_for_cpm":       &me.UsernamePasswordForCPM,
		"application_id":                  &me.ApplicationID,
		"safe_name":                       &me.SafeName,
		"folder_name":                     &me.FolderName,
		"account_name":                    &me.AccountName,
		"location_for_synchronization_id": &me.LocationForSynchronizationId,
	}); err != nil {
		return err
	}

	if me.ClientID != nil || me.ClientSecret != nil || me.TenantID != nil {
		me.SourceAuthMethod = SourceAuthMethods.AzureKeyVaultClientSecret
	} else if me.RoleID != nil {
		me.SourceAuthMethod = SourceAuthMethods.HashicorpVaultAppRole
	} else if me.UsernamePasswordForCPM != nil {
		me.SourceAuthMethod = SourceAuthMethods.CyberarkVaultUsernamePassword
	} else if me.ApplicationID != nil || me.SafeName != nil || me.FolderName != nil || me.AccountName != nil || me.LocationForSynchronizationId != nil {
		me.SourceAuthMethod = SourceAuthMethods.CyberarkVaultAllowedLocation
	} else if me.Certificate != nil {
		me.SourceAuthMethod = SourceAuthMethods.HashicorpVaultCertificate
	}
	return nil
}
