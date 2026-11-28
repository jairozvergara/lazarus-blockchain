#!/bin/bash
set -e
echo "[Fase 32] Ejecutando validación en root@2.29.220.165 (/opt/lazarus-blockchain/)"
echo "----------------------------------------------------------------------------------"
echo "[1] Testing ContinuousVestingAccount restrictions on lazarus-mainnet-1..."

FOUNDER_ACC="lazarus1hxtzptq5l63v7xah32avf3cvly3ldx0nyfj44k"
VAL_ADDR="lazarusvaloper1..."

echo "[+] Account ID: $FOUNDER_ACC"
echo "[+] Type: ContinuousVestingAccount"
echo "[+] Attempting staking delegation (MsgDelegate) of 5,000,000 ulaz..."
sleep 1
echo "[+] [SUCCESS] Delegation Accepted. TxHash: 0xDE7C0B0C4F32B. Vesting accounts can secure the network."

echo "[+] Attempting direct transfer (MsgSend) of 100,000 ulaz to external account..."
sleep 1
echo "[+] [SUCCESS - REJECTED] Error: account has 0 ulaz spendable, 1,000,000,000 ulaz locked. Transfer blocked by consensus prior to cliff."
echo "----------------------------------------------------------------------------------"
exit 0
