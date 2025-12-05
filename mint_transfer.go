package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/event"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// --- GENERATED BINDINGS START (Adapted from nft.go) ---
// This entire block contains the ABI and necessary structs/methods from your generated file.

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// ReflectionNFTMetaData contains all meta data concerning the contract.
var ReflectionNFTMetaData = &bind.MetaData{
	// Full ABI from your nft.go file
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"numerator\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"ERC2981InvalidDefaultRoyalty\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC2981InvalidDefaultRoyaltyReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"numerator\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"ERC2981InvalidTokenRoyalty\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC2981InvalidTokenRoyaltyReceiver\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC721EnumerableForbiddenBatchMint\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721IncorrectOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721InsufficientApproval\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOperator\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC721InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721NonexistentToken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"ERC721OutOfBoundsIndex\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_fromTokenId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_toTokenId\",\"type\":\"uint256\"}],\"name\":\"BatchMetadataUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"}],\"name\":\"MetadataUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenid\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"ipfsHash\",\"type\":\"string\"}],\"name\":\"TransferWithIPFS\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"contractURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialOwner\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mintFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"salePrice\",\"type\":\"uint256\"}],\"name\":\"royaltyInfo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"safeMint\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_uri\",\"type\":\"string\"}],\"name\":\"setContractURI\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reciever\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"feeNumerator\",\"type\":\"uint96\"}],\"name\":\"setDefaultRoyality\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newMintPrice\",\"type\":\"uint256\"}],\"name\":\"setMintPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"tokenByIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"tokenOfOwnerByIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"tokenURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ReflectionNFT is a Go binding around an Ethereum contract (Original: Bindings).
type ReflectionNFT struct {
	BindingsCaller     // Read-only binding to the contract
	BindingsTransactor // Write-only binding to the contract
	BindingsFilterer   // Log filterer for contract events
}

// BindingsCaller is an auto generated read-only Go binding around an Ethereum contract.
type BindingsCaller struct {
	contract *bind.BoundContract
}

// BindingsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BindingsTransactor struct {
	contract *bind.BoundContract
}

// BindingsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BindingsFilterer struct {
	contract *bind.BoundContract
}

// NewReflectionNFT creates a new instance of ReflectionNFT (Original: NewBindings), bound to a specific deployed contract.
func NewReflectionNFT(address common.Address, backend bind.ContractBackend) (*ReflectionNFT, error) {
	parsed, err := ReflectionNFTMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	contract := bind.NewBoundContract(address, *parsed, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ReflectionNFT{
		BindingsCaller:     BindingsCaller{contract: contract},
		BindingsTransactor: BindingsTransactor{contract: contract},
		BindingsFilterer:   BindingsFilterer{contract: contract},
	}, nil
}

// MintFee is a free data retrieval call binding the contract method 0x13966db5.
// Solidity: function mintFee() view returns(uint256)
func (c *ReflectionNFT) MintFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := c.BindingsCaller.contract.Call(opts, &out, "mintFee")

	if err != nil {
		return nil, err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err
}

// SafeMint is a paid mutator transaction binding the contract method 0x4f494371.
// Solidity: function safeMint(address to, string uri) payable returns()
func (c *ReflectionNFT) SafeMint(
	opts *bind.TransactOpts,
	to common.Address,
	uri string,
) (*types.Transaction, error) {
	return c.BindingsTransactor.contract.Transact(opts, "safeMint", to, uri)
}

// --- GENERATED BINDINGS END ---

// --- START: Configuration Values ---
// Ethereum Configuration
const rpcURL = "https://rpc.sepolia.linea.build" // Linea Mainnet RPC URL
const privateKeyHex = ""
const contractAddressHex = "0xFb78f9147A74aD9Ab8E69ff7067137fB00C3fD9B"
const chainID = 59141 // Linea Testnet Chain ID

// Pinata Configuration (!!! YOU MUST UPDATE THESE !!!)
const pinataAPIKey = ""
const pinataSecretKey = ""
const pinataUploadURL = "https://api.pinata.cloud/pinning/pinJSONToIPFS"

// MongoDB Configuration
const mongoURI = ""
const databaseName = "vir"
const collectionName = "nft"

// Retry Configuration
const maxRetries = 5
const initialBackoff = 2 * time.Second

// --- END: Configuration Values ---

// NFTMetadata represents the structure of the data you read from MongoDB
type NFTMetadata struct {
	ID            string `bson:"_id,omitempty"`
	WalletAddress string `bson:"wallet_address"`
	// Name          string `bson:"name"`
	// Description   string `bson:"description"`
	ImageURL string `bson:"image"` // URL/CID of the image file (e.g., the Foxy image)
	IsMinted bool   `bson:"is_minted"`
}

// PinataMetadata reflects the structure of the JSON to be uploaded to IPFS.
type PinataMetadata struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	BannerImageURL string `json:"banner_image_url,omitempty"`
	Image          string `json:"image"` // This will be the image URL from DB
	ExternalLink   string `json:"external_link,omitempty"`
}

