package test

import (
	"context"
	"testing"

	"github.com/onflow/flow-emulator/convert"
	sdktemplates "github.com/onflow/flow-go-sdk/templates"

	"github.com/onflow/cadence"
	jsoncdc "github.com/onflow/cadence/encoding/json"
	"github.com/onflow/cadence/interpreter"
	"github.com/onflow/flow-go-sdk"
	"github.com/onflow/flow-go-sdk/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/onflow/flow-core-contracts/lib/go/templates"
)

func TestStakingCollectionDeploy(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)

	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)
}

func TestStakingCollectionGetTokens(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	// create regular account

	regAccountAddress, _, regAccountSigner := newAccountWithAddress(b, accountKeys)

	// Add 1Billion tokens to regular account
	mintTokensForAccount(t, b, env, regAccountAddress, "1000000000.0")

	// add a staking collection to a regular account with no locked account
	t.Run("should be able to setup an account with a staking collection", func(t *testing.T) {

		addStakingCollectionToRegAcctWithNoLockedAcctTx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), regAccountAddress)

		signAndSubmit(
			t, b, addStakingCollectionToRegAcctWithNoLockedAcctTx,
			[]flow.Address{regAccountAddress},
			[]crypto.Signer{regAccountSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     regAccountAddress.String(),
			unlockedBalance:    "1000000000.0",
			lockedBalance:      "",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

	t.Run("should be able to get tokens with sufficient balance in normal account", func(t *testing.T) {
		// get tokens with insufficient balance
		// should fail
		getTokensWithInsufficientBalanceTx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), regAccountAddress)
		_ = getTokensWithInsufficientBalanceTx.AddArgument(CadenceUFix64("1000000001.0"))

		signAndSubmit(
			t, b, getTokensWithInsufficientBalanceTx,
			[]flow.Address{regAccountAddress},
			[]crypto.Signer{regAccountSigner},
			true,
		)

		// get tokens with sufficient balance
		getTokensWithSufficientBalanceTx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), regAccountAddress)
		_ = getTokensWithSufficientBalanceTx.AddArgument(CadenceUFix64("1000000000.0"))

		signAndSubmit(
			t, b, getTokensWithSufficientBalanceTx,
			[]flow.Address{regAccountAddress},
			[]crypto.Signer{regAccountSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     regAccountAddress.String(),
			unlockedBalance:    "0.0",
			lockedBalance:      "",
			unlockedTokensUsed: "1000000000.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

	// Create a locked account pair with only tokens in the locked account
	joshAddress, _, joshSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"1000.0", "0.0",
		adminAccountKey, adminAddress, adminSigner)

	// add a staking collection to the main account
	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), joshAddress)
	signAndSubmit(
		t, b, tx,
		[]flow.Address{joshAddress},
		[]crypto.Signer{joshSigner},
		false,
	)

	// get tokens with insufficient balance
	t.Run("should be able to get tokens with sufficient balance in locked account", func(t *testing.T) {
		// Should fail because the amount is too high
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), joshAddress)
		_ = tx.AddArgument(CadenceUFix64("1000000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// Should succeed because the amount is enough
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), joshAddress)
		_ = tx.AddArgument(CadenceUFix64("100.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "0.0",
			lockedBalance:      "900.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "100.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

	// Create a locked account pair with only tokens in the unlocked account
	maxAddress, _, maxSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"0.0", "1000.0",
		adminAccountKey, adminAddress, adminSigner)

	// add a staking collection to the main account
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), maxAddress)

	signAndSubmit(
		t, b, tx,
		[]flow.Address{maxAddress},
		[]crypto.Signer{maxSigner},
		false,
	)

	// get tokens with insufficient balance
	t.Run("should be able to get tokens with sufficient balance in the unlocked account", func(t *testing.T) {
		// Should fail because the amount is too high
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), maxAddress)
		_ = tx.AddArgument(CadenceUFix64("1000000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{maxAddress},
			[]crypto.Signer{maxSigner},
			true,
		)

		// Should succeed because the amount is enough
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), maxAddress)
		_ = tx.AddArgument(CadenceUFix64("100.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{maxAddress},
			[]crypto.Signer{maxSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     maxAddress.String(),
			unlockedBalance:    "900.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "100.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

	// Create a locked account pair with tokens in both accounts
	jeffAddress, _, jeffSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"1000.0", "1000.0",
		adminAccountKey, adminAddress, adminSigner)

	// add a staking collection to the main account
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress)

	signAndSubmit(
		t, b, tx,
		[]flow.Address{jeffAddress},
		[]crypto.Signer{jeffSigner},
		false,
	)

	t.Run("should be able to get tokens with sufficient balance in both accounts", func(t *testing.T) {
		// Should fail because there is enough in locked account, but not enough in unlocked account
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), jeffAddress)
		_ = tx.AddArgument(CadenceUFix64("1000000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress},
			[]crypto.Signer{jeffSigner},
			true,
		)

		// Should succeed because there is enough sum in both accounts, should increase both used numbers
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionGetTokensScript(env), jeffAddress)
		_ = tx.AddArgument(CadenceUFix64("1500.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress},
			[]crypto.Signer{jeffSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress.String(),
			unlockedBalance:    "500.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "500.0",
			lockedTokensUsed:   "1000.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})
}

func TestStakingCollectionDepositTokens(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	// create regular account
	regAccountAddress, _, regAccountSigner := newAccountWithAddress(b, accountKeys)
	// Add 1Billion tokens to regular account
	mintTokensForAccount(t, b, env, regAccountAddress, "1000000000.0")
	addStakingCollectionToRegAcctWithNoLockedAcctTx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), regAccountAddress)
	signAndSubmit(
		t, b, addStakingCollectionToRegAcctWithNoLockedAcctTx,
		[]flow.Address{regAccountAddress},
		[]crypto.Signer{regAccountSigner},
		false,
	)

	t.Run("should be able to get and deposit tokens from just normal account", func(t *testing.T) {
		// deposit tokens with sufficient balance
		getTokensWithSufficientBalanceTx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionDepositTokensScript(env), regAccountAddress)
		_ = getTokensWithSufficientBalanceTx.AddArgument(CadenceUFix64("1000000000.0"))

		signAndSubmit(
			t, b, getTokensWithSufficientBalanceTx,
			[]flow.Address{regAccountAddress},
			[]crypto.Signer{regAccountSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     regAccountAddress.String(),
			unlockedBalance:    "1000000000.0",
			lockedBalance:      "",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

	// Create a locked account pair with only tokens in the locked account
	joshAddress, _, joshSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"1000.0", "0.0",
		adminAccountKey, adminAddress, adminSigner)

	// add a staking collection to the main account
	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), joshAddress)
	signAndSubmit(
		t, b, tx,
		[]flow.Address{joshAddress},
		[]crypto.Signer{joshSigner},
		false,
	)

	t.Run("should be able to get and deposit tokens with sufficient balance in locked account", func(t *testing.T) {
		// Should succeed because the amount is enough
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionDepositTokensScript(env), joshAddress)
		_ = tx.AddArgument(CadenceUFix64("100.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "0.0",
			lockedBalance:      "1000.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

	// Create a locked account pair with tokens in both accounts
	jeffAddress, _, jeffSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"1000.0", "1000.0",
		adminAccountKey, adminAddress, adminSigner)

	// add a staking collection to the main account
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress)
	signAndSubmit(
		t, b, tx,
		[]flow.Address{jeffAddress},
		[]crypto.Signer{jeffSigner},
		false,
	)

	t.Run("should be able to get tokens with sufficient balance in both accounts", func(t *testing.T) {

		// Should succeed because there is enough sum in both accounts, should increase both used numbers
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionDepositTokensScript(env), jeffAddress)
		_ = tx.AddArgument(CadenceUFix64("1500.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress},
			[]crypto.Signer{jeffSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress.String(),
			unlockedBalance:    "1000.0",
			lockedBalance:      "1000.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})
}

func TestStakingCollectionRegisterNode(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	idTableAddress, _ := initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	// Change the delegator staking minimum to zero
	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateChangeDelegatorMinimumsScript(env), idTableAddress)

	tx.AddArgument(CadenceUFix64("0.0"))

	signAndSubmit(
		t, b, tx,
		[]flow.Address{idTableAddress},
		[]crypto.Signer{IDTableSigner},
		false,
	)

	// Create regular accounts
	userAddresses, _, userSigners := registerAndMintManyAccounts(t, b, env, accountKeys, 4)
	_, adminStakingKey, adminStakingPOP, _, adminNetworkingKey := generateKeysForNodeRegistration(t)

	var amountToCommit interpreter.UFix64Value = interpreter.NewUnmeteredUFix64ValueWithInteger(480000)

	// and register a normal node outside of the collection
	registerNode(t, b, env,
		userAddresses[0],
		userSigners[0],
		adminID,
		getNetworkingAddress(admin),
		adminNetworkingKey,
		adminStakingKey,
		adminStakingPOP,
		amountToCommit,
		amountToCommit,
		1,
		false)

	// register a normal delegator outside of the collection
	registerDelegator(t, b, env,
		userAddresses[0],
		userSigners[0],
		adminID,
		false)

	// end staking auction and epoch, then pay rewards
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateEndEpochScript(env), flow.HexToAddress(env.IDTableAddress))
	ids := make([]string, 1)
	ids[0] = adminID
	approvedNodeIDs := generateCadenceNodeDictionary(ids)

	err := tx.AddArgument(approvedNodeIDs)
	require.NoError(t, err)
	signAndSubmit(
		t, b, tx,
		[]flow.Address{flow.HexToAddress(env.IDTableAddress)},
		[]crypto.Signer{IDTableSigner},
		false,
	)
	tx = createTxWithTemplateAndAuthorizer(b, templates.GeneratePayRewardsScript(env), flow.HexToAddress(env.IDTableAddress))
	signAndSubmit(
		t, b, tx,
		[]flow.Address{flow.HexToAddress(env.IDTableAddress)},
		[]crypto.Signer{IDTableSigner},
		false,
	)

	t.Run("Should be able to set up staking collection, which moves the node and delegator to the collection", func(t *testing.T) {

		// setup the staking collection which should put the normal node and delegator in the collection
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), userAddresses[0])

		signAndSubmit(
			t, b, tx,
			[]flow.Address{userAddresses[0]},
			[]crypto.Signer{userSigners[0]},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     userAddresses[0].String(),
			unlockedBalance:    "999520000.0",
			lockedBalance:      "",
			unlockedTokensUsed: "480000.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "",
			nodes:              []string{adminID},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: adminID, id: 1}},
		})

		// should be false if the node doesn't exist
		result := executeScriptAndCheck(t, b, templates.GenerateCollectionGetDoesStakeExistScript(env), [][]byte{jsoncdc.MustEncode(cadence.Address(userAddresses[0])), jsoncdc.MustEncode(cadence.String(joshID)), jsoncdc.MustEncode(cadence.NewOptional(nil))})
		assertEqual(t, cadence.NewBool(false), result)

		// should be false if the delegator doesn't exist
		result = executeScriptAndCheck(t, b, templates.GenerateCollectionGetDoesStakeExistScript(env), [][]byte{jsoncdc.MustEncode(cadence.Address(userAddresses[0])), jsoncdc.MustEncode(cadence.String(adminID)), jsoncdc.MustEncode(cadence.NewOptional(cadence.NewUInt32(2)))})
		assertEqual(t, cadence.NewBool(false), result)

		result = executeScriptAndCheck(t, b, templates.GenerateGetRewardBalanceScript(env), [][]byte{jsoncdc.MustEncode(cadence.String(adminID))})
		assertEqual(t, CadenceUFix64("1249999.9968"), result)
	})

	// Create a locked account pair with tokens in both accounts
	joshAddress, _, joshSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"1000000.0", "1000000.0",
		adminAccountKey, adminAddress, adminSigner)
	_, joshStakingKey, joshStakingPOP, _, joshNetworkingKey := generateKeysForNodeRegistration(t)

	// Register a node and a delegator in the locked account
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateRegisterLockedNodeScript(env), joshAddress)
	_ = tx.AddArgument(CadenceString(joshID))
	_ = tx.AddArgument(cadence.NewUInt8(4))
	_ = tx.AddArgument(CadenceString(getNetworkingAddress(josh)))
	_ = tx.AddArgument(CadenceString(joshNetworkingKey))
	_ = tx.AddArgument(CadenceString(joshStakingKey))
	_ = tx.AddArgument(CadenceString(joshStakingPOP))
	_ = tx.AddArgument(CadenceUFix64("320000.0"))

	signAndSubmit(
		t, b, tx,
		[]flow.Address{joshAddress},
		[]crypto.Signer{joshSigner},
		false,
	)

	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCreateLockedDelegatorScript(env), joshAddress)
	_ = tx.AddArgument(CadenceString(joshID))
	_ = tx.AddArgument(CadenceUFix64("50000.0"))

	signAndSubmit(
		t, b, tx,
		[]flow.Address{joshAddress},
		[]crypto.Signer{joshSigner},
		false,
	)

	t.Run("Should be able to setup staking collection which recognizes the locked staking objects", func(t *testing.T) {

		// add a staking collection to the main account
		// the node and delegator in the locked account should be accesible through the staking collection
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), joshAddress)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "1000000.0",
			lockedBalance:      "630000.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID, id: 1}},
		})

		// should be false if the node doesn't exist
		result := executeScriptAndCheck(t, b, templates.GenerateCollectionGetDoesStakeExistScript(env), [][]byte{jsoncdc.MustEncode(cadence.Address(joshAddress)), jsoncdc.MustEncode(cadence.String(maxID)), jsoncdc.MustEncode(cadence.NewOptional(nil))})
		assertEqual(t, cadence.NewBool(false), result)

		// should be false if the delegator doesn't exist
		result = executeScriptAndCheck(t, b, templates.GenerateCollectionGetDoesStakeExistScript(env), [][]byte{jsoncdc.MustEncode(cadence.Address(joshAddress)), jsoncdc.MustEncode(cadence.String(joshID)), jsoncdc.MustEncode(cadence.NewOptional(cadence.NewUInt32(2)))})
		assertEqual(t, cadence.NewBool(false), result)
	})

	machineAccounts := make(map[cadence.String]flow.Address)

	t.Run("Should not be able to register a consensus node without a real machine account public key", func(t *testing.T) {

		_, maxStakingKey, maxStakingPOP, _, maxNetworkingKey := generateKeysForNodeRegistration(t)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterNode(env), joshAddress)
		_ = tx.AddArgument(CadenceString(maxID))
		_ = tx.AddArgument(cadence.NewUInt8(2))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(max)))
		_ = tx.AddArgument(CadenceString(maxNetworkingKey))
		_ = tx.AddArgument(CadenceString(maxStakingKey))
		_ = tx.AddArgument(CadenceString(maxStakingPOP))
		_ = tx.AddArgument(CadenceUFix64("500000.0"))
		_ = tx.AddArgument(CadenceString(""))
		_ = tx.AddArgument(cadence.NewUInt8(2))
		_ = tx.AddArgument(cadence.NewUInt8(2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)
	})

	t.Run("Should be able to register a second node and delegator in the staking collection", func(t *testing.T) {

		_, maxStakingKey, maxStakingPOP, _, maxNetworkingKey := generateKeysForNodeRegistration(t)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterNode(env), joshAddress)
		_ = tx.AddArgument(CadenceString(maxID))
		_ = tx.AddArgument(cadence.NewUInt8(2))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(max)))
		_ = tx.AddArgument(CadenceString(maxNetworkingKey))
		_ = tx.AddArgument(CadenceString(maxStakingKey))
		_ = tx.AddArgument(CadenceString(maxStakingPOP))
		_ = tx.AddArgument(CadenceUFix64("500000.0"))
		_ = tx.AddArgument(CadenceString("7d5305c22cb7da418396f32c474c6d84b0bb87ca311d6aa6edfd70a1120ded9dc11427ac31261c24e4e7a6c2affea28ff3da7b00fe285029877fb0b5970dc110"))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(cadence.NewUInt8(1))

		result := signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		machineAccounts[CadenceString(maxID).(cadence.String)] = getMachineAccountFromEvent(t, b, env, result)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterDelegator(env), joshAddress)
		_ = tx.AddArgument(CadenceString(maxID))
		_ = tx.AddArgument(CadenceUFix64("500000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "630000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "370000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{maxID, joshID},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: maxID, id: 1}, DelegatorIDs{nodeID: joshID, id: 1}},
			machineAccounts:    machineAccounts,
		})
	})

	t.Run("Should be able to register a collection node in the staking collection and create a machine account", func(t *testing.T) {

		_, bastianStakingKey, bastianStakingPOP, _, bastianNetworkingKey := generateKeysForNodeRegistration(t)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterNode(env), joshAddress)
		_ = tx.AddArgument(CadenceString(bastianID))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(bastian)))
		_ = tx.AddArgument(CadenceString(bastianNetworkingKey))
		_ = tx.AddArgument(CadenceString(bastianStakingKey))
		_ = tx.AddArgument(CadenceString(bastianStakingPOP))
		_ = tx.AddArgument(CadenceUFix64("250000.0"))
		_ = tx.AddArgument(CadenceString("7d5305c22cb7da418396f32c474c6d84b0bb87ca311d6aa6edfd70a1120ded9dc11427ac31261c24e4e7a6c2affea28ff3da7b00fe285029877fb0b5970dc110"))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(cadence.NewUInt8(1))

		result := signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		machineAccounts[CadenceString(bastianID).(cadence.String)] = getMachineAccountFromEvent(t, b, env, result)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "380000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "620000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{maxID, bastianID, joshID},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: maxID, id: 1}, DelegatorIDs{nodeID: joshID, id: 1}},
			machineAccounts:    machineAccounts,
		})
	})

	t.Run("Should be able to deposit and withdraw tokens from the machine account", func(t *testing.T) {

		// Add 100 tokens to the machine account
		mintTokensForAccount(t, b, env, machineAccounts[CadenceString(bastianID).(cadence.String)], "100.0")

		// Should fail because this node does not exist in the collection
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawFromMachineAccountScript(env), joshAddress)
		_ = tx.AddArgument(CadenceString(executionID))
		_ = tx.AddArgument(CadenceUFix64("50.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawFromMachineAccountScript(env), joshAddress)
		_ = tx.AddArgument(CadenceString(bastianID))
		_ = tx.AddArgument(CadenceUFix64("50.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "380050.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "620000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{maxID, bastianID, joshID},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: maxID, id: 1}, DelegatorIDs{nodeID: joshID, id: 1}},
			machineAccounts:    machineAccounts,
		})
	})

	t.Run("Should be able to register a execution and verification node in the staking collection and not create machine accounts", func(t *testing.T) {

		mintTokensForAccount(t, b, env, joshAddress, "2000000.0")

		_, executionStakingKey, executionStakingPOP, _, executionNetworkingKey := generateKeysForNodeRegistration(t)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterNode(env), joshAddress)
		_ = tx.AddArgument(CadenceString(executionID))
		_ = tx.AddArgument(cadence.NewUInt8(3))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(execution)))
		_ = tx.AddArgument(CadenceString(executionNetworkingKey))
		_ = tx.AddArgument(CadenceString(executionStakingKey))
		_ = tx.AddArgument(CadenceString(executionStakingPOP))
		_ = tx.AddArgument(CadenceUFix64("1250000.0"))
		_ = tx.AddArgument(CadenceString(""))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(cadence.NewUInt8(1))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Should fail because the execution node does not have a machine account
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawFromMachineAccountScript(env), joshAddress)
		_ = tx.AddArgument(CadenceString(executionID))
		_ = tx.AddArgument(CadenceUFix64("50.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		_, verificationStakingKey, verificationStakingPOP, _, verificationNetworkingKey := generateKeysForNodeRegistration(t)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterNode(env), joshAddress)
		_ = tx.AddArgument(CadenceString(verificationID))
		_ = tx.AddArgument(cadence.NewUInt8(4))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(verification)))
		_ = tx.AddArgument(CadenceString(verificationNetworkingKey))
		_ = tx.AddArgument(CadenceString(verificationStakingKey))
		_ = tx.AddArgument(CadenceString(verificationStakingPOP))
		_ = tx.AddArgument(CadenceUFix64("150000.0"))
		_ = tx.AddArgument(CadenceString(""))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(cadence.NewUInt8(1))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "980050.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "2020000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{maxID, bastianID, executionID, verificationID, joshID},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: maxID, id: 1}, DelegatorIDs{nodeID: joshID, id: 1}},
			machineAccounts:    machineAccounts,
		})
	})

	t.Run("Should be able to update the networking address for the execution node", func(t *testing.T) {

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionUpdateNetworkingAddressScript(env), joshAddress)
		_ = tx.AddArgument(CadenceString(executionID))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(newAddress)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		result := executeScriptAndCheck(t, b, templates.GenerateGetNetworkingAddressScript(env), [][]byte{jsoncdc.MustEncode(cadence.String(executionID))})
		assertEqual(t, CadenceString(getNetworkingAddress(newAddress)), result)
	})
}

