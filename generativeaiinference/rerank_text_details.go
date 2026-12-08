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

// RerankTextDetails Details required for a rerank request.
type RerankTextDetails struct {

	// Input query for search in the documents.
	Input *string `mandatory:"true" json:"input"`

	// The OCID of the compartment to call into the Generative AI service LLMs.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	ServingMode ServingMode `mandatory:"true" json:"servingMode"`

	// A list of document strings to rerank based on the query asked.
	Documents []string `mandatory:"true" json:"documents"`

	// The number of most relevant documents or indices to return. Defaults to the length of the documents.
	TopN *int `mandatory:"false" json:"topN"`

	// Whether or not to return the documents in the response.
	IsEcho *bool `mandatory:"false" json:"isEcho"`

	// The maximum number of chunks to produce internally from a document.
	MaxChunksPerDocument *int `mandatory:"false" json:"maxChunksPerDocument"`

	// Used to truncate the long documents with the specified no of tokens.
	MaxTokensPerDocument *int `mandatory:"false" json:"maxTokensPerDocument"`
}

func (m RerankTextDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m RerankTextDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *RerankTextDetails) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		TopN                 *int        `json:"topN"`
		IsEcho               *bool       `json:"isEcho"`
		MaxChunksPerDocument *int        `json:"maxChunksPerDocument"`
		MaxTokensPerDocument *int        `json:"maxTokensPerDocument"`
		Input                *string     `json:"input"`
		CompartmentId        *string     `json:"compartmentId"`
		ServingMode          servingmode `json:"servingMode"`
		Documents            []string    `json:"documents"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.TopN = model.TopN

	m.IsEcho = model.IsEcho

	m.MaxChunksPerDocument = model.MaxChunksPerDocument

	m.MaxTokensPerDocument = model.MaxTokensPerDocument

	m.Input = model.Input

	m.CompartmentId = model.CompartmentId

	nn, e = model.ServingMode.UnmarshalPolymorphicJSON(model.ServingMode.JsonData)
	if e != nil {
		return
	}
	if nn != nil {
		m.ServingMode = nn.(ServingMode)
	} else {
		m.ServingMode = nil
	}

	m.Documents = make([]string, len(model.Documents))
	copy(m.Documents, model.Documents)
	return
}
