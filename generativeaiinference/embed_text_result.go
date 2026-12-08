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

// EmbedTextResult The generated embedded result to return.
type EmbedTextResult struct {

	// A unique identifier for the generated result.
	Id *string `mandatory:"true" json:"id"`

	// The embeddings corresponding to float.
	Embeddings [][]float32 `mandatory:"true" json:"embeddings"`

	// The original inputs. Only present if "isEcho" is set to true.
	Inputs []string `mandatory:"false" json:"inputs"`

	// The original inputs. Only present if "isEcho" is set to true.
	EmbedContents []EmbedContent `mandatory:"false" json:"embedContents"`

	// The embeddings corresponding to embedding types input.
	EmbeddingsByType *interface{} `mandatory:"false" json:"embeddingsByType"`

	// The OCID of the model used in this inference request.
	ModelId *string `mandatory:"false" json:"modelId"`

	// The version of the model.
	ModelVersion *string `mandatory:"false" json:"modelVersion"`

	Usage *Usage `mandatory:"false" json:"usage"`
}

func (m EmbedTextResult) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EmbedTextResult) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *EmbedTextResult) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		Inputs           []string       `json:"inputs"`
		EmbedContents    []embedcontent `json:"embedContents"`
		EmbeddingsByType *interface{}   `json:"embeddingsByType"`
		ModelId          *string        `json:"modelId"`
		ModelVersion     *string        `json:"modelVersion"`
		Usage            *Usage         `json:"usage"`
		Id               *string        `json:"id"`
		Embeddings       [][]float32    `json:"embeddings"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.Inputs = make([]string, len(model.Inputs))
	copy(m.Inputs, model.Inputs)
	m.EmbedContents = make([]EmbedContent, len(model.EmbedContents))
	for i, n := range model.EmbedContents {
		nn, e = n.UnmarshalPolymorphicJSON(n.JsonData)
		if e != nil {
			return e
		}
		if nn != nil {
			m.EmbedContents[i] = nn.(EmbedContent)
		} else {
			m.EmbedContents[i] = nil
		}
	}
	m.EmbeddingsByType = model.EmbeddingsByType

	m.ModelId = model.ModelId

	m.ModelVersion = model.ModelVersion

	m.Usage = model.Usage

	m.Id = model.Id

	m.Embeddings = make([][]float32, len(model.Embeddings))
	for i := range model.Embeddings {
		if model.Embeddings[i] != nil {
			m.Embeddings[i] = make([]float32, len(model.Embeddings[i]))
			copy(m.Embeddings[i], model.Embeddings[i])
		}
	}
	return
}
