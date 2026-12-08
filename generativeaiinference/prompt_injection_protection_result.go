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

// PromptInjectionProtectionResult The result of prompt injection protection.
type PromptInjectionProtectionResult struct {

	// The score indicating the likelihood of a prompt injection attack.
	Score *float64 `mandatory:"true" json:"score"`

	// The input modalities flagged by the prompt injection result. Present only when the request
	// is processed using a non-empty `multimodalInput`.
	FlaggedModalities []PromptInjectionProtectionResultFlaggedModalitiesEnum `mandatory:"false" json:"flaggedModalities,omitempty"`
}

func (m PromptInjectionProtectionResult) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m PromptInjectionProtectionResult) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	for _, val := range m.FlaggedModalities {
		if _, ok := GetMappingPromptInjectionProtectionResultFlaggedModalitiesEnum(string(val)); !ok && val != "" {
			errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for FlaggedModalities: %s. Supported values are: %s.", val, strings.Join(GetPromptInjectionProtectionResultFlaggedModalitiesEnumStringValues(), ",")))
		}
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// PromptInjectionProtectionResultFlaggedModalitiesEnum Enum with underlying type: string
type PromptInjectionProtectionResultFlaggedModalitiesEnum string

// Set of constants representing the allowable values for PromptInjectionProtectionResultFlaggedModalitiesEnum
const (
	PromptInjectionProtectionResultFlaggedModalitiesText  PromptInjectionProtectionResultFlaggedModalitiesEnum = "TEXT"
	PromptInjectionProtectionResultFlaggedModalitiesImage PromptInjectionProtectionResultFlaggedModalitiesEnum = "IMAGE"
)

var mappingPromptInjectionProtectionResultFlaggedModalitiesEnum = map[string]PromptInjectionProtectionResultFlaggedModalitiesEnum{
	"TEXT":  PromptInjectionProtectionResultFlaggedModalitiesText,
	"IMAGE": PromptInjectionProtectionResultFlaggedModalitiesImage,
}

var mappingPromptInjectionProtectionResultFlaggedModalitiesEnumLowerCase = map[string]PromptInjectionProtectionResultFlaggedModalitiesEnum{
	"text":  PromptInjectionProtectionResultFlaggedModalitiesText,
	"image": PromptInjectionProtectionResultFlaggedModalitiesImage,
}

// GetPromptInjectionProtectionResultFlaggedModalitiesEnumValues Enumerates the set of values for PromptInjectionProtectionResultFlaggedModalitiesEnum
func GetPromptInjectionProtectionResultFlaggedModalitiesEnumValues() []PromptInjectionProtectionResultFlaggedModalitiesEnum {
	values := make([]PromptInjectionProtectionResultFlaggedModalitiesEnum, 0)
	for _, v := range mappingPromptInjectionProtectionResultFlaggedModalitiesEnum {
		values = append(values, v)
	}
	return values
}

// GetPromptInjectionProtectionResultFlaggedModalitiesEnumStringValues Enumerates the set of values in String for PromptInjectionProtectionResultFlaggedModalitiesEnum
func GetPromptInjectionProtectionResultFlaggedModalitiesEnumStringValues() []string {
	return []string{
		"TEXT",
		"IMAGE",
	}
}

// GetMappingPromptInjectionProtectionResultFlaggedModalitiesEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingPromptInjectionProtectionResultFlaggedModalitiesEnum(val string) (PromptInjectionProtectionResultFlaggedModalitiesEnum, bool) {
	enum, ok := mappingPromptInjectionProtectionResultFlaggedModalitiesEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
