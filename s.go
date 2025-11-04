package token2022

import (
	"encoding/json"
	"math"
	"strconv"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gridexswap/chain-follower/parser/common"
	"github.com/gridexswap/utils/math/decimal"
	"github.com/samber/lo"
)

type (
	InstructionData[T any] struct {
		Info T      `json:"info"`
		Type string `json:"type"`
	}

	InitializeAccount struct {
		token.InitializeAccount
	}
	InitializeAccount2 struct {
		token.InitializeAccount2
	}
	InitializeAccount3 struct {
		token.InitializeAccount3
	}

	Transfer struct {
		token.Transfer
	}
	TransferChecked struct {
		token.TransferChecked
	}

	KnownInstruction struct {
		Type string `json:"type"`
	}
)

func (m InitializeAccount) MarshalJSON() ([]byte, error) {
	return json.Marshal(&InstructionData[map[string]any]{
		Type: "initializeAccount",
		Info: map[string]any{
			"account": m.GetAccount().PublicKey,
			"mint":    m.GetMintAccount().PublicKey,
			"owner":   m.GetOwnerAccount().PublicKey,
		},
	})
}

func (m InitializeAccount2) MarshalJSON() ([]byte, error) {
	return json.Marshal(&InstructionData[map[string]any]{
		Type: "initializeAccount2",
		Info: map[string]any{
			"account": m.GetAccount().PublicKey,
			"mint":    m.GetMintAccount().PublicKey,
			"owner":   m.Owner,
		},
	})
}

func (m InitializeAccount3) MarshalJSON() ([]byte, error) {
	return json.Marshal(&InstructionData[map[string]any]{
		Type: "initializeAccount3",
		Info: map[string]any{
			"account": m.GetAccount().PublicKey,
			"mint":    m.GetMintAccount().PublicKey,
			"owner":   m.Owner,
		},
	})
}

func (m Transfer) MarshalJSON() ([]byte, error) {
	info := map[string]any{
		"source":      m.GetSourceAccount().PublicKey,
		"destination": m.GetDestinationAccount().PublicKey,
		"amount":      uint2str(*m.Amount),
	}
	if len(m.Signers) <= 1 {
		info["authority"] = m.GetOwnerAccount().PublicKey // owner or delegate ?
	} else {
		info["multisigAuthority"] = m.GetOwnerAccount().PublicKey
		info["signers"] = lo.Map(m.Signers, func(item *solana.AccountMeta, index int) solana.PublicKey {
			return item.PublicKey
		})
	}
	return json.Marshal(&InstructionData[map[string]any]{
		Type: "transfer",
		Info: info,
	})
}

func (m TransferChecked) MarshalJSON() ([]byte, error) {
	info := map[string]any{
		"source":      m.GetSourceAccount().PublicKey,
		"destination": m.GetDestinationAccount().PublicKey,
		"mint":        m.GetMintAccount().PublicKey,
		"tokenAmount": map[string]any{
			"amount":         uint2str(*m.Amount),
			"decimals":       *m.Decimals,
			"uiAmount":       float64(*m.Amount) / math.Pow(10, float64(*m.Decimals)),
			"uiAmountString": decimal.NewFromUint64(*m.Amount, int(*m.Decimals)),
		},
	}
	if len(m.Signers) <= 1 {
		info["authority"] = m.GetOwnerAccount().PublicKey // owner or delegate ?
	} else {
		info["multisigAuthority"] = m.GetOwnerAccount().PublicKey
		info["signers"] = lo.Map(m.Signers, func(item *solana.AccountMeta, index int) solana.PublicKey {
			return item.PublicKey
		})
	}
	return json.Marshal(&InstructionData[map[string]any]{
		Type: "transferChecked",
		Info: info,
	})
}

func uint2str(n uint64) string {
	return strconv.FormatUint(n, 10)
}

