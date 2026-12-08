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

// CohereToolV2 A definition of tool (function).
type CohereToolV2 struct {

	// The name of the tool to be called. Valid names contain only the characters a-z, A-Z, 0-9, _ and must not begin with a digit.
	Type CohereToolV2TypeEnum `mandatory:"true" json:"type"`

	Function *Function `mandatory:"true" json:"function"`
}

func (m CohereToolV2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CohereToolV2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingCohereToolV2TypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetCohereToolV2TypeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CohereToolV2TypeEnum Enum with underlying type: string
type CohereToolV2TypeEnum string

// Set of constants representing the allowable values for CohereToolV2TypeEnum
const (
	CohereToolV2TypeFunction CohereToolV2TypeEnum = "FUNCTION"
)

var mappingCohereToolV2TypeEnum = map[string]CohereToolV2TypeEnum{
	"FUNCTION": CohereToolV2TypeFunction,
}

var mappingCohereToolV2TypeEnumLowerCase = map[string]CohereToolV2TypeEnum{
	"function": CohereToolV2TypeFunction,
}

// GetCohereToolV2TypeEnumValues Enumerates the set of values for CohereToolV2TypeEnum
func GetCohereToolV2TypeEnumValues() []CohereToolV2TypeEnum {
	values := make([]CohereToolV2TypeEnum, 0)
	for _, v := range mappingCohereToolV2TypeEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereToolV2TypeEnumStringValues Enumerates the set of values in String for CohereToolV2TypeEnum
func GetCohereToolV2TypeEnumStringValues() []string {
	return []string{
		"FUNCTION",
	}
}

// GetMappingCohereToolV2TypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereToolV2TypeEnum(val string) (CohereToolV2TypeEnum, bool) {
	enum, ok := mappingCohereToolV2TypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