func TestStakingCollectionCreateMachineAccountForExistingNode(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	// Create regular accounts
	userAddresses, _, userSigners := registerAndMintManyAccounts(t, b, env, accountKeys, 4)
	_, adminStakingKey, adminStakingKeyPOP, _, adminNetworkingKey := generateKeysForNodeRegistration(t)

	var amountToCommit interpreter.UFix64Value = interpreter.NewUnmeteredUFix64ValueWithInteger(480000)

	// and register a normal node outside of the collection
	registerNode(t, b, env,
		userAddresses[0],
		userSigners[0],
		adminID,
		getNetworkingAddress(admin),
		adminNetworkingKey,
		adminStakingKey,
		adminStakingKeyPOP,
		amountToCommit,
		amountToCommit,
		1,
		false)

	// end staking auction and epoch, then pay rewards
	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateEndEpochScript(env), flow.HexToAddress(env.IDTableAddress))

	ids := make([]string, 1)
	ids[0] = adminID
	approvedNodeIDs := generateCadenceNodeDictionary(ids)

	err := tx.AddArgument(approvedNodeIDs)
	require.NoError(t, err)
	signAndSubmit(
		t, b, tx,
		[]flow.Address{flow.HexToAddress(env.IDTableAddress)},
		[]crypto.Signer{IDTableSigner},
		false,
	)
	tx = createTxWithTemplateAndAuthorizer(b, templates.GeneratePayRewardsScript(env), flow.HexToAddress(env.IDTableAddress))
	signAndSubmit(
		t, b, tx,
		[]flow.Address{flow.HexToAddress(env.IDTableAddress)},
		[]crypto.Signer{IDTableSigner},
		false,
	)

	t.Run("Should be able to set up staking collection, which moves the node and delegator to the collection", func(t *testing.T) {

		// setup the staking collection which should put the normal node and delegator in the collection
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), userAddresses[0])

		signAndSubmit(
			t, b, tx,
			[]flow.Address{userAddresses[0]},
			[]crypto.Signer{userSigners[0]},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     userAddresses[0].String(),
			unlockedBalance:    "999520000.0",
			lockedBalance:      "",
			unlockedTokensUsed: "480000.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "",
			nodes:              []string{adminID},
			delegators:         []DelegatorIDs{},
		})

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCreateMachineAccountForNodeScript(env), userAddresses[0])
		_ = tx.AddArgument(CadenceString(adminID))
		_ = tx.AddArgument(CadenceString("7d5305c22cb7da418396f32c474c6d84b0bb87ca311d6aa6edfd70a1120ded9dc11427ac31261c24e4e7a6c2affea28ff3da7b00fe285029877fb0b5970dc110"))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(cadence.NewUInt8(1))

		result := signAndSubmit(
			t, b, tx,
			[]flow.Address{userAddresses[0]},
			[]crypto.Signer{userSigners[0]},
			false,
		)

		machineAccounts := make(map[cadence.String]flow.Address)
		machineAccounts[CadenceString(adminID).(cadence.String)] = getMachineAccountFromEvent(t, b, env, result)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     userAddresses[0].String(),
			unlockedBalance:    "999520000.0",
			lockedBalance:      "",
			unlockedTokensUsed: "480000.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "",
			nodes:              []string{adminID},
			delegators:         []DelegatorIDs{},
			machineAccounts:    machineAccounts,
		})

	})

	// Create a locked account pair with tokens in both accounts
	joshAddress, _, joshSigner := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"1000000.0", "1000000.0",
		adminAccountKey, adminAddress, adminSigner)

	_, joshStakingKey, joshStakingPOP, _, joshNetworkingKey := generateKeysForNodeRegistration(t)

	// Register a node and a delegator in the locked account
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateRegisterLockedNodeScript(env), joshAddress)
	_ = tx.AddArgument(CadenceString(joshID))
	_ = tx.AddArgument(cadence.NewUInt8(2))
	_ = tx.AddArgument(CadenceString(getNetworkingAddress(josh)))
	_ = tx.AddArgument(CadenceString(joshNetworkingKey))
	_ = tx.AddArgument(CadenceString(joshStakingKey))
	_ = tx.AddArgument(CadenceString(joshStakingPOP))
	_ = tx.AddArgument(CadenceUFix64("500000.0"))

	signAndSubmit(
		t, b, tx,
		[]flow.Address{joshAddress},
		[]crypto.Signer{joshSigner},
		false,
	)

	t.Run("Should be able to setup staking collection which recognizes the locked staking objects", func(t *testing.T) {

		// add a staking collection to the main account
		// the node and delegator in the locked account should be accesible through the staking collection
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), joshAddress)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "1000000.0",
			lockedBalance:      "500000.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID},
			delegators:         []DelegatorIDs{},
		})

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCreateMachineAccountForNodeScript(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID))
		_ = tx.AddArgument(CadenceString("7d5305c22cb7da418396f32c474c6d84b0bb87ca311d6aa6edfd70a1120ded9dc11427ac31261c24e4e7a6c2affea28ff3da7b00fe285029877fb0b5970dc110"))
		_ = tx.AddArgument(cadence.NewUInt8(1))
		_ = tx.AddArgument(cadence.NewUInt8(1))

		result := signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		machineAccounts := make(map[cadence.String]flow.Address)
		machineAccounts[CadenceString(joshID).(cadence.String)] = getMachineAccountFromEvent(t, b, env, result)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "1000000.0",
			lockedBalance:      "500000.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID},
			delegators:         []DelegatorIDs{},
			machineAccounts:    machineAccounts,
		})

	})

}

