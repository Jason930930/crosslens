# CrossLens checkup of `gno.land/r/gnoland/wugnot`

29 of 29 judged tests passed, 0 warnings, 15 could not tell.

| Exported functions | Crossing | Change state | Move value | Open to anyone |
|---|---|---|---|---|
| 9 | 5 | 5 | 4 | 0 |

Source hash `0b5adda1e37db739a8da8785059cfae7176f6d632b8f4b7ea11935c4cbdfc962`

## Who can do what

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  subgraph entry["/r/gnoland/wugnot (+4 read-only)"]
    f0["Deposit"]:::scoped
    f4["Withdraw"]:::scoped
    f6["Transfer"]:::scoped
    f7["Approve"]:::scoped
    f8["TransferFrom"]:::scoped
  end
  subgraph stateGroup["State"]
    s1[("adm")]:::state
  end
  subgraph moneyGroup["Value"]
    m2{{"moves tokens"}}:::money
    m3{{"receives coins"}}:::money
    m5{{"sends coins"}}:::money
  end
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 ==> m2
  f0 ==> m3
  anyone -->|"acts as itself"| f4
  f4 -->|writes| s1
  f4 ==> m2
  f4 ==> m5
  anyone -->|"acts as itself"| f6
  f6 -->|writes| s1
  f6 ==> m2
  anyone -->|"acts as itself"| f7
  f7 -->|writes| s1
  anyone -->|"acts as itself"| f8
  f8 -->|writes| s1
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
| `Deposit` | ➖ needs real arguments or setup: invalid non-origin call | ➖ acts for its caller; check that it only touches the caller's own data | ➖ no payment |
| `Withdraw` | ➖ needs real arguments or setup: invalid non-origin call | ➖ acts for its caller; check that it only touches the caller's own data | ➖ amount zero, ➖ amount negative, ➖ amount maximum |
| `Render` | ✅ accepted | - | ✅ path empty, ✅ path very long, ✅ markup in path |
| `TotalSupply` | ✅ accepted | - | - |
| `BalanceOf` | ✅ accepted | - | ✅ owner empty, ✅ owner invalid |
| `Allowance` | ✅ accepted | - | ✅ owner empty, ✅ owner invalid, ✅ spender empty, ✅ spender invalid |
| `Transfer` | ➖ needs real arguments or setup: insufficient balance | ➖ acts for its caller; check that it only touches the caller's own data | ✅ to empty, ✅ to invalid, ✅ amount zero, ✅ amount negative, ➖ amount maximum |
| `Approve` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ✅ spender empty, ✅ spender invalid, ✅ amount zero, ✅ amount negative, ✅ amount maximum |
| `TransferFrom` | ➖ needs real arguments or setup: insufficient balance | ➖ acts for its caller; check that it only touches the caller's own data | ✅ from empty, ✅ from invalid, ✅ to empty, ✅ to invalid, ✅ amount zero, ✅ amount negative, ➖ amount maximum |

✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.
