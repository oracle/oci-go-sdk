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

// ApplyGuardrailsDetails Details for applying guardrails to the input content.
// Case 1: Use `input` for simple single-text moderation. Existing customers can continue to
// use this field for the current text-only flow.
// Case 2: Use `multimodalInput` for moderation over text, image, or a combination of both.
// `multimodalInput` supports a single text item, an array of text items only, an array of
// images only, or a mixed ordered combination of text and image items.
// Clients may provide `input`, `multimodalInput`, or both. At least one of these fields must
// be provided. If both `input` and `multimodalInput` are provided, the service will process
// `input` and discard `multimodalInput`.
type ApplyGuardrailsDetails struct {
	GuardrailConfigs *GuardrailConfigs `mandatory:"true" json:"guardrailConfigs"`

	// The OCID of the compartment to apply guardrails.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	Input GuardrailsInput `mandatory:"false" json:"input"`

	// An ordered list of text and image inputs for multimodal guardrail evaluation. This field supports a single text item, an array of text items only, an array of images only, or a mixed ordered combination of text and image items. If both `input` and `multimodalInput` are provided, this field is ignored.
	MultimodalInput []GuardrailsInput `mandatory:"false" json:"multimodalInput"`

	GuardrailVersionConfig *GuardrailVersionConfig `mandatory:"false" json:"guardrailVersionConfig"`
}

func (m ApplyGuardrailsDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ApplyGuardrailsDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *ApplyGuardrailsDetails) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		Input                  guardrailsinput         `json:"input"`
		MultimodalInput        []guardrailsinput       `json:"multimodalInput"`
		GuardrailVersionConfig *GuardrailVersionConfig `json:"guardrailVersionConfig"`
		GuardrailConfigs       *GuardrailConfigs       `json:"guardrailConfigs"`
		CompartmentId          *string                 `json:"compartmentId"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	nn, e = model.Input.UnmarshalPolymorphicJSON(model.Input.JsonData)
	if e != nil {
		return
	}
	if nn != nil {
		m.Input = nn.(GuardrailsInput)
	} else {
		m.Input = nil
	}

	m.MultimodalInput = make([]GuardrailsInput, len(model.MultimodalInput))
	for i, n := range model.MultimodalInput {
		nn, e = n.UnmarshalPolymorphicJSON(n.JsonData)
		if e != nil {
			return e
		}
		if nn != nil {
			m.MultimodalInput[i] = nn.(GuardrailsInput)
		} else {
			m.MultimodalInput[i] = nil
		}
	}
	m.GuardrailVersionConfig = model.GuardrailVersionConfig

	m.GuardrailConfigs = model.GuardrailConfigs

	m.CompartmentId = model.CompartmentId

	return
}
