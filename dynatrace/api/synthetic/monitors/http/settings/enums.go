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

type MonitorType string

var MonitorTypes = struct {
	Http MonitorType
}{
	"HTTP",
}

type MethodType string

var MethodTypes = struct {
	Get     MethodType
	Post    MethodType
	Put     MethodType
	Delete  MethodType
	Head    MethodType
	Options MethodType
	Patch   MethodType
}{
	"GET",
	"POST",
	"PUT",
	"DELETE",
	"HEAD",
	"OPTIONS",
	"PATCH",
}

type AuthenticationType string

var AuthenticationTypes = struct {
	BasicAuthentication AuthenticationType
	NTLM                AuthenticationType
	Kerberos            AuthenticationType
}{
	"BASIC_AUTHENTICATION",
	"NTLM",
	"KERBEROS",
}
