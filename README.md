# CrossLens

A checkup for Gno packages before they go to mainnet. CrossLens shows who can change a realm's state and move its coins, writes tests that act as a stranger, runs them with `gno test`, and stores the result on chain where anyone can recompute it.

**Deployments**

| Network | Realm |
|---|---|
| Mainnet (`gnoland-1`) | not deployed yet |
| Testnet (`onyx-1`) | [`gno.land/r/g1nxxyanr8g2t2e0lkxxrnkj6e9dczdu0kanes2k/crosslens`](https://onyx.testnets.gno.land/r/g1nxxyanr8g2t2e0lkxxrnkj6e9dczdu0kanes2k/crosslens) |

## Why

Realm code is hard to change once people depend on it, and the costly mistakes are small: a crossing function without a caller check, a payment read without confirming that it arrived, an owner set to an empty address. They compile, and the author's own tests pass, because authors test what they meant to write.

## What it finds

[`gno/r/vault`](gno/r/vault/vault.gno) is a tip jar with deliberate mistakes. `crosslens check gno/r/vault` draws this:

```mermaid
flowchart LR
  anyone(["Anyone"]):::anyone
  allowed(["Allowed callers"]):::allowed
  subgraph entry["vault"]
    f0["Tip"]:::scoped
    f4["Withdraw"]:::guarded
    f8["Refund"]:::open
    f9["SetOwner"]:::guarded
  end
  s1[("tips")]:::state
  s10[("owner")]:::state
  m3{{"receives coins"}}:::money
  m5{{"sends coins"}}:::money
  anyone -->|"acts as itself"| f0
  f0 -->|writes| s1
  f0 ==> m3
  allowed -->|"only owner"| f4
  f4 ==> m5
  anyone --> f8
  f8 ==> m5
  allowed -->|"only owner"| f9
  f9 -->|writes| s10
  classDef open fill:#fde2e1,stroke:#c0392b,color:#5b1a13
  classDef scoped fill:#fff4d6,stroke:#b7791f,color:#4a3208
  classDef guarded fill:#dff3e4,stroke:#2f855a,color:#173d29
  classDef state fill:#e1ecfb,stroke:#2b6cb0,color:#12304f
  classDef money fill:#efe3fb,stroke:#6b46c1,color:#2f1a5c
  classDef anyone fill:#ffffff,stroke:#c0392b,color:#5b1a13
  classDef allowed fill:#ffffff,stroke:#2f855a,color:#173d29
```

<sub>Shortened. The full diagram is in [docs/reports/vault.md](docs/reports/vault.md).</sub>

`Refund` is red: anyone can make it send coins. The generated tests then show what happens when someone tries:

```
warn  Refund unauthorized: anyone can do this; add //crosslens:public if intended
pass  Withdraw unauthorized: stranger refused: owner only
warn  SetOwner with newOwner empty: accepted; the contract itself has no check for this value
fail  TipperAt with i negative: crashed: runtime error: nil slice index (out of bounds)
warn  Render with markup in path: Render echoes a link from the URL; sanitize the path
```

## Results on real contracts

| Package | Source | Result | Report |
|---|---|---|---|
| `r/gnoland/wugnot` | live mainnet code | 5 functions change state, none open to anyone; 29 of 29 judged tests passed | [report](docs/reports/wugnot.md) |
| `r/demo/defi/foo20` | official examples | Mint and Burn refuse strangers; 42 of 42 passed | [report](docs/reports/foo20.md) |
| `r/demo/defi/grc20factory` | official examples | none open to anyone; 41 of 41 passed, 86 could not be judged without setup | [report](docs/reports/grc20factory.md) |
| `r/demo/defi/atomicswap` | official examples | 11 of 11 passed, 2 warnings | [report](docs/reports/atomicswap.md) |
| CrossLens's own realm | this repository | 36 of 36 passed | [report](docs/reports/crosslens.md) |

The atomicswap warnings are real but minor: `NewCoinSwap` accepts an empty or malformed recipient, so nobody can claim that swap and the sender's coins stay locked until the timelock allows a refund.

The analyzer also runs without errors on all 149 packages of the official examples that we tried, and the tests it generates for them compile.

## Install

You need Go 1.25 or later and the `gno` and `gnokey` tools ([installation](https://docs.gno.land)). Developed with v1.9.0 on Linux (WSL).

```sh
git clone https://github.com/Jason930930/crosslens
cd crosslens/cli
go build -o ~/go/bin/crosslens .
```

CrossLens uses only the Go standard library.

## Use

A package is a directory or an on-chain path. On-chain source is read from mainnet unless you pass `-network onyx`.

```sh
crosslens analyze gno.land/r/gnoland/wugnot            # who can do what, as text
crosslens analyze -format mermaid ./myrealm            # the same as a diagram
crosslens gentest ./myrealm                            # only write generated_audit_test.gno
crosslens check -md report.md -json report.json ./myrealm
```

`check` exits with 1 when a test fails, so it can gate CI. To publish the result and check someone else's:

```sh
crosslens publish -network onyx -realm gno.land/r/<address>/crosslens -key <key> report.json
crosslens verify  -network onyx -realm gno.land/r/<address>/crosslens -submitter <address> gno.land/r/demo/counter
```

`publish` only simulates until you add `-broadcast`. It runs `gnokey`, which asks for your password itself.

### Reading the results

| Function | Meaning |
|---|---|
| guarded | refuses callers who are not on a list or a specific address |
| scoped | anyone may call it, and it acts for the caller (a token transfer, for example) |
| open | changes state or moves value with no caller check found |

| Test | Meaning |
|---|---|
| pass, fail | counted in the pass rate |
| warn | allowed, and worth confirming |
| skip | the test could not tell, usually because the call needs real setup |

### Helping it along

- Put `//crosslens:public` in the comment above a function that is meant to be open.
- In any `_test.gno` file of the package, define `func crosslensSetup(cur realm)` to prepare state before each generated test, and `var crosslensAdmin address` to name the account that passes your caller checks.
- Delete `generated_audit_test.gno` before deploying if you don't want to pay for its storage.

## How it works

1. **Analyze.** `go/parser` and `go/types` read the package. Summaries of each function are combined until they stop changing, so a check or a write inside a helper counts for every function that calls it.
2. **Generate.** Each exported function gets a normal call, a call by a stranger, and calls with unusual arguments. A refusal of an unusual argument only counts if ordinary arguments are not refused with the same message.
3. **Run.** Each generated test runs in its own `gno test` process, because the test banker stops the whole process on an overdraft.
4. **Publish.** The [realm](gno/r/crosslens/crosslens.gno) stores the counts, the pass rate and a SHA-256 of the source, one report per package and submitter. `Render` shows whether the package's author or a third party signed it.
5. **Verify.** `verify` downloads the target's source, repeats the analysis and compares the hash and counts. A false count is reported as a mismatch.

## Limits

- It is not an audit. No findings means that these rules found nothing.
- It sees that a caller check exists, not that it is the right one.
- Calls into other packages are recognised for the banker, common token and ownership packages, and AVL trees. Other imported code is not followed.
- Functions that need a realm, a callback or another value it cannot build get no test. The report lists them.
- `verify` recomputes the analysis. The pass rate is the submitter's claim until you run `crosslens check` yourself.

## Not to be confused with

RealmLens and Tavern Lens are separate hackathon entries. As we understand them, they explain transactions and collect reviews. CrossLens works on source code, before deployment.

## Develop

```sh
cd cli && go test ./...
cd gno/r/crosslens && gno test .
bash scripts/deploy.sh onyx <key>               # simulate
bash scripts/deploy.sh onyx <key> --broadcast   # deploy under your address
```

Do not deploy `gno/r/vault`.

[MIT](LICENSE)
