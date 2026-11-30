package templates

import (
	_ "github.com/kevinburke/go-bindata"
	"github.com/onflow/flow-core-contracts/lib/go/templates/internal/assets"
)

const (
	// admin templates
	deployStakingCollectionFilename = "stakingCollection/deploy_collection_contract.cdc"

	// setup template
	collectionSetupFilename = "stakingCollection/setup_staking_collection.cdc"

	// user templates
	collectionAddDelegatorFilename                           = "stakingCollection/add_delegator.cdc"
	collectionAddNodeFilename                                = "stakingCollection/add_node.cdc"
	collectionCreateMachineAccountForNodeFilename            = "stakingCollection/create_machine_account.cdc"
	collectionRegisterDelegatorFilename                      = "stakingCollection/register_delegator.cdc"
	collectionRegisterNodeFilename                           = "stakingCollection/register_node.cdc"
	collectionRegisterNodeOldFilename                        = "stakingCollection/register_node_old.cdc"
	collectionRequestUnstakingFilename                       = "stakingCollection/request_unstaking.cdc"
	collectionStakeNewTokensFilename                         = "stakingCollection/stake_new_tokens.cdc"
	collectionStakeRewardedTokensFilename                    = "stakingCollection/stake_rewarded_tokens.cdc"
	collectionStakeUnstakedTokensFilename                    = "stakingCollection/stake_unstaked_tokens.cdc"
	collectionRestakeAllStakersFilename                      = "stakingCollection/restake_all_stakers.cdc"
	collectionUnstakeAllFilename                             = "stakingCollection/unstake_all.cdc"
	collectionWithdrawRewardedTokensFilename                 = "stakingCollection/withdraw_rewarded_tokens.cdc"
	collectionWithdrawUnstakedTokensFilename                 = "stakingCollection/withdraw_unstaked_tokens.cdc"
	collectionWithdrawUnstakedTokensAsVaultFilename          = "stakingCollection/withdraw_unstaked_tokens_as_vault.cdc"
	collectionWithdrawRewardedTokensAsVaultFilename          = "stakingCollection/withdraw_rewarded_tokens_as_vault.cdc"
	collectionWithdrawUnstakedTokensAsVaultToAccountFilename = "stakingCollection/test/withdraw_unstaked_tokens_as_vault_to_account.cdc"
	collectionCloseStakeFilename                             = "stakingCollection/close_stake.cdc"
	collectionTransferNodeFilename                           = "stakingCollection/transfer_node.cdc"
	collectionTransferDelegatorFilename                      = "stakingCollection/transfer_delegator.cdc"
	collectionWithdrawFromMachineAccountFilename             = "stakingCollection/withdraw_from_machine_account.cdc"
	collectionUpdateNetworkingAddressFilename                = "stakingCollection/update_networking_address.cdc"
	collectionCreateNewTokenHolderAccountFilename            = "stakingCollection/create_new_tokenholder_acct.cdc"
	collectionRegisterMultipleNodesFilename                  = "stakingCollection/register_multiple_nodes.cdc"
	collectionRegisterMultipleDelegatorsFilename             = "stakingCollection/register_multiple_delegators.cdc"

	// scripts
	collectionGetDoesStakeExistFilename                = "stakingCollection/scripts/get_does_stake_exist.cdc"
	collectionGetNodeIDs                               = "stakingCollection/scripts/get_node_ids.cdc"
	collectionGetDelegatorIDs                          = "stakingCollection/scripts/get_delegator_ids.cdc"
	collectionGetAllNodeInfo                           = "stakingCollection/scripts/get_all_node_info.cdc"
	collectionGetAllDelegatorInfo                      = "stakingCollection/scripts/get_all_delegator_info.cdc"
	collectionGetLockedTokensUsedFilename              = "stakingCollection/scripts/get_locked_tokens_used.cdc"
	collectionGetUnlockedTokensUsedFilename            = "stakingCollection/scripts/get_unlocked_tokens_used.cdc"
	collectionDoesAccountHaveStakingCollectionFilename = "stakingCollection/scripts/does_account_have_staking_collection.cdc"
	collectionGetMachineAccountsFilename               = "stakingCollection/scripts/get_machine_accounts.cdc"
	collectionGetMachineAccountAddressFilename         = "stakingCollection/scripts/get_machine_account_address.cdc"

	// tests
	getCollectionTokensFilename     = "stakingCollection/test/get_tokens.cdc"
	depositCollectionTokensFilename = "stakingCollection/test/deposit_tokens.cdc"
)

func GenerateDeployStakingCollectionScript() []byte {
	return assets.MustAsset(deployStakingCollectionFilename)
}

// User Templates

