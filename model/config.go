package model

// ChainInfo represents a supported blockchain.
type ChainInfo struct {
	ID                   int    `json:"id"`
	Chain                string `json:"chain"`
	ChainDesc            string `json:"chainDesc"`
	BaseChainSymbol      string `json:"baseChainSymbol"`
	BaseChainCoin        string `json:"baseChainCoin"`
	Decimals             int    `json:"decimals"`
	Enable               bool   `json:"enable"`
	WalletConnectEnable  bool   `json:"walletConnectEnable"`
	EIP1559Support       bool   `json:"EIP1559Support"`
	TxConfirmCount       int64  `json:"txConfirmCount"`
	ChainID              int64  `json:"chainId"`
}

// FiatInfo represents a supported fiat currency.
type FiatInfo struct {
	FiatCode    string `json:"fiatCode"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// CoinInfo represents a supported cryptocurrency.
type CoinInfo struct {
	ID              int    `json:"id"`
	Chain           string `json:"chain"`
	ChainCode       string `json:"chainCode"`
	CoinCode        string `json:"coinCode"`
	ContractAddress string `json:"contractAddress"`
	CoinDesc        string `json:"coinDesc"`
	IsToken         bool   `json:"isToken"`
	Enable          bool   `json:"enable"`
	Decimals        int64  `json:"decimals"`
}
