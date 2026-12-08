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

// OnDemandServingMode The model's serving mode is on-demand serving on a shared infrastructure.
type OnDemandServingMode struct {

	// The ID of the on-demand model or routing profile to use. Use ListModels to list available models and ListRoutingProfiles to list available routing profiles.
	// For Chat, EmbedText, and RerankText, a region-only routing profile requires
	// `<routing-profile-ocid>/<model-id>`.
	// The routing profile must belong to the region receiving the request. The model ID
	// selects the model for this request; it does not change the stored profile.
	// The separator is the first `/` after the complete routing profile OCID. The remaining
	// model ID is preserved, including any `/` characters. Do not URL-encode this value.
	// A direct model ID, including a provider-qualified ID containing `/`, remains a direct
	// model ID and is not interpreted as a routing profile reference.
	// Use a model-bound routing profile's OCID without a model suffix to select its stored
	// model. A region-only profile without a model suffix, a model-bound profile with a
	// model suffix, an empty suffix, and a suffix referencing another routing profile or
	// a dedicated endpoint are invalid. The compound form is supported for Chat, EmbedText,
	// and RerankText only; it does not enable unsupported API/model combinations or other
	// operations using this serving mode. The profile's allowed regions constrain every
	// execution attempt. Providing both a routing profile and the
	// opc-genai-preferred-routing-regions header returns HTTP 400, even if their regions match.
	// Existing profile READ and operation-specific model authorization still apply; the
	// inference compartment is not replaced by the profile's compartment.
	ModelId *string `mandatory:"true" json:"modelId"`
}

func (m OnDemandServingMode) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OnDemandServingMode) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// MarshalJSON marshals to json representation
func (m OnDemandServingMode) MarshalJSON() (buff []byte, e error) {
	type MarshalTypeOnDemandServingMode OnDemandServingMode
	s := struct {
		DiscriminatorParam string `json:"servingType"`
		MarshalTypeOnDemandServingMode
	}{
		"ON_DEMAND",
		(MarshalTypeOnDemandServingMode)(m),
	}

	return json.Marshal(&s)
}
