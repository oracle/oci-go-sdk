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

// CitationOptionsV2 Options for controlling citation generation.
type CitationOptionsV2 struct {

	// Dictates the approach taken to generating citations.   - "ACCURATE": More precise citation generation.   - "FAST": Faster but may be less precise.   - "OFF": Disables citation generation.
	Mode CitationOptionsV2ModeEnum `mandatory:"false" json:"mode,omitempty"`
}

func (m CitationOptionsV2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CitationOptionsV2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingCitationOptionsV2ModeEnum(string(m.Mode)); !ok && m.Mode != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Mode: %s. Supported values are: %s.", m.Mode, strings.Join(GetCitationOptionsV2ModeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CitationOptionsV2ModeEnum Enum with underlying type: string
type CitationOptionsV2ModeEnum string

// Set of constants representing the allowable values for CitationOptionsV2ModeEnum
const (
	CitationOptionsV2ModeFast     CitationOptionsV2ModeEnum = "FAST"
	CitationOptionsV2ModeAccurate CitationOptionsV2ModeEnum = "ACCURATE"
	CitationOptionsV2ModeOff      CitationOptionsV2ModeEnum = "OFF"
)

var mappingCitationOptionsV2ModeEnum = map[string]CitationOptionsV2ModeEnum{
	"FAST":     CitationOptionsV2ModeFast,
	"ACCURATE": CitationOptionsV2ModeAccurate,
	"OFF":      CitationOptionsV2ModeOff,
}

var mappingCitationOptionsV2ModeEnumLowerCase = map[string]CitationOptionsV2ModeEnum{
	"fast":     CitationOptionsV2ModeFast,
	"accurate": CitationOptionsV2ModeAccurate,
	"off":      CitationOptionsV2ModeOff,
}

// GetCitationOptionsV2ModeEnumValues Enumerates the set of values for CitationOptionsV2ModeEnum
func GetCitationOptionsV2ModeEnumValues() []CitationOptionsV2ModeEnum {
	values := make([]CitationOptionsV2ModeEnum, 0)
	for _, v := range mappingCitationOptionsV2ModeEnum {
		values = append(values, v)
	}
	return values
}

// GetCitationOptionsV2ModeEnumStringValues Enumerates the set of values in String for CitationOptionsV2ModeEnum
func GetCitationOptionsV2ModeEnumStringValues() []string {
	return []string{
		"FAST",
		"ACCURATE",
		"OFF",
	}
}

// GetMappingCitationOptionsV2ModeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCitationOptionsV2ModeEnum(val string) (CitationOptionsV2ModeEnum, bool) {
	enum, ok := mappingCitationOptionsV2ModeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