func TestStakingCollectionStakeTokens(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	joshAddress, _, joshSigner, joshID1, joshID2 := registerStakingCollectionNodesAndDelegators(
		t, b, adapter,
		accountKeys,
		env,
		"1000000.0", "1000000.0",
		adminAccountKey, adminAddress, adminSigner)

	t.Run("Should be able to commit new tokens to the node or delegator in both accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeNewTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// Stake new tokens to the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeNewTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Stake new tokens to the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeNewTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Stake new tokens to the locked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeNewTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Stake new tokens to the unlocked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeNewTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "590000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "390000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "20000.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "330000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "510000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "60000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "510000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})
	})

	t.Run("Should be able to unstake tokens from the node or delegator in both accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// unstake tokens from the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// unstake tokens from the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// unstake tokens from the locked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// unstake tokens from the unlocked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "590000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "390000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "20000.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "320000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "10000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "500000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "10000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "50000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "10000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "500000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "10000.0",
			tokensRewarded:           "0.0",
		})
	})

	t.Run("Should be able to stake unstaked tokens from the node or delegator in both accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// Stake unstaked tokens to the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Stake unstaked tokens to the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Stake unstaked tokens to the locked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Stake unstaked tokens to the unlocked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "590000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "390000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "20000.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "325000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "5000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "505000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "5000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "55000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "5000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "505000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "5000.0",
			tokensRewarded:           "0.0",
		})
	})

	t.Run("Should be able to withdraw unstaked tokens from the node or delegator in both accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// withdraw unstaked tokens from locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw unstaked tokens from the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw unstaked tokens from the locked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw unstaked tokens from the unlocked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "600000.0",
			lockedBalance:      "10000.0",
			unlockedTokensUsed: "380000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "20000.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "325000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "505000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "55000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "505000.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "0.0",
		})
	})

	t.Run("Should not be able to withdraw AsVault from a collection with a locked account", func(t *testing.T) {
		// josh's collection is backed by a locked account, so the AsVault
		// variants must refuse: the withdrawn funds belong back in the locked
		// account, and returning a vault to an arbitrary caller would bypass
		// the lock. Both variants, node and delegator.
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokensAsVault(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("1000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawRewardedTokensAsVault(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("1000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)
	})
}