func GenerateCollectionSetup(env Environment) []byte {
	code := assets.MustAssetString(collectionSetupFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionAddDelegator(env Environment) []byte {
	code := assets.MustAssetString(collectionAddDelegatorFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionAddNode(env Environment) []byte {
	code := assets.MustAssetString(collectionAddNodeFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRegisterDelegator(env Environment) []byte {
	code := assets.MustAssetString(collectionRegisterDelegatorFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRegisterNode(env Environment) []byte {
	code := assets.MustAssetString(collectionRegisterNodeFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRegisterNodeOld(env Environment) []byte {
	code := assets.MustAssetString(collectionRegisterNodeOldFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionCreateMachineAccountForNodeScript(env Environment) []byte {
	code := assets.MustAssetString(collectionCreateMachineAccountForNodeFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRequestUnstaking(env Environment) []byte {
	code := assets.MustAssetString(collectionRequestUnstakingFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionStakeNewTokens(env Environment) []byte {
	code := assets.MustAssetString(collectionStakeNewTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionStakeRewardedTokens(env Environment) []byte {
	code := assets.MustAssetString(collectionStakeRewardedTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionStakeUnstakedTokens(env Environment) []byte {
	code := assets.MustAssetString(collectionStakeUnstakedTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRestakeAllStakersTokens(env Environment) []byte {
	code := assets.MustAssetString(collectionRestakeAllStakersFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionUnstakeAll(env Environment) []byte {
	code := assets.MustAssetString(collectionUnstakeAllFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionWithdrawRewardedTokens(env Environment) []byte {
	code := assets.MustAssetString(collectionWithdrawRewardedTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionWithdrawUnstakedTokens(env Environment) []byte {
	code := assets.MustAssetString(collectionWithdrawUnstakedTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}

// GenerateCollectionWithdrawUnstakedTokensAsVault withdraws unstaked tokens and
// returns them as a vault to the caller, rather than depositing them into the
// collection's own vault.
func GenerateCollectionWithdrawUnstakedTokensAsVault(env Environment) []byte {
	code := assets.MustAssetString(collectionWithdrawUnstakedTokensAsVaultFilename)

	return []byte(ReplaceAddresses(code, env))
}

// GenerateCollectionWithdrawRewardedTokensAsVault withdraws rewarded tokens and
// returns them as a vault to the caller, rather than depositing them into the
// collection's own vault.
func GenerateCollectionWithdrawRewardedTokensAsVault(env Environment) []byte {
	code := assets.MustAssetString(collectionWithdrawRewardedTokensAsVaultFilename)

	return []byte(ReplaceAddresses(code, env))
}

// GenerateCollectionWithdrawUnstakedTokensAsVaultToAccount withdraws unstaked
// tokens as a vault and routes them to a *different* account's vault — the
// capability the AsVault variants exist for.
func GenerateCollectionWithdrawUnstakedTokensAsVaultToAccount(env Environment) []byte {
	code := assets.MustAssetString(collectionWithdrawUnstakedTokensAsVaultToAccountFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionCloseStake(env Environment) []byte {
	code := assets.MustAssetString(collectionCloseStakeFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionTransferNode(env Environment) []byte {
	code := assets.MustAssetString(collectionTransferNodeFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionTransferDelegator(env Environment) []byte {
	code := assets.MustAssetString(collectionTransferDelegatorFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionWithdrawFromMachineAccountScript(env Environment) []byte {
	code := assets.MustAssetString(collectionWithdrawFromMachineAccountFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionUpdateNetworkingAddressScript(env Environment) []byte {
	code := assets.MustAssetString(collectionUpdateNetworkingAddressFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionCreateNewTokenHolderAccountScript(env Environment) []byte {
	code := assets.MustAssetString(collectionCreateNewTokenHolderAccountFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRegisterMultipleNodesScript(env Environment) []byte {
	code := assets.MustAssetString(collectionRegisterMultipleNodesFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionRegisterMultipleDelegatorsScript(env Environment) []byte {
	code := assets.MustAssetString(collectionRegisterMultipleDelegatorsFilename)

	return []byte(ReplaceAddresses(code, env))
}

// Script templates

func GenerateCollectionGetDoesStakeExistScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetDoesStakeExistFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetNodeIDsScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetNodeIDs)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetDelegatorIDsScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetDelegatorIDs)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetAllNodeInfoScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetAllNodeInfo)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetAllDelegatorInfoScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetAllDelegatorInfo)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetUnlockedTokensUsedScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetUnlockedTokensUsedFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetLockedTokensUsedScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetLockedTokensUsedFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionDoesAccountHaveStakingCollection(env Environment) []byte {
	code := assets.MustAssetString(collectionDoesAccountHaveStakingCollectionFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetMachineAccountsScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetMachineAccountsFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionGetMachineAccountAddressScript(env Environment) []byte {
	code := assets.MustAssetString(collectionGetMachineAccountAddressFilename)

	return []byte(ReplaceAddresses(code, env))
}

// Test Templates

func GenerateCollectionGetTokensScript(env Environment) []byte {
	code := assets.MustAssetString(getCollectionTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}

func GenerateCollectionDepositTokensScript(env Environment) []byte {
	code := assets.MustAssetString(depositCollectionTokensFilename)

	return []byte(ReplaceAddresses(code, env))
}
