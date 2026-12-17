package cryptures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// BlockchainOperationsService broadcasts signed transactions and forwards raw
// JSON-RPC requests to chain nodes.
//
// Broadcast is never retried automatically by this SDK, whatever the
// client's retry setting: the API gives up waiting on a slow chain after
// about five seconds and answers 500, but a transaction that was already
// broadcast can still confirm afterwards. Retrying blindly risks spending
// twice. Confirm the transaction is absent (Blockchain.Lookups.GetTransaction
// or Blockchain.Data.GetTransactionHistory) before resending.
type BlockchainOperationsService struct {
	client *Client
}

// ---------------------------------------------------------------------------
// tx.broadcast
// ---------------------------------------------------------------------------

// BroadcastRequest carries an already-signed raw transaction.
type BroadcastRequest struct {
	// TxData is the raw signed transaction (hex or the chain's native
	// serialization), 1-500,000 characters.
	TxData string `json:"txData"`
}

// Broadcast broadcasts an already-built and signed raw transaction. It is
// never retried automatically; see BlockchainOperationsService.
func (s *BlockchainOperationsService) Broadcast(ctx context.Context, chain string, req *BroadcastRequest, opts ...RequestOption) (*TxIDResponse, error) {
	if req == nil {
		return nil, errors.New("cryptures: Broadcast: nil request")
	}
	return doJSON[TxIDResponse](ctx, s.client, &requestSpec{
		method: http.MethodPost,
		path:   pathf("/api/v1/blockchain/operations/transaction/%s/broadcast", chain),
		route:  "/api/v1/blockchain/operations/transaction/{chain}/broadcast",
		body:   req,
	}, opts)
}

// ---------------------------------------------------------------------------
// rpc.gateway
// ---------------------------------------------------------------------------

// RPCRequest is a JSON-RPC 2.0 request forwarded to the chain's node as-is.
type RPCRequest struct {
	// JSONRPC defaults to "2.0" when empty.
	JSONRPC string `json:"jsonrpc"`
	// ID is the request id (an integer or a string), echoed back on the response.
	ID any `json:"id,omitempty"`
	// Method is the node's RPC method name; the available set varies by chain.
	Method string `json:"method"`
	// Params are the method parameters, typically a slice. Their shape
	// depends on Method.
	Params any `json:"params,omitempty"`
}

// RPCResponse is a JSON-RPC 2.0 response, returned as-is from the node. An
// RPC-level failure (bad method, bad params, reverted eth_call) arrives with
// HTTP 200 and a non-nil Error, so always check Error.
type RPCResponse struct {
	JSONRPC string `json:"jsonrpc"`
	// ID is the request id echoed back (an integer or a string).
	ID json.RawMessage `json:"id,omitempty"`
	// Result is present on success; its shape depends on the method.
	Result json.RawMessage `json:"result,omitempty"`
	// Error is present on an RPC-level error instead of Result.
	Error *RPCError `json:"error,omitempty"`
}

// RPCError is a JSON-RPC error object.
type RPCError struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface.
func (e *RPCError) Error() string {
	return fmt.Sprintf("cryptures: JSON-RPC error %d: %s", e.Code, e.Message)
}

// DecodeResult unmarshals Result into v. It returns the RPC error instead if
// the node reported one.
func (r *RPCResponse) DecodeResult(v any) error {
	if r.Error != nil {
		return r.Error
	}
	if len(r.Result) == 0 {
		return errors.New("cryptures: JSON-RPC response has no result")
	}
	return json.Unmarshal(r.Result, v)
}

// RPC forwards a JSON-RPC 2.0 request to the given chain's node and returns
// the node's response. For a state-changing contract call, sign locally and
// use eth_sendRawTransaction; eth_sendTransaction cannot work against these
// shared nodes. RPC calls are not retried automatically, since the method may
// have side effects.
func (s *BlockchainOperationsService) RPC(ctx context.Context, chain string, req *RPCRequest, opts ...RequestOption) (*RPCResponse, error) {
	if req == nil {
		return nil, errors.New("cryptures: RPC: nil request")
	}
	body := *req
	if body.JSONRPC == "" {
		body.JSONRPC = "2.0"
	}
	return doJSON[RPCResponse](ctx, s.client, &requestSpec{
		method: http.MethodPost,
		path:   pathf("/api/v1/blockchain/operations/rpc/%s", chain),
		route:  "/api/v1/blockchain/operations/rpc/{chain}",
		body:   &body,
	}, opts)
}
