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
	"encoding/json"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// CohereContentV2 The base class for the chat content.
type CohereContentV2 interface {
}

type coherecontentv2 struct {
	JsonData []byte
	Type     string `json:"type"`
}

// UnmarshalJSON unmarshals json
func (m *coherecontentv2) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalercoherecontentv2 coherecontentv2
	s := struct {
		Model Unmarshalercoherecontentv2
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.Type = s.Model.Type

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *coherecontentv2) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.Type {
	case "THINKING":
		mm := CohereThinkingContentV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "TEXT":
		mm := CohereTextContentV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "IMAGE_URL":
		mm := CohereImageContentV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "DOCUMENT":
		mm := CohereDocumentContentV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for CohereContentV2: %s.", m.Type)
		return *m, nil
	}
}

func (m coherecontentv2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m coherecontentv2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CohereContentV2TypeEnum Enum with underlying type: string
type CohereContentV2TypeEnum string

// Set of constants representing the allowable values for CohereContentV2TypeEnum
const (
	CohereContentV2TypeText     CohereContentV2TypeEnum = "TEXT"
	CohereContentV2TypeImageUrl CohereContentV2TypeEnum = "IMAGE_URL"
	CohereContentV2TypeDocument CohereContentV2TypeEnum = "DOCUMENT"
	CohereContentV2TypeThinking CohereContentV2TypeEnum = "THINKING"
)

var mappingCohereContentV2TypeEnum = map[string]CohereContentV2TypeEnum{
	"TEXT":      CohereContentV2TypeText,
	"IMAGE_URL": CohereContentV2TypeImageUrl,
	"DOCUMENT":  CohereContentV2TypeDocument,
	"THINKING":  CohereContentV2TypeThinking,
}

var mappingCohereContentV2TypeEnumLowerCase = map[string]CohereContentV2TypeEnum{
	"text":      CohereContentV2TypeText,
	"image_url": CohereContentV2TypeImageUrl,
	"document":  CohereContentV2TypeDocument,
	"thinking":  CohereContentV2TypeThinking,
}

// GetCohereContentV2TypeEnumValues Enumerates the set of values for CohereContentV2TypeEnum
func GetCohereContentV2TypeEnumValues() []CohereContentV2TypeEnum {
	values := make([]CohereContentV2TypeEnum, 0)
	for _, v := range mappingCohereContentV2TypeEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereContentV2TypeEnumStringValues Enumerates the set of values in String for CohereContentV2TypeEnum
func GetCohereContentV2TypeEnumStringValues() []string {
	return []string{
		"TEXT",
		"IMAGE_URL",
		"DOCUMENT",
		"THINKING",
	}
}

// GetMappingCohereContentV2TypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereContentV2TypeEnum(val string) (CohereContentV2TypeEnum, bool) {
	enum, ok := mappingCohereContentV2TypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
