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

// TopicConfiguration Request-scoped configuration for classifying customer-defined topics in text input. This
// configuration is not stored as a reusable customer resource. The service evaluates the input
// against all supplied topics and returns one classification result for each topic, in the same
// order as the request.
// The request's `input` field must be omitted, `multimodalInput` must contain exactly one text item, and
// `guardrailVersionConfig.guardrailVersion` must specify a topic-supported guardrail version.
// The text item's `languageCode` is optional; when provided, it must be `en` or an English regional variant.
// An invalid or non-English language code produces an `UNSUPPORTED_LANGUAGE` error.
// Images in a mixed request are not evaluated for customer-defined topics.
type TopicConfiguration struct {

	// The customer-defined topics to classify. A request can contain at most 25 topics. Topic names must be unique after trimming leading and trailing whitespace and comparing case-insensitively.
	Topics []TopicDefinition `mandatory:"true" json:"topics"`

	// Optional labeled examples used to guide topic classification. Every classification must contain exactly the names of the topics supplied in this request. Each value must be the string `"true"` when its topic applies to the example text and `"false"` otherwise.
	FewShotExamples []TopicModerationExample `mandatory:"false" json:"fewShotExamples"`
}

func (m TopicConfiguration) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m TopicConfiguration) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