func ParseToken2022Instruction(accounts []solana.PublicKey, data []byte) (tag byte, instruction any, ok bool, err error) {
	di := common.DataIter(data)
	tag, rest, err := di.SplitFirst()
	if err != nil {
		return
	}
	ok = true
	switch tag {
	case 1:
		instruction, err = parseInitializeAccount(accounts, rest)
	case 3:
		instruction, err = parseTransfer(accounts, rest)
	case 12:
		instruction, err = parseTransferChecked(accounts, rest)
	case 16:
		instruction, err = parseInitializeAccount2(accounts, rest)
	case 18:
		instruction, err = parseInitializeAccount3(accounts, rest)
	case 0:
		instruction = &KnownInstruction{
			Type: "InitializeMint",
		}
	case 2:
		instruction = &KnownInstruction{
			Type: "InitializeMultisig",
		}
	case 4:
		instruction = &KnownInstruction{
			Type: "Approve",
		}
	case 5:
		instruction = &KnownInstruction{
			Type: "Revoke",
		}
	case 6:
		instruction = &KnownInstruction{
			Type: "SetAuthority",
		}
	case 7:
		instruction = &KnownInstruction{
			Type: "MintTo",
		}
	case 8:
		instruction = &KnownInstruction{
			Type: "Burn",
		}
	case 9:
		instruction = &KnownInstruction{
			Type: "CloseAccount",
		}
	case 10:
		instruction = &KnownInstruction{
			Type: "FreezeAccount",
		}
	case 11:
		instruction = &KnownInstruction{
			Type: "ThawAccount",
		}
	case 13:
		instruction = &KnownInstruction{
			Type: "ApproveChecked",
		}
	case 14:
		instruction = &KnownInstruction{
			Type: "MintToChecked",
		}
	case 15:
		instruction = &KnownInstruction{
			Type: "BurnChecked",
		}
	case 17:
		instruction = &KnownInstruction{
			Type: "SyncNative",
		}
	case 19:
		instruction = &KnownInstruction{
			Type: "InitializeMultisig2",
		}
	case 20:
		instruction = &KnownInstruction{
			Type: "InitializeMint2",
		}
	case 21:
		instruction = &KnownInstruction{
			Type: "GetAccountDataSize",
		}
	case 22:
		instruction = &KnownInstruction{
			Type: "InitializeImmutableOwner",
		}
	case 23:
		instruction = &KnownInstruction{
			Type: "AmountToUiAmount",
		}
	case 24:
		instruction = &KnownInstruction{
			Type: "UiAmountToAmount",
		}
	case 25:
		instruction = &KnownInstruction{
			Type: "InitializeMintCloseAuthority",
		}
	case 26:
		instruction = &KnownInstruction{
			Type: "TransferFeeExtension",
		}
	case 27:
		instruction = &KnownInstruction{
			Type: "ConfidentialTransferExtension",
		}
	case 28:
		instruction = &KnownInstruction{
			Type: "DefaultAccountStateExtension",
		}
	case 29:
		instruction = &KnownInstruction{
			Type: "Reallocate",
		}
	case 30:
		instruction = &KnownInstruction{
			Type: "MemoTransferExtension",
		}
	case 31:
		instruction = &KnownInstruction{
			Type: "CreateNativeMint",
		}
	case 32:
		instruction = &KnownInstruction{
			Type: "InitializeNonTransferableMint",
		}
	case 33:
		instruction = &KnownInstruction{
			Type: "InterestBearingMintExtension",
		}
	case 34:
		instruction = &KnownInstruction{
			Type: "CpiGuardExtension",
		}
	case 35:
		instruction = &KnownInstruction{
			Type: "InitializePermanentDelegate",
		}
	case 36:
		instruction = &KnownInstruction{
			Type: "TransferHookExtension",
		}
	case 37:
		instruction = &KnownInstruction{
			Type: "ConfidentialTransferFeeExtension",
		}
	case 38:
		instruction = &KnownInstruction{
			Type: "WithdrawExcessLamports",
		}
	case 39:
		instruction = &KnownInstruction{
			Type: "MetadataPointerExtension",
		}
	case 40:
		instruction = &KnownInstruction{
			Type: "GroupPointerExtension",
		}
	case 41:
		instruction = &KnownInstruction{
			Type: "GroupMemberPointerExtension",
		}
	case 42:
		instruction = &KnownInstruction{
			Type: "ConfidentialMintBurnExtension",
		}
	case 43:
		instruction = &KnownInstruction{
			Type: "ScaledUiAmountExtension",
		}
	case 44:
		instruction = &KnownInstruction{
			Type: "PausableExtension",
		}
	default:
		if len(data) < 8 {
			ok = false
			return
		}
		switch [8]byte(data[:8]) {
		case [8]byte{210, 225, 30, 162, 88, 184, 77, 141}:
			instruction = &KnownInstruction{
				Type: "TokenMetadataInitialize",
			}
		case [8]byte{250, 166, 180, 250, 13, 12, 184, 70}:
			instruction = &KnownInstruction{
				Type: "TokenMetadataEmit",
			}
		case [8]byte{221, 233, 49, 45, 181, 202, 220, 200}:
			instruction = &KnownInstruction{
				Type: "TokenMetadataUpdateField",
			}
		case [8]byte{234, 18, 32, 56, 89, 141, 37, 181}:
			instruction = &KnownInstruction{
				Type: "TokenMetadataRemoveKey",
			}
		case [8]byte{215, 228, 166, 228, 84, 100, 86, 123}:
			instruction = &KnownInstruction{
				Type: "TokenMetadataUpdateAuthority",
			}

		case [8]byte{121, 113, 108, 39, 54, 51, 0, 4}:
			instruction = &KnownInstruction{
				Type: "TokenGroupInitialize",
			}
		case [8]byte{108, 37, 171, 143, 248, 30, 18, 110}:
			instruction = &KnownInstruction{
				Type: "TokenGroupUpdateGroupMaxSize",
			}
		case [8]byte{161, 105, 88, 1, 237, 221, 216, 203}:
			instruction = &KnownInstruction{
				Type: "TokenGroupUpdateGroupAuthority",
			}
		case [8]byte{152, 32, 222, 176, 223, 237, 116, 134}:
			instruction = &KnownInstruction{
				Type: "TokenGroupInitializeMember",
			}
		default:
			ok = false
		}
	}
	return
}

