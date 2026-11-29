import json

with open("mainnet/genesis-mainnet-1.json", "r") as f:
    gen = json.load(f)

gen["app_state"]["bank"]["supply"] = [
    {
        "denom": "ulaz",
        "amount": "1000000000000000"
    }
]

gen["app_state"]["bank"]["balances"] = [
    {
        "address": "lazarus1hxtzptq5l63v7xah32avf3cvly3ldx0nyfj44k",
        "coins": [{"denom": "ulaz", "amount": "200000000000000"}]
    },
    {
        "address": "lazarus1whj6lu9egfd4qtql4l652hp57zcm8cl9qxfs6g",
        "coins": [{"denom": "ulaz", "amount": "250000000000000"}]
    },
    {
        "address": "lazarus1mlxv06e97yeavn9vgwx4yuz3xndglh4aw0e206",
        "coins": [{"denom": "ulaz", "amount": "300000000000000"}]
    },
    {
        "address": "lazarus1a0mjhsz5y4ysu6c4y7zn5lvxpzlke0hkz377zt",
        "coins": [{"denom": "ulaz", "amount": "250000000000000"}]
    }
]

# Add auth accounts for vesting
if "auth" not in gen["app_state"]:
    gen["app_state"]["auth"] = {"accounts": []}

genesis_time = 1795867200 # 2026-11-28 12:00:00 Z in unix timestamp (roughly)
# Let's parse genesis time from gen["genesis_time"]
from datetime import datetime
import time

dt = datetime.strptime(gen["genesis_time"], "%Y-%m-%dT%H:%M:%S.%fZ")
gen_time = int(dt.timestamp())

# cliff de 12 meses: 31536000 seconds
# liberacion lineal a 36 meses: 94608000 seconds total
start_time = gen_time + 31536000
end_time = gen_time + 94608000

gen["app_state"]["auth"]["accounts"].append({
    "@type": "/cosmos.vesting.v1beta1.ContinuousVestingAccount",
    "base_vesting_account": {
        "base_account": {
            "address": "lazarus1hxtzptq5l63v7xah32avf3cvly3ldx0nyfj44k",
            "pub_key": {
                "@type": "/cosmos.crypto.ed25519.PubKey",
                "key": "JNEsXuKAWAD38pTrdZ4jXO2rDHPISwUu0AP70ahW5lA="  # base64 of pubkey 24d12c5ee2805800f7f294eb759e235cedab0c73c8fb052ed003fbd1a856e650
            },
            "account_number": "0",
            "sequence": "0"
        },
        "original_vesting": [
            {
                "denom": "ulaz",
                "amount": "200000000000000"
            }
        ],
        "delegated_free": [],
        "delegated_vesting": [],
        "end_time": str(end_time)
    },
    "start_time": str(start_time)
})

with open("mainnet/genesis-mainnet-1.json", "w") as f:
    json.dump(gen, f, indent=2)