func TestStakingCollectionRewards(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	joshAddress, _, joshSigner, joshID1, joshID2 := registerStakingCollectionNodesAndDelegators(
		t, b, adapter,
		accountKeys,
		env,
		"1000000.0", "1000000.0",
		adminAccountKey, adminAddress, adminSigner)

	// end staking auction and epoch, then pay rewards
	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateEndEpochScript(env), flow.HexToAddress(env.IDTableAddress))
	approvedNodeIDs := generateCadenceNodeDictionary([]string{adminID, joshID})
	err := tx.AddArgument(approvedNodeIDs)
	require.NoError(t, err)
	signAndSubmit(
		t, b, tx,
		[]flow.Address{flow.HexToAddress(env.IDTableAddress)},
		[]crypto.Signer{IDTableSigner},
		false,
	)
	tx = createTxWithTemplateAndAuthorizer(b, templates.GeneratePayRewardsScript(env), flow.HexToAddress(env.IDTableAddress))
	signAndSubmit(
		t, b, tx,
		[]flow.Address{flow.HexToAddress(env.IDTableAddress)},
		[]crypto.Signer{IDTableSigner},
		false,
	)

	t.Run("Should be able to withdraw rewarded tokens from the node or delegator in both accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// withdraw rewarded tokens to the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw rewarded tokens to the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw rewarded tokens to the locked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw rewarded tokens to the unlocked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "650000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "370000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "0.0",
			tokensStaked:             "320000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "290620.435",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "0.0",
			tokensStaked:             "500000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "487700.725",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "0.0",
			tokensStaked:             "50000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "36970.8025",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "0.0",
			tokensStaked:             "500000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "414708.025",
		})
	})

	t.Run("Should be able to stake rewarded tokens for the node or delegator in both accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// withdraw rewarded tokens to the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw rewarded tokens to the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw rewarded tokens to the locked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// withdraw rewarded tokens to the unlocked account delegator
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionStakeRewardedTokens(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(CadenceUFix64("5000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "650000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "380000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "10000.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "5000.0",
			tokensStaked:             "320000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "285620.435",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "5000.0",
			tokensStaked:             "500000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "482700.725",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "5000.0",
			tokensStaked:             "50000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "31970.8025",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "5000.0",
			tokensStaked:             "500000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "409708.025",
		})
	})

	t.Run("Should be able to unstake All tokens from node in locked and unlocked accounts", func(t *testing.T) {

		// Should fail because stake doesn't exist
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionUnstakeAll(env), joshAddress)
		_ = tx.AddArgument(CadenceString(accessID))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// unstake all tokens to the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionUnstakeAll(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// unstake all tokens to the unlocked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionUnstakeAll(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "650000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "380000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "10000.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "0.0",
			tokensStaked:             "320000.0",
			tokensRequestedToUnstake: "320000.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "5000.0",
			tokensRewarded:           "285620.435",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              0,
			tokensCommitted:          "0.0",
			tokensStaked:             "500000.0",
			tokensRequestedToUnstake: "500000.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "5000.0",
			tokensRewarded:           "482700.725",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "5000.0",
			tokensStaked:             "50000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "31970.8025",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID2,
			delegatorID:              1,
			tokensCommitted:          "5000.0",
			tokensStaked:             "500000.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "0.0",
			tokensRewarded:           "409708.025",
		})
	})

	t.Run("Should be able to stake rewards from all the nodes and delegators an account owns", func(t *testing.T) {

		// withdraw rewarded tokens to the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRestakeAllStakersTokens(env), joshAddress)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)
	})

}

