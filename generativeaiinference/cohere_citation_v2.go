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

// CohereCitationV2 A source reference or citation for a piece of content.
type CohereCitationV2 struct {

	// Start index of the cited snippet in the original source text.
	Start *int `mandatory:"false" json:"start"`

	// End index of the cited snippet in the original source text.
	End *int `mandatory:"false" json:"end"`

	// Text snippet that is being cited.
	Text *string `mandatory:"false" json:"text"`

	// Index of the content block in which this citation appears.
	ContentIndex *int `mandatory:"false" json:"contentIndex"`

	// The type of citation indicating what part of the response it is for.
	Type CohereCitationV2TypeEnum `mandatory:"false" json:"type,omitempty"`

	// List of source objects for this citation.
	Sources []CohereCitationSourceV2 `mandatory:"false" json:"sources"`
}

func (m CohereCitationV2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CohereCitationV2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingCohereCitationV2TypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetCohereCitationV2TypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CohereCitationV2TypeEnum Enum with underlying type: string
type CohereCitationV2TypeEnum string

// Set of constants representing the allowable values for CohereCitationV2TypeEnum
const (
	CohereCitationV2TypeTextContent     CohereCitationV2TypeEnum = "TEXT_CONTENT"
	CohereCitationV2TypeThinkingContent CohereCitationV2TypeEnum = "THINKING_CONTENT"
	CohereCitationV2TypePlan            CohereCitationV2TypeEnum = "PLAN"
)

var mappingCohereCitationV2TypeEnum = map[string]CohereCitationV2TypeEnum{
	"TEXT_CONTENT":     CohereCitationV2TypeTextContent,
	"THINKING_CONTENT": CohereCitationV2TypeThinkingContent,
	"PLAN":             CohereCitationV2TypePlan,
}

var mappingCohereCitationV2TypeEnumLowerCase = map[string]CohereCitationV2TypeEnum{
	"text_content":     CohereCitationV2TypeTextContent,
	"thinking_content": CohereCitationV2TypeThinkingContent,
	"plan":             CohereCitationV2TypePlan,
}

// GetCohereCitationV2TypeEnumValues Enumerates the set of values for CohereCitationV2TypeEnum
func GetCohereCitationV2TypeEnumValues() []CohereCitationV2TypeEnum {
	values := make([]CohereCitationV2TypeEnum, 0)
	for _, v := range mappingCohereCitationV2TypeEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereCitationV2TypeEnumStringValues Enumerates the set of values in String for CohereCitationV2TypeEnum
func GetCohereCitationV2TypeEnumStringValues() []string {
	return []string{
		"TEXT_CONTENT",
		"THINKING_CONTENT",
		"PLAN",
	}
}

// GetMappingCohereCitationV2TypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereCitationV2TypeEnum(val string) (CohereCitationV2TypeEnum, bool) {
	enum, ok := mappingCohereCitationV2TypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
