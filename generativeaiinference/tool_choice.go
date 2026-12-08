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

// ToolChoice The tool choice for a tool.
type ToolChoice interface {
}

type toolchoice struct {
	JsonData []byte
	Type     string `json:"type"`
}

// UnmarshalJSON unmarshals json
func (m *toolchoice) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalertoolchoice toolchoice
	s := struct {
		Model Unmarshalertoolchoice
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.Type = s.Model.Type

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *toolchoice) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.Type {
	case "FUNCTION":
		mm := ToolChoiceFunction{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "NONE":
		mm := ToolChoiceNone{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "AUTO":
		mm := ToolChoiceAuto{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "REQUIRED":
		mm := ToolChoiceRequired{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for ToolChoice: %s.", m.Type)
		return *m, nil
	}
}

func (m toolchoice) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m toolchoice) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ToolChoiceTypeEnum Enum with underlying type: string
type ToolChoiceTypeEnum string

// Set of constants representing the allowable values for ToolChoiceTypeEnum
const (
	ToolChoiceTypeNone     ToolChoiceTypeEnum = "NONE"
	ToolChoiceTypeAuto     ToolChoiceTypeEnum = "AUTO"
	ToolChoiceTypeRequired ToolChoiceTypeEnum = "REQUIRED"
	ToolChoiceTypeFunction ToolChoiceTypeEnum = "FUNCTION"
)

var mappingToolChoiceTypeEnum = map[string]ToolChoiceTypeEnum{
	"NONE":     ToolChoiceTypeNone,
	"AUTO":     ToolChoiceTypeAuto,
	"REQUIRED": ToolChoiceTypeRequired,
	"FUNCTION": ToolChoiceTypeFunction,
}

var mappingToolChoiceTypeEnumLowerCase = map[string]ToolChoiceTypeEnum{
	"none":     ToolChoiceTypeNone,
	"auto":     ToolChoiceTypeAuto,
	"required": ToolChoiceTypeRequired,
	"function": ToolChoiceTypeFunction,
}

// GetToolChoiceTypeEnumValues Enumerates the set of values for ToolChoiceTypeEnum
func GetToolChoiceTypeEnumValues() []ToolChoiceTypeEnum {
	values := make([]ToolChoiceTypeEnum, 0)
	for _, v := range mappingToolChoiceTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetToolChoiceTypeEnumStringValues Enumerates the set of values in String for ToolChoiceTypeEnum
func GetToolChoiceTypeEnumStringValues() []string {
	return []string{
		"NONE",
		"AUTO",
		"REQUIRED",
		"FUNCTION",
	}
}

// GetMappingToolChoiceTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingToolChoiceTypeEnum(val string) (ToolChoiceTypeEnum, bool) {
	enum, ok := mappingToolChoiceTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