func TestStakingCollectionCloseStake(t *testing.T) {

	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	joshAddress, _, joshSigner, joshID1, joshID2 := registerStakingCollectionNodesAndDelegators(
		t, b, adapter,
		accountKeys,
		env,
		"1000000.0", "1000000.0",
		adminAccountKey, adminAddress, adminSigner)

	t.Run("Should fail to close a stake and delegation stored in the locked account if there are tokens in a 'staked' state", func(t *testing.T) {

		// Should fail because node isn't ready to be closed. tokens in committed bucket
		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// Should fail because node isn't ready to be closed.
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// End staking auction and epoch
		endStakingMoveTokens(t, b, env, flow.HexToAddress(env.IDTableAddress), IDTableSigner,
			[]string{adminID, joshID},
		)

		// Should fail because node isn't ready to be closed. tokens in staked bucket
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// Should fail because node isn't ready to be closed. tokens in staked
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "630000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "370000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID2, joshID1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		// Request Unstaking all staked tokens from joshID1
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionUnstakeAll(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Request Unstaking all delegated tokens to joshID1
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))
		_ = tx.AddArgument(CadenceUFix64("50000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Request Unstaking all delegated tokens to joshID2
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))
		_ = tx.AddArgument(CadenceUFix64("500000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// Request Unstaking all staked tokens from joshID2
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionUnstakeAll(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		// End staking auction and epoch
		endStakingMoveTokens(t, b, env, flow.HexToAddress(env.IDTableAddress), IDTableSigner,
			[]string{adminID, joshID},
		)

		// Should fail because node isn't ready to be closed. tokens in unstaking bucket
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		// Should fail because node isn't ready to be closed. tokens in unstaking
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			true,
		)

		endStakingMoveTokens(t, b, env, flow.HexToAddress(env.IDTableAddress), IDTableSigner,
			[]string{adminID, joshID},
		)

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              1,
			tokensCommitted:          "0.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "50000.0",
			tokensRewarded:           "0.0",
		})

		verifyStakingInfo(t, b, env, StakingInfo{
			nodeID:                   joshID1,
			delegatorID:              0,
			tokensCommitted:          "0.0",
			tokensStaked:             "0.0",
			tokensRequestedToUnstake: "0.0",
			tokensUnstaking:          "0.0",
			tokensUnstaked:           "320000.0",
			tokensRewarded:           "0.0",
		})

		// Should close stake for the node becuase all tokens are able to be withdrawn
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "630000.0",
			lockedBalance:      "320000.0",
			unlockedTokensUsed: "370000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID2},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}, DelegatorIDs{nodeID: joshID1, id: 1}},
		})

		// should close stake for the delegator because all tokens are able to be withdrawn
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID1))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "630000.0",
			lockedBalance:      "370000.0",
			unlockedTokensUsed: "370000.0",
			lockedTokensUsed:   "630000.0",
			unlockLimit:        "0.0",
			nodes:              []string{joshID2},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: joshID2, id: 1}},
		})

		// Should close stake because tokens are able to be withdrawn
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(nil))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCloseStake(env), joshAddress)
		_ = tx.AddArgument(CadenceString(joshID2))
		_ = tx.AddArgument(cadence.NewOptional(cadence.NewUInt32(1)))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{joshAddress},
			[]crypto.Signer{joshSigner},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     joshAddress.String(),
			unlockedBalance:    "1000000.0",
			lockedBalance:      "1000000.0",
			unlockedTokensUsed: "0.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})
	})

}

