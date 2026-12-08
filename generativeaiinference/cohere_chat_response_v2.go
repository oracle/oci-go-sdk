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

// CohereChatResponseV2 The response to the chat conversation.
type CohereChatResponseV2 struct {

	// Unique identifier for the generated reply
	Id *string `mandatory:"true" json:"id"`

	Message *CohereAssistantMessageV2 `mandatory:"true" json:"message"`

	// The log probabilities of the generated tokens.
	LogProbabilities []LogProbability `mandatory:"false" json:"logProbabilities"`

	// If there is an error during the streaming scenario, then the `errorMessage` parameter contains details for the error.
	ErrorMessage *string `mandatory:"false" json:"errorMessage"`

	Usage *Usage `mandatory:"false" json:"usage"`

	// Why the generation stopped.
	FinishReason CohereChatResponseV2FinishReasonEnum `mandatory:"true" json:"finishReason"`
}

func (m CohereChatResponseV2) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CohereChatResponseV2) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingCohereChatResponseV2FinishReasonEnum(string(m.FinishReason)); !ok && m.FinishReason != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for FinishReason: %s. Supported values are: %s.", m.FinishReason, strings.Join(GetCohereChatResponseV2FinishReasonEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// MarshalJSON marshals to json representation
func (m CohereChatResponseV2) MarshalJSON() (buff []byte, e error) {
	type MarshalTypeCohereChatResponseV2 CohereChatResponseV2
	s := struct {
		DiscriminatorParam string `json:"apiFormat"`
		MarshalTypeCohereChatResponseV2
	}{
		"COHEREV2",
		(MarshalTypeCohereChatResponseV2)(m),
	}

	return json.Marshal(&s)
}

// CohereChatResponseV2FinishReasonEnum Enum with underlying type: string
type CohereChatResponseV2FinishReasonEnum string

// Set of constants representing the allowable values for CohereChatResponseV2FinishReasonEnum
const (
	CohereChatResponseV2FinishReasonComplete     CohereChatResponseV2FinishReasonEnum = "COMPLETE"
	CohereChatResponseV2FinishReasonStopSequence CohereChatResponseV2FinishReasonEnum = "STOP_SEQUENCE"
	CohereChatResponseV2FinishReasonMaxTokens    CohereChatResponseV2FinishReasonEnum = "MAX_TOKENS"
	CohereChatResponseV2FinishReasonToolCall     CohereChatResponseV2FinishReasonEnum = "TOOL_CALL"
	CohereChatResponseV2FinishReasonError        CohereChatResponseV2FinishReasonEnum = "ERROR"
)

var mappingCohereChatResponseV2FinishReasonEnum = map[string]CohereChatResponseV2FinishReasonEnum{
	"COMPLETE":      CohereChatResponseV2FinishReasonComplete,
	"STOP_SEQUENCE": CohereChatResponseV2FinishReasonStopSequence,
	"MAX_TOKENS":    CohereChatResponseV2FinishReasonMaxTokens,
	"TOOL_CALL":     CohereChatResponseV2FinishReasonToolCall,
	"ERROR":         CohereChatResponseV2FinishReasonError,
}

var mappingCohereChatResponseV2FinishReasonEnumLowerCase = map[string]CohereChatResponseV2FinishReasonEnum{
	"complete":      CohereChatResponseV2FinishReasonComplete,
	"stop_sequence": CohereChatResponseV2FinishReasonStopSequence,
	"max_tokens":    CohereChatResponseV2FinishReasonMaxTokens,
	"tool_call":     CohereChatResponseV2FinishReasonToolCall,
	"error":         CohereChatResponseV2FinishReasonError,
}

// GetCohereChatResponseV2FinishReasonEnumValues Enumerates the set of values for CohereChatResponseV2FinishReasonEnum
func GetCohereChatResponseV2FinishReasonEnumValues() []CohereChatResponseV2FinishReasonEnum {
	values := make([]CohereChatResponseV2FinishReasonEnum, 0)
	for _, v := range mappingCohereChatResponseV2FinishReasonEnum {
		values = append(values, v)
	}
	return values
}

// GetCohereChatResponseV2FinishReasonEnumStringValues Enumerates the set of values in String for CohereChatResponseV2FinishReasonEnum
func GetCohereChatResponseV2FinishReasonEnumStringValues() []string {
	return []string{
		"COMPLETE",
		"STOP_SEQUENCE",
		"MAX_TOKENS",
		"TOOL_CALL",
		"ERROR",
	}
}

// GetMappingCohereChatResponseV2FinishReasonEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCohereChatResponseV2FinishReasonEnum(val string) (CohereChatResponseV2FinishReasonEnum, bool) {
	enum, ok := mappingCohereChatResponseV2FinishReasonEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
