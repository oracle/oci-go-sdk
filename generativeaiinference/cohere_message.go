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

// CohereMessage A message that represents a single chat dialog.
type CohereMessage interface {
}

type coheremessage struct {
	JsonData []byte
	Role     string `json:"role"`
}

// UnmarshalJSON unmarshals json
func (m *coheremessage) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalercoheremessage coheremessage
	s := struct {
		Model Unmarshalercoheremessage
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.Role = s.Model.Role

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *coheremessage) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.Role {
	case "CHATBOT":
		mm := CohereChatBotMessage{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "SYSTEM":
		mm := CohereSystemMessage{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "TOOL":
		mm := CohereToolMessage{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "USER":
		mm := CohereUserMessage{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for CohereMessage: %s.", m.Role)
		return *m, nil
	}
}

func (m coheremessage) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m coheremessage) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// CohereMessageRoleEnum Enum with underlying type: string
type CohereMessageRoleEnum string

// Set of constants representing the allowable values for CohereMessageRoleEnum
const (
	CohereMessageRoleChatbot CohereMessageRoleEnum = "CHATBOT"
	CohereMessageRoleUser    CohereMessageRoleEnum = "USER"
	CohereMessageRoleSystem  CohereMessageRoleEnum = "SYSTEM"
	CohereMessageRoleTool    CohereMessageRoleEnum = "TOOL"
)

var mappingCohereMessageRoleEnum = map[string]CohereMessageRoleEnum{
	"CHATBOT": CohereMessageRoleChatbot,
	"USER":    CohereMessageRoleUser,
	"SYSTEM":  CohereMessageRoleSystem,
	"TOOL":    CohereMessageRoleTool,
}

var mappingCohereMessageRoleEnumLowerCase = map[string]CohereMessageRoleEnum{
	"chatbot": CohereMessageRoleChatbot,
	"user":    CohereMessageRoleUser,
	"system":  CohereMessageRoleSystem,
	"tool":    CohereMessageRoleTool,
}

// GetCohereMessageRoleEnumValues Enumerates the set of values for CohereMessageRoleEnum
func GetCohereMessageRoleEnumValues() []CohereMessageRoleEnum {
	values := make([]CohereMessageRoleEnum, 0)
	for _, v := range mappingCohereMessageRoleEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereMessageRoleEnumStringValues Enumerates the set of values in String for CohereMessageRoleEnum
func GetCohereMessageRoleEnumStringValues() []string {
	return []string{
		"CHATBOT",
		"USER",
		"SYSTEM",
		"TOOL",
	}
}

// GetMappingCohereMessageRoleEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereMessageRoleEnum(val string) (CohereMessageRoleEnum, bool) {
	enum, ok := mappingCohereMessageRoleEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