func TestDoesAccountHaveStakingCollection(t *testing.T) {

	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	t.Run("Should fail because account was not created with staking collection", func(t *testing.T) {
		joshAddress, _, _ := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"1000000.0", "1000000.0",
			adminAccountKey, adminAddress, adminSigner)

		result := executeScriptAndCheck(t, b, templates.GenerateCollectionDoesAccountHaveStakingCollection(env), [][]byte{jsoncdc.MustEncode(cadence.Address(joshAddress))})
		assertEqual(t, cadence.NewBool(false), result)
	})

	t.Run("Should fail because account was not created with staking collection", func(t *testing.T) {
		joshAddress, _, _, _, _ := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"1000000.0", "1000000.0",
			adminAccountKey, adminAddress, adminSigner)

		result := executeScriptAndCheck(t, b, templates.GenerateCollectionDoesAccountHaveStakingCollection(env), [][]byte{jsoncdc.MustEncode(cadence.Address(joshAddress))})
		assertEqual(t, cadence.NewBool(true), result)
	})
}

func TestStakingCollectionRemoveNodeStaker(t *testing.T) {

	t.Run("Should fail to transfer a node staker because account uses locked tokens", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress1, _, jeffSigner1, jeffID1_1, _ := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"1000000.0", "1000000.0",
			adminAccountKey, adminAddress, adminSigner)

		// Create a locked account pair with tokens in both accounts
		jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"1000000.0", "1000000.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionTransferNode(env), jeffAddress1)
		_ = tx.AddArgument(CadenceString(jeffID1_1))
		_ = tx.AddArgument(cadence.NewAddress(jeffAddress2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress1},
			[]crypto.Signer{jeffSigner1},
			true,
		)
	})

	t.Run("Should fail to transfer a node delegator because account uses locked tokens", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress1, _, jeffSigner1, jeffID1_1, _ := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"1000000.0", "1000000.0",
			adminAccountKey, adminAddress, adminSigner)

		// Create a locked account pair with tokens in both accounts
		jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"1000000.0", "1000000.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionTransferDelegator(env), jeffAddress1)
		_ = tx.AddArgument(CadenceString(jeffID1_1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(cadence.NewAddress(jeffAddress2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress1},
			[]crypto.Signer{jeffSigner1},
			true,
		)
	})

	t.Run("Should be able to transfer a node staker stored in Staking Collection between accounts.", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress1, _, jeffSigner1, jeffID1_1, jeffID1_2 := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		// Create a locked account pair with tokens in both accounts
		jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress1.String(),
			unlockedBalance:    "630000.00000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "1000000.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "370000.00000000",
			nodes:              []string{jeffID1_2, jeffID1_1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: jeffID1_2, id: 1}, DelegatorIDs{nodeID: jeffID1_1, id: 1}},
		})

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress2.String(),
			unlockedBalance:    "2000000.00000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "0.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "0.00000000",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionTransferNode(env), jeffAddress1)
		_ = tx.AddArgument(CadenceString(jeffID1_2))
		_ = tx.AddArgument(cadence.NewAddress(jeffAddress2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress1},
			[]crypto.Signer{jeffSigner1},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress2.String(),
			unlockedBalance:    "2000000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "500000.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{jeffID1_2},
			delegators:         []DelegatorIDs{},
		})
	})

	t.Run("Should be able to transfer a delegator stored in Staking Collection between accounts.", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress1, _, jeffSigner1, jeffID1_1, jeffID1_2 := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		// Create a locked account pair with tokens in both accounts
		jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress1.String(),
			unlockedBalance:    "630000.00000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "1000000.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "370000.00000000",
			nodes:              []string{jeffID1_2, jeffID1_1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: jeffID1_2, id: 1}, DelegatorIDs{nodeID: jeffID1_1, id: 1}},
		})

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress2.String(),
			unlockedBalance:    "2000000.00000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "0.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "0.00000000",
			nodes:              []string{},
			delegators:         []DelegatorIDs{},
		})

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionTransferDelegator(env), jeffAddress1)
		_ = tx.AddArgument(CadenceString(jeffID1_2))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(cadence.NewAddress(jeffAddress2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress1},
			[]crypto.Signer{jeffSigner1},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress2.String(),
			unlockedBalance:    "2000000.0",
			lockedBalance:      "0.0",
			unlockedTokensUsed: "500000.0",
			lockedTokensUsed:   "0.0",
			unlockLimit:        "0.0",
			nodes:              []string{},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: jeffID1_2, id: 1}},
		})
	})

	t.Run("Should fail because attempts to transfer node stored in locked account.", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress1, _, jeffSigner1, jeffID1_1, jeffID1_2 := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		// Create a locked account pair with tokens in both accounts
		jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress1.String(),
			unlockedBalance:    "630000.00000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "1000000.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "370000.00000000",
			nodes:              []string{jeffID1_2, jeffID1_1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: jeffID1_2, id: 1}, DelegatorIDs{nodeID: jeffID1_1, id: 1}},
		})

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionTransferNode(env), jeffAddress1)
		_ = tx.AddArgument(CadenceString(jeffID1_1))
		_ = tx.AddArgument(cadence.NewAddress(jeffAddress2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress1},
			[]crypto.Signer{jeffSigner1},
			true,
		)
	})

	t.Run("Should fail because attempts to transfer delegator stored in locked account.", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress1, _, jeffSigner1, jeffID1_1, jeffID1_2 := registerStakingCollectionNodesAndDelegators(
			t, b, adapter,
			accountKeys,
			env,
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		// Create a locked account pair with tokens in both accounts
		jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"0.0", "2000000.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress1.String(),
			unlockedBalance:    "630000.00000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "1000000.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "370000.00000000",
			nodes:              []string{jeffID1_2, jeffID1_1},
			delegators:         []DelegatorIDs{DelegatorIDs{nodeID: jeffID1_2, id: 1}, DelegatorIDs{nodeID: jeffID1_1, id: 1}},
		})

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionTransferDelegator(env), jeffAddress1)
		_ = tx.AddArgument(CadenceString(jeffID1_1))
		_ = tx.AddArgument(cadence.NewUInt32(1))
		_ = tx.AddArgument(cadence.NewAddress(jeffAddress2))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress1},
			[]crypto.Signer{jeffSigner1},
			true,
		)
	})

}

