# CrossLens checkup of `gno.land/r/demo/defi/atomicswap`

11 of 11 judged tests passed, 2 warnings, 25 could not tell. The package's own tests: 7 passed, 0 failed.

| Exported functions | Crossing | Change state | Move value | Open to anyone |
|---|---|---|---|---|
| 7 | 6 | 6 | 4 | 0 |

Source hash `ea903b2934483d60b190fcbd0468bcd3ac6d9c5bec7d9b7bd4195662c00688bf`

## Who can do what

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  subgraph entry["/r/demo/defi/atomicswap (+1 read-only)"]
    f0["NewCoinSwap"]:::scoped
    f5["NewGRC20Swap"]:::scoped
    f8["NewCustomCoinSwap"]:::scoped
    f9["NewCustomGRC20Swap"]:::scoped
    f10["Claim"]:::scoped
    f11["Refund"]:::scoped
  end
  subgraph stateGroup["State"]
    s1[("counter")]:::state
    s2[("swaps")]:::state
  end
  subgraph moneyGroup["Value"]
    m3{{"receives coins"}}:::money
    m4{{"sends coins"}}:::money
    m6{{"moves tokens"}}:::money
  end
  subgraph realmGroup["Other realms"]
    x7[["/r/nt/grc20reg/v0"]]:::realm
  end
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 -->|writes| s2
  f0 ==> m3
  f0 ==> m4
  anyone -->|"acts as itself"| f5
  f5 -->|writes| s1
  f5 -->|writes| s2
  f5 ==> m6
  f5 -.->|"MustGet"| x7
  anyone -->|"acts as itself"| f8
  f8 -->|writes| s1
  f8 -->|writes| s2
  f8 ==> m3
  f8 ==> m4
  anyone -->|"acts as itself"| f9
  f9 -->|writes| s1
  f9 -->|writes| s2
  f9 ==> m6
  anyone -->|"acts as itself"| f10
  f10 -->|writes| s2
  anyone -->|"acts as itself"| f11
  f11 -->|writes| s2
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
| `NewCoinSwap` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ⚠️ recipient empty, ⚠️ recipient invalid, ✅ hashlock empty, ✅ hashlock very long, ✅ no payment |
| `NewGRC20Swap` | ➖ needs real arguments or setup: unknown token: demo | ➖ acts for its caller; check that it only touches the caller's own data | ➖ recipient empty, ➖ recipient invalid, ➖ hashlock empty, ➖ hashlock very long, ✅ tokenRegistryKey empty, ✅ tokenRegistryKey very long |
| `NewCustomCoinSwap` | ➖ needs real arguments or setup: timelock must be in the future | ➖ acts for its caller; check that it only touches the caller's own data | ➖ recipient empty, ➖ recipient invalid, ➖ hashlock empty, ➖ hashlock very long, ✅ no payment |
| `NewCustomGRC20Swap` | not generated: needs a *grc20.Token | - | - |
| `Claim` | ➖ needs real arguments or setup: unknown swap ID | ➖ acts for its caller; check that it only touches the caller's own data | ➖ id zero, ➖ id negative, ➖ id maximum, ➖ secret empty, ➖ secret very long |
| `Refund` | ➖ needs real arguments or setup: unknown swap ID | ➖ acts for its caller; check that it only touches the caller's own data | ➖ id zero, ➖ id negative, ➖ id maximum |
| `Render` | ✅ accepted | - | ✅ path empty, ✅ path very long, ✅ markup in path |

✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.
