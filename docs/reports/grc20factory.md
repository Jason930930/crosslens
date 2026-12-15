# CrossLens checkup of `gno.land/r/demo/defi/grc20factory`

41 of 41 judged tests passed, 0 warnings, 86 could not tell. The package's own tests: 1 passed, 0 failed.

| Exported functions | Crossing | Change state | Move value | Open to anyone |
|---|---|---|---|---|
| 17 | 10 | 10 | 7 | 0 |

Source hash `3d5bb21b4d1badf9cc860008fb13f96c029a4880027e890c191f952ecd11b6e3`

## Who can do what

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  allowed(["Allowed callers"]):::allowed
  subgraph entry["/r/demo/defi/grc20factory (+7 read-only)"]
    f0["New"]:::scoped
    f5["NewWithAdmin"]:::scoped
    f6["Transfer"]:::scoped
    f7["Approve"]:::scoped
    f8["TransferFrom"]:::scoped
    f9["Faucet"]:::scoped
    f10["Mint"]:::guarded
    f11["Burn"]:::guarded
    f12["DropInstanceOwnership"]:::scoped
    f13["TransferInstanceOwnership"]:::scoped
  end
  subgraph stateGroup["State"]
    s1[("instances")]:::state
    s2[("nextTokenID")]:::state
  end
  subgraph moneyGroup["Value"]
    m3{{"moves tokens"}}:::money
  end
  subgraph realmGroup["Other realms"]
    x4[["/r/nt/grc20reg/v0"]]:::realm
  end
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 -->|writes| s2
  f0 ==> m3
  f0 -.->|"Register, as this realm"| x4
  anyone -->|"acts as itself"| f5
  f5 -->|writes| s1
  f5 -->|writes| s2
  f5 ==> m3
  f5 -.->|"Register, as this realm"| x4
  anyone -->|"acts as itself"| f6
  f6 -->|writes| s1
  f6 ==> m3
  anyone -->|"acts as itself"| f7
  f7 -->|writes| s1
  anyone -->|"acts as itself"| f8
  f8 -->|writes| s1
  f8 ==> m3
  anyone -->|"acts as itself"| f9
  f9 -->|writes| s1
  f9 ==> m3
  allowed -->|"if inst.admin.AssertOwnedBy(cur.Previous().Address())"| f10
  f10 -->|writes| s1
  f10 ==> m3
  allowed -->|"if inst.admin.AssertOwnedBy(cur.Previous().Address())"| f11
  f11 -->|writes| s1
  f11 ==> m3
  anyone -->|"acts as itself"| f12
  f12 -->|writes| s1
  anyone -->|"acts as itself"| f13
  f13 -->|writes| s1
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
| `New` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ✅ name empty, ✅ name very long, ✅ symbol empty, ✅ symbol very long, ✅ decimals zero, ✅ decimals negative, ✅ decimals maximum, ✅ initialMint zero, ✅ initialMint negative, ✅ initialMint maximum, ✅ faucet zero, ✅ faucet negative, ✅ faucet maximum |
| `NewWithAdmin` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ✅ name empty, ✅ name very long, ✅ symbol empty, ✅ symbol very long, ✅ decimals zero, ✅ decimals negative, ✅ decimals maximum, ✅ initialMint zero, ✅ initialMint negative, ✅ initialMint maximum, ✅ faucet zero, ✅ faucet negative, ✅ faucet maximum, ✅ admin empty, ✅ admin invalid |
| `Bank` | ➖ needs real arguments or setup: token instance does not exist | - | ➖ symbol empty, ➖ symbol very long |
| `TotalSupply` | ➖ needs real arguments or setup: token instance does not exist | - | ➖ symbol empty, ➖ symbol very long |
| `HasAddr` | ➖ needs real arguments or setup: token instance does not exist | - | ➖ symbol empty, ➖ symbol very long, ➖ owner empty, ➖ owner invalid |
| `BalanceOf` | ➖ needs real arguments or setup: token instance does not exist | - | ➖ symbol empty, ➖ symbol very long, ➖ owner empty, ➖ owner invalid |
| `Allowance` | ➖ needs real arguments or setup: token instance does not exist | - | ➖ symbol empty, ➖ symbol very long, ➖ owner empty, ➖ owner invalid, ➖ spender empty, ➖ spender invalid |
| `Transfer` | ➖ needs real arguments or setup: token instance does not exist | ➖ acts for its caller; check that it only touches the caller's own data | ➖ symbol empty, ➖ symbol very long, ➖ to empty, ➖ to invalid, ➖ amount zero, ➖ amount negative, ➖ amount maximum |
| `Approve` | ➖ needs real arguments or setup: token instance does not exist | ➖ acts for its caller; check that it only touches the caller's own data | ➖ symbol empty, ➖ symbol very long, ➖ spender empty, ➖ spender invalid, ➖ amount zero, ➖ amount negative, ➖ amount maximum |
| `TransferFrom` | ➖ needs real arguments or setup: token instance does not exist | ➖ acts for its caller; check that it only touches the caller's own data | ➖ symbol empty, ➖ symbol very long, ➖ from empty, ➖ from invalid, ➖ to empty, ➖ to invalid, ➖ amount zero, ➖ amount negative, ➖ amount maximum |
| `Faucet` | ➖ needs real arguments or setup: token instance does not exist | ➖ acts for its caller; check that it only touches the caller's own data | ➖ symbol empty, ➖ symbol very long |
| `Mint` | ➖ needs real arguments or setup: token instance does not exist | ➖ refused, but no allowed caller is known to compare with: token instance does not exist | ➖ symbol empty, ➖ symbol very long, ➖ to empty, ➖ to invalid, ➖ amount zero, ➖ amount negative, ➖ amount maximum |
| `Burn` | ➖ needs real arguments or setup: token instance does not exist | ➖ refused, but no allowed caller is known to compare with: token instance does not exist | ➖ symbol empty, ➖ symbol very long, ➖ from empty, ➖ from invalid, ➖ amount zero, ➖ amount negative, ➖ amount maximum |
| `DropInstanceOwnership` | ➖ needs real arguments or setup: token instance does not exist | ➖ acts for its caller; check that it only touches the caller's own data | ➖ symbol empty, ➖ symbol very long |
| `TransferInstanceOwnership` | ➖ needs real arguments or setup: token instance does not exist | ➖ acts for its caller; check that it only touches the caller's own data | ➖ symbol empty, ➖ symbol very long, ➖ newOwner empty, ➖ newOwner invalid |
| `ListTokens` | ✅ accepted | - | ✅ pageNumber zero, ✅ pageNumber negative, ✅ pageNumber maximum, ✅ pageSize zero, ✅ pageSize negative, ✅ pageSize maximum |
| `Render` | ✅ accepted | - | ✅ path empty, ✅ path very long, ✅ markup in path |

✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.
