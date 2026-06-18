# corren CLI

The official command-line interface for **Corren** — the programmable
Islamic-finance ledger. Run and validate FaRl scripts, check Sharia compliance,
and manage wallets, contracts and the ledger, with table or JSON output and
sandbox/production profiles.

## Install

**npm (prebuilt binary):**

```bash
npm install -g @corren/cli
corren --version
```

**From source (Go 1.21+):**

```bash
git clone https://github.com/amezianechayer/corren-cli
cd corren-cli
make build        # → ./corren
make install      # → $GOPATH/bin/corren
```

## Configuration

The CLI never hardcodes an API URL — it reads it from the active profile or the
`CORREN_API_URL` environment variable.

```bash
# development
export CORREN_API_URL=http://localhost:3068
# production (when available)
export CORREN_API_URL=https://api.corren.io
```

Or store named profiles with `corren login` (saved to `~/.corren/config.json`):

```bash
corren login --profile sandbox    --api-url http://localhost:3068 --api-key sk_sandbox_xxx
corren login --profile production --api-url https://api.corren.io  --api-key sk_live_xxx
```

```json
{
  "profiles": {
    "sandbox":    { "api_url": "http://localhost:3068", "api_key": "sk_sandbox_xxx" },
    "production": { "api_url": "https://api.corren.io",  "api_key": "sk_live_xxx" }
  },
  "active_profile": "sandbox"
}
```

Switch per command with `--profile production`. Global flags (work on every
command): `--profile/-p`, `--ledger/-l` (default `main`), `--output/-o`
(`table`|`json`), `--no-color`.

## Commands

### FaRl (local — no server needed)

```bash
corren validate script.farl          # syntax check, inline errors with line:col
corren fmt script.farl               # format to the canonical style (in place)
corren fmt --check script.farl       # CI: exit 1 if not formatted, no write
corren run script.farl --dry-run     # compile + simulate, print generated postings
corren run script.farl --dry-run \
  --var montant='{"asset":"AED.2","amount":20000}' --var sender=@wallet:alice
corren sharia check script.farl      # static Sharia lint → violations + AAOIFI ref
```

`--var name=value`: `value` is used as-is when it is valid JSON
(`{"asset":"AED.2","amount":20000}`, `5`), otherwise wrapped as a string
(`@wallet:alice`, `10/100`).

### run (live)

```bash
corren run script.farl --var ...     # execute against the active profile's ledger
```

### wallets

```bash
corren wallet create --owner alice --asset AED.2
corren wallet list
corren wallet balance wlt_9f3a...
```

### contracts (Sharia)

```bash
corren contracts list
corren contracts show <id>
corren contracts audit <id>          # audit trail + hash-chain verification
```

### ledger

```bash
corren ledger transactions
corren ledger accounts
```

### shell completion

```bash
corren completion bash > /etc/bash_completion.d/corren
corren completion zsh  > "${fpath[1]}/_corren"
corren completion fish > ~/.config/fish/completions/corren.fish
```

## Examples

```bash
# Dry-run a marketplace split and see exactly how the money is allocated:
$ corren run split.farl --dry-run \
    --var montant='{"asset":"AED.2","amount":10000}' \
    --var source=@shop:sales --var vendeur=@seller:1 --var commission=10/100
SOURCE        DESTINATION              ASSET   AMOUNT
@shop:sales   @plateforme:commission   AED.2   1000
@shop:sales   @seller:1                AED.2   9000

# Catch a non-compliant script before it ever reaches the ledger:
$ corren sharia check riba.farl
LINE   ACCOUNT                 STANDARD_REF   ISSUE
5      @bank:interest:income   AAOIFI-SS-8    interest-bearing account — Riba is prohibited

# JSON output for scripting:
$ corren wallet list --output json
```

## Notes

- The static `sharia check` is a linter; the FaRl **Guard** is authoritative and
  denies offending postings at commit time (returning the AAOIFI `standard_ref`).
- `validate`, `fmt`, `run --dry-run` and `sharia check` run entirely locally
  (they embed the FaRl compiler/VM); the other commands talk to the API.

## Releasing

```bash
make release VERSION=0.1.0   # cross-compiles dist/corren_<os>_<arch>
```

Upload the `dist/` binaries to the GitHub Release `v0.1.0`; `npm install -g
@corren/cli` then fetches the matching binary for the user's platform.

## License

MIT
