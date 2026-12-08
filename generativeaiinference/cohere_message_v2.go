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

// CohereMessageV2 A message that represents a single message dialog.
type CohereMessageV2 interface {

	// Contents of the chat message.
	GetContent() []CohereContentV2
}

type coheremessagev2 struct {
	JsonData []byte
	Content  json.RawMessage `mandatory:"true" json:"content"`
	Role     string          `json:"role"`
}

// UnmarshalJSON unmarshals json
func (m *coheremessagev2) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalercoheremessagev2 coheremessagev2
	s := struct {
		Model Unmarshalercoheremessagev2
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.Content = s.Model.Content
	m.Role = s.Model.Role

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *coheremessagev2) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.Role {
	case "SYSTEM":
		mm := CohereSystemMessageV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "ASSISTANT":
		mm := CohereAssistantMessageV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "USER":
		mm := CohereUserMessageV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "TOOL":
		mm := CohereToolMessageV2{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for CohereMessageV2: %s.", m.Role)
		return *m, nil
	}
}

// GetContent returns Content
func (m coheremessagev2) GetContent() json.RawMessage {
	return m.Content
}

func (m coheremessagev2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m coheremessagev2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CohereMessageV2RoleEnum Enum with underlying type: string
type CohereMessageV2RoleEnum string

// Set of constants representing the allowable values for CohereMessageV2RoleEnum
const (
	CohereMessageV2RoleAssistant CohereMessageV2RoleEnum = "ASSISTANT"
	CohereMessageV2RoleUser      CohereMessageV2RoleEnum = "USER"
	CohereMessageV2RoleSystem    CohereMessageV2RoleEnum = "SYSTEM"
	CohereMessageV2RoleTool      CohereMessageV2RoleEnum = "TOOL"
)

var mappingCohereMessageV2RoleEnum = map[string]CohereMessageV2RoleEnum{
	"ASSISTANT": CohereMessageV2RoleAssistant,
	"USER":      CohereMessageV2RoleUser,
	"SYSTEM":    CohereMessageV2RoleSystem,
	"TOOL":      CohereMessageV2RoleTool,
}

var mappingCohereMessageV2RoleEnumLowerCase = map[string]CohereMessageV2RoleEnum{
	"assistant": CohereMessageV2RoleAssistant,
	"user":      CohereMessageV2RoleUser,
	"system":    CohereMessageV2RoleSystem,
	"tool":      CohereMessageV2RoleTool,
}

// GetCohereMessageV2RoleEnumValues Enumerates the set of values for CohereMessageV2RoleEnum
func GetCohereMessageV2RoleEnumValues() []CohereMessageV2RoleEnum {
	values := make([]CohereMessageV2RoleEnum, 0)
	for _, v := range mappingCohereMessageV2RoleEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereMessageV2RoleEnumStringValues Enumerates the set of values in String for CohereMessageV2RoleEnum
func GetCohereMessageV2RoleEnumStringValues() []string {
	return []string{
		"ASSISTANT",
		"USER",
		"SYSTEM",
		"TOOL",
	}
}

// GetMappingCohereMessageV2RoleEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereMessageV2RoleEnum(val string) (CohereMessageV2RoleEnum, bool) {
	enum, ok := mappingCohereMessageV2RoleEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
