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
	"context"
	"encoding/json"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/settings"

	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"

	configuration "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/configuration/settings"
)

// id is the fixed id of the singleton configuration.
const id = "dynatrace_synthetic_v2_configuration"

func Service(clientSet rest.ClientSet) (settings.CRUDService[*configuration.Configuration], error) {
	platformClient, err := clientSet.PlatformClient()
	if err != nil {
		return nil, err
	}

	return &service{client: synthetic.NewClient(platformClient)}, nil
}

type service struct {
	client *synthetic.Client
}

func (me *service) SkipReadAfterWrite() bool {
	// Skip the GET after update due to eventual consistency delays.
	return true
}

func (me *service) SchemaID() string {
	return "platform:synthetic:configuration"
}

func (me *service) List(ctx context.Context) (api.Stubs, error) {
	return api.Stubs{&api.Stub{ID: id, Name: id}}, nil
}

// Get ignores the ID, as there is only one configuration per environment.
func (me *service) Get(ctx context.Context, _ string, v *configuration.Configuration) error {
	response, err := me.client.GetConfiguration(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal(response.Data, v)
}

func (me *service) Create(ctx context.Context, v *configuration.Configuration) (*api.Stub, error) {
	if err := me.Update(ctx, "", v); err != nil {
		return nil, err
	}
	return &api.Stub{ID: id, Name: id}, nil
}

func (me *service) Update(ctx context.Context, _ string, v *configuration.Configuration) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = me.client.UpdateConfiguration(ctx, body)
	return err
}

// Delete only removes the resource from the state.
func (me *service) Delete(ctx context.Context, id string) error {
	return nil
}

func (me *service) New() *configuration.Configuration {
	return new(configuration.Configuration)
}