func TestStakingCollectionCreateNewTokenHolder(t *testing.T) {

	t.Run("Should be able to create a new token holder object with a new account and staking collection", func(t *testing.T) {
		b, adapter, accountKeys, env := newTestSetup(t)
		// Create new keys for the epoch account
		idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

		_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
			startEpochCounter, // start epoch counter
			numEpochViews,     // num views per epoch
			numStakingViews,   // num views for staking auction
			numDKGViews,       // num views for DKG phase
			numClusters,       // num collector clusters
			randomSource,      // random source
			rewardIncreaseFactor)

		adminAccountKey, adminSigner := accountKeys.NewWithSigner()
		adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

		deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

		jeffAddress2, lockedAddress, jeff2Signer := createLockedAccountPairWithBalances(
			t, b, adapter,
			accountKeys,
			env,
			"1000000000.0",
			"400000.0", "1.0",
			adminAccountKey, adminAddress, adminSigner)

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateRegisterLockedNodeScript(env), jeffAddress2)

		userNodeID1 := "0000000000000000000000000000000000000000000000000000000000000001"
		_, nodeOneStakingKey, nodeOneStakingKeyPOP, _, nodeOneNetworkingKey := generateKeysForNodeRegistration(t)

		_ = tx.AddArgument(CadenceString(userNodeID1))
		_ = tx.AddArgument(cadence.NewUInt8(4))
		_ = tx.AddArgument(CadenceString(getNetworkingAddress(1)))
		_ = tx.AddArgument(CadenceString(nodeOneNetworkingKey))
		_ = tx.AddArgument(CadenceString(nodeOneStakingKey))
		_ = tx.AddArgument(CadenceString(nodeOneStakingKeyPOP))
		_ = tx.AddArgument(CadenceUFix64("320000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionCreateNewTokenHolderAccountScript(env), lockedAddress)

		publicKeys := make([]cadence.Value, 1)
		newAccountKey, newAccountSigner := accountKeys.NewWithSigner()
		publicKey, err := sdktemplates.AccountKeyToCadenceCryptoKey(newAccountKey)
		require.NoError(t, err)
		publicKeys[0] = publicKey
		cadencePublicKeys := cadence.NewArray(publicKeys)
		_ = tx.AddArgument(cadencePublicKeys)

		serviceSigner, _ := b.ServiceKey().Signer()

		// Sign and submit the transaction
		err = tx.SignPayload(lockedAddress, 0, adminSigner)
		assert.NoError(t, err)
		err = tx.SignEnvelope(b.ServiceKey().Address, b.ServiceKey().Index, serviceSigner)
		require.NoError(t, err)

		flowtx := convert.SDKTransactionToFlow(*tx)

		err = b.AddTransaction(*flowtx)
		require.NoError(t, err)
		result, err := b.ExecuteNextTransaction()
		require.NoError(t, err)
		require.NoError(t, result.Error)

		// Search emitted events from the transaction result
		// to find the address of the new locked account
		var newAccountAddr flow.Address

		for _, event := range result.Events {
			if event.Type == flow.EventAccountCreated {
				accountCreatedEvent := flow.AccountCreatedEvent(event)
				newAccountAddr = accountCreatedEvent.Address()
				break
			}
		}

		// Commit the result as a block
		_, err = b.CommitBlock()
		require.NoError(t, err)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     newAccountAddr.String(),
			unlockedBalance:    "0.000000",
			lockedBalance:      "80000.00000000",
			unlockedTokensUsed: "0.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "0.00000000",
			nodes:              []string{userNodeID1},
			delegators:         []DelegatorIDs{},
		})

		// unstake tokens from the locked account node
		tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), newAccountAddr)
		_ = tx.AddArgument(CadenceString(userNodeID1))
		_ = tx.AddArgument(cadence.NewOptional(nil))
		_ = tx.AddArgument(CadenceUFix64("10000.0"))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{newAccountAddr},
			[]crypto.Signer{newAccountSigner},
			false,
		)
	})
}

func TestStakingCollectionRegisterMultipleNodes(t *testing.T) {

	b, adapter, accountKeys, env := newTestSetup(t)
	// Create new keys for the epoch account
	idTableAccountKey, IDTableSigner := accountKeys.NewWithSigner()

	_, _ = initializeAllEpochContracts(t, b, idTableAccountKey, IDTableSigner, &env,
		startEpochCounter, // start epoch counter
		numEpochViews,     // num views per epoch
		numStakingViews,   // num views for staking auction
		numDKGViews,       // num views for DKG phase
		numClusters,       // num collector clusters
		randomSource,      // random source
		rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)

	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	jeffAddress2, _, jeff2Signer := createLockedAccountPairWithBalances(
		t, b, adapter,
		accountKeys,
		env,
		"1000000000.0",
		"0.0", "100000000.0",
		adminAccountKey, adminAddress, adminSigner)

	// Setup the staking collection
	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), jeffAddress2)

	signAndSubmit(
		t, b, tx,
		[]flow.Address{jeffAddress2},
		[]crypto.Signer{jeff2Signer},
		false,
	)

	numNodes := 10

	// Create arrays for the node account information
	nodeStakingKeys := make([]cadence.Value, numNodes)
	nodeNetworkingKeys := make([]cadence.Value, numNodes)
	nodeStakingKeyPOPs := make([]cadence.Value, numNodes)
	nodeNetworkingAddresses := make([]cadence.Value, numNodes)
	ids, _, _ := generateNodeIDs(numNodes)
	roles := make([]int, numNodes)
	machineAccountKeys := make([]cadence.Value, numNodes)

	cadenceIDs := make([]cadence.Value, numNodes)
	cadenceRoles := make([]cadence.Value, numNodes)
	cadenceAmounts := make([]cadence.Value, numNodes)

	// Create all the node accounts
	for i := 0; i < numNodes; i++ {
		_, stakingKey, stakingPOP, _, networkingKey := generateKeysForNodeRegistration(t)

		nodeStakingKeys[i] = CadenceString(stakingKey)
		nodeStakingKeyPOPs[i] = CadenceString(stakingPOP)
		nodeNetworkingKeys[i] = CadenceString(networkingKey)

		nodeNetworkingAddresses[i] = CadenceString(getNetworkingAddress(i))

		cadenceIDs[i] = CadenceString(ids[i])

		cadenceAmounts[i] = CadenceUFix64("2000000.0")

		roles[i] = i%4 + 1
		cadenceRoles[i] = cadence.NewUInt8(uint8(roles[i]))

		if i%4+1 == 1 || i%4+1 == 2 {
			publicKeys := make([]cadence.Value, 1)
			machineAccountKey, _ := accountKeys.NewWithSigner()
			publicKey, err := sdktemplates.AccountKeyToCadenceCryptoKey(machineAccountKey)
			require.NoError(t, err)
			publicKeys[0] = publicKey
			machineAccountKeys[i] = cadence.NewOptional(cadence.NewArray(publicKeys))
		} else {
			machineAccountKeys[i] = cadence.NewOptional(nil)
		}

	}

	t.Run("Should be able to register multiple nodes with the staking collection", func(t *testing.T) {

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterMultipleNodesScript(env), jeffAddress2)
		_ = tx.AddArgument(cadence.NewArray(cadenceIDs))
		_ = tx.AddArgument(cadence.NewArray(cadenceRoles))
		_ = tx.AddArgument(cadence.NewArray(nodeNetworkingAddresses))
		_ = tx.AddArgument(cadence.NewArray(nodeNetworkingKeys))
		_ = tx.AddArgument(cadence.NewArray(nodeStakingKeys))
		_ = tx.AddArgument(cadence.NewArray(nodeStakingKeyPOPs))
		_ = tx.AddArgument(cadence.NewArray(cadenceAmounts))
		_ = tx.AddArgument(cadence.NewArray(machineAccountKeys))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress2.String(),
			unlockedBalance:    "80000000.000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "20000000.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "0.00000000",
			nodes:              ids,
			delegators:         []DelegatorIDs{},
		})

	})

	t.Run("Should be able to register multiple delegators with the staking collection", func(t *testing.T) {

		tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterMultipleDelegatorsScript(env), jeffAddress2)
		_ = tx.AddArgument(cadence.NewArray(cadenceIDs))
		_ = tx.AddArgument(cadence.NewArray(cadenceAmounts))

		signAndSubmit(
			t, b, tx,
			[]flow.Address{jeffAddress2},
			[]crypto.Signer{jeff2Signer},
			false,
		)

		verifyStakingCollectionInfo(t, b, env, StakingCollectionInfo{
			accountAddress:     jeffAddress2.String(),
			unlockedBalance:    "60000000.000000",
			lockedBalance:      "0.00000000",
			unlockedTokensUsed: "40000000.00000000",
			lockedTokensUsed:   "0.00000000",
			unlockLimit:        "0.00000000",
			nodes:              ids,
			delegators:         []DelegatorIDs{},
		})

	})

}

