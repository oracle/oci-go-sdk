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

// WebSearchOptions Options for performing a web search to augment the response.
type WebSearchOptions struct {

	// Specifies the size of the web search context.
	//   - HIGH: Most comprehensive context, highest cost, slower response.
	//   - MEDIUM: Balanced context, cost, and latency.
	//   - LOW: Least context, lowest cost, fastest response, but potentially lower answer quality.
	SearchContextSize WebSearchOptionsSearchContextSizeEnum `mandatory:"false" json:"searchContextSize,omitempty"`

	UserLocation *ApproximateLocation `mandatory:"false" json:"userLocation"`
}

func (m WebSearchOptions) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m WebSearchOptions) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingWebSearchOptionsSearchContextSizeEnum(string(m.SearchContextSize)); !ok && m.SearchContextSize != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SearchContextSize: %s. Supported values are: %s.", m.SearchContextSize, strings.Join(GetWebSearchOptionsSearchContextSizeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// WebSearchOptionsSearchContextSizeEnum Enum with underlying type: string
type WebSearchOptionsSearchContextSizeEnum string

// Set of constants representing the allowable values for WebSearchOptionsSearchContextSizeEnum
const (
	WebSearchOptionsSearchContextSizeHigh   WebSearchOptionsSearchContextSizeEnum = "HIGH"
	WebSearchOptionsSearchContextSizeMedium WebSearchOptionsSearchContextSizeEnum = "MEDIUM"
	WebSearchOptionsSearchContextSizeLow    WebSearchOptionsSearchContextSizeEnum = "LOW"
)

var mappingWebSearchOptionsSearchContextSizeEnum = map[string]WebSearchOptionsSearchContextSizeEnum{
	"HIGH":   WebSearchOptionsSearchContextSizeHigh,
	"MEDIUM": WebSearchOptionsSearchContextSizeMedium,
	"LOW":    WebSearchOptionsSearchContextSizeLow,
}

var mappingWebSearchOptionsSearchContextSizeEnumLowerCase = map[string]WebSearchOptionsSearchContextSizeEnum{
	"high":   WebSearchOptionsSearchContextSizeHigh,
	"medium": WebSearchOptionsSearchContextSizeMedium,
	"low":    WebSearchOptionsSearchContextSizeLow,
}

// GetWebSearchOptionsSearchContextSizeEnumValues Enumerates the set of values for WebSearchOptionsSearchContextSizeEnum
func GetWebSearchOptionsSearchContextSizeEnumValues() []WebSearchOptionsSearchContextSizeEnum {
	values := make([]WebSearchOptionsSearchContextSizeEnum, 0)
	for _, v := range mappingWebSearchOptionsSearchContextSizeEnum {
		values = append(values, v)
	}
	return values
}

// GetWebSearchOptionsSearchContextSizeEnumStringValues Enumerates the set of values in String for WebSearchOptionsSearchContextSizeEnum
func GetWebSearchOptionsSearchContextSizeEnumStringValues() []string {
	return []string{
		"HIGH",
		"MEDIUM",
		"LOW",
	}
}

// GetMappingWebSearchOptionsSearchContextSizeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingWebSearchOptionsSearchContextSizeEnum(val string) (WebSearchOptionsSearchContextSizeEnum, bool) {
	enum, ok := mappingWebSearchOptionsSearchContextSizeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
