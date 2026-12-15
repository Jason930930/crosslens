# CrossLens checkup of `gno.land/r/crosslens/vault`

20 of 24 judged tests passed, 6 warnings, 1 could not tell.

| Exported functions | Crossing | Change state | Move value | Open to anyone |
|---|---|---|---|---|
| 7 | 5 | 3 | 2 | 1 |

Source hash `472b7a77c27ea7ea7c3b4dcddbe2b92ab6b44293299a01d00d5f537d8bcd8011`

## Who can do what

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  allowed(["Allowed callers"]):::allowed
  subgraph entry["/r/crosslens/vault (+2 read-only)"]
    f0["Tip"]:::scoped
    f4["Withdraw"]:::guarded
    f6["SetNotice"]:::guarded
    f8["Refund"]:::open
    f9["SetOwner"]:::guarded
  end
  subgraph stateGroup["State"]
    s1[("history")]:::state
    s2[("tips")]:::state
    s7[("notice")]:::state
    s10[("owner")]:::state
  end
  subgraph moneyGroup["Value"]
    m3{{"receives coins"}}:::money
    m5{{"sends coins"}}:::money
  end
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 -->|writes| s2
  f0 ==> m3
  allowed -->|"only owner"| f4
  f4 ==> m5
  allowed -->|"only owner"| f6
  f6 -->|writes| s7
  anyone --> f8
  f8 ==> m5
  allowed -->|"only owner"| f9
  f9 -->|writes| s10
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

## Look at these

| Where | What | Rule |
|---|---|---|
| vault.gno:49 | `Refund`: anyone can call this and it sends coins; no caller check found | open-entry |

## Generated tests

| Function | Normal call | Stranger | Edge cases |
|---|---|---|---|
| `Tip` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ✅ no payment |
| `Withdraw` | ✅ accepted | ✅ stranger refused: owner only | ✅ amount zero, ✅ amount negative, ✅ amount maximum |
| `SetNotice` | ✅ accepted | ✅ stranger refused: owner only | ✅ text empty, ✅ text very long |
| `Refund` | ✅ accepted | ⚠️ anyone can do this; add //crosslens:public if intended | ⚠️ to empty, ⚠️ to invalid, ✅ amount zero, ✅ amount negative, ✅ amount maximum |
| `SetOwner` | ✅ accepted | ✅ stranger refused: owner only | ⚠️ newOwner empty, ⚠️ newOwner invalid |
| `TipperAt` | ❌ crashed: runtime error: nil slice index (out of bounds) | - | ❌ i zero, ❌ i negative, ❌ i maximum |
| `Render` | ✅ accepted | - | ✅ path empty, ✅ path very long, ⚠️ markup in path |

✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.
