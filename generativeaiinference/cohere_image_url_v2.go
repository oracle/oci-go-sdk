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

// CohereImageUrlV2 Provide a base64 encoded image or an image uri if it's supported.
type CohereImageUrlV2 struct {

	// URL of an image. Can be either a base64 data URI or a web URL (type can be either image_url or text).
	Url *string `mandatory:"true" json:"url"`

	// Controls the level of detail in image processing. "auto" is the default and lets the system choose, "low" is faster but less detailed, and "high" preserves maximum detail. You can save tokens and speed up responses by using detail "low".
	Detail CohereImageUrlV2DetailEnum `mandatory:"false" json:"detail,omitempty"`
}

func (m CohereImageUrlV2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CohereImageUrlV2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingCohereImageUrlV2DetailEnum(string(m.Detail)); !ok && m.Detail != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Detail: %s. Supported values are: %s.", m.Detail, strings.Join(GetCohereImageUrlV2DetailEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CohereImageUrlV2DetailEnum Enum with underlying type: string
type CohereImageUrlV2DetailEnum string

// Set of constants representing the allowable values for CohereImageUrlV2DetailEnum
const (
	CohereImageUrlV2DetailAuto CohereImageUrlV2DetailEnum = "AUTO"
	CohereImageUrlV2DetailHigh CohereImageUrlV2DetailEnum = "HIGH"
	CohereImageUrlV2DetailLow  CohereImageUrlV2DetailEnum = "LOW"
)

var mappingCohereImageUrlV2DetailEnum = map[string]CohereImageUrlV2DetailEnum{
	"AUTO": CohereImageUrlV2DetailAuto,
	"HIGH": CohereImageUrlV2DetailHigh,
	"LOW":  CohereImageUrlV2DetailLow,
}

var mappingCohereImageUrlV2DetailEnumLowerCase = map[string]CohereImageUrlV2DetailEnum{
	"auto": CohereImageUrlV2DetailAuto,
	"high": CohereImageUrlV2DetailHigh,
	"low":  CohereImageUrlV2DetailLow,
}

// GetCohereImageUrlV2DetailEnumValues Enumerates the set of values for CohereImageUrlV2DetailEnum
func GetCohereImageUrlV2DetailEnumValues() []CohereImageUrlV2DetailEnum {
	values := make([]CohereImageUrlV2DetailEnum, 0)
	for _, v := range mappingCohereImageUrlV2DetailEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereImageUrlV2DetailEnumStringValues Enumerates the set of values in String for CohereImageUrlV2DetailEnum
func GetCohereImageUrlV2DetailEnumStringValues() []string {
	return []string{
		"AUTO",
		"HIGH",
		"LOW",
	}
}

// GetMappingCohereImageUrlV2DetailEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereImageUrlV2DetailEnum(val string) (CohereImageUrlV2DetailEnum, bool) {
	enum, ok := mappingCohereImageUrlV2DetailEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
