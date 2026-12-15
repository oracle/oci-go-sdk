// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

package generativeaiinference

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"net/http"
	"strings"
)

// ChatRequest wrapper for the Chat operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/generativeaiinference/Chat.go.html to see an example of how to use ChatRequest.
type ChatRequest struct {

	// Details of the conversation for the model to respond.
	ChatDetails `contributesTo:"body"`

	// A token that uniquely identifies a request so it can be retried in case of a timeout or
	// server error without risk of executing that same action again. Retry tokens expire after 24
	// hours, but can be invalidated before that, in case of conflicting operations. For example, if a resource is deleted and purged from the system, then a retry of the original creation request
	// is rejected.
	OpcRetryToken *string `mandatory:"false" contributesTo:"header" name:"opc-retry-token"`

	// The client request ID for tracing.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Optional JSON metadata used to select a Guardrails system version, for example `{"guardrailVersion":"1.1.2"}`.
	OpcGuardrailMetadata *string `mandatory:"false" contributesTo:"header" name:"opc-guardrail-metadata"`

	// A comma-separated, unordered set of OCI public region identifiers that restricts
	// model execution to the listed regions. Generative AI selects an eligible execution
	// region only from this set, and all retries remain within the set. List order and
	// duplicate identifiers do not specify priority, weight, or failover order.
	// If no listed region is eligible, the request returns HTTP 503 without falling back
	// to an unlisted region or implicitly adding the entry region. The entry region
	// receives, validates, and coordinates the request even when it is not listed, but
	// model inference executes only in an eligible listed region.
	// If the header is omitted, existing ordinary or routing-profile behavior applies.
	// Values are trimmed, compared case-insensitively, normalized to lowercase, and
	// de-duplicated. Each identifier must contain no more than 64 ASCII characters and
	// must belong to the same realm as the entry region. Invalid values or repeated
	// physical occurrences of the header return HTTP 400.
	// The complete raw header value must contain only ASCII characters and must not
	// exceed 4096 characters. Commas, duplicate identifiers, and whitespace count toward
	// this limit. The limit is checked before splitting, trimming, normalization, or
	// de-duplication. Values exceeding the limit return HTTP 400.
	// The header does not require additional signature coverage. Existing authentication
	// and authorization requirements continue to apply.
	OpcGenaiPreferredRoutingRegions *string `mandatory:"false" contributesTo:"header" name:"opc-genai-preferred-routing-regions"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ChatRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ChatRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ChatRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ChatRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ChatRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ChatResponse wrapper for the Chat operation
type ChatResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// The ChatResult instance
	ChatResult `presentIn:"body"`

	// For optimistic concurrency control. See `if-match`.
	Etag *string `presentIn:"header" name:"etag"`

	// Unique Oracle-assigned identifier for the request. If you need to contact
	// Oracle about a particular request, please provide the request ID.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// Provides deprecation details for models, included only when a model is deprecated.
	ModelDeprecationInfo *string `presentIn:"header" name:"model-deprecation-info"`
}

func (response ChatResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ChatResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}
