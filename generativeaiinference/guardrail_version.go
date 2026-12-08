// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Generative AI Service Inference API
//
// OCI Generative AI is Oracle Cloud Infrastructure's Enterprise AI platform for building, deploying, and governing AI applications at scale. It provides access to foundational models, imported models, and fine-tuned custom models, along with agent-development capabilities and governance controls for production AI workloads.
//  Use the OCI Generative AI service inference API to invoke on-demand foundational models and endpoints hosted on dedicated AI clusters. Dedicated endpoints can serve foundational, imported, or fine-tuned custom models. You can use the API to chat with models, embed and rerank text, and apply guardrails to evaluate and help control model inputs and outputs.
// Use the /EN/generative-ai/latest/ to create and manage Generative AI resources, including imported models, custom models, dedicated AI clusters, endpoints, guardrails, hosted applications, semantic stores, and vector stores.
// For Enterprise AI NL2SQL, see the NL2SQL API (https://docs.oracle.com/iaas/api/#/en/generative-ai-nl2sql/latest/).
// To learn more about the service, see the Generative AI documentation (https://docs.oracle.com/iaas/Content/generative-ai/home.htm).
// **Important:** The IP addresses behind each DNS endpoint might change over time. Always use the DNS hostname listed under the following **API Endpoints** section and avoid using hard-coded fixed IP addresses.
// **IPv6 Endpoints:** The Generative AI Service API provides both IPv4 and dual-stack (IPv4 and IPv6) endpoints. By default, OCI-published SDKs and the CLI use IPv4-only endpoints. Use the dual-stack API endpoint to connect over IPv6 while remaining compatible with IPv4-only endpoints. Dual-stack endpoints use the dual-stack API endpoint format: <code>https://{service}.{region}.ds.oci.{secondLevelDomain}</code>.
//

package generativeaiinference

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// GuardrailVersion Details of a guardrail version.
type GuardrailVersion struct {

	// The guardrail system version string, e.g., "1.0.0"
	GuardrailVersion *string `mandatory:"true" json:"guardrailVersion"`

	// The state of the guardrail version.
	State GuardrailVersionStateEnum `mandatory:"true" json:"state"`

	// The description of the guardrail version.
	Description *string `mandatory:"true" json:"description"`

	// The preview date of the guardrail version.
	TimePreviewed *common.SDKTime `mandatory:"false" json:"timePreviewed"`

	// The activation date of the guardrail version.
	TimeActivated *common.SDKTime `mandatory:"false" json:"timeActivated"`

	// The deprecated date of the guardrail version.
	TimeDeprecated *common.SDKTime `mandatory:"false" json:"timeDeprecated"`

	// The retired date of the guardrail version.
	TimeRetired *common.SDKTime `mandatory:"false" json:"timeRetired"`
}

func (m GuardrailVersion) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m GuardrailVersion) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingGuardrailVersionStateEnum(string(m.State)); !ok && m.State != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for State: %s. Supported values are: %s.", m.State, strings.Join(GetGuardrailVersionStateEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// GuardrailVersionStateEnum Enum with underlying type: string
type GuardrailVersionStateEnum string

// Set of constants representing the allowable values for GuardrailVersionStateEnum
const (
	GuardrailVersionStateActive     GuardrailVersionStateEnum = "ACTIVE"
	GuardrailVersionStatePreview    GuardrailVersionStateEnum = "PREVIEW"
	GuardrailVersionStateDeprecated GuardrailVersionStateEnum = "DEPRECATED"
	GuardrailVersionStateRetired    GuardrailVersionStateEnum = "RETIRED"
)

var mappingGuardrailVersionStateEnum = map[string]GuardrailVersionStateEnum{
	"ACTIVE":     GuardrailVersionStateActive,
	"PREVIEW":    GuardrailVersionStatePreview,
	"DEPRECATED": GuardrailVersionStateDeprecated,
	"RETIRED":    GuardrailVersionStateRetired,
}

var mappingGuardrailVersionStateEnumLowerCase = map[string]GuardrailVersionStateEnum{
	"active":     GuardrailVersionStateActive,
	"preview":    GuardrailVersionStatePreview,
	"deprecated": GuardrailVersionStateDeprecated,
	"retired":    GuardrailVersionStateRetired,
}

// GetGuardrailVersionStateEnumValues Enumerates the set of values for GuardrailVersionStateEnum
func GetGuardrailVersionStateEnumValues() []GuardrailVersionStateEnum {
	values := make([]GuardrailVersionStateEnum, 0)
	for _, v := range mappingGuardrailVersionStateEnum {
		values = append(values, v)
	}
	return values
}

// GetGuardrailVersionStateEnumStringValues Enumerates the set of values in String for GuardrailVersionStateEnum
func GetGuardrailVersionStateEnumStringValues() []string {
	return []string{
		"ACTIVE",
		"PREVIEW",
		"DEPRECATED",
		"RETIRED",
	}
}

// GetMappingGuardrailVersionStateEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingGuardrailVersionStateEnum(val string) (GuardrailVersionStateEnum, bool) {
	enum, ok := mappingGuardrailVersionStateEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
