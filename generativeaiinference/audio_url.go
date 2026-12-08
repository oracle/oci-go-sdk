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

// AudioUrl Provide a base64 encoded audio or an audio uri if it's supported.
type AudioUrl struct {

	// The base64 encoded audio data or an audio uri if it's supported.
	// Example for an mp3 audio:
	//   `{
	//     "type": "AUDIO",
	//     "audioUrl": {
	//       "url": "data:audio/mp3;base64,<base64 encoded audio content>"
	//     }
	//   }`
	// Example with an audio uri:
	//   `{
	//     "type": "AUDIO",
	//     "audioUrl": {
	//       "url": "data:audio/mp3;uri,<audio uri>"
	//     }
	//   }`
	Url *string `mandatory:"true" json:"url"`

	// The default value is AUTO and only AUTO is supported. This option controls how to convert the base64 encoded audio to tokens.
	Detail AudioUrlDetailEnum `mandatory:"false" json:"detail,omitempty"`
}

func (m AudioUrl) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AudioUrl) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingAudioUrlDetailEnum(string(m.Detail)); !ok && m.Detail != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Detail: %s. Supported values are: %s.", m.Detail, strings.Join(GetAudioUrlDetailEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// AudioUrlDetailEnum Enum with underlying type: string
type AudioUrlDetailEnum string

// Set of constants representing the allowable values for AudioUrlDetailEnum
const (
	AudioUrlDetailAuto AudioUrlDetailEnum = "AUTO"
	AudioUrlDetailHigh AudioUrlDetailEnum = "HIGH"
	AudioUrlDetailLow  AudioUrlDetailEnum = "LOW"
)

var mappingAudioUrlDetailEnum = map[string]AudioUrlDetailEnum{
	"AUTO": AudioUrlDetailAuto,
	"HIGH": AudioUrlDetailHigh,
	"LOW":  AudioUrlDetailLow,
}

var mappingAudioUrlDetailEnumLowerCase = map[string]AudioUrlDetailEnum{
	"auto": AudioUrlDetailAuto,
	"high": AudioUrlDetailHigh,
	"low":  AudioUrlDetailLow,
}

// GetAudioUrlDetailEnumValues Enumerates the set of values for AudioUrlDetailEnum
func GetAudioUrlDetailEnumValues() []AudioUrlDetailEnum {
	values := make([]AudioUrlDetailEnum, 0)
	for _, v := range mappingAudioUrlDetailEnum {
		values = append(values, v)
	}
	return values
}

// GetAudioUrlDetailEnumStringValues Enumerates the set of values in String for AudioUrlDetailEnum
func GetAudioUrlDetailEnumStringValues() []string {
	return []string{
		"AUTO",
		"HIGH",
		"LOW",
	}
}

// GetMappingAudioUrlDetailEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAudioUrlDetailEnum(val string) (AudioUrlDetailEnum, bool) {
	enum, ok := mappingAudioUrlDetailEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