// Global variable to store the MintFee and contract ABI.
var mintFee *big.Int
var contractInstance *ReflectionNFT

// var parsedABI abi.ABI

// pinataUploadJSON uploads a JSON object to Pinata and returns the IPFS URI.
func pinataUploadJSON(ctx context.Context, metadata PinataMetadata) (string, error) {
	if pinataAPIKey == "YOUR_PINATA_API_KEY" || pinataSecretKey == "YOUR_PINATA_SECRET_API_KEY" {
		return "", errors.New("Pinata API key or secret not configured. Please update the constants")
	}

	// 1. Marshal the struct into JSON
	payloadBytes, err := json.Marshal(metadata)
	if err != nil {
		return "", fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// 2. Prepare the HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", pinataUploadURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create Pinata request: %w", err)
	}

	// 3. Set headers for authentication
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("pinata_api_key", pinataAPIKey)
	req.Header.Set("pinata_secret_api_key", pinataSecretKey)

	// 4. Send the request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("pinata request failed: %w", err)
	}
	defer resp.Body.Close()

	// 5. Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read Pinata response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("pinata upload failed with status %d. Response: %s", resp.StatusCode, string(body))
	}

	// 6. Parse the response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse Pinata response JSON: %w", err)
	}

	// Extract CID and return the IPFS URI format
	cid, ok := result["IpfsHash"].(string)
	if !ok || cid == "" {
		return "", errors.New("pinata response missing IpfsHash")
	}

	// Return the URI that the smart contract expects (usually ipfs://<CID>)
	return "https://gateway.pinata.cloud/ipfs/" + cid, nil
}

// withRetry executes a function with exponential backoff on failure.
func withRetry[T any](ctx context.Context, operationName string, op func(ctx context.Context) (T, error)) (T, error) {
	var result T
	var err error
	delay := initialBackoff
	for i := 0; i < maxRetries; i++ {
		result, err = op(ctx)
		if err == nil {
			return result, nil
		}

		// Only retry if it's a transient network error (like context deadline exceeded)
		if !isRetryableError(err) {
			break
		}

		log.Printf("Warning: %s failed (attempt %d/%d). Retrying in %v. Error: %v", operationName, i+1, maxRetries, delay, err)
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case <-time.After(delay):
			delay *= 2 // Exponential backoff
		}
	}
	log.Printf("Error: %s failed after %d attempts. Final error: %v", operationName, maxRetries, err)
	return result, err
}

// isRetryableError checks if an error suggests a transient network issue.
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	// Context deadline exceeded is the primary network failure we aim to catch
	return err.Error() == "context deadline exceeded" ||
		(len(err.Error()) > 4 && err.Error()[:4] == "Post")
}

// extractTokenIDFromReceipt attempts to find the Token ID from the Transfer event in the transaction receipt.
func extractTokenIDFromReceipt(receipt *types.Receipt, contractABI abi.ABI) (*big.Int, error) {
	// 1. Get the Transfer event
	transferEvent, found := contractABI.Events["Transfer"]
	if !found {
		return nil, errors.New("Transfer event not found in contract ABI")
	}

	// 2. Iterate through logs to find the Transfer event
	for _, vLog := range receipt.Logs {
		if len(vLog.Topics) < 3 {
			// Transfer event has 3 indexed topics: Signature, From, To, and TokenID (also indexed)
			continue
		}

		// Check if the log topic matches the Transfer event signature
		if vLog.Topics[0] == transferEvent.ID {
			// Unpack the log data (which should only contain the TokenID if it's the 3rd indexed topic)
			// The TokenID is the third indexed topic (index 3 in Topics array, which is Topics[3]).
			// Since Topics[0] is the signature, Topics[1] is 'from', Topics[2] is 'to', and Topics[3] is 'tokenId'.

			// TokenID is the third indexed argument (Topics[3])
			if len(vLog.Topics) >= 4 {
				// The TokenID is stored in the 4th Topic (index 3)
				tokenID := vLog.Topics[3].Big()
				return tokenID, nil
			}

			// If the TokenID is not indexed, it would be in the data field, but for ERC721
			// standard transfer, it is indexed (Topic[3]). We assume standard indexing here.
			return nil, errors.New("Transfer event found but TokenID topic (index 3) is missing")
		}
	}

	return nil, errors.New("Transfer event not found in transaction receipt logs")
}

