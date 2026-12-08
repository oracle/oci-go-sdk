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

// ChatContent The base class for the chat content.
type ChatContent interface {
}

type chatcontent struct {
	JsonData []byte
	Type     string `json:"type"`
}

// UnmarshalJSON unmarshals json
func (m *chatcontent) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalerchatcontent chatcontent
	s := struct {
		Model Unmarshalerchatcontent
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.Type = s.Model.Type

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *chatcontent) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.Type {
	case "VIDEO":
		mm := VideoContent{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "IMAGE":
		mm := ImageContent{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "DOCUMENT":
		mm := DocumentContent{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "AUDIO":
		mm := AudioContent{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "TEXT":
		mm := TextContent{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for ChatContent: %s.", m.Type)
		return *m, nil
	}
}

func (m chatcontent) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m chatcontent) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ChatContentTypeEnum Enum with underlying type: string
type ChatContentTypeEnum string

// Set of constants representing the allowable values for ChatContentTypeEnum
const (
	ChatContentTypeText     ChatContentTypeEnum = "TEXT"
	ChatContentTypeImage    ChatContentTypeEnum = "IMAGE"
	ChatContentTypeVideo    ChatContentTypeEnum = "VIDEO"
	ChatContentTypeAudio    ChatContentTypeEnum = "AUDIO"
	ChatContentTypeDocument ChatContentTypeEnum = "DOCUMENT"
)

var mappingChatContentTypeEnum = map[string]ChatContentTypeEnum{
	"TEXT":     ChatContentTypeText,
	"IMAGE":    ChatContentTypeImage,
	"VIDEO":    ChatContentTypeVideo,
	"AUDIO":    ChatContentTypeAudio,
	"DOCUMENT": ChatContentTypeDocument,
}

var mappingChatContentTypeEnumLowerCase = map[string]ChatContentTypeEnum{
	"text":     ChatContentTypeText,
	"image":    ChatContentTypeImage,
	"video":    ChatContentTypeVideo,
	"audio":    ChatContentTypeAudio,
	"document": ChatContentTypeDocument,
}

// GetChatContentTypeEnumValues Enumerates the set of values for ChatContentTypeEnum
func GetChatContentTypeEnumValues() []ChatContentTypeEnum {
	values := make([]ChatContentTypeEnum, 0)
	for _, v := range mappingChatContentTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetChatContentTypeEnumStringValues Enumerates the set of values in String for ChatContentTypeEnum
func GetChatContentTypeEnumStringValues() []string {
	return []string{
		"TEXT",
		"IMAGE",
		"VIDEO",
		"AUDIO",
		"DOCUMENT",
	}
}

// GetMappingChatContentTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingChatContentTypeEnum(val string) (ChatContentTypeEnum, bool) {
	enum, ok := mappingChatContentTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
