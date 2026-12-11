package vip

import (
	"crypto/ecdsa"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	blockrun "github.com/BlockRunAI/blockrun-llm-go"
)

// multiChainRequirement mirrors a 402 that offers both chains with the EVM
// option first, as the gateway does for clients that have not declared a chain.
func multiChainRequirement() string {
	req := blockrun.PaymentRequirement{
		X402Version: 2,
		Accepts: []blockrun.PaymentOption{
			{
				Scheme: "exact", Network: "base", Amount: "1000",
				Asset: blockrun.USDCBase, PayTo: "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
				MaxTimeoutSeconds: 60,
			},
			{
				Scheme: "exact", Network: "solana", Amount: "2000",
				Asset: blockrun.USDCSolanaMainnet, PayTo: "Vote111111111111111111111111111111111111111",
				MaxTimeoutSeconds: 60,
				Extra: map[string]any{
					"feePayer":             "Stake11111111111111111111111111111111111111",
					"recentBlockhash":      testBlockhashA,
					"lastValidBlockHeight": "123456789",
				},
			},
		},
		Resource: blockrun.ResourceInfo{URL: "https://blockrun.ai/api/v1/messages", Description: "test"},
	}
	raw, _ := json.Marshal(req)
	return base64.StdEncoding.EncodeToString(raw)
}

func TestSignSolanaPaymentPrefersSolanaOption(t *testing.T) {
	payload, err := signSolanaPayment(testSolanaKey, "", multiChainRequirement(), "https://blockrun.ai/api/v1/messages")
	if err != nil {
		t.Fatalf("sign Solana payment: %v", err)
	}
	if strings.Contains(payload, blockrun.USDCBase) {
		t.Fatal("Solana signer produced a payload using the Base USDC asset")
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if !strings.Contains(string(raw), blockrun.USDCSolanaMainnet) {
		t.Fatalf("payload does not reference Solana USDC: %s", raw)
	}
}

func TestSignPaymentPrefersBaseOption(t *testing.T) {
	payload, err := signPayment(mustBaseKey(t), multiChainRequirement(), "https://blockrun.ai/api/v1/messages")
	if err != nil {
		t.Fatalf("sign Base payment: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if !strings.Contains(string(raw), `"network":"base"`) || !strings.Contains(string(raw), blockrun.USDCBase) {
		t.Fatalf("EVM signer did not select the Base option: %s", raw)
	}
}

func mustBaseKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := blockrun.GetPrivateKeyFromHex(testWalletKey)
	if err != nil {
		t.Fatalf("test wallet key: %v", err)
	}
	return key
}
