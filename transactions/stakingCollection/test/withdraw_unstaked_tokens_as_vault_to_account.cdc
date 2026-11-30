import "FlowStakingCollection"
import "FungibleToken"

/// Withdraw unstaked tokens as a vault and route them to a *different*
/// account's FlowToken vault.
///
/// This is what the AsVault variants are for: the caller receives the vault and
/// decides where it goes, rather than the collection depositing it into its own
/// vault. The signer does not end up with the funds — the recipient does.
transaction(nodeID: String, delegatorID: UInt32?, amount: UFix64, recipient: Address) {

    let stakingCollectionRef: auth(FlowStakingCollection.CollectionOwner) &FlowStakingCollection.StakingCollection
    let receiver: &{FungibleToken.Receiver}

    prepare(account: auth(BorrowValue) &Account) {
        self.stakingCollectionRef = account.storage.borrow<auth(FlowStakingCollection.CollectionOwner) &FlowStakingCollection.StakingCollection>(from: FlowStakingCollection.StakingCollectionStoragePath)
            ?? panic(FlowStakingCollection.getCollectionMissingError(nil))

        self.receiver = getAccount(recipient).capabilities.borrow<&{FungibleToken.Receiver}>(/public/flowTokenReceiver)
            ?? panic("recipient has no FlowToken receiver")
    }

    execute {
        let tokens <- self.stakingCollectionRef.withdrawUnstakedTokensAsVault(nodeID: nodeID, delegatorID: delegatorID, amount: amount)
        self.receiver.deposit(from: <-tokens)
    }
}
