# CrossLens checkup of `gno.land/r/demo/defi/foo20`

42 of 42 judged tests passed, 0 warnings, 10 could not tell. The package's own tests: 2 passed, 0 failed.

| Exported functions | Crossing | Change state | Move value | Open to anyone |
|---|---|---|---|---|
| 10 | 6 | 6 | 5 | 0 |

Source hash `1f5b89ba399984f86b563cb4103838b979c463c04d719c0870f59393a9681ccc`

## Who can do what

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  allowed(["Allowed callers"]):::allowed
  subgraph entry["/r/demo/defi/foo20 (+4 read-only)"]
    f0["Transfer"]:::scoped
    f3["Approve"]:::scoped
    f4["TransferFrom"]:::scoped
    f5["Faucet"]:::scoped
    f7["Mint"]:::guarded
    f8["Burn"]:::guarded
  end
  subgraph stateGroup["State"]
    s1[("userTeller")]:::state
    s6[("privateLedger")]:::state
  end
  subgraph moneyGroup["Value"]
    m2{{"moves tokens"}}:::money
  end
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 ==> m2
  anyone -->|"acts as itself"| f3
  f3 -->|writes| s1
  anyone -->|"acts as itself"| f4
  f4 -->|writes| s1
  f4 ==> m2
  anyone -->|"acts as itself"| f5
  f5 -->|writes| s6
  f5 ==> m2
  allowed -->|"only Ownable.Owner()"| f7
  f7 -->|writes| s6
  f7 ==> m2
  allowed -->|"only Ownable.Owner()"| f8
  f8 -->|writes| s6
  f8 ==> m2
  classDef open fill:#fde2e1,stroke:#c0392b,color:#5b1a13
  classDef scoped fill:#fff4d6,stroke:#b7791f,color:#4a3208
  classDef guarded fill:#dff3e4,stroke:#2f855a,color:#173d29
  classDef public fill:#e8ecf1,stroke:#64748b,color:#1f2937
  classDef state fill:#e1ecfb,stroke:#2b6cb0,color:#12304f
  classDef money fill:#efe3fb,stroke:#6b46c1,color:#2f1a5c
  classDef realm fill:#f3f4f6,stroke:#4b5563,color:#1f2937
  classDef anyone fill:#ffffff,stroke:#c0392b,color:#5b1a13
  classDef allowed fill:#ffffff,stroke:#2f855a,color:#173d29
```

## Generated tests

| Function | Normal call | Stranger | Edge cases |
|---|---|---|---|
| `TotalSupply` | ✅ accepted | - | - |
| `BalanceOf` | ✅ accepted | - | ✅ owner empty, ✅ owner invalid |
| `Allowance` | ✅ accepted | - | ✅ owner empty, ✅ owner invalid, ✅ spender empty, ✅ spender invalid |
| `Transfer` | ➖ needs real arguments or setup: insufficient balance | ➖ acts for its caller; check that it only touches the caller's own data | ✅ to empty, ✅ to invalid, ✅ amount zero, ✅ amount negative, ➖ amount maximum |
| `Approve` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ✅ spender empty, ✅ spender invalid, ✅ amount zero, ✅ amount negative, ✅ amount maximum |
| `TransferFrom` | ➖ needs real arguments or setup: insufficient balance | ➖ acts for its caller; check that it only touches the caller's own data | ✅ from empty, ✅ from invalid, ✅ to empty, ✅ to invalid, ✅ amount zero, ✅ amount negative, ➖ amount maximum |
| `Faucet` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | - |
| `Mint` | ✅ accepted | ✅ stranger refused: ownable: caller is not owner | ✅ to empty, ✅ to invalid, ✅ amount zero, ✅ amount negative, ✅ amount maximum |
| `Burn` | ➖ needs real arguments or setup: insufficient balance | ✅ stranger refused: ownable: caller is not owner | ✅ from empty, ✅ from invalid, ✅ amount zero, ✅ amount negative, ➖ amount maximum |
| `Render` | ✅ accepted | - | ✅ path empty, ✅ path very long, ✅ markup in path |

✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.
