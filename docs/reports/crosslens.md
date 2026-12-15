# CrossLens checkup of `gno.land/r/crosslens/crosslens`

36 of 36 judged tests passed, 0 warnings, 5 could not tell. The package's own tests: 5 passed, 0 failed.

| Exported functions | Crossing | Change state | Move value | Open to anyone |
|---|---|---|---|---|
| 5 | 2 | 2 | 0 | 0 |

Source hash `29b04816303d79c4b6c526628daf859f30f47cf23e4cbf49507e05a35fd91219`

## Who can do what

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  subgraph entry["/r/crosslens/crosslens (+3 read-only)"]
    f0["SubmitReport"]:::scoped
    f4["RemoveReport"]:::scoped
  end
  subgraph stateGroup["State"]
    s1[("byID")]:::state
    s2[("byKey")]:::state
    s3[("lastID")]:::state
  end
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 -->|writes| s2
  f0 -->|writes| s3
  anyone -->|"acts as itself"| f4
  f4 -->|writes| s1
  f4 -->|writes| s2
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
| `SubmitReport` | ✅ accepted | ➖ acts for its caller; check that it only touches the caller's own data | ✅ target empty, ✅ target very long, ✅ sourceHash empty, ✅ sourceHash very long, ✅ functions zero, ✅ functions negative, ✅ functions maximum, ✅ crossing zero, ✅ crossing negative, ✅ crossing maximum, ✅ writers zero, ✅ writers negative, ✅ writers maximum, ✅ movers zero, ✅ movers negative, ✅ movers ... |
| `RemoveReport` | ➖ needs real arguments or setup: no report by this address | ➖ acts for its caller; check that it only touches the caller's own data | ➖ target empty, ➖ target very long |
| `GetReport` | ✅ accepted | - | ✅ target empty, ✅ target very long, ✅ submitter empty, ✅ submitter invalid |
| `Size` | ✅ accepted | - | - |
| `Render` | ✅ accepted | - | ✅ path empty, ✅ path very long, ✅ markup in path |

✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.
