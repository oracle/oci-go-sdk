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

// DocumentUrl The base64 encoded document data or a document uri if it's supported.
type DocumentUrl struct {

	// The base64 encoded document data or a document uri if it's supported.
	// Example for a pdf document:
	//   `{
	//     "type": "DOCUMENT",
	//     "documentUrl": {
	//       "url": "data:application/pdf;base64,<base64 encoded document content>"
	//     }
	//   }`
	// Example with a document uri:
	//   `{
	//     "type": "DOCUMENT",
	//     "videoUrl": {
	//       "url": "data:application/pdf;uri,<document uri>"
	//     }
	//   }`
	Url *string `mandatory:"true" json:"url"`

	// The default value is AUTO and only AUTO is supported. This option controls how to convert the base64 encoded document to tokens.
	Detail DocumentUrlDetailEnum `mandatory:"false" json:"detail,omitempty"`
}

func (m DocumentUrl) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m DocumentUrl) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingDocumentUrlDetailEnum(string(m.Detail)); !ok && m.Detail != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Detail: %s. Supported values are: %s.", m.Detail, strings.Join(GetDocumentUrlDetailEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// DocumentUrlDetailEnum Enum with underlying type: string
type DocumentUrlDetailEnum string

// Set of constants representing the allowable values for DocumentUrlDetailEnum
const (
	DocumentUrlDetailAuto DocumentUrlDetailEnum = "AUTO"
	DocumentUrlDetailHigh DocumentUrlDetailEnum = "HIGH"
	DocumentUrlDetailLow  DocumentUrlDetailEnum = "LOW"
)

var mappingDocumentUrlDetailEnum = map[string]DocumentUrlDetailEnum{
	"AUTO": DocumentUrlDetailAuto,
	"HIGH": DocumentUrlDetailHigh,
	"LOW":  DocumentUrlDetailLow,
}

var mappingDocumentUrlDetailEnumLowerCase = map[string]DocumentUrlDetailEnum{
	"auto": DocumentUrlDetailAuto,
	"high": DocumentUrlDetailHigh,
	"low":  DocumentUrlDetailLow,
}

// GetDocumentUrlDetailEnumValues Enumerates the set of values for DocumentUrlDetailEnum
func GetDocumentUrlDetailEnumValues() []DocumentUrlDetailEnum {
	values := make([]DocumentUrlDetailEnum, 0)
	for _, v := range mappingDocumentUrlDetailEnum {
		values = append(values, v)
	}
	return values
}

// GetDocumentUrlDetailEnumStringValues Enumerates the set of values in String for DocumentUrlDetailEnum
func GetDocumentUrlDetailEnumStringValues() []string {
	return []string{
		"AUTO",
		"HIGH",
		"LOW",
	}
}

// GetMappingDocumentUrlDetailEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingDocumentUrlDetailEnum(val string) (DocumentUrlDetailEnum, bool) {
	enum, ok := mappingDocumentUrlDetailEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
