package cryptures

// BlockchainService groups the blockchain-domain operations: chain data and
// market data, transaction broadcasting, fee estimation, chain lookups, NFTs,
// and IPFS storage.
type BlockchainService struct {
	// Data covers balances, transaction history, portfolios, exchange rates,
	// address screening, and market data.
	Data *BlockchainDataService
	// Operations covers broadcasting signed transactions and the raw JSON-RPC
	// gateway.
	Operations *BlockchainOperationsService
	// Fee covers network fee tiers and EVM gas estimation.
	Fee *BlockchainFeeService
	// Lookups covers transactions by hash, blocks, token metadata, and UTXOs.
	Lookups *BlockchainLookupsService
	// NFT covers NFT collection listings and token ownership.
	NFT *BlockchainNFTService
	// Storage covers IPFS uploads.
	Storage *BlockchainStorageService
}

// TxIDResponse is returned by Broadcast.
type TxIDResponse struct {
	// TxID is the broadcast transaction hash/id.
	TxID string `json:"txId"`
}