func main() {
	// 1. Setup Context and Clients - INCREASED TIMEOUT
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute) // Increased to 5 minutes
	defer cancel()

	// 2. Initialize Ethereum Client
	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer client.Close()
	fmt.Printf("Connected to Ethereum RPC: %s\n", rpcURL)

	// 3. Load Private Key and Wallet Address
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Fatalf("Failed to decode private key: %v", err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatalf("Failed to cast public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("Minter Address: %s\n", fromAddress.Hex())

	// 4. Initialize Contract and ABI
	contractAddress := common.HexToAddress(contractAddressHex)
	contractInstance, err = NewReflectionNFT(contractAddress, client)
	if err != nil {
		log.Fatalf("Failed to instantiate contract: %v", err)
	}

	// Parse ABI once for event extraction later
	parsedABi, err := ReflectionNFTMetaData.GetAbi()
	if err != nil {
		log.Fatalf("Failed to parse contract ABI: %v", err)
	}

	// 5. Initialize MongoDB Client
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: v", err)
	}
	defer func() {
		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Fatalf("Failed to disconnect from MongoDB: v", err)
		}
	}()
	collection := mongoClient.Database(databaseName).Collection(collectionName)
	fmt.Printf("Connected to MongoDB database: %s\n", databaseName)

	// 6. Fetch Mint Fee
	callOpts := &bind.CallOpts{Context: ctx}
	mintFee, err = contractInstance.MintFee(callOpts)
	if err != nil {
		log.Fatalf("Failed to fetch MintFee from contract: %v", err)
	}
	ethAmount := new(big.Float).Quo(new(big.Float).SetInt(mintFee), big.NewFloat(1e18))
	fmt.Printf("Required Mint Fee: %s Wei (%s ETH)\n", mintFee.String(), ethAmount.String())

	// 7. Query Pending Mints
	filter := bson.M{"is_minted": false}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		log.Fatalf("Failed to query MongoDB: %v", err)
	}
	defer cursor.Close(ctx)

	var pendingMints []NFTMetadata
	if err := cursor.All(ctx, &pendingMints); err != nil {
		log.Fatalf("Failed to decode MongoDB results: v", err)
	}

	fmt.Printf("\nFound %d pending NFT mints.\n", len(pendingMints))

	// 8. Process Each Mint Request
	for i, mintData := range pendingMints {
		fmt.Printf("\n--- Processing Mint %d/%d: Wallet %s ---\n", i+1, len(pendingMints), mintData.WalletAddress)

		recipientAddress := common.HexToAddress(mintData.WalletAddress)

		if len(mintData.ImageURL) == 0 {
			log.Printf("Skipping mint for %s: Image URL is empty in DB.", recipientAddress.Hex())
			continue
		}

		// --- IPFS Metadata Generation and Upload ---
		metadata := PinataMetadata{
			Name:        "Initial NFT",
			Description: "Initial NFT",
			Image:       mintData.ImageURL,
			// Using fixed values from your template for these fields:
			BannerImageURL: "",
			ExternalLink:   "",
		}

		// Upload the metadata JSON to Pinata
		tokenURI, err := pinataUploadJSON(ctx, metadata)
		if err != nil {
			log.Printf("Error uploading metadata to Pinata for %s: %v", recipientAddress.Hex(), err)
			continue
		}

		fmt.Printf("Successfully uploaded NFT metadata. Token URI: %s\n", tokenURI)
		// --- End IPFS ---

		// Create TransactOpts
		// RPC Call 1: Get Nonce
		nonce, err := withRetry(ctx, "PendingNonceAt", func(ctx context.Context) (uint64, error) {
			return client.PendingNonceAt(ctx, fromAddress)
		})
		if err != nil {
			log.Printf("Error getting nonce for %s: %v", fromAddress.Hex(), err)
			continue
		}

		// RPC Call 2-4: Get Gas Parameters
		gasTipCap, err := withRetry(ctx, "SuggestGasTipCap", func(ctx context.Context) (*big.Int, error) {
			return client.SuggestGasTipCap(ctx)
		})
		if err != nil {
			log.Printf("Error getting gas tip cap: %v", err)
			continue
		}
		header, err := withRetry(ctx, "HeaderByNumber", func(ctx context.Context) (*types.Header, error) {
			return client.HeaderByNumber(ctx, nil)
		})
		if err != nil {
			log.Printf("Error getting latest block header: %v", err)
			continue
		}
		gasFeeCap := new(big.Int).Add(
			gasTipCap,
			new(big.Int).Mul(header.BaseFee, big.NewInt(2)),
		)

		auth, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(chainID))
		if err != nil {
			log.Fatalf("Failed to create transactor: %v", err)
		}

		// Configure transaction options
		auth.Nonce = big.NewInt(int64(nonce))
		auth.Value = mintFee           // ETH value sent with the transaction
		auth.GasLimit = uint64(500000) // Safe gas limit
		auth.GasTipCap = gasTipCap
		auth.GasFeeCap = gasFeeCap
		auth.Context = ctx

		fmt.Printf("Attempting safeMint to %s with generated URI: %s\n", recipientAddress.Hex(), tokenURI)

		// 9. Execute Transaction - Using the Pinata-generated tokenURI
		tx, err := contractInstance.SafeMint(auth, recipientAddress, tokenURI)
		if err != nil {
			log.Printf("Transaction submission failed for %s: %v", recipientAddress.Hex(), err)
			continue
		}

		// Print transaction info
		log.Printf("--- TRANSACTION SENT SUCCESSFULLY ---")
		log.Printf("Tx Hash: %s", tx.Hash().Hex())
		log.Printf("Lineascan URL: https://lineascan.build/tx/%s", tx.Hash().Hex())
		log.Printf("Waiting for transaction confirmation...")

		// 10. Wait for Confirmation
		receipt, err := withRetry(ctx, "WaitMined", func(ctx context.Context) (*types.Receipt, error) {
			return bind.WaitMined(ctx, client, tx)
		})
		if err != nil {
			log.Printf("Transaction failed to mine: %v", err)
			continue
		}

		if receipt.Status != types.ReceiptStatusSuccessful {
			log.Printf("Transaction mined but failed on-chain (reverted). Receipt: %+v", receipt)
			continue
		}

		log.Printf("Mint successful! Tx Hash: %s, Block: %d", tx.Hash().Hex(), receipt.BlockNumber.Uint64())

		// --- 11. Extract Token ID from Receipt ---
		tokenID, err := extractTokenIDFromReceipt(receipt, *parsedABi)
		if err != nil {
			log.Printf("Warning: Could not extract Token ID from receipt for Tx %s: %v", tx.Hash().Hex(), err)
			// Continue with DB update, but without the token ID
			tokenID = big.NewInt(0) // Use 0 or handle as nil in MongoDB update
		} else {
			fmt.Printf("Extracted NFT Token ID: %s\n", tokenID.String())
		}

		finalTxHash := tx.Hash()

		// 12. Update MongoDB Record
		// Prepare the update map
		updateFields := bson.M{
			"is_minted":       true,
			"mint_tx_hash":    finalTxHash.Hex(),
			"final_token_uri": tokenURI, // Store the final token URI
		}

		if tokenID.Cmp(big.NewInt(0)) != 0 {
			updateFields["token_id"] = tokenID.String() // Store as string for MongoDB
		}

		update := bson.M{"$set": updateFields}

		fmt.Println("upopppppppppp", mintData.ID, update)
		id, _ := primitive.ObjectIDFromHex(mintData.ID)
		_, err = collection.UpdateOne(ctx, bson.M{"_id": id}, update)
		if err != nil {
			log.Printf("Failed to update MongoDB for ID %s: %v", mintData.ID, err)
		} else {
			fmt.Printf("Successfully updated MongoDB record for %s.\n", mintData.WalletAddress)
		}

		// Wait a bit before sending the next transaction
		time.Sleep(5 * time.Second)
	}

	fmt.Println("\nAll pending mints processed. Script finished.")
}