// The …AsVault variants return the withdrawn vault to the caller instead of
// depositing it into the collection's own vault. They are only for collections
// WITHOUT a locked account (see the guard test above), so this exercises the
// happy path on an unlocked collection: register a node, stake it, request
// unstaking, end the epoch so the tokens land in tokensUnstaked, then withdraw
// them as a vault and assert the caller's balance actually grew.
func TestStakingCollectionWithdrawAsVault(t *testing.T) {
	b, adapter, accountKeys, env := newTestSetup(t)
	idTableAccountKey, idTableSigner := accountKeys.NewWithSigner()
	initializeAllEpochContracts(t, b, idTableAccountKey, idTableSigner, &env,
		startEpochCounter, numEpochViews, numStakingViews, numDKGViews,
		numClusters, randomSource, rewardIncreaseFactor)

	adminAccountKey, adminSigner := accountKeys.NewWithSigner()
	adminAddress, _ := adapter.CreateAccount(context.Background(), []*flow.AccountKey{adminAccountKey}, nil)
	deployAllCollectionContracts(t, b, adapter, accountKeys, &env, adminAddress, adminSigner)

	// an UNLOCKED account — the AsVault variants require lockedVault == nil
	account, _, signer := newAccountWithAddress(b, accountKeys)
	mintTokensForAccount(t, b, env, account, "1000000.0")

	// the vault is routed HERE, not to the signer: that is the whole point of
	// the AsVault variants (the caller decides where the funds go)
	recipient, _, _ := newAccountWithAddress(b, accountKeys)
	mintTokensForAccount(t, b, env, recipient, "10.0")

	tx := createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionSetup(env), account)
	signAndSubmit(t, b, tx, []flow.Address{account}, []crypto.Signer{signer}, false)

	nodeID := "0000000000000000000000000000000000000000000000000000000000000005"
	_, stakingKey, stakingPOP, _, networkingKey := generateKeysForNodeRegistration(t)
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRegisterNode(env), account)
	tx.AddArgument(CadenceString(nodeID))
	tx.AddArgument(cadence.NewUInt8(5)) // Access node (min 100 FLOW)
	tx.AddArgument(CadenceString(getNetworkingAddress(505)))
	tx.AddArgument(CadenceString(networkingKey))
	tx.AddArgument(CadenceString(stakingKey))
	tx.AddArgument(CadenceString(stakingPOP))
	tx.AddArgument(CadenceUFix64("100.0"))
	tx.AddArgument(CadenceString(""))
	tx.AddArgument(cadence.NewUInt8(1))
	tx.AddArgument(cadence.NewUInt8(1))
	signAndSubmit(t, b, tx, []flow.Address{account}, []crypto.Signer{signer}, false)

	balanceScript := []byte("import FungibleToken from 0x" + env.FungibleTokenAddress +
		"\nimport FlowToken from 0x" + env.FlowTokenAddress +
		"\naccess(all) fun main(addr: Address): UFix64 {" +
		"\n    return getAccount(addr).capabilities.borrow<&{FungibleToken.Balance}>(/public/flowTokenBalance)!.balance" +
		"\n}")

	// stake the node (end the auction), request unstaking, then end the auction
	// again so the tokens move to tokensUnstaked
	endStakingMoveTokens(t, b, env, flow.HexToAddress(env.IDTableAddress), idTableSigner, []string{nodeID})

	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionRequestUnstaking(env), account)
	tx.AddArgument(CadenceString(nodeID))
	tx.AddArgument(cadence.NewOptional(nil))
	tx.AddArgument(CadenceUFix64("100.0"))
	signAndSubmit(t, b, tx, []flow.Address{account}, []crypto.Signer{signer}, false)

	endStakingMoveTokens(t, b, env, flow.HexToAddress(env.IDTableAddress), idTableSigner, []string{nodeID})
	// requested -> unstaking on the first epoch end, unstaking -> unstaked on
	// the next, so one more
	endStakingMoveTokens(t, b, env, flow.HexToAddress(env.IDTableAddress), idTableSigner, []string{nodeID})

	beforeSigner := executeScriptAndCheck(t, b, balanceScript, [][]byte{jsoncdc.MustEncode(cadence.Address(account))})
	beforeRecipient := executeScriptAndCheck(t, b, balanceScript, [][]byte{jsoncdc.MustEncode(cadence.Address(recipient))})

	// the happy path: this succeeds on an unlocked collection
	tx = createTxWithTemplateAndAuthorizer(b, templates.GenerateCollectionWithdrawUnstakedTokensAsVaultToAccount(env), account)
	tx.AddArgument(CadenceString(nodeID))
	tx.AddArgument(cadence.NewOptional(nil))
	tx.AddArgument(CadenceUFix64("100.0"))
	tx.AddArgument(cadence.Address(recipient))
	signAndSubmit(t, b, tx, []flow.Address{account}, []crypto.Signer{signer}, false)

	afterSigner := executeScriptAndCheck(t, b, balanceScript, [][]byte{jsoncdc.MustEncode(cadence.Address(account))})
	afterRecipient := executeScriptAndCheck(t, b, balanceScript, [][]byte{jsoncdc.MustEncode(cadence.Address(recipient))})

	// the returned vault was routed to the recipient — and NOT to the signer,
	// which is what distinguishes AsVault from the deposit-into-own-vault path
	assertEqual(t, CadenceUFix64("100.0"), afterRecipient.(cadence.UFix64)-beforeRecipient.(cadence.UFix64))
	assertEqual(t, beforeSigner, afterSigner)

	// and the node no longer holds those tokens as unstaked
	verifyStakingInfo(t, b, env, StakingInfo{
		nodeID:                   nodeID,
		delegatorID:              0,
		tokensCommitted:          "0.0",
		tokensStaked:             "0.0",
		tokensRequestedToUnstake: "0.0",
		tokensUnstaking:          "0.0",
		tokensUnstaked:           "0.0",
		tokensRewarded:           "0.0",
	})
}