func parseInitializeAccount(accounts []solana.PublicKey, data []byte) (parsed InitializeAccount, err error) {
	if err = parsed.UnmarshalWithDecoder(bin.NewBinDecoder(data)); err != nil {
		return
	}
	if len(accounts) < 4 {
		return parsed, common.ErrBadAccountLength
	}
	parsed.AccountMetaSlice = make([]*solana.AccountMeta, 4)
	parsed.SetAccount(accounts[0])
	parsed.SetMintAccount(accounts[1])
	parsed.SetOwnerAccount(accounts[2])
	parsed.SetSysVarRentPubkeyAccount(accounts[3])
	return
}

func parseInitializeAccount2(accounts []solana.PublicKey, data []byte) (parsed InitializeAccount2, err error) {
	if err = parsed.UnmarshalWithDecoder(bin.NewBinDecoder(data)); err != nil {
		return
	}
	if len(accounts) < 3 {
		return parsed, common.ErrBadAccountLength
	}
	parsed.AccountMetaSlice = make([]*solana.AccountMeta, 3)
	parsed.SetAccount(accounts[0])
	parsed.SetMintAccount(accounts[1])
	parsed.SetSysVarRentPubkeyAccount(accounts[2])
	return
}

func parseInitializeAccount3(accounts []solana.PublicKey, data []byte) (parsed InitializeAccount3, err error) {
	if err = parsed.UnmarshalWithDecoder(bin.NewBinDecoder(data)); err != nil {
		return
	}
	if len(accounts) < 2 {
		return parsed, common.ErrBadAccountLength
	}
	parsed.AccountMetaSlice = make([]*solana.AccountMeta, 2)
	parsed.SetAccount(accounts[0])
	parsed.SetMintAccount(accounts[1])
	return
}

func parseTransfer(accounts []solana.PublicKey, data []byte) (parsed Transfer, err error) {
	if err = parsed.UnmarshalWithDecoder(bin.NewBinDecoder(data)); err != nil {
		return parsed, err
	}
	if len(accounts) < 3 {
		return parsed, common.ErrBadAccountLength
	}
	parsed.Accounts = make([]*solana.AccountMeta, 3)
	parsed.SetSourceAccount(accounts[0])
	parsed.SetDestinationAccount(accounts[1])
	parsed.SetOwnerAccount(accounts[2])
	parsed.Signers = make([]*solana.AccountMeta, len(accounts)-3)
	for i, item := range accounts[3:] {
		parsed.Signers[i] = solana.NewAccountMeta(item, false, true)
	}
	return
}

func parseTransferChecked(accounts []solana.PublicKey, data []byte) (parsed TransferChecked, err error) {
	if err = parsed.UnmarshalWithDecoder(bin.NewBinDecoder(data)); err != nil {
		return parsed, err
	}
	if len(accounts) < 4 {
		return parsed, common.ErrBadAccountLength
	}
	parsed.Accounts = make([]*solana.AccountMeta, 4)
	parsed.SetSourceAccount(accounts[0])
	parsed.SetMintAccount(accounts[1])
	parsed.SetDestinationAccount(accounts[2])
	parsed.SetOwnerAccount(accounts[3])
	parsed.Signers = make([]*solana.AccountMeta, len(accounts)-4)
	for i, item := range accounts[4:] {
		parsed.Signers[i] = solana.NewAccountMeta(item, false, true)
	}
	return
}
