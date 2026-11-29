# Development

How to run the game on your own computer, check it on a phone, and run the
same checks a pull request runs.

## What to install

- **Go**, any recent version. The repository pins its own toolchain in
  `go.mod`, and Go downloads it on first use.
- **Node.js 26**, the version in `.nvmrc`. With nvm: `nvm install` in the
  repository, then `nvm use`.
- **npm 12**. Either `npm install -g npm@12`, or `node client/build/npm.mjs`,
  which installs the exact version pinned in `client/package.json` and checks
  its hash.
- **Docker or Podman**, for the database: `tools/dev` runs PostgreSQL 18 in a
  container. Docker Desktop on macOS and Windows; Docker or Podman on Linux.
  Or, instead, **a PostgreSQL 18 of your own**: set `KEEL_DEV_DATABASE_URL`
  to it and no container is started (see [The database](#the-database)).

Nothing else: the certificate tool, linters and scanners are Go tools listed
in `go.mod` and run with `go tool`. TinyGo, which builds the physics package
for the browser, is downloaded into `.dev/` on first use (about 180 MB, once)
and checked against the digest pinned in `tools/internal/pinned`; its
`wasm-opt` comes with the client's packages. cosign and the Flux CLI, which
only a release needs, are pinned and fetched the same way (see
[Releases](#releases)).

## The one command

```sh
go run ./tools/dev
```

It checks Node and npm, installs the client's packages when the lock file
has changed, regenerates the catalog, builds the physics module, starts the
database (or finds it running), makes a local HTTPS certificate, builds
`keel`, runs `keel migrate` and starts `keel serve`, starts Vite, and prints
QR codes for setting up a phone and for the game. Changing a Go file
rebuilds the server, migrates and restarts it (with no bell, `KEEL_BELL=0s`;
the boats are kept, see [Restarts and deploys](#restarts-and-deploys)), and
rebuilds the physics module when the file is in `internal/physics`;
changing a client file reloads the page. Ctrl-C stops everything but the database, which is left
running for next time and for `go test`.

The first run asks for your computer's password once, to trust the local
certificate authority that signs the certificate (mkcert). On macOS it also
asks to allow incoming connections, so phones can reach Vite.

The game is served at your computer's `.local` name, for example
`https://macbook.local:5173` (on a Mac, its `LocalHostName`: System Settings
→ General → Sharing → Local hostname). Use that address on the computer
too, so the computer and phones share one origin, and one passkey: no
browser makes a passkey for an IP address ([Passkeys on a
phone](#passkeys-on-a-phone)).

`go run ./tools/dev -lag 200ms,2%` does the same with the game's traffic
between Vite and `keel` slowed and lost as a phone's network would: half the
round trip each way, and that share of packets lost each way (see [The game
connection](#the-game-connection)). `go run ./tools/dev -limit 2` lets at
most two boats sail: a third tab waits in the queue (see [Other
boats](#other-boats)). `keel` runs with `KEEL_DEV_COMMANDS=1`,
so `curl -X POST 'http://127.0.0.1:9090/debug/wind?knots=15&from=270'`
sets a steady wind and `…/debug/weather?regime=stormy` holds a regime (see
[Setting the weather](#setting-the-weather)).

## On a phone

The game is served over HTTPS with a certificate your computer makes itself,
so a phone shows "not secure" until it trusts your computer. You do that once
per phone. Keep `go run ./tools/dev` running throughout, and have the phone on
the same Wi-Fi as the computer.

`tools/dev` prints two QR codes:

1. **Once per phone, trust this computer**: a page served by your computer
   over plain HTTP (port 5174), with the steps below and a button to download
   the certificate.
2. **The game**: the HTTPS address (port 5173).

Scan the first, follow the steps for your phone, then scan the second.

### iPhone

1. Open the first QR code in **Safari**: other browsers cannot install
   profiles. If Safari is not your default browser, type the address shown
   above the QR code into Safari. Tap **Download the certificate**, then **Allow** and **Close**.
2. Open **Settings**. Near the top, tap **Profile Downloaded**, then
   **Install**, and enter your passcode. If it is not there: Settings →
   General → VPN & Device Management → the mkcert profile → Install.
3. Settings → General → About → **Certificate Trust Settings**, at the very
   bottom. Turn on the switch for **mkcert**, then tap Continue. Without
   this step the phone still does not trust the certificate.

### Android

1. Open the first QR code in **Chrome**. Tap **Download the certificate**.
2. Open **Settings** and search for **CA certificate**. It is usually under
   Security → More security settings → Encryption & credentials → Install a
   certificate → CA certificate; the names vary by maker.
3. Tap **Install anyway** and choose `keel-dev-root.crt` from Downloads.

### Check it worked

Scan the game's QR code: the sea and the Jolly boat load with no warning,
and the boat can be sailed.
Then open `/dev.html` at the same address, the developer page. Its first line
reads **Secure context: HTTPS**. The rest of the list shows what the phone
offers: WebGPU (and whether its adapter has WebGPU's core features or only
compatibility mode), the screen wake lock, passkeys and module workers. Under
**Physics**, the phone runs every golden scenario in the physics module and
shows whether it got the same bits as the server, and how long a step takes.

### Passkeys on a phone

A sailor is made with a passkey ([Accounts and
passkeys](#accounts-and-passkeys)), and a passkey belongs to a domain name:
Chrome and WebKit refuse an IP address ("This is an invalid domain"), and so
does `keel`, which will not start with one as `KEEL_PASSKEY_RP_ID`. So both
`tools/dev` and the local cluster serve the game at the Mac's `.local` name,
and the passkey is made for that name. Chrome on the Mac makes and uses
passkeys at a `.local` name and at `localhost`. A phone must reach the
`.local` name, trust the local root (above), and accept a passkey for it:
check on each new phone that Set sail shows the phone's own passkey prompt.
A phone that cannot resolve `.local` names (some Androids, or one on a VPN)
can open the game at the Wi-Fi address, but cannot make or use a passkey
there.

The certificate stays trusted until you remove it, so next time just scan the
game's QR code. To remove it later: on iPhone, Settings → General → VPN &
Device Management; on Android, Settings → Encryption & credentials → User
credentials.

## Checks

| Workflow | When | What | Locally |
|----------|------|------|---------|
| `ci.yaml` | Every pull request (each part only when its files changed); every push to `main`, called by `release.yaml` | Go tests on amd64 and arm64, each with a PostgreSQL service: in their short forms with the race detector, then at full length without it (the physics, simulation, sky and world generator tests also built with `GOAMD64=v3`), the tick's benchmarks as a smoke test, short fuzzes of the catalog decoder, the input log's reader, the sailor name check, the chat line check, the decoding of what a game client sends and of the other boats' views (Go's and the page's), the physics module built and its golden tests run in WebAssembly, client tests, the client build (which fails on a bundled package with a licence not in `tools/licences/allowed.txt`) and the sizes of its parts loaded apart (the approval page, the log, the news), the one command started from scratch, its database container included, and checked over HTTPS with a sailor made with a passkey and read back, its game connection, and a second player seeing the first's boat; and the image built on amd64 and arm64 (not pushed), checked to be for its runner's machine, to run as 65532 with no shell, `keel help` to run and the page to be in it, its size in the job's summary. A pull request from this repository labelled `hotfix`, and its release, run the short form instead ([Hotfixes](#hotfixes)) | `go run ./tools/dev -db` once, then `go test -race -short ./...` and `go test ./...`, `go run ./tools/physics` then `npm test` in `client/`, `go run ./tools/dev -smoke`, `docker buildx build .` |
| `pr.lint.yaml` | Pull requests, not drafts, that change its files | gofmt, go vet, staticcheck, the store's queries compiled against the migrations and their generated code current (`sqlc compile`, `sqlc diff`), the look-alike table current, Biome and tsc (the client and `art/`) | `go run ./tools/dev -lint` |
| `pr.render.yaml` | Pull requests, not drafts, that change its files: the page's tests and the scene's each when theirs did (`tools/e2e/filters_test.go`) | The browser tests that block a merge, none retried. The page's: keel, the account and the screen's words, on Chromium pages that draw nothing (`?draw=off`), three at a time and then those that change the shared world one at a time, against `keel` and a PostgreSQL service; and the net worker, the passkeys and the layout on WebKit. The scene's: the sea, the sky, the land and their pictures on the offline sandbox, on WebGL 2 (drawn on lavapipe, which a step checks first) in three jobs and WebGPU (on SwiftShader) in five. The built page's, when either's ran: the page built and served by keel, and a new sailor's first download to the reveal held under 4 MB on the wire (`critical.spec.ts`); on a pull request labelled `hotfix`, this alone ([Hotfixes](#hotfixes)). Each job's runner (its CPU and a fixed work's time), its tests' outcomes, its ten slowest and each file's time in its summary | `go run ./tools/physics`, then in `client/` `npx playwright test --project page-serial` and `--project webgl2`; `npx vite build`, then `npx playwright test -c playwright.built.config.ts` |
| `render-nightly.yaml` | Every night at 04:17 UTC on `main`; by hand; pull requests labelled `render`, on each push while the label stays | What `pr.render` leaves: the `@long` and `@nightly` tests on both back ends and the page's, the sea's tests on a WebGPU device held to compatibility mode's limits, the slow-network tests through real TCP loss where the runner has netem, and the flake hunt: `pr.render`'s suite five times over (the page's, the scene's on WebGL 2, WebKit's), a test that passed in one run and failed in another named flaky in the summary. Not a required check; GitHub mails a failed night | the same, with `--grep '@long\|@nightly'` or `--repeat-each 5` |
| `pr.licences.yaml` | Pull requests, not drafts, that change its files | The licence header in every source file (and the art header in `art/`'s scripts and sound recipes); licences of Go packages linked into `keel` | `go run ./tools/licences` |
| `pr.catalog.yaml` | Pull requests, not drafts, that change its files | The catalog against its schema, unique ids, art present, generated files current, no kind's id used as a string in code | `go run ./tools/catalog -check` |
| `pr.physics.yaml` | Pull requests, not drafts, that change its files | The physics package's rules (imports, `math` functions, no fused multiply-add in the source or the compiled code for arm64 and amd64, nor in the simulation's), the world generator's and the sea's life's float rules, its layout files current, and the module built with no heap allocation and within its size budget; each boat's polar against its original's measured data, each boat's trimmed sails against ORC's mainsail and jib, and the polar in a breeze's sea and a gale's, printed and not checked | `go run ./tools/physics -check`, `go run ./tools/polar -check`, `go run ./tools/polar -sail`, `go run ./tools/polar -sea 12` |
| `pr.infra.yaml` | Pull requests, not drafts, that change its files | Every entry point of both clusters in `infra/cluster` rendered with kustomize, as a release renders it, checked against the manifests' rules (each rule also broken on purpose) and with kubeconform against its kinds' schemas (a field no schema knows, and a kind with no schema, also tried); no Secret under `infra/`; the release's signer accepted and every other refused; a promotion's refusals; `tools/cluster`'s and `tools/release`'s steps against fake commands, a fake registry and a fake GitHub; the pinned tools' downloads; Renovate's patterns finding every pin; every alert rule made to fire and to stay quiet, with VictoriaMetrics' `vmalert-tool`; the dashboards and the vendored manifests against their records; and the signatures Flux cannot check, of cert-manager's chart and images and Kured's image, with cosign (see [The local cluster](#the-local-cluster), [Releases](#releases) and [Monitoring](#monitoring)) | `go test ./tools/cluster ./tools/release ./tools/dashboards ./tools/vendored ./tools/ops ./tools/internal/...`, `go run ./tools/release -verify-keyed` |
| `pr.machine.yaml` | Pull requests, not drafts, that change its files | The tailnet policy's rules (each broken on purpose); `tools/machine`'s and `tools/tailnet`'s steps against fake programs, a fake registry, a fake Infisical and a fake Tailscale; `join.sh` in bash and shellcheck; Ansible and ansible-lint from hashed requirements, the playbooks' syntax and the `production` profile, in a couple of minutes | `go test ./tools/machine ./tools/tailnet`, `go run ./tools/tailnet -check` |
| `pr.accounts.yaml` | Pull requests, not drafts, that change its files | `infra/tofu` formatted, initialised without a backend from the lock file alone, and valid; the lock file what OpenTofu writes for every platform; `website/wrangler.jsonc` what the website's deploy needs; `tools/accounts` against a fake OpenTofu and a fake Infisical (the credentials in tofu's environment alone, masked first; no value of a plan shown; addresses scrubbed from errors; a plan from elsewhere refused). No credential | `go run ./tools/accounts -check`, `go test ./tools/accounts` |
| `pr.worldgen.yaml` | Pull requests labelled `worldgen` (each push while the label stays), and by hand; not a required check | The world generator over a hundred seeds: each world passes the validator's rules within its attempts; how long they took, their attempts, land and islands, in the log (see [The world](#the-world)) | `go test ./internal/worldgen -run '^TestSeeds$' -seeds 100 -v` |
| `machine-test.yaml` | Pull requests labelled `machine` (each push while the label stays), and by hand; not a required check | **The whole playbook on a fresh Ubuntu 26.04 runner, twice, the second run changing nothing**; `verify.yaml` (the firewall, the hardening, k3s, Flux following the real `prod`); Lynis with no warning not accepted; kube-bench as a report (see [The machine](#the-machine)) | |
| `pr.actions.yaml` | Pull requests, not drafts | actionlint and zizmor over the workflows | `go tool actionlint` |
| `pr.hotfix.yaml` | A pull request from this repository labelled `hotfix`, or marked ready with the label; not a required check | Every other pull request's runs, queued or running, cancelled (never `main`'s), and this one's newest `ci` and `pr.render` runs run again in their short form if they read its labels before it had this one ([Hotfixes](#hotfixes)) | |
| `pr.dependencies.yaml` | Pull requests, not drafts, that change its files | GitHub's dependency review, govulncheck, npm registry signatures of the client's packages and the website's | `go tool govulncheck ./...`, `npm audit signatures` in `client/` and `website/` |
| `pr.website.yaml` | Pull requests, not drafts, that change its files: the website, and the chart's painters, fonts and catalog it shares with the game, and the art its pictures are | Biome (the client's configuration) and tsc over `website/`; the Worker's tests in workerd (`@cloudflare/vitest-plugin`); the pictures' manifest against the files it names, and the page's colours, words and build, in Node; the page built by Vite and the Worker by `wrangler deploy --dry-run`, nothing uploaded; the page's checks in Chromium through `wrangler dev` (see [The website](#the-website)) | in `website/`, `npm test`, `npm run typecheck`, `npm run build`, `npm run checks` |
| `pr.secrets.yaml` | Pull requests, not drafts | gitleaks over the pull request's commits | `go tool gitleaks git --log-opts="main..HEAD" .` |
| `codeql.yaml` | Pull requests (not drafts), pushes to `main`, weekly | CodeQL for Go, TypeScript and the workflows | |
| `release.yaml` | Every push to `main` | `ci.yaml`, whole (after a hotfix, its short form, with the whole beside the build as `after`); then the image for amd64 and arm64, signed and attested, each checked on a runner of its own machine; then every cluster's manifests rendered, checked and pushed as a signed artifact (see [Releases](#releases)) | `go run ./tools/release -render <dir> -image <image>` |
| `promote.yaml` | By hand, approved by the owner | The tag production follows moved to a release, once its signature, its place on `main` and its gate are checked; whether the world starts empty, said before the approval | |
| `machine.yaml` | By hand, approved by the owner | The playbook on production's machine, over Tailscale SSH: `check`, `apply` (then `verify.yaml`; with **rebuild**, on a machine reinstalled from nothing), or `audit` (see [The machine](#the-machine)) | |
| `accounts.yaml` | By hand, approved by the owner (twice to apply) | OpenTofu on `infra/tofu`: `plan`, or `apply` of the plan the owner read, then the website deployed (see [Online](#online)) | `go run ./tools/accounts -check` |
| `tailnet.yaml` | Pushes to `main` that change `infra/tailnet/`, and by hand; approved by the owner | The tailnet policy validated by Tailscale, its tests run, then written over the live one | `go run ./tools/tailnet -check` |
| `scorecard.yaml` | Pushes to `main`, weekly | OpenSSF Scorecard | |
| `security.yaml` | Weekly, and by hand | govulncheck and npm signatures on `main`; every fuzz target in the module for a minute each, a failing input kept as an artifact (see [What protects the game](#what-protects-the-game)) | `go test -run '^$' -fuzz '^FuzzBegin$' -fuzztime 60s ./internal/api` |

Every workflow pins its actions to full commit hashes; the repository refuses
any other. Each multi-job workflow a pull request runs ends in one job named
after the workflow, and that job is the required check.

A workflow marked "that change its files" starts with a `changes` job, which
asks `dorny/paths-filter` whether the pull request touches any file the check
reads (the filter is in the workflow, and always includes the workflow itself
and `.github/actions/setup`). The checks run only if it does; the last job
always runs, and passes when every job before it passed or was skipped, so
the required check is reported either way. Those two jobs, which only ask
GitHub's API or read results, run on `ubuntu-slim` (one CPU, a 15-minute
limit); the rest run on `ubuntu-24.04`. A new file a check reads, outside
the paths its filter lists, must be added to the filter. `pr.actions`,
`pr.secrets` and `codeql` are not filtered: the first and last upload to code
scanning, which the `main` ruleset waits for, and gitleaks must see every
commit.

## The catalog

Kinds of things in the game, such as boat types, are data in
`shared/catalog/*.yaml`, checked against `shared/catalog.schema.json`.
`go run ./tools/catalog` turns them into the server's copy in
`internal/catalog/` and the client's copy in `client/src/catalog/`, with
types for both. Edit the YAML and run the tool; never edit the generated
files. Code reads a kind's properties, never its id.

The world's values are `shared/catalog/world.yaml`: how a world is made
and how a boat meets its ground (see [The world](#the-world)). The island
names are not in the catalog: they are the generator's
([Names](#names)). The id check covers the world's biomes and surfaces as it
does the top-level kinds.

A boat's `physics` object holds every number its physics needs, in groups
(`hull`, `rig`, `headsails`, `square`, `downwind`, `foils`, `sailor`,
`rates`, `autopilot`, `hulls`, `pitch`), in SI units with angles in
degrees; a group a boat has none of (a monohull's `hulls`, a rig that does
not pitch her) holds the values that make it nothing, by a YAML anchor. Every value is required, with its unit and range in the schema. The
schema's fields must match the physics package's `Params` field for field;
the tool checks that and generates `catalog.PhysicsParams` for the server and
`writeParams` (`client/src/predict/params.gen.ts`) for the client, so the
three cannot drift.

A boat's `stations` are where the people aboard are drawn, one for each
person it can carry (`capacity`), in seat order: the first is the helm,
where its sailor is today (the gunwale's seat of a boat with a tiller, the
`sailor` node of one with a wheel), then each seat's; each a point in the
model's frame, standing (the deck between the feet) or seated (the seat's
edge, as a dinghy's helmsman sits), and the way the person faces. The tool
checks that there is one for each person, within the hull's beam and
length, above the waterline and below the boom, and none within 0.45 m of
another; `render/sailors/crew.test.ts` holds each to its model's deck
within 1 cm, the first to the helm, with nothing of the hull where a
person stands. On a boat of two hulls (`hulls.hullSpacing`) every station
is on a hull's top or, between the hulls, over her bridgedeck (her model's
hull's `bridgedeck`, from its fore to its after end: a cruising
catamaran's cockpit's seats and her raised helm), and only such a boat
has one `on a hull` (`hull`: sat
by the hull's inner edge with the legs across the net, out on the trapeze's
wire beside the helm once the helm is on theirs). Her people are drawn with
her own clips (her art's `sailorClips`, `cat`, placed from her model's
`aboard` node): they cross her net facing forward along its middle in turn, the crew
forward of its middle and the helm aft of it, at a crouch and on hands and
knees under the boom; in a tack the crew first as the wind comes ahead, in
a gybe the helm first; at a handover they pass along her windward hull,
one on its top and one on the net beside it. Her helm's clips are blended
by how far out the physics puts the sailor, sat on her hull, sitting out
and then on the wire, as the skiff's are. On every boat, a capsize puts
everyone aboard in the water (on a beach cat, up on her lower hull beside
the sailor righting her, and thrown off over her bows as she pitchpoles),
and back aboard as she comes up. `render/sailors/catcrew.test.ts` holds a
boat of two hulls' people clear of her and of each other through all of it.

A station `on a bench` (`bench`) is a cockpit's bench's front edge on its
top: only a boat whose model has a `bench` node, or a `seats` node whose
seats each give a front edge, a facing and its ends, has one, and the tool
holds it there (on one of the seats, facing as it faces); a station on the rail of a boat with `lifelines` sits between its
pulpit and pushpit, 0.25 m or more from every stanchion. A cruising yacht's
people (her art's `sailorClips`, `cruiser`) are drawn with her own clips,
placed from her model's places (`render/sailors/yacht.ts`): on her windward
bench at ease, one of the ship's sitting idles at a time by the world's
time, talking with a neighbour near, and braced as she heels; on her
windward rail, the legs under the lower lifeline, leaning out on the upper
as she heels, placed by where the lifeline runs; her helm sat outboard of
the windward wheel in a light wind and standing aft of it in a breeze, the
wheel away from the boom. They walk her ways at a crouch, read from her
model (`yachtWay`: her bench, table, coachroof, wheels, lifelines and the
shrouds' chainplates, the mast's data): the cockpit crossed aft of the
table, the side decks inboard of the lifelines and outboard of the
chainplates, the coachroof forward of the mast, the helm between the
wheels; out of the cockpit and into it on the lee side only. In a tack the
trimmer goes first, then the cockpit, then the rail once she has come
upright; in a gybe the rail first; each way's file led by the one nearest
it, to the place furthest from it along her side deck, so nobody passes
anybody sat on the rail. `render/sailors/yachtcrew.test.ts` holds her eight
clear of her (her lifelines as a solid) and of each other, and measures
what getting up, sitting down and climbing brush for a moment.

A cruising catamaran's people (her art's `sailorClips`, `bridgedeck`) are
drawn with her own clips, placed from her model's `seats` node
(`render/sailors/bridgedeck.ts`): each on her seat their station is on
(the settle beside the helm, the L-bench round her table, her aft bench,
her lounger), one of its sitting idles at a time, talking with someone
near, and braced at the table and on the aft bench in an apparent wind
past 7 m/s or as she pitches (`crewrules.ts`'s `BRACE_WIND`,
`BRACE_PITCH`), not as she heels. Nobody crosses in a tack or a gybe. Her
helm sits on the settle behind her wheel in a light wind and stands at it
in a breeze, by the apparent wind alone, the hands on the rim standing.
At a handover the two walk her ways (her model's `ways` node, walked by
the ship's way graph, `bridgecrew.ts`): upright on her sole, two passing
on the lane by her table each keeping right (`wide`); one at a time edging
along the gaps between her seats and her table, standing, facing it
(`narrow`); turning on the spot at her ladder's foot, and up or down it on
its clips. `render/sailors/bridgecrew.test.ts` holds twelve clear of her
and of each other, sat up and braced, through a tack and a gybe, and
along every way of a handover from each of her seats; the sandbox's
`?boat=<her id>&crew=12` shows them.

## The physics package

`internal/physics` steps boats. The server runs it natively, and the client
runs the same code compiled to WebAssembly by TinyGo to predict the player's
own boat, so both must get the same bits from the same inputs. The package's
rules, at the top of `physics.go`, make that hold:

- It calls only the `math` functions that IEEE 754 rounds exactly, and has
  its own sine, cosine, exponential, logarithm and arctangent (`fmath.go`).
- Every product of floats is written `float64(x*y)`, unless it only feeds
  another product or a division, so Go cannot fuse it into a multiply-add on
  arm64 or amd64 v3. Go fuses across statements and through inlined calls,
  so a product kept in a variable and added later counts too. The check
  disassembles the package and names each line it finds fused.
- Floats become integers only through `toInt32`; a step never allocates.

```sh
go run ./tools/physics          # write the layout files, build client/src/predict/physics.wasm
go run ./tools/physics -check   # the rules, the layout files, the module's allocations and size
```

The records a step reads and writes (`records.go`) are all `float64` or
fixed arrays of them, and the client reads them through typed arrays at
indices generated into `client/src/predict/layout.gen.ts` (an array's index
is its first value's; `ARRAYS` gives its length). Changing a record changes
the layout version; the client refuses a module whose version differs.

- `State`, `Control` and `Env`: what a step reads and writes.
- `Params`: a kind of boat, the catalog's raw values. The client writes them
  with `writeParams` and calls the module's `prepare`; the server calls
  `physics.Prepare`. Everything derived from them is computed there, in the
  package, never in JavaScript.
- `SeaParams`: the catalog's sea values. The client writes them with
  `writeSeaParams` and calls `seaPrepare`, before `prepare`; the server
  calls `physics.PrepareSea` (`catalog.Prepare` does both, in order).
- `GroundParams`: the catalog's grounding values, each surface's friction
  by its index; the client writes them and calls `groundPrepare`. The
  ground and the shelter themselves are not records: the module holds their
  chunks (see [The world](#the-world)).
- `Out`: what a step derives for drawing and instruments (the apparent wind
  at the masthead and the sail, each sail strip's angle of attack and flow,
  the sail's and foils' forces, leeway, speed and course over ground, the
  heeling and righting moments, the sea under the hull and the speed
  through the water). A step writes it and never reads it, and it is never
  sent.
- `Components` and `EffectiveWave`: the sea's waves, and the sea under a
  hull, for drawing (see [Waves](#waves)).
- `WeatherParams`, `Regime` and `Spell`: the catalog's wind values, a kind
  of spell, and a spell of weather; `WindPoint`, the wind at a point in
  full, and `GustFrame`, what the GPU needs of the gust fields (see
  [Wind and weather](#wind-and-weather)).

A step sails in a sea, `physics.Sea`, or in flat water with none. The sea is
not a record: the module keeps it, and the client fills it through exports
(`seaWindow`, `seaArea`, `seaSeal`, `seaUse`, `seaAt`).

The golden tests run the scenarios in `internal/physics/testdata/scenarios.json`
natively (`go test ./internal/physics`) and in the module (`npm test` in
`client/`), and compare every step's state and `Out`, and a table of
function values, with `testdata/golden.json`. The file's `params` hold every
catalog boat's values by id, in the catalog's order (`catalog_test.go` checks
them against the catalog bit for bit); a scenario names its `boat`, the first
if it names none, and the module runs it as that kind. A scenario can steer with a
simple heading-hold (`steer`), which both runners compute with exactly
rounded operations only. CI runs them on amd64 and arm64. After a deliberate
change to the physics, rewrite the file and review the diff:

```sh
go test ./internal/physics -run Golden -update
```

`go test ./internal/physics -run Accuracy -samples 100000` measures the
functions against values computed with `math/big` on a hundred thousand
inputs each; CI draws four thousand.

## The boat's physics

### The model

A boat is a rigid body in surge, sway, yaw and roll, heaving and pitching on
the waves ([Waves](#waves)), with the boom, and the headsails' clew, as bodies
of their own and the sailor's position as state. In flat water it neither heaves nor pitches, and
sails exactly as it did before it knew of waves. Each part of the boat computes its
force from the flow it meets, including the flow from the boat's own turning
and rolling, so tacks, gybes, luffing, weather helm and capsizes follow from
the forces, with no special cases. Each step is four substeps of
semi-implicit Euler (`Substeps`).

| File | What |
|------|------|
| `wind.go` | The frames; the wind at each height by the open sea's log profile (z₀ = 0.0002 m; the game's wind is 10 m up); the apparent flow at any point of the boat, turned into the heeled body's plane |
| `sail.go` | The sail groups, each two strips, foot and head, the head twisted further out (more as the sailor flattens the sail and as the boom or clew goes out); lift and drag from each strip's angle of attack; the boom on its sheet; the backed head that drags the boom across in an accidental gybe; the headsails about their tack; the square sails on their yards, drawing or aback; the reef; a capsized sail floating on the water |
| `foils.go` | Daggerboard or fixed keel, and rudder: Helmbold's lift slope, the stall to a flat plate, reversed flow, the hull's carry-over, the board's downwash at the rudder |
| `hull.go` | Upright resistance from the towed hull's drag area, cross-flow drag, the Munk moment, a long hull's resistance to turning, the righting lever |
| `sailor.go` | The automatic sailor: hiking to the position that balances the boat, flattening the sail by the apparent wind, falling in past the boat's fall-out heel (70° in the Jolly boat; never in the keelboat), swimming to the board, righting the boat, climbing back in |
| `boat.go` | The step: the rudder, sheets and reef following the controls at the hands' rates, a ship's braces and her crew's rule, the substeps, the boom's and clew's stops, `Out` |
| `prepare.go` | `Prepare`: every derived constant |
| `sea.go`, `waves.go` | The sea and the boat in it: see [Waves](#waves) |

The player has three controls, `Helm`, `Sheet` and `Reef`. The sheet sets how far the
boom may swing out; it never pulls the boom in, so an eased sail luffs, a
trimmed one presses on the sheet, and a sail with the wind behind its leech
swings across. On a ship the sheet is the braces (below).

**The sail groups.** A boat's rig is up to five groups, each in its own
`Params` fields, and a group of no area is skipped, so a boat with the main
alone steps as it always did:

- **The main**, on its boom about the mast (the Jolly boat's one sail, the
  keelboat's main).
- **The headsails**, tacked at a stay ahead of the mast (`headsailTack`,
  `headsailTackHeight`), two strips about the tack. Their clew is a body as
  the boom is (`State.Jib`, `JibRate`), lighter, swinging free to its own
  sheet's limit (`JibLimit`) and crossing in a tack by itself. The one sheet
  trims them in the same share as the main, over their own travel
  (`headsailIn` … `headsailOut`), the crew trimming the jib to the main.
  They have no backed head. Induced drag is the whole rig's: its area on
  its effective height (ORC VPP 2023, eq. 5.34). `Out.JibFootAttack`,
  `JibHeadAttack`, `JibFootFlow`, `JibHeadFlow` and `JibTwist` are theirs.
- **Fore and after square sails**, on yards held at the braces' angle, in
  a fore group (the foremast's) and an after group (the main and mizzen
  masts' and the staysails between them, at their centre by area), each
  two strips, the lower sails and the upper, the upper braced
  `squareTwist` squarer. A square sail is the same from either yardarm: the
  flow meets it at an angle of attack off the yards' line, 0 to 90°. On
  its after face it draws, its lift and drag from tables every 5° of
  attack (`squareLift`, `squareDrag`), a wind tunnel's foremast of six
  square sails (Tadano, Ohsugi, Amemiya and Yoshimura 1991): bellied, they
  lift even along their yards' line, their lift rising steadily to its
  greatest, 1.01, at 30° and falling gently past it, with no sudden stall,
  and their drag, the mast's own induced drag in it, rising to 0.88 square
  to the wind. On its fore face it is aback: it lies flat against its mast
  and gives a normal force (`squareNormalForce`), driving her astern. Its
  centre of pressure lies out along the yards toward the arm the wind
  meets first, a tenth of the sails' half-width with the flow attached
  (`squarePressure`), in to the mast as the flow separates.
  `Out.ForeFootAttack` … `AfterHeadFlow` are each group's strips', negative
  and `FlowAback` aback; `Out.Sail` on a ship is the after yards' lower
  sails': aback, lifting below the attack of a quarter of the greatest
  lift (brace up), stalled past 1.75 times the attack of the greatest lift
  with the yards not square (square them), or drawing.

- **The downwind sail**, a gennaker tacked on the centreline at a
  bowsprit's end (`downwindTack`, `downwindTackHeight`), two strips about
  its tack as the headsails are, its clew a body (`State.Kite`,
  `KiteRate`) swinging free to its own sheet's limit (`KiteLimit`), the one
  sheet trimming it in the same share as the main over its own travel
  (`downwindIn` … `downwindOut`). It is never flattened. `State.Hoist`,
  from 0 in its bag to 1 set, scales its area; while it is set its area
  joins the whole rig's induced drag. `Out.KiteFootAttack`,
  `KiteHeadAttack`, `KiteFootFlow`, `KiteHeadFlow` and `KiteTwist` are its
  strips'; while it is more than half set, `Out.Sail` is its word
  (`kiteState`), on a run stalled only past 130° of attack, where it
  stands across the wind at its fastest.

**The crew and the gennaker.** No control sets it: the crew does, a rule
in the physics as a ship's braces are. They set it (`State.HoistTarget`
1) as the boat bears away with the mean wind `setAngle` or more off her
bow, and take it in (0) as she comes up forward of `dropAngle`; between
the two they carry on, so a steady heading through the wind's shifts
leaves it as it is. They keep it in while the reef ordered keeps none of
it (`downwindReefs`, 1 set or 0 kept in, a level each: the skiff's
"Gennaker in" is its first reef, its main full), and take it in when the
sailor is out of the boat. The hoist follows at `hoistTime` up and
`dropTime` down. In a gybe, once the wind is 10° over the side its clew
is on, they take the clew round through aft to the new side, at 70° a
second.

**The braces.** On a boat with square sails the sheet, 0 … 1, is the
braces: the yards' angle off the centreline is `braceSharp` (braced up
sharp, where they meet the lee shrouds) + sheet × (90° − `braceSharp`),
square at 1. The same sheet still sets the mizzen's boom and the
headsails' clew as on the other boats: the crew trims them to the braces.
`State.Yards` and `State.ForeYards` are the after and fore yards' angle
off the centreline, signed by the side they are braced for: positive braced
for the wind over port, the port yardarm forward. To change sides they
swing through square, where either sign is the same yards; 0 is never
braced, and such yards are braced at once for the side the wind fills.

**The crew's rule.** The crew is a rule in the physics, as the dinghy's
sailor's hiking is: it braces each group of yards for the side the wind
fills, swinging them at `braceRate`, the travel from sharp up on one side
to sharp up on the other in `braceTime`, and hauls them round in a turn as
a ship's crew does (Willis 2003). In a tack, as her head comes within
`hauls` of the wind and turns on through it, the after yards swing to the
new side, "mainsail haul", and stay there as she turns on past head to
wind; the fore yards stay, aback, and push her head round, until the wind
is `letGo` on the new bow, "let go and haul". From the time she comes up
within `hauls` and `letGo` of the wind until the fore yards come round, the
crew lets the headsails' sheets fly, so that they never hold her head off
the wind. A ship that stops short falls back, and the after yards come
back to her old side. Wearing, both groups keep their side until the wind
is `letGo` on the new quarter. Each rule keeps its side within its margin,
so a yawing ship never braces back and forth. A tack the autopilot orders
without way enough (`steerage`) stalls by its stall rule, "Tack stalled",
and she pays off on her old tack.

**The reef.** `Control.Reef` is a target, 0 (full sail), 1 or 2; `State.Reef`
follows it continuously at `reefTime` seconds a level while the sailor is
sailing, so prediction replays it. Each group's `reefs [3]` is the share of
its luff kept at each level: its area goes as the share's square, its strips'
heights above the boom, or the tack, with it (ORC's `rfm`). `Out.ReefShare`
is the main's share. The Jolly boat reefs as the ILCA 6 and 4 rigs, 0.903
and 0.816 (a licence: an ILCA changes its rig ashore); the keelboat's main
takes two slab reefs, 0.85 and 0.70, and its jib none. The tall ship's
first reef takes her topgallants in and her second reefs her topsails twice
and takes her spritsail in (Beaufort's man-of-war scale at forces 6 and 7):
her square sails' shares 0.91 and 0.83, her headsails' 1 and 0.79; her
mizzen is not reefed, and her crew takes a level in 120 s. The skiff's
first reef shortens nothing and keeps her gennaker in, "Gennaker in"; her
second slab reefs her main to 0.80 of its luff (a licence: a 29er has no
reefs). The autopilot never reefs.

**The fixed keel.** A boat with `fixed` 1 has a fin keel where the Jolly
boat has its daggerboard: the ground never pushes it up, its tip meets the
bottom and drags there (`ground.go`), and the boat stops where the water is
its draught (`physics.Draught`: the hull's and the keel's). Its ballast is
in its centre of gravity and its righting lever. A boat pushed off the
ground is put in water its draught and a metre deep, or the ground's
`pushDepth`, whichever is deeper (`physics.PushDepth`). A boat whose
`fallOutHeel` is 180° never loses its sailor: a knockdown leaves the helm
and sheet live, and the sails in the water and the keel bring her back.

**A long hull's turning.** `yawDamping` is a hull's resistance to turning
by the water flowing across it as it turns, its moment against the rate of
turn times the rate's size, ½ρ C_D T L⁴/32 for a hull of draught T and
length L. A dinghy's and a keelboat's are 0: their board or keel and rudder
damp their turning. The tall ship's keel is one foil at one place, which
gives her almost none, and without it a tack's turn carried her on round
with no way to stop it.

**Two hulls.** A catamaran is one rigid body with one heel, whose values
are her two hulls' (the catalog's `hulls` group; a monohull's spacing is 0,
her counts 1 and her flying drag 1, and she steps exactly as she did before
the group was added). `hullSpacing` is between the hulls' centrelines.
`rudderCount` and `boardCount` are 2: a rudder and a lateral plane on each
hull, each the one foil's lift and drag. Her windward hull leaves the water
from `liftHeel` and is clear 5° later: its rudder and lateral plane go with
it, the count falling from 2 to 1, and the drag area falls to `flyingDrag`
of itself. `Out.HullFlying` is 1 while it is more than half clear. Her
righting lever, which peaks within a few degrees of upright as the weight
goes onto the lee hull, is read at a finer step, `rightingLeverStep` (10°
for every monohull, from 0° to 180°; 5° for the beach cat and the
catamaran, from 0° to 90°, held beyond: the beach cat's mast and sails
float, and the catamaran's lever is held at a tenth of its greatest past
its fall, so that she never turns over). Her hulls' lateral planes
are a fixed keel's (`fixed` 1), the asymmetric hulls' deep run below the
canoe body. The outline the contacts use ends in a flat bow, its last
value the bows' half-spread, a corner each side (`outline.go`). Nothing in
the physics reads a kind's name: the cruising catamaran takes the same
values, her one sailor on her centreline (`hikeReach` and `leeReach` 0) at
her helm's height, where the drawing stands the helm at her wheel off it.

**Two rudders on one hull.** A monohull may carry two rudders either side
of her centreline (`rudderCount` 2, `rudderSpread` each stock's distance
out; every other monohull's spread is 0 and her count 1). Each is the one
rudder foil's lift and drag, acting at the centreline's rudder position
(their small roll moment is left out). Heeled, the windward blade comes out
of the water: its root at `rudderLiftHeel` and its tip at
`rudderClearHeel` (both from the model, in still water), its share of the
steering falling smoothly from 1 to 0 between them; the lee blade stays in
to the boat's `foilDryHeel`. A boat of two hulls keeps her own rule: her
rudders go with her hulls, and her spread and heels are 0.

**Pitch from the rig.** On a boat whose rig pitches her (the catalog's
`pitch` group, `rigPitch` 1; every other boat's 0, its pitch the waves'
alone) the sails' drive, from their centre of effort above the centre of
gravity, and the hull's resistance, below it, pitch her bow down against
her waterplane's spring to the water's surface (`pitch.go`). Her sailor
steps aft as the hike moves them across, toward the place whose weight
balances that moment, up to `aftReach` (`State.SailorAft`). Past
`bowBuryPitch` off the surface (sooner with the windward hull clear, as the
lee hull settles) her bows bury: the spring's slope falls to
`bowBuryRestoring` of itself and the drag area grows by `bowBuryDrag` of
itself a degree past it (`Out.BowsBurying`). Past `pitchpoleAngle` the
sailor is thrown off over the bows, into the water as in a capsize, and
swims back. `Out.Trim` is the pitch off the effective wave; it goes on the
wire for others to add to the pitch they float her at.

### The Jolly boat's numbers

The Jolly boat is an ILCA 7 (formerly the Laser, full rig) with an 80 kg,
1.83 m sailor. Each value in `shared/catalog/boats.yaml` says where it comes
from:

- **Measured or published:** hull form and the upright resistance of a towed
  Laser (Day and Nixon 2014); masses, centre of gravity, windage, the
  sailor's reach (Day 2017); rig dimensions (ILCA class); the board's carry-over
  and loss of lift with heel (Keuning and Verwerft 2009); induced and
  quadratic drag (ORC VPP 2023).
- **Fitted:** the sail's greatest lift, stall, drag and separated-flow table,
  and its eased twist, to ORC's low-lift mainsail (`tools/polar -sail`).
- **Estimates, tuned against the reference data:** the board's position and
  the rudder's downwash (weather helm), the flattening (VMG above 9 knots),
  the backed head (where an accidental gybe comes), the sailor's roll-rate
  gain (no death roll running in 22 knots with the boat sailed well), the
  swim and climb times (righting in 15 to 45 s).
- **Estimates, left as argued:** the righting lever beyond the data, added
  masses and inertias, the rudder's size, the sail on the water.

### The keelboat's numbers

The keelboat is a J/22, a fractionally rigged day-sailing keelboat of 1983,
sailed by one 80 kg sailor under main and jib, with no spinnaker, after its
ORC International One Design certificate (2021). Each value in
`shared/catalog/boats.yaml` says where it comes from:

- **Published (the certificate):** length, beam and draft; the displacement,
  857 kg, to which the game adds its sailor's 80 kg; the main's and jib's
  areas, 13.76 and 9.49 m²; the rig's P, E and J; the righting moment at 1°,
  15.9 kg·m, and the limit of positive stability, 105°; the freeboards; the
  rated speeds `tools/polar -check` holds it to. ORC's VPP (2023): induced
  and quadratic drag, flattening to its floor of 0.6, the reef.
- **Fitted:** the main to ORC's low-lift mainsail, as the Jolly boat's (the
  same coefficients, its eased twist its own), and the jib to ORC's
  low-lift jib from 27° to 100° of apparent wind (`tools/polar -sail`),
  with its clew stopped at the rail.
- **Estimates, tuned against the certificate:** the keel's position and its
  downwash at the rudder (weather helm), the flattening (the beat VMG), the
  hull's drag area (the reaches above 12 knots), the autopilot's gain and
  damping (its holding in a stormy spell), the start sheet (`-start`).
- **Estimated from a simple hull:** the righting lever, from sections on
  the plan at the sheer and the certificate's freeboards, a canoe body, the
  cuddy, the fin and its lead, heeled in still water, its centre of gravity
  set for the certificate's moment at 1° and its sections' fullness for the
  limit of positive stability; then the sailor seated on the centreline.
  Its greatest lever is 0.41 m from 40° to 60°.
- **Estimates, left as argued:** added masses and inertias, the waterplane,
  the rudder's size, the jib's clew as a body, the reefs' shares and time.

`reference.json`'s notes give each value's change and its reason.

### The tall ship's numbers

The tall ship is the HM Bark Endeavour replica (1994), after the collier
bark of 1768, under her plain sail: courses, topsails and topgallants on
the fore and main, a mizzen topsail and the mizzen on its gaff and boom,
the jib, fore topmast staysail and spritsail. She is steered from a wheel
by one sailor standing on her quarterdeck, and her crew is the rule above.
No stability booklet or polar of hers is published. Each value in
`shared/catalog/boats.yaml` says where it comes from:

- **Published:** her length on deck, 33.3 m, beam 9.28 m, draught 3.4 m,
  displacement 550 t and the area of her plain sail (Australian National
  Maritime Museum).
- **Fitted:** her square sails' lift and drag, the wind tunnel's foremast
  of six (`tools/polar -sail`), and their centre of pressure near the mast.
  Her mizzen and headsails keep the main's and the jib's coefficients as
  the other boats fit them.
- **Estimates from her sail plan and lines:** her groups' areas and
  centres (the fore 275 m² on the foremast, 11.4 m ahead of her centre of
  gravity; the after 435 m² centred 0.7 m aft of it; the mizzen 80 m² on
  its boom 9.6 m aft; the headsails 120 m² tacked 21 m ahead), their
  heights, the hull's outline, waterplane and masses.
- **Estimates, tuned against her references and the seamanship of square
  rig** (`tools/polar`): how sharp her yards brace (42°, so that her best
  VMG is 65° off the wind), her lateral plane (the keel and deadwood the
  foil below a 0.8 m body, its centre a metre aft of her centre of gravity,
  its carry-over and the Munk moment, for her leeway and her balance), her
  rudder's flow, the hull's drag past 7.5 knots (her passages' speeds), her
  resistance to turning, her crew's brace time, and her autopilot's gain,
  damping, gybe helm, steerage and tack by the lee (her tacks and wears).
- **Estimates, left as argued:** her righting lever, a metacentric height
  of 1.2 m, the greatest lever 0.68 m at 50° and a range of 110°, past the
  90° large sailing vessels are held to, so that a squall that lays her on
  her beam ends never leaves her there; her inertias, the reefs' shares and
  time.

She carries about 4° of lee helm close-hauled and none reaching: every
balance that gave her weather helm close-hauled left her, slow and sliding
sideways after a tack or a wear, rounding up into the wind until she
tacked back.

### The skiff's numbers

The skiff is a 29er, the two-person trapeze skiff of 1998, with its racks,
a fully battened main, a self-tacking jib and a gennaker on a bowsprit,
sailed by one 80 kg sailor who helms from the trapeze. No polar, tank test
or VPP of a 29er is published. Each value in `shared/catalog/boats.yaml`
says where it comes from:

- **Published:** its length, 4.45 m, and beam over the racks, 1.77 m; the
  hull's least weight, 74 kg (class rule C.7.5(a)), to which the game adds
  20 kg of rig and foils and its sailor's 80 kg; 12.5 m² upwind and a
  16.83 m² gennaker (the class and its builder); the main's foot, 2.1 m.
- **Measured on the nearest hull:** its resistance, the Musto Skiff's at
  167.5 kg (Day, Cameron and Dai 2019) to 8 knots, falling past the hump
  to an estimated planing value held to 18 knots, its table every three
  quarters of a knot.
- **Fitted:** the main and jib as the keelboat's; the gennaker to ORC's
  asymmetric spinnaker tacked on the centreline (Table 5.7) from 41° to
  180° of apparent wind (`tools/polar -sail`).
- **Estimates:** the split of the upwind area (main 9.0, jib 3.5 m²), the
  rig's heights, the gennaker's luff and foot, the foils, the righting
  lever, the inertias; the sailor's reach on the wire, 1.84 m (Day's bound
  beyond the rack's edge), moving at 0.8 m/s with a lag of 0.6 s, so that
  the wind dying at once under her sailor on the wire takes her over to
  windward; the crew's angles, setting the gennaker at 105° and taking it
  in at 90°, inside the band where it pays (tools/polar's report: from 90°
  in 6 knots to 115° in 20, as the 470's spinnaker does, Masuyama and
  Ogihara 2020); her hoist and drop times, 5 and 6 s.

She is checked as raced (`reference.json`): `tools/polar` sails her with
the 29er's crew of two in place of her sailor (130 kg, their centre of
mass 1.55 m to windward) round a course of four equal legs, a beat, a beam
reach, a broad reach at 135° and a run, each at its best, against the
Jolly boat's own time, and holds the time at most the ratio of their 2026
Portsmouth Numbers, 900 and 1103, and 8% (0.88). Sailed at its best in
flat water she goes round in 0.61 to 0.73 of the Jolly boat's time: the
yardstick, a club fleet's average over its races, holds no closer, and
the check holds only that she is never slower than it. Printed beside it,
not checked: the course sailed by her one sailor; her speeds in 8 m/s of
wind beside the 470's measured ones; where her gennaker pays in each wind;
her best downwind angle. Weather helm is light, as the Jolly boat's.

### The beach cat's numbers

The beach cat is a Hobie 16, the beach catamaran of 1969: two asymmetric
hulls 2 m apart with no boards, two beams and a trampoline, a fully
battened main on a rotating mast, a jib on a bridled forestay, two kick-up
rudders on a crossbar and two trapezes a side, sailed by one 80 kg sailor
who helms from the windward hull and from the wire. No VPP or tank test of
a beach catamaran is published. Each value in `shared/catalog/boats.yaml`
says where it comes from:

- **Published:** her length, 5.04 m, and beam, 2.41 m; her sailing
  weight, 145 kg (Hobie; SCHRS weighs 145.15 kg), to which the game adds
  its sailor's 80 kg; her main's and jib's areas, 13.77 and 5.12 m²; her
  waterline, 4.72 m, and her main's luff, 7.375 m (SCHRS); her hulls 2 m
  apart (Hobie Cat Europe).
- **Fitted:** the main and jib as the keelboat's, held to ORC's by
  `tools/polar -sail`.
- **Estimates:** the hulls' resistance (ITTC 1957's friction on both
  hulls' wetted area and a slender hull's small wave-making hump near a
  Froude number of 0.45), her righting lever (from two hulls 2 m apart,
  rising to its greatest as the windward hull lifts and falling to nothing
  near 58°), the hulls' lateral planes and their carry-over, the rudders,
  the flying drag (0.85), the sailor's reach on the wire, 2.16 m, and to
  leeward, 1.0 m, her fall-out heel (75°: she is past her vanishing angle
  as the sailor comes off the wire), the righting reach on the line, her
  reefs (a licence: two take her to the Easy rig's 10.50 and 3.70 m²), and
  her pitch from the rig (the bows bury at 5° off the surface, the
  pitchpole at 25°, her sailor stepping 0.8 m aft).

She is checked as raced, as the skiff is (`reference.json`): her crew of
two, 130 kg on the wire 2.16 m out, round the course against the Jolly
boat's time, held at most to the yardstick, the Hobie 16's SCHRS rating,
1.227, times the RYA's 678 (the RYA's 2026 list rates a catamaran it does
not list so: PN 832, against the ILCA 7's 1103, 0.754), and 8%; at most
the Hobie Hotline's polar at 10 knots (60°, 90°, 120° and 135°), which its
author called optimistic; her best upwind angle 45° ±5° at 10 and 15
knots, Hobie's own words. SCHRS's formula is the property of SCHRS: only
its published ratings are used. Sailed alone, as players sail her, she
makes at least 12 knots on a beam reach at her best in some wind from 10
to 16 knots, at any reef (`atLeast`). Printed beside them, not checked:
the course sailed alone, against SCHRS's rating worked for one sailor
(PN 804, unpublished) and against the Easy rig's (PN 904) at each reef;
the wind in which her windward hull clears, close-hauled and on a beam
reach; her best downwind angle in each wind; and the wind and angle in
which she first pitchpoles with the sheet held where it sails her fastest
in 16 knots.

Her behaviour tests (`beachcat_test.go`): close-hauled with the sheet
hauled in, the windward hull stays down in 6 knots and is clear in 20; on
a beam reach in 14 knots she is fastest with it just clear, over 12 knots;
luffed in a 24-knot gust hauled in she capsizes onto her side, and let fly
she comes down; on her side she stays there, her mast floating, until her
sailor rights her from the lower hull; she tacks from full speed in 12
knots; borne away in a 30-knot gust from 20 knots on a broad reach with
the sheet held she pitchpoles, and let fly, at two reefs or borne away to
a run she does not, nor in a 12-knot breeze's gusts nor close-hauled; her
sailor stands further aft as the wind rises. The pilot's fixed-sheet tests
sail her stormy spells at her last reef, and her beam reach in the trade
spells only: with her sheet fixed, the gusts of an unsettled spell take
her over there.

### The yacht's numbers

The yacht is a Jeanneau Sun Odyssey 410 of 2018, a cruising sloop of 12 m
with a deep fin keel and bulb, two spade rudders and two wheels, a
fractional rig with two pairs of spreaders and a backstay, the classic main
and a furling genoa, sailed by one 80 kg sailor at the windward wheel, with
no engine and no propeller. Each value in `shared/catalog/boats.yaml` says
where it comes from:

- **Published:** her length, 11.985 m (ORC), beam, 3.99 m, waterline,
  11.47 m, draught, 2.14 m, and displacement, 7,784 kg (Jeanneau), to which
  the game adds its sailor's 80 kg; her main's and genoa's areas, 42.8 and
  34.3 m², and P, E and J (Jeanneau); the boom's height above the sheer
  (BAS), I, IG and ISP (ORC); her rated righting moment at 1°, 348.5 kg·m
  (KANALOA's certificate: entered, not measured), and her angle of
  vanishing stability, 122° (ISO 12217, her builder's).
- **Fitted:** the main and genoa to ORC's medium sets for a rig with a
  backstay and no runners (`tools/polar -sail`); the keelboat's
  coefficients hold within 5%.
- **From her model:** the canoe body's draught, waterline beam, waterplane
  and its second moment; the rudders' spread and the heels at which the
  windward one's root and tip leave the water; and her righting lever
  (`tools/lever`): her sections and appendages heeled in still water, her
  centre of gravity set for the rated moment at 1°, which gives her
  vanishing stability at 126°.
- **Estimates:** the hull's resistance (ITTC 1957's friction on her canoe
  body and the keelboat's residuary resistance at the same Froude number,
  their displacement-length ratios near; tuned against her certificate's
  reaching speeds), the keel's place and downwash (weather helm), the
  flattening (her beat in a breeze), her inertias and damping, the reefs
  (two of about 12% of the luff each, the genoa rolled), the wheel's rate
  (1.5 s hard over to hard over), and her autopilot (her tacks).

She is checked against SKY LINA's 2026 ORC Club certificate, the standard
boat at her builder's numbers: upwind and at 52°, 60° and 75° within ±10%
from 6 to 12 knots; above 12 knots at most the certificate, whose crew of
780 kg sits out; from 90° aft at most the certificate, rated under an
asymmetric spinnaker she has not; and sailed as players sail her, at least
7.6 knots on a beam reach at her best in some wind from 12 to 16 knots.
Printed beside them, not checked: her sister the Oceanis 40.1 under main
and jib alone from 90° aft, three other 410s' certificates at 52° in 12
knots, and her certificate's beat angles. The certificates rate a folding
propeller, about 1% of her resistance: she has none.

Her behaviour tests (`yacht_test.go`): close-hauled at her fastest sheet in
12 knots she heels 8° to 20°; held at a fixed helm in a 35-knot gust with
her sheet held she heels past 30° and rounds up, and let fly comes back;
her autopilot tacks her from full speed in 6, 12 and 18 knots; heeled, her
windward rudder's root and then its tip leave the water, and past that her
lee rudder alone still turns her. Knocked down, she comes back
(`TestKnockdownRecovers`). Her reef wind in the handbook is high: heel
costs this model's hull little, and she stands up to her full sail in a
breeze her crew would reef in.

### The catamaran's numbers

The catamaran is a Lagoon 42 of 2016, a cruising catamaran of 12.8 m: two
hulls 5.6 m apart joined by a bridgedeck that carries a saloon and an aft
cockpit under a hard roof, a fixed mini keel and a suspended rudder under
each hull, one wheel at a raised helm station to port, a fractional sloop
with one level of spreaders and no backstay, a fully battened main on a
long boom and a self-tacking jib, sailed by one 80 kg sailor at her
wheel, with no engine and no propeller. Each value in
`shared/catalog/boats.yaml` says where it comes from:

- **Published:** her length, 12.80 m, waterline, 12.50 m, beam, 7.70 m,
  and light displacement, 12,242 kg (Lagoon), to which the game adds its
  sailor's 80 kg; I, J, P and E; the keels' draught, 1.25 m; the jib,
  35.2 m², and the main as her ORC multihull certificate MC133 rates it,
  64.64 m² (her builder gives 55); twelve aboard in category A; the
  manual's reef table (full main to 26 knots of apparent wind).
- **Fitted:** the main and jib to ORC's low sets, her rig having no
  backstay (`tools/polar -sail`), the self-tacker's horse as the jib's
  travel.
- **From her model:** her hulls' spacing, both hulls' waterline beam,
  waterplane and its second moment, the canoe bodies' draught, the heel at
  which her windward hull leaves the water, and her righting lever
  (`tools/lever`): her two hulls' sections, the bridgedeck and the saloon
  over it, and her keels and rudders, heeled in still water about a centre
  of gravity estimated from her parts' masses. Its greatest is 2.44 m at
  12.5°, some 30 t·m; ISO 12217-2's Annex G has her reef at 29 knots of
  apparent wind, above her plate's 26. Past its fall her lever is held at
  a tenth of its greatest: a licence, so that she never turns over, as a
  real catamaran held too long in a squall would.
- **Estimates:** the hulls' resistance (ITTC 1957's friction on both
  hulls' 41 m² wetted, with a form factor of 1.3, and a slender hull's
  wave-making by the Froude number, its hump near 0.45, steepened a fifth
  from 0.4 to 0.5 against her certificate's reaching speeds), her windage
  (the saloon's front), the keels' place and carry-over (her balance and
  pointing), the rudders' span, the reefs (two of the main, the jib rolled
  to 75% and 60% of its area), the flattening (her sailor barely flattens
  her main: she is reefed instead), her inertias, damping and autopilot
  (her tacks).

She is checked against MC133, as players sail her, alone: the beat VMG,
the speeds at 52° to 150° and the run VMG within ±10% from 6 to 16
knots, and at least 7.6 knots on a beam reach at her best in some wind
from 12 to 16. Printed beside them, not checked: 20 and 24 knots, two
larger neighbours' certificates (a Leopard 45 and a Lagoon 46), a
measured 6.1 knots at 50° in 11.6, her heel close-hauled, the wind she is
told to reef in, and the apparent wind in which her windward hull lifts
close-hauled at full sail hauled in, held to at least 37 knots (her
plate's 26 over ISO's 70%). The certificate rates two propellers: with
none she is a little faster than it.

Her behaviour tests (`catamaran_test.go`): close-hauled she heels under 5°
in 8 to 16 knots; held in a 40-knot squall at full sail she flies her
windward hull past her lever's greatest and, let fly, comes back; held in
55 knots she is laid past 75° and comes back too; her autopilot tacks her
in 12 and 18 knots, and in 6 knots tacks slowly or stalls and pays off.
Knocked down she comes back (`TestKnockdownRecovers`, laid past her
lever's greatest). Reefed in a gale she heels less but is much slower: she
is reefed for the gusts, not for her speed. The handbook tells her sailor
to reef by the wind (her heel will not warn them), at her plate's 26 knots
of apparent wind, from 20 knots close-hauled.

### `tools/lever`

```sh
go run ./tools/lever -boat yacht          # her lever from her model, and the values for the catalog
go run ./tools/lever -boat yacht -check   # fail unless the catalog's centre of gravity and lever are the model's
go run ./tools/lever -boat catamaran      # two hulls: and her hull's lift, her greatest lever's heel, Annex G's reef wind
```

A boat's model may carry its sections and appendages in its hull node's
`lever` data (its build script writes them): every few tenths of a metre,
the starboard half of the watertight body, from the keel round the
planking to the sheer, across the deck, over the coachroof or down into
the open cockpit to its sole, and its appendages (keel, bulb, rudders) as
small volumes. The tool floats the boat alone (the catalog's displacement
less its sailor) at each heel, sinking until it displaces its weight, and
gives the lever of its centre of buoyancy about its centre of gravity. The
centre of gravity is set for the righting moment at 1° its reference data
give (`reference.json`'s `stability`), and its angle of vanishing stability
held to theirs within their tolerance; the boat alone must float within
1 cm of her drawn waterline. Then the sailor is put aboard on the
centreline (standing at the `sailor` node if she is steered by a wheel,
else seated there), and the whole boat's lever, every `rightingLeverStep`,
and centre of gravity are what the catalog holds; a test holds them to the
model, its 19 values at the catalog's step. Its test holds a wall-sided
box's lever to the formula's, and two boxes' to the formula of the lee
one carrying the boat.

A boat of two hulls' sections run from the centreline along her
bridgedeck's underside to the inner side of her starboard hull, round it
and back over her deck and saloon, or, where the hulls stand apart, out
along the deck's height to the hull and back (no area). Where no righting
moment is published, the reference gives the boat alone's centre of
gravity itself (`centreOfGravity`, an estimate). The reference may also
hold the heel of her greatest lever within a range (`peak`), ISO 12217-2
Annex G's wind at which she must reef to at least her builder's plate's
(`reefWind`: G.2 to G.4, from her model's spacing, waterline beams and
profiles and the catalog's sails), and her lever past its fall at a share
of its greatest (`hold`). The tool gives the heel at which her windward
hull is clear of the water, whole boat aboard; the catalog's `liftHeel` is
5° before it.

### `tools/polar`

```sh
go run ./tools/polar               # every boat's polar at 6 to 20 knots: a table, and .dev/polar/<boat>.json and .svg
go run ./tools/polar -check        # against internal/physics/testdata/reference.json; fails outside its tolerances,
                                   # unless the sail says drawing at its fastest sheet, or unless the
                                   # machine sailors' handbook's trim tables and reefing advice are the polar's
go run ./tools/polar -handbook     # writes those tables and the reefing advice into internal/agentapi/handbook/trim.md
go run ./tools/polar -sail         # each boat's trimmed sails against ORC's mainsail and jib
go run ./tools/polar -manoeuvres   # tacks and gybes at 6, 12 and 18 knots, and where an accidental gybe comes
go run ./tools/polar -start        # starts from rest by the sheet, beside the catalog's start sheet
go run ./tools/polar -sea 12       # the polar in 12 knots and the sea it raises over open water, beside flat water
```

Every mode sails every boat of the catalog, or `-boat` one of them by its
id (but `-handbook`, which writes every boat's). The tool steers with a heading-hold of its own, tries the sheet from hauled
in to let fly at every true wind angle, and measures each point after 60 s
of sailing; a boat whose sailor stays aboard counts as capsized past 75° of
heel. A boat slow to answer her helm and her sails, one whose hull's drag
takes more than two minutes to change her speed at 1.5 m/s, the tall ship,
is sailed as she answers: the helmsman meets her turn as far ahead as her
wheel takes and learns the standing helm she needs; each sail begins at 30%
of the wind's speed, no faster than a Froude number of 0.19, and settles
for as long as her hull takes to change her speed there, two to eight
minutes; her braces are searched every fifth of their travel, then about
the best. A ship counts as not sailing a point where her square sails are
aback or lifting, where she is out of hand, her helm held past half its
travel, or where she goes more sideways than ahead; her VMG is what she
makes good over the ground, her leeway in it, and her boom column is her
yards' angle. Its winds are given at each boat's reference height, its entry's
`height` in `reference.json`: the Jolly boat's 3 m, its sail's, where the
reference data's wind was measured, the table showing the 10 m wind beside
them; the keelboat's 10 m, where its certificate rates it, the game's own.
Its columns:
speed and VMG in knots; heel, positive to leeward; rudder, positive for
weather helm; leeway; boom; the foot's angle of attack; how far out the
sailor is; the flattening; the best sheet. In the chart, filled points are
measurements and hollow ones upper bounds.

`-sail` trims each sail for the most drive within its sheet's travel and
compares it with its source: the main with ORC's low-lift mainsail (Table
5.1), held from 28° to 180° of apparent wind and its side force at 28° and
60°; the headsails with ORC's low-lift jib (Table 5.4), held from 27° to
100° and their side force at 27°, 50° and 60°. A reference whose `rig` has
a backstay (and no runners) is held to ORC's medium sets instead, blended
from the low and high by the rig's fractionality, IG over ISP (ORC VPP
2023, eqs. 5.5, 5.6 and 5.9); a downwind sail with ORC's
asymmetric spinnaker tacked on the centreline (Table 5.7), set, its area
in the rig's induced drag, held from 41° to 180° on its drive alone. From 150° aft ORC's jib
stands across the wind as if poled out; a jib sheeted to the rail stands
behind the main, and is not held there. A ship's square sails, held by
their yards at each angle of attack, are compared with the wind tunnel's
foremast of six (Tadano and others 1991, Figure 9) from 5° to 90°, within
5% of its whole force there. Her mizzen and headsails are shown against
ORC's but not held: in her rig, whose induced drag is three times a
sloop's, the trim that drives her best near the wind is not ORC's.

A reference may name a `crew` to sail its points with in place of the
catalog's sailor, and a `course` point the time round a course of a beat,
a beam reach, a broad reach and a run over another boat's (`against`). A
point is held `atMost` or `atLeast` its value and tolerance, or within
them; `alone` sails it with the catalog's sailor in place of the crew;
`winds` makes it the boat's best in any of them at any reef; `reef` sails
a course reefed; `report` prints it beside its value and never fails. For
a boat of two hulls or a rig that pitches her `-check` also prints the
wind in which her windward hull clears, her best downwind angle and where
she first pitchpoles.
For a boat with a downwind sail `-check` also prints, without failing, the
course sailed by its own sailor, where its downwind sail pays in each wind
and its best downwind angle. For a boat of two hulls whose sailor never
falls in (a cruising catamaran) it prints her heel close-hauled, and sails
her close-hauled at full sail with the sheet hauled in, in a wind rising a
knot at a time, for the apparent wind in which her windward hull lifts,
which the reference's `stability.liftWind` holds to a least.

`-handbook` writes each boat's table of the fastest boom, at 6, 12 and 20
knots 10 m up, under a line naming the boat, and when to reef: the least
wind in which the boat heels past its trim at full sail, the wind in which,
close-hauled, its fastest sheet is no longer hauled in hard (eased more than
2.5°), since hauled in it heels further than its sailor can hold. A ship's
table is of her braces, the yards' angle off the centreline from braced up
sharp to 90°, square (an AI app's `boom` on a ship), "aback" where she
cannot sail; her yards stay braced up sharp close-hauled in any wind, and
she reefs from the wind in which, close-hauled at full sail, she heels past
10°, where her crew takes her topgallants in (Beaufort's force 6). Under the
table of a boat with a downwind sail it writes where her crew sets it and
takes it in, and the wind from which it no longer pays where they set it.
It prints how each boat sails close-hauled with no reef, one and two in
that wind and above. A boat of two hulls whose sailor never falls in
barely heels, and her fastest sheet eases long before she is pressed: she
reefs from the least wind in which, close-hauled at full sail at her
fastest sheet, the apparent wind reaches her builder's plate's
(`stability.reefWind`), and her paragraph tells her sailor to reef by the
wind, not by her heel.

`-manoeuvres` tacks from close-hauled, 45° or the boat's own angle if she
cannot sail so close, and gybes from 150°; for a ship it then sails her own
autopilot and crew in 12 knots, braced up sharp: her tack from her full
speed, which must come round; her tack from 2.5 knots, which must stall and
leave her on her old tack; and her wear, which must stay within four of
her lengths of where it began, as the best ships wore (Willis 2003). It
fails if any does not.

`-sea` sails each angle for two minutes in the sea the wind raises, with the
sheet that sails it fastest among those that keep the boat upright, and
prints the mean speed with its 10th and 90th percentiles, the VMG, and the
greatest heel, heave and pitch, beside the flat-water speed. Nothing is
checked: no published polar of these boats in known waves exists to check
against. Off the wind a dinghy surfs and gains; to windward it loses a
little.

The reference data (`reference.json`) holds each point with its source,
as a speed at an angle, the best upwind or downwind VMG, the angle of the
best upwind VMG (`upwindAngle`) or the leeway there (`upwindLeeway`). The
Jolly boat's: Day's VPP for upwind and downwind VMG (±5% and ±10%), Binns,
Bethwaite and Saunders's measured close-hauled and beam-reach speeds (±10%),
and their broad-reach and run speeds as upper bounds. The keelboat's, from
the J/22's certificate: the beat VMG and the speeds at 52°, 60° and 75°
within ±10% from 6 to 12 knots; above 12 knots at most the rating upwind,
since one 80 kg sailor carries less righting moment than the rated crew of
up to 275 kg; and from 90° aft at most the rating at every wind, since the
rating sets a spinnaker there, which the game's keelboat has not. The tall
ship's, from the seamanship of square rig and her passages: her best VMG
65° to 70° off the wind in 10, 15 and 20 knots, as the best ships sailed six
points (Willis 2003; replicas 60° to 65°, Whitewright 2011), and her leeway
there 6° to 12°; 7 to 8 knots with the wind on the quarter in 15 and 18
knots, her long passages; at most 9 knots off the wind in 20 knots of flat
water.

### Recalibrating

When a parameter changes, or better data arrive:

1. Fit the sails first: `go run ./tools/polar -sail` must hold each sail
   within 5% of its source where it is held. Change only the coefficients
   (`maxLift`, `stallAngle`, `stallWidth`, `sailDrag`, `normalForce` and
   their `headsail` twins), the twists (`twistEased`, `headsailTwist`,
   `headsailTwistEased`) and the jib's sheet travel.
2. The board's position and the downwash, for weather helm upwind
   (`go run ./tools/polar`, the rudder column).
3. `headBacked`, for accidental gybes 10° to 25° by the lee
   (`-manoeuvres`).
4. The flattening, against the upwind VMG above 9 knots (`-check`).
5. The drag area above 9 knots, only if the reaches miss by more than 10%.

For a ship: fit the square sails to their tables first, then the braces'
sharpest angle for her pointing, the lateral plane (the keel's place, its
carry-over, the Munk moment) for her leeway and her balance, the drag area
for her passages' speeds, and last her crew's times and her autopilot by
`-manoeuvres` and the behaviour tests (`ship_test.go`): her tack with way,
her stalled tack and her wear.

Never change the Jolly boat's values for another boat, nor the published
ones (dimensions, areas, rig, displacement, draft), nor the geometry the
boat's model is built from. Then run the behaviour tests (`go test ./internal/physics`), rewrite the
golden file, and copy the catalog's new values into that boat's
`scenarios.json` `params` (a test fails until they match). Rewrite the
handbook's tables (`-handbook`), and set the start sheet from `-start`. Note each change and its reason in
`reference.json`'s notes.

### Adding a boat

A kind of boat is data: nothing reads its name or id. Adding one touches:

1. `shared/catalog/boats.yaml`: its entry, appended (the kinds before it
   keep their numbers), every value with its source; its stations, its
   `fleet`, its `art`. A monohull takes the `hulls` and `pitch` groups'
   anchors (`*oneHull`, `*noPitch`). Then `go run ./tools/catalog`, and
   `go run ./tools/catalog -check` by hand (the lint skips it), and
   `go run ./tools/physics` if a record changed.
2. `internal/physics/testdata/scenarios.json`: every boat's `params`, by
   id in the catalog's order, as the catalog has them, and the boat's own
   scenarios. Before the golden file is rewritten, compare every other
   boat's steps with the old code's, field by field: they must not change.
   Then `go test ./internal/physics -run 'Golden|EncounterFile' -update`,
   and check it with `GOARCH=amd64`.
3. `internal/physics/testdata/reference.json`: its references; then
   `tools/polar` `-check`, `-sail`, `-manoeuvres` and `-start` (its start
   sheet), and `-handbook` (`internal/agentapi/handbook/trim.md`; the trim
   page's token limit in `internal/agentapi/tools_test.go`).
4. Its behaviour tests, and the pilot's (`pilot_behaviour_test.go`, which
   says by data what each boat is held to).
5. Its model, `art/boats/<id>/build.ts`, in `client/package.json`'s `art`
   and `art/README.md`, and `tools/catalog/catalog_test.go`'s art fixture;
   held by `model.test.ts` (its rudders by their count and spread, its
   wheels by their data, on the centreline or one off it, its lights by
   their kind, its sternlight at its aftmost structure), `crew.test.ts` (its
   stations on its deck), `hulls.test.ts` (its volume in the sea) and
   `runtime.test.ts` (its sailor clear of its solid). If no righting lever
   is published, its build writes its sections (`lever`) and
   `tools/lever` gives the lever and centre of gravity the catalog holds,
   from the stability `reference.json` gives; the canoe body is drawn so
   that the boat floats on her waterline. A boat of two hulls with a
   bridgedeck says so in her hull's `bridgedeck` (its plan, underside and
   the top of what stands at its after end), which the sea, the stations
   and the sternlight's place read.
6. The fleet: a migration giving every human account one
   (`internal/store/migrations/`, `SUMS` by
   `go test ./internal/store -run AppendOnly -args -update`), and
   `internal/store/fleet_test.go`'s counts.
7. A catalog change changes the catalog's version, which the edge's
   recorded traces carry: `go test -short -run
   'TestTraces|TestFleetTraces|TestOverTheLipOnline' ./internal/edge/edgetest/
   -update`. A new state field also changes `sim.RigSize`,
   `shared/protocol/snapshot.txt`, the snapshot's layout,
   `sim.SnapshotVersion`, the replay's format and the client's
   `snapshot.ts`; then `go run ./tools/protocol`, the replay fixture
   (`go test ./internal/sim -run Fixture -update`) and the sandbox's
   recording (`UPDATE_RECORDING=1 npx vitest run src/sandbox/sandbox.test.ts`).
8. If its people need clips of their own (seats, a rail, crossings no
   other boat has), a stage of hers in the sailors' build (`art/README.md`,
   Sailors in Blender), a file of clips her art names in `sailorClips`
   (never her id: the catalog's check refuses code quoting one), built on
   every look with `go run ./tools/sailors -add`, and held by
   `files.test.ts`.
9. The browser's specs: the mixed fleet's budgets (`fleet.spec.ts`, and a
   test of the kind's likeness of its own), the looks (`boatlook.spec.ts`),
   the layout's heel hold (`layout.spec.ts`; a boat wider than half her
   length is framed as twice her beam long);
   and, if it carries more than one, its people (`crew.spec.ts`, or
   `crew-cruisers.spec.ts` for the yacht and the catamaran, and
   `catcrew.test.ts` for a boat of two hulls, `yachtcrew.test.ts` for a
   cruising yacht). Tests that find a kind by a trait name the trait they
   mean (a keelboat: her crew on her rail and her trimmer sat to windward),
   so a new kind never matches by accident.
10. The machine sailors' aboard page, and the report's words if the boat
    does something new.
11. The chooser's picture (`client/src/account/boats.tsx`) if its form is
    new.
12. Its numbers here.

The sandbox sails it: `?sandbox&boat=<id>`.

### Where the model and the data differ

- **Weather helm is light.** Upwind the boat needs 0.1° of weather helm at
  9 knots, 0.7° at 12 and 1.7° at 15: it grows with heel, as it should, but a
  real dinghy carries 2° to 4°. The rudder, working at the leeway angle at the
  stern, balances the boat close to neutral when it is flat.
- **It heels more than Day's boat at 12 knots**: about 6° to 10° upwind,
  where Day holds 2° to 3°. The towed hull's resistance is upright only, so
  heel costs this model less than it costs a real hull.
- **The sail's side force from a beam reach aft** is not ORC's: there, an
  attached trim and a stalled one give nearly the same drive, and which is
  best decides the side force. Drive matches.
- **The keelboat's jib from a broad reach aft** gives a third to a half of
  the drive ORC's jib gives, which stands across the wind as if poled out.
  With no spinnaker either, she is 3% to 26% slower than her rating from
  90° aft.
- **Heel costs the keelboat's hull nothing**, as the Jolly boat's: in 20
  knots her beat VMG is near the rating's with the full crew sitting out,
  and only the flattening holds it under. Her weather helm is light too,
  within a degree of neutral close-hauled.
- **The keelboat's righting lever** is from a simple hull: matching the
  certificate's moment at 1° and its limit of positive stability puts her
  centre of gravity near the waterline, higher than her lead suggests.
- **The tall ship's lateral plane** is a foil at one place and the Munk
  moment, tuned for her balance and her tacks, not measured; it gives her
  a little lee helm close-hauled where a ship carried a little weather
  helm. Her square sails are a wind tunnel's model foremast; at full scale
  they "stalled at about 25°" and gave more lift and drag (Ohsugi and
  Amemiya 1988).
- **The tall ship's speed past 8 knots** is held down by a steep drag table,
  to her passages' 7 to 8 knots in 15 to 18 knots: in flat water she makes
  at most 8.3 knots in 20 knots, where in a sea she would surf, as she did
  at 13 knots in 2012.
- **The tall ship tacks slowly and nearly stops**: from 4.3 knots in 12
  knots of wind she is within 5° of her new course in about a minute and a
  half, her speed down to a quarter of a knot through the wind, and pays
  off 40° past it before she gathers way.

## Wind and weather

The wind differs from place to place and from second to second: a base wind
that is lighter at the centre and stronger at the rim, slow shifts of its
direction, a field of gusts and lulls carried downwind, fronts that cross
the disk, and weather systems (squalls, showers, storms, fog banks and
patches of light air) that move over it. The physics package computes it
(`weather.go`, `gusts.go`, `systems.go`, `pressure.go`), so the server, the
client's prediction and what is drawn on the water are the same wind. It is
a pure function of the tick, the place and a few records of whole numbers.

Each world has its own **week** of weather, made from its seed with the
world and stored with it, so a restart or a deploy never changes it. The
simulation reads the week's systems into **keyframes** every ten seconds,
and the server and the phone interpolate between the same keyframes; the
week itself never leaves the server.

### Spells and the week

A **spell** is a stretch of time with one base wind, its shifts, its gust
field and its pressure's level (`physics.Spell`, whole numbers all: speeds
in steps of 0.01 m/s, directions in 65536ths of a turn, times in ticks,
pressures in hundredths of a hPa). A **regime** is a kind of spell, in the
catalog's `weather.regimes`: the ranges a spell's numbers are drawn from,
how long a spell of it lasts, and what follows it.

| Regime | Wind at mid-disk | Gust factor | Shifts | Spell | Pressure | Gives way to | Share of the time |
|--------|------------------|-------------|--------|-------|----------|--------------|-------------------|
| `settled` | 3–9 knots | 1.2 | ±5°, 6–10 minutes | 3–8 h | 1020–1030 hPa | trade | 25% |
| `trade` | 10–16 knots | 1.3 | ±8°, 5–8 minutes | 4–10 h | 1012–1020 hPa | settled 0.7, unsettled 0.3 | 40% |
| `unsettled` | 12–20 knots | 1.45 | ±12°, 4–7 minutes | 2–6 h | 1000–1012 hPa | trade 0.31, stormy 0.69 | 25% |
| `stormy` | 16–24 knots | 1.5 | ±12°, 4–7 minutes | 2–4 h | 990–1005 hPa | unsettled | 10% |

The transition table is fitted to the shares: its long-run shares are 23,
42, 23 and 12 in a hundred (`tools/catalog` checks each row adds up to 1
and the long-run shares are within three points of the catalog's).

`weather.Generate` (`internal/weather/week.go`, server only) makes a
world's week from its seed, its epoch and its end, through a PCG stream of
its own (the terrain's streams never share it): a chain of spells from the
table, each spell's length drawn in its regime's range, covering the world
and a day beyond its end. It is drawn again (the stream goes on) until it
passes `weather.week`'s checks: the first two hours settled or trade with
no front on the disk, the last two hours one trade spell with no front on
the disk (the closing race's), a settled or trade spell of six hours or
more, and, for a world of three days or more, each regime's share within
five points of the catalog's. About one chain in thirty-six passes; a week
takes 2–6 ms. After a thousand draws the best drawn is kept and the log
says so. Each spell's numbers are drawn from its regime by
`physics.DrawSpell`, and its direction walks from the last's: a veer of
40–90° as a front passes, a swing of up to 30° either way at another
change.

A frame holds the **spells in play** (`bus.Frame.Spells`, four at most):
the one in effect, the one before it until ten seconds after their change
has ended, or a front's line has left the disk, and the next from ten
seconds before its change begins. They are not in the checkpoint: a world
that is loaded computes them again.

### Fronts

Every change into or out of a frontal regime (`unsettled`, `stormy`) is a
**front**: a straight line across the disk, lying in a trough
(`weather.front`). Its spell carries it (`Spell.Front`, `Toward`,
`Trough`): the line enters the disk's reach at the spell's `Begin`, moves
toward where the new spell's wind blows (±15°) at 4–8 knots, crosses the
centre at the change and leaves at `Begin + Change`. Ahead of the line the
old spell blows, behind it the new, blended within 0.12 NM of it. The
trough deepens toward the line as e^(−s / 1.1 NM), tapering to nothing 3.3
NM ahead, and fills within 0.35 NM behind; its wind is the trough's slope
turned 70° clockwise, 7 knots at its steepest, weakened toward the centre
as a squall's. So the wind backs and freshens ahead of the line and veers
sharply at it, with gusts stronger for a mile behind, as a cold front
passes. A change from a regime of no front (`settled`, `trade`) into a
frontal one comes as a **warm front** (`Spell.Warm`): its rain and low
cloud lie in a band ahead of its line (`clouds.frontWarm`, 5 mm an hour
0.6 NM ahead), the wind veers 20–40° spell to spell as it passes
(`week.warmVeer`) and the gusts do not surge behind it; every other front
is a cold front, its rain behind its line, veering 40–90°. One front is on
the disk at a time: a front is made faster, or the
spell before it longer, until it enters after the last has left. A change
with no front is a ten-minute blend everywhere at once.

### Weather systems

The kinds are in the catalog's `weather.systems`. Each is a pressure shape
that moves with it, and its wind blows toward lower pressure turned
clockwise by its kind's angle, as the northern hemisphere's winds are:

| Kind | Shape | Turned | Size (radius) | Moves | Lasts | Its wind at full strength | Pressure |
|------|-------|--------|---------------|-------|-------|---------------------------|----------|
| `squall` | a dome, steeper ahead | 10° | 0.3–0.6 NM | 0.6–0.9 of the wind | 20–50 min | adds 12–18 knots at its gust front | 2–4 hPa |
| `shower` | a dome | 10° | 0.15–0.35 NM | with the wind | 10–25 min | adds 4–8 knots | 1 hPa |
| `storm` | a low: a core and a broad shallow low | 70° | 1.5–2.5 NM | 3–6 knots round the outer waters | 1–3 h | adds 18–26 knots in its ring | 10–20 hPa |
| `depression` (a low) | a low, at half a storm's strength | 70° | 1.2–2 NM | 3–6 knots round the outer waters | 1–2.5 h | adds 10–16 knots in its ring | 5–10 hPa |
| `squall-line` | a line: a dome stretched across its motion | 10° | 0.1–0.15 NM deep, 1.5–3 NM long | 0.7–0.9 of the wind | 25–40 min | adds 12–18 knots along its gust front | 2–4 hPa |
| `trough` | a line | 10° | 0.15–0.25 NM deep, 2–4 NM long | with the wind | 30–60 min | adds 4–8 knots | 1 hPa |
| `fog` | a patch, stretched along its track | — | 0.4–1.5 NM | 0.8 of the wind | 20–90 min | × 0.9 | — |
| `light-air` | a patch | — | 0.2–0.5 NM | with the wind | 10–30 min | × 0.3–0.5 | — |

A **line** (`physics.ShapeLine`) is a dome stretched across its motion
along its length (`System.Length`): across it its wind and pressure are a
dome's at its middle, all along its length, and past its ends they fall off
as a dome's does from its centre, so a squall line's gust front runs along
its whole leading edge in one slot. Its rain falls along it, its
cloud stands as up to six towers along it (`HeapedClouds`), and its
lightning strikes along it.

Its wind is added to the spells' mean wind, the patches' factors taken
over the sum, before the refuge, the gusts, the land's shelter, the veer
and the fall draft; so the refuge still holds the centre to 14 knots and
gusts of 18 whatever arrives. A front's, a squall's and a shower's wind
weakens toward the centre to 0.35 of itself, a storm's to nothing, between
3 NM and 0.8 NM out (`weather.reach`). A shape ends four of its widths from
its centre, where its wind is 0.2% of its peak.

The week's systems are born at the regimes' rates, a Poisson process in
each spell (some of a regime's only by day or at night, `when`, and a
storm's peak in a trade spell drawn from the lower half of its range,
`peak`), and one storm as each stormy spell begins: squalls and squall
lines beyond the windward rim, crossing the disk on a chord; storms and
lows on the windward side, then round the outer waters at 3–4.5 NM the way
the wind carries them, a fifth of storms and a third of lows turning in
(`turnsIn`; no storm in a spell of a regime of no front); showers and
troughs inside, by day half the showers over an island's land by its area;
a squall line ahead of every cold front into a stormy spell, 0.5–1 NM ahead
of its line, moving with it (`week.lineAhead`); fog in light wind at night or within half an hour of
sunrise (the sun at the place, `sky.SunAltitude`), lifting 15–30 minutes
after sunrise or as the wind rises past 12 knots; light air where the wind
is under 10 knots. Each has a life (born, mature, decaying, gone), a
planned track, a line or an arc, and apart from it a wobble (up to 0.5 NM,
and its strength ±15%, over 6–12 hours); a week made before the wobble was
slowed (`weather.Version` 1) is sailed as it was made. Storms are born in
every regime but settled, lows in every one. No storm or squall line is
born in a world's first two hours nor in its closing spell
(`week.quiet`), and at most two storms are on the disk at once
(`week.storms`). At most twenty-four systems are on the disk at once,
each in a slot it holds from birth to end; one that would be a
twenty-fifth is not born. Wherever the disk would be empty after the
opening, with nothing within the lip and no front crossing it, a low is
born ten minutes before (`week.fill`), so the chart always has weather on
it. Over a thousand weeks the disk is never empty after the opening, it
rains somewhere 98.7% of the time, a storm or a low is on it 86%, a storm
44%, a front or a trough 54%, with 5.9 systems on it on average (3.7 in
settled spells, 4.7 trade, 8.5 unsettled, 9.0 stormy). A storm raises swell,
which runs ahead of it (see [Swell](#swell)); its strength's swing is its
throb (`SystemRecord.Throb`, stored in a week under its old name, `Swell`).

### Pressure

`physics.PressureAt(t, x, y)`, hPa: the spells' levels mixed as their winds
are, a front's new spell's level rising behind the line by 0.15 hPa a
minute to its own, at a change with no front the old spell's level moving
evenly to the new over the hour from the change's start (`pressure.ease`,
so a change of spell reads as a real one does, over hours, and never
"very rapidly"), a slope across the disk of 0.02 hPa a knot a mile with
low pressure on the left of the base wind, a front's trough, and each
dome's and low's shape. `physics.Tendency(now, five minutes before, fifteen
minutes before)` names the change over a quarter of an hour (a real three
hours at the world's pace) as the Met Office's marine forecasts do:
steady, slowly, plain, quickly, very rapidly, rising or falling, and "now
rising" when the last minutes turned. A storm 4.5 knots off reads falling
at least twenty minutes before its ring arrives, and falling quickly at
least ten (`go test ./internal/physics -run Barometer`).

### Keyframes and the wire

At each ten-second boundary (`weather.keyframe`) the simulation reads each
system alive from the week (`physics.SystemAt(record, tick)`: its planned
track and its wobble, its life and its swell, rounded to whole numbers:
position in quarter metres, heading in 65536ths, speed in 0.01 m/s,
strength in 4096ths, size in metres). A frame holds the keyframes at the
last boundary and the two after (`bus.Frame.Keys`), made again only at a
boundary or when a developer places a system. Between two keyframes the
physics interpolates linearly, the same on the server and the phone; a
system in one and not the other fades in or out. The sea's past samples
are made with the keyframes of their own ticks, so the sea follows a
squall after its four minutes' lag.

`WeatherSystems` (`game.proto`) carries the spells in play (or
`keep_spells`) and keyframes. The edge sends it after the `Welcome` with
the last boundary's keyframe and the two after, whenever the spells change,
and at each boundary with the keyframe twenty seconds on
(`internal/edge/weather.go`): never more than twenty seconds of the future.
About 13 B/s with three systems, 65 B/s with sixteen. The client keeps
the latest spells and four keyframes by their ticks in the physics module
(`client/src/predict/weather.ts`, `internal/client`), and before each step
it predicts or replays asks the module for the wind at its boat at that
step's tick (`windAt`), as the simulation does for every boat. The snapshot
carries no wind. Through a front and a squall the Go client sails with no
correction (`go test ./internal/edge/edgetest -run 'SailThroughWeather' -v`).

### The wind at a point

`physics.WeatherAt` computes a tick's part once (each spell's direction, the
turn of its axis, how far its field has travelled, the systems interpolated;
22 ns in a spell, about 220 ns with sixteen systems), and
`physics.WindAt(t, x, y)` the wind one boat sails in (65 ns in a spell, 95
ns through a change, 150 ns with sixteen systems over the disk and 220 ns
with all sixteen in reach, on the Mac). From the spell:

- **Speed.** The spell's wind is its wind at mid-disk, 2.1 NM out. It is
  multiplied by 0.65 at the centre rising to 1.35 at the mist band, 4.2 NM
  out, by a smooth step (`weather.disk`).
- **Direction.** Where it comes from at its start, a drift of up to 20° over
  its length, two shifts that swing two thirds and one third of the regime's
  `shift` with periods of their own, and a difference of up to 5° from one
  side of the disk to the other along an axis that turns once in four to
  eight hours. A shift's phase is the fraction of `turns × tick`, the
  product taken exactly, as a wave's is.
- **Systems.** A front's wind and the systems' are added to the mean wind,
  and the patches' factors taken over it (above).
- **Gusts.** The gust field, n in [−1, 1], makes the wind `mean × (1 + (G −
  1) × rim × (h(n) − 0.0821))`: G the gust factor, h(n) = n in a gust and
  n ÷ 2 in a lull, the constant h's mean over the field so that the mean
  wind is kept, and `rim` rising from 1 at 3 NM to 1.3 at the rim. The
  strongest gust veers the wind by 8° and the deepest lull backs it by 4°.
  Near a squall's core and behind a front's line the gust factor is greater.
- **The refuge.** In Port Royal's harbour, its basin and its narrows
  (`physics.Harbour`, the world's, from its basin's circle at its widest
  and its narrows to the mouth), the mean wind above 10 knots is passed
  through `knee + soft × tanh((v − knee) ÷ soft)`, which nears 14 knots and
  never passes it, and the wind with its gusts the same way from 14 knots
  toward 18; the limits fade out 150 m beyond the harbour. So a boat in the
  harbour never meets more than a force 4 with gusts into 5, whatever blows
  outside. The swell, set a sea area at a time, is held the same way in
  the areas the harbour reaches into.
- **The start's breeze.** About Port Royal, outside its harbour, the mean
  wind below 8 knots is passed through `knee − soft × tanh((knee − v) ÷
  soft)` toward a floor of 5 knots: a calm there is a light breeze, 3 knots
  becomes 5.2 and 6 becomes 6.3, and above the knee nothing changes. It
  holds in full within 0.8 NM of the centre and fades out by 1.2 NM, and in
  the harbour it fades from the mouth to nothing 100 m in, so the basin
  keeps its calm. It lifts the mean the sea follows, and after the land's
  shelter the wind with its gusts, the mean and the typical gust, each once,
  so the island's lee cannot take it away. A world with no harbour (the
  sandbox, a test's) has one of no size at the centre. The world's harbour
  reaches the phone in the Welcome, in decimetres, so its wind is the
  server's to the bit; on the server each world's timeline carries its own
  copy of the wind's constants with its harbour (`Timeline.InHarbour`).

A **steady** spell is one wind everywhere with none of this: what a
developer's `/debug/wind` sets, what the tests of other things sail in, and
`sim.DefaultSpell` (10 knots from the north) for a world given no timeline.

### The rules, tested

`go test ./internal/physics -run 'Systems|Front|BuysBallot|Barometer|Tendency|Inward|Refuge'`
holds the model to what a sailor learns: a squall's wind blows out of its
dome, a storm's anticlockwise and in; the wind backs or freshens ahead of a
front and veers at its line; with one's back to the wind a storm's centre is
on the left wherever its own wind is the greater part of the wind; the
barometer warns of a storm. `go test ./internal/weather -run TestWeeks`
makes fifty weeks (a thousand with `KEEL_WEEKS=1000`, as the nightly run
does, its tally in `KEEL_WEEKS_SUMMARY`) and holds each to its checks, one
front at a time veering 40–90° spell to spell, fog only at night and dawn
in light wind, storms in the outer waters, at most twenty-four systems, the
veer across each front's line (15–150°: the spells' 40–90°, their shifts
and differences across the disk, and the trough's own wind), Buys Ballot's
law about every storm, the refuge's limits, sampled every minute on a
grid a tenth of a mile apart, and the weather's busyness: something on the
disk every minute after the opening, rain somewhere 95% of the time or
more, a storm or a low 70%, a storm 40%, a front or a trough 50%, five
systems on the disk on average and eight in a frontal spell
(`busy_test.go`).

`internal/weather/testdata/weeks.json` holds seeds 1–8's weeks' digests;
a change that moves any raises `weather.Version`, stored with every week,
and is written again with `go test ./internal/weather -run WeekDigests
-update`.

### The week stored

A world's week is in `world_weather` (`00012_weather.sql`): the version
that made it, the epoch and end it was made for, its records (a JSON
header with the report and each record's fields' names, given once, then
every record's numbers as little-endian float64s, about 140 KB: JSON's
reflection cost half a second under the race detector as a world opened),
their digest, checked as it loads. The next world's job makes it right
after the terrain, for when the world is planned to begin; a world that
begins at another time (late, after keel was down, or by the owner's hand)
has its week made again for its epoch as it opens, and a world stored
without one (every world from before weeks) gets one as it opens. Once a
world has begun its week is never made again: a restart, or a new build,
sails the week it has.

```sh
go run ./cmd/keel weather -seed 7 -epoch 2026-10-18T22:00:00Z   # a week's spells, fronts, systems and checks
go run ./cmd/keel weather -seed 7 -report -world .dev/worlds/7.world
go run ./cmd/keel weather -seed 7 -out week.json               # as stored
```

The input log's header holds the week's version, end and digest; `keel
replay` makes the week again from the seed, epoch and end and the world's
islands, and checks the digest, or reads `-weather week.json`.

### The wave wind

The sea lags the wind. Each sea area's waves are raised by its **wave
wind**: the mean wind at its centre, without gusts, averaged over the last
minutes with a time constant of 240 s (`weather.waveWind`). The average is
of samples on a grid of world time, one every 30 s taken at the middle of
its interval, forty of them, blended with the present mean so that it moves
every second. It is a pure function of the tick and the weather
(`physics.WaveWindAt`), so the simulation keeps only a ring of samples for
each area (`internal/sim/sea.go`) and a world that is loaded makes them
again. After a change of spell the sea reaches 95% of its new height in
about twelve minutes; behind a squall's gust front it builds a few minutes
later and goes down after the squall has gone (`go test ./internal/sim
-run SeaFollowsASquall -v`).

Every area now has its own inputs, and most change every second: see
[Waves](#waves) for what they raise.

### Setting the weather

With `KEEL_DEV_COMMANDS=1`, on the internal listener (`bus.SetWeather`):

```sh
curl -X POST 'http://127.0.0.1:9090/debug/weather?regime=stormy'   # one endless spell of a regime
curl -X POST 'http://127.0.0.1:9090/debug/weather?front'           # a front now, the first frontal regime behind it
curl -X POST 'http://127.0.0.1:9090/debug/weather?front=stormy'    # a front bringing a stormy spell
curl -X POST 'http://127.0.0.1:9090/debug/weather?system=squall&at=boat&in=5m'          # a squall's gust front at the first player's boat in five minutes
curl -X POST 'http://127.0.0.1:9090/debug/weather?system=storm&east=5000&north=0&in=20m'
curl -X POST 'http://127.0.0.1:9090/debug/wind?knots=15&from=270'  # a steady wind
curl -X POST 'http://127.0.0.1:9090/debug/weather?auto'            # the world's own week again
```

Each weather takes effect at the second after next, at once and without a
blend, and every client has heard of it by then. A held regime's spell is
drawn as the week draws one, with no drift, its pressure the middle of its
regime's; while it, a steady wind or a front of a developer's blows, the
week's systems are stilled (`Spell.Still`). A developer's system is born at
the first keyframe from the second after next, in one of four slots of its
own (16–19), on a straight track with the wind in effect then, its kind's
middling size and strength, at its strongest as its gust front (a dome's)
or its centre reaches the point, and blows under any weather. The frame
keeps the last eight weathers a developer set and the systems until they
have gone, since the wave wind looks back over twenty minutes of them, and
so do checkpoints and the input log.

### In the module

`go run ./tools/physics` builds the same code into the client's module. Its
exports: `weatherPrepare` (the catalog's `weather.disk`, `gusts`,
`waveWind`, `front`, `pressure` and `reach`, written by
`writeWeatherParams`) and `systemKindSet` (each kind of system,
`systemKindRecord`), `spellSet` and `spellCount` (the spells in play),
`keyframeSet`, `systemSet` and `keyframeCount` (the keyframes),
`spellDraw` (a spell from a regime, for a client with no server),
`systemAt` (a keyframe from a system's record), `recordSet` and
`recordCount` (systems computed from their records at every tick, for the
sandbox, which makes its own sea), `windAt` (the env the next step sails
in), `windPoint`, `windSample` and `meanSample` (the wind at the boat or at
many points), `pressure`, `frontReach`, `gustFrameAt` (what the GPU needs
of the fields) and `waveWind`.

`go test ./internal/physics -run WindFile -update` writes
`internal/physics/testdata/wind.json`: in nine weathers and places (a trade
spell, a stormy one in the refuge and at the rim, a change of spell with
and without the next in play, a steady wind alone and after a spell,
systems of every kind between two keyframes, and a front crossing with a
squall at its line), near the present tick and late, the wind in full and
the pressure at 240 points, the gust field's frame and the wave wind.
`client/src/predict/wind.test.ts` loads the same spells and keyframes into
the module, which must give the same bits; `/dev.html` runs the same check
on a phone and times `windAt`. The golden scenarios sail in spells too
(`"weather"` in `scenarios.json`).

### The sandbox's weather

`?sandbox&weather=front` meets a front crossing the boat three minutes in;
`?sandbox&weather=squall` (or any kind's id: `shower`, `storm`, `fog`,
`light-air`) a system of that kind reaching the boat then, in the
commonest regime's spell, or the lightest's for a kind of light winds. The
sandbox computes the systems from their records at every tick
(`recordSet`), so its own sea follows them as the server's does.

### The water's signs

Where the wind is suddenly stronger than the sea has caught up with, as
under a squall's gust front, the water roughens and darkens before its
waves build; where it is lighter, as in a patch of light air, the ripples
die and the water goes glassy. Four times a second the page samples the
mean wind on a grid of 24 by 24 points 12.5 m apart about the floating
origin (`weather.water`, `client/src/ocean/water.ts`, `meanSample`), and
each point's sign is its share of its sea area's wave wind, from −1 at half
of it to 1 at half again; the tiles add it to the gust field's own
darkening and roughening (`SIGN_LOOK`). A steady wind, which the sea has
caught up with, shows none.

### The world page's weather

The world page shows the week, on the internal listener only:
`/owner/api/weather.json[?at=TICK]` (and `/owner/api/next/weather.json` for
the next world) is the week's spells, fronts and storms for the strip, and
at the tick shown the spell, the next, the front's line and when it passes
Port Royal, the systems alive with their true tracks for the hour after,
and a pressure grid; `/owner/api/pressure.json?east=…&north=…[&at=…]` a
point's pressure and tendency. On the map, the Systems layer draws each
system in a chart's symbols by its kind's shape and the Isobars layer the
pressure every 2 hPa with its highs and lows; the week's strip drags the
map through the week. The Sea layer (`/owner/api/sea.json[?east=…&north=…]`)
shades each area by its band's Hs, draws an arrow for its swell and hatches
the areas a current raises by more than a tenth; a clicked point gives the
wind sea's and the swell's heights and periods, the current's factor and
the lee's; the systems list gives each storm's swell at its edge.

The Forecast layer (off at first) draws the forecast over the truth: each
system's track over the forecast's reach, minute by minute from its
record, where it is at the tick shown, squall lines and troughs along
their length, warm and cold fronts, and the gale's area at the nearest step
(`/owner/api/forecast.json[?at=…]`; within an hour of now the issue the
players were sent, further off one made again). Beside the week: the
forecast in force, the busy weather's figures for the world sailed, so far
and over its week (`busy.json`: the share of minutes with nothing on the
disk, with rain, a storm or a low, a storm, a front or a trough, and the
systems on it on average, by regime), the gale warnings issued
(`gales.json`), and the box
of a clicked point, island or place, its weather and outlook as the phone
words them (`place.json?east=…&north=…`, `?island=n` or `?place=n`).

### Gusts on the water

A gust is drawn where it is: its tiles are darker and their ripples steeper,
and a lull's ripples flatter. `client/src/ocean/gusts.ts` is the
field again in TSL, evaluated once a tile in the tile pass (it shares the
pass's target, in rows of its own). Each frame the page asks the module for
the **gust frame** (`gustFrameAt`): for each spell in play and each octave,
the lattice cell the floating origin is in and how far across it, found in
64 bits, with the direction, the seeds and the two spells' shares. The cells
and seeds are 32-bit integers and cross as two 16-bit halves in floats. So
the shader works only with a tile's few metres, and never sees a world
position or the hours a field has travelled. The hash, the gradient and an
octave's noise are functions of the shader's own, and the gusts' rows are
drawn only while a spell in play has gusts (and once more when it has gone,
to nothing), so a page in a steady wind never builds their shader: on CI's
software GPU that shader takes seconds to compile, on a real one
milliseconds. How a gust looks is `GUST_LOOK` in `gusts.ts`; none of it
moves a boat.

`e2e/wind.spec.ts` gives the page the weathers of `wind.json` and reads back
what the GPU computed at every tile: within 10⁻⁴ of the server's field, on
WebGL 2 and WebGPU. It also checks that a gust's tiles are darker and
rougher than they are with the gusts hidden, at noon and under a full moon,
that a steady wind draws none, and that the tiles' rows are zero before any
field and after it has gone.

### The readout and the ring

The wind readout is the wind at the boat, gusts and all, averaged over the
last three seconds of world time as an anemometer's is, with the Beaufort
force of the **mean** wind there: "Wind WSW 14 kn · F4" (`ui/format.ts`,
`ui/model.ts`). The force is by the Met Office's table of knots.

With the menu's wind overlay on, a dashed **ring** lies on the water round
each gust that is heading for the boat (`client/src/render/gustring.ts`).
Four times a second the module's field is sampled on a grid 240 m upwind of
the boat and 160 m across; the patches where the gust is at least half way
to the spell's gust factor are found; and each whose edge will pass within
30 m of the boat within a minute, by the field's travel and the boat's own
way, gets a ring, the three soonest at most (`weather.ring`). The rings come
from the field the boat feels, not from what is drawn.

### Tuning

Everything is in `shared/catalog/weather.yaml`. After a change:

```sh
go run ./tools/catalog                                   # the generated catalog
go run ./tools/physics                                   # the layout files and the module
go test ./internal/physics -run 'Golden|WindFile' -update
go test ./internal/sim -run Fixture -args -update
go test ./internal/edge/edgetest -run Traces -update
(cd client && UPDATE_RECORDING=1 npx vitest run src/sandbox)
```

A change to the regimes or the sequence changes the catalog's version, so
the deploy that carries it is a reset (see [Restarts and
deploys](#restarts-and-deploys)). To judge a change, hold a regime with
`/debug/weather`, or open `?sandbox&dev&weather=stormy` and use the panel:
its wind line gives the mean, the wind with its gust, the gust factor, the
field and the veer at the boat. The behaviour tests say what must stay true
(`go test ./internal/physics -run 'HeelFollows|PlayingTheShifts|CapsizeInAGust|Refuge' -v`): a still
sailor's heel follows the gusts, tacking on the headers gains on holding a
tack, a gust can capsize a boat sheeted hard in, and the refuge's limits
hold.

## Clouds and rain

What the weather shows in the sky is computed in the physics package
(`clouds.go`, `rain.go`) from the same spells and systems as the wind, by
the server and by every phone, so what one player sees another sees and
the rules that read the sky later read what is drawn. Nothing of it is
sent: only the coming front's line and the islands' caps, below, are new
on the wire.

| Field | What |
|---|---|
| `HeapedClouds(t, out)` | Each squall's, shower's and storm's cloud: its form (`FormCumulus`, `FormCumulonimbus`, `FormStorm`), centre, heading and speed, its **cloud strength** (its strength times its kind's `lead`, at most 1), base, top, its top's reach behind and ahead of its centre, its deck, how dark its base is, and its rain at its core and how far that falls |
| `SheetAt(t, x, y)` | The cover of the three **sheets**, cirrus, middle and low, 0 to 1: bilinear between the corners of a world-fixed lattice (`weather.clouds.lattice`, 250 m); `SheetGrid` gives the corners themselves |
| `CumulusAt(t, x, y, reach, sun, caps, out)` | The fair-weather cumulus within reach: each spell's lattice of cells (`cumulusCell`) in a frame drifting with its wind, each cell's cloud living in slots of `cumulusLife`, growing over its first quarter and shrinking over its last, shown where its hash is under the spell's regime's `cumulus` cover times its share there, less under the middle and low sheets; and by day each island's cap and its street downwind |
| `RainAt(t, x, y)` | Rain, mm an hour: the most of a front's band behind its line and each system's (a core's Gaussian, or a storm's spiral bands turning with the tick); a system's follows its strength, not its cloud strength, so rain comes with the gust front |
| `RainVisibility(rate, clear)`, `RainWord(rate)` | Visibility in rain, 3.912 over the clear air's and the rain's extinctions, the rain's 0.16 R^0.74 per km taken over 0.4 for the game's stage; WMO-No. 8's words |

The cloud grows **ahead of its wind**: with a `lead` of 2 it is whole when
its wind is half grown, its top and reach scaling with its cloud
strength, so a squall's tower and a storm's cloud are the warning, even
where a storm forms over the boat and its swell gives none. A front carries
cirrus far ahead of its line, then a middle sheet, low cloud and rain in a
band behind it, and clears behind that (`frontCirrus`, `frontMiddle`,
`frontLow`, `frontRain`); a storm carries its outflow's sheets about it
(its kind's `cloud.sheets`).

The catalog: each kind's `cloud` (form, heights, reach, deck, lead,
darkness, a storm's sheets) and `rain` (rate, width, bands and their turn),
each regime's `cumulus`, and `weather.clouds` (the layers' heights, the
lattice, the cumulus, the caps, a front's sheets and rain, rain's words and
visibility), which `writeCloudParams` writes into the module's
`cloudParams`. A form's puffs are art: `art/clouds/<form>.json`, layers of
puffs each a count and ranges of place, height, radius and tone as shares
of the cloud's size and height, and the cloud strength it grows over;
`tools/catalog -check` fails on a heaped form without its recipe, a top
under its base and layers out of order. Tuning a recipe changes no
catalog: the world survives it.

### The coming front and the islands' caps

A front's cirrus shows up to 41 minutes before its spell is in play, which
the phone hears of only ten seconds before it begins. So `WeatherSystems`
carries `coming`: the next front's begin, change and direction, **its line
alone**, from when its cirrus could first be seen from the disk
(`Timeline.Coming`, `ComingAhead`) until its spell is announced. The
physics takes the line from the spell or from `coming` alike, so the
sheets do not step as it is announced.

`IslandCaps` sends each island's centre and width, to 50 m, once the eye
is within sight of its cap and its street (`CapReach`), and drops it beyond
that by the lights' margin (`internal/edge/caps.go`), as lights are sent:
no more of where land is than the sky shows.

### Drawing it

| File | What |
|---|---|
| `client/src/sky/weather.ts` | Five times a second lays the heaped clouds and the cumulus out from the module (`cloudsAt`, `cumulusAt`), once a second writes the sheets' texture, four times a second asks the rain and the overcast at the camera; eases the overcast over ten seconds and the rain over one and a half |
| `client/src/sky/clouds.ts` | Every puff of every cloud, one instanced draw of an icosahedron of one subdivision: laid out by its form's recipe from its system's seed, carried on its cloud's velocity between layouts, lit from the main light with its top's and base's colours (`cloudTop`, `cloudBase` in the light table), hazed toward the sky's colour in its direction, halfway at 3 km, shorter in rain |
| `client/src/sky/sheets.ts` | The sheets' texture of the module's lattice about the camera (48 points a side) and the sky shader's layers: where each view ray meets each layer's paraboloid over the dome, the cover by the module's own bilinear, a crisp edge where it passes a threshold, cirrus as streaks along the wind, a 22° halo where the cirrus is whole and no middle sheet has come, the sun dimmed through the middle sheet and hidden by the low |
| `client/src/render/rain.ts` | Curtains under the clouds that rain, and streaks in a box about the camera as many as the rate asks, falling at the median drop's terminal speed (Marshall and Palmer; Atlas's fit to Gunn and Kinzer), slanted by the wind: a draw each |
| `client/src/ocean/water.ts`, `seamaterial.ts` | The water's grid's second channel: under rain the ripples flatten, a breeze's whitecaps go (not a gale's), the colour greys and pocks of drops roughen the water near the eye; the far sea takes the rain at the camera |
| `art/sound/rain.json`, `client/src/audio/` | Rain's hiss, by the logarithm of the rate at the boat, and in heavy rain a drumming |

The camera's far plane is 8 km, beyond where a storm's deck can be seen.
Rain's optical depth along each ray, with the fog's, is drawn in every
material (see Fog, visibility and lightning). Overcast dims the main light
by up to 0.6 and greys the sky's and the sea's colours.

### Seeing it

```sh
# https://localhost:5173/?sandbox&weather=squall    a squall meets the boat three minutes in, its tower first
# https://localhost:5173/?sandbox&weather=storm     a storm, 45 minutes off: its cloud and its sheets
# https://localhost:5173/?sandbox&front=40          a front 40 minutes off: its cirrus, then its sheet
# https://localhost:5173/?sandbox&cloud=trade       a trade spell's cumulus
# https://localhost:5173/?sandbox&rain=20           20 mm an hour held at the camera
# https://localhost:5173/?sandbox&world=1&cloud=settled&sky=13   the islands' caps by day
```

The developer panel reads out the rain and its word, each sheet's cover
overhead and the overcast, and the heaped clouds in sight. The world page's
**Cloud** and **Rain** layers draw `/owner/api/clouds.json` (internal
listener only): each heaped cloud's outline and top, the sheets shaded, the
cumulus, and the rain stippled by its words; a clicked point gives its
rain, the sheets' cover and the cloud overhead.

`go test ./internal/physics -run CloudsFile -update` writes
`internal/physics/testdata/clouds.json`, which `client/src/predict/clouds.test.ts`
holds the module to bit for bit. `TestWeeks` holds the signs before weather
to their rule: a squall's tower before its 10-knot gust front at every
place and by five minutes or more at 95%, a storm's cloud before its
20-knot wind at every place and by ten minutes or more at 95%, and a front's
cirrus forty minutes or more before its line (three weeks on a half-mile
grid in CI; a hundred nightly, side by side).

## Fog, visibility and lightning

How far a thing is seen is one rule of the physics package (`fog.go`),
computed from the same spells and systems as the wind, by the server and
every phone: the **optical depth** along a straight line over the dome,
the integral of the air's **extinction** along it. The extinction is the
clear air's (3.912 over `world.lights.clearAir`, 4.5 NM), each **fog
bank**'s, the rain's and the mist band's. A thing is seen while the depth
to it is at most `weather.visibility.contrast`, 3.912, Koschmieder's 2%,
as every visual range in the game is.

| Function | What |
|---|---|
| `FogAt(t, x, y, h)` | The fog banks' extinction: each bank's core's, 3.912 over its core's visibility drawn from its seed in `fog.core` (50–150 m), times its strength (at most 1) and the stretched Gaussian its wind's patch has, times e^(−h / `fog.height`), 40 m |
| `OpticalDepth(t, x0, y0, h0, x1, y1, h1)` | Along the line, the height above the curved sea h0 + u (h1 − h0) − (D² / 2R) u (1 − u): fog banks, rain's cores (Shipley's R^0.74 of a Gaussian is a narrower Gaussian) and a front's band in closed form, a difference of Numerical Recipes' erfcc with the peak's exponent folded into each, cut at their cloud's base; a storm's spiral bands and the mist at sixteen points |
| `AirAt(t, x, y, h)`, `VisibilityAt(t, x, y)`, `VisibilityWord(v)` | The extinction by what makes it; the visibility 2 m up, 3.912 over it; its words, the Met Office's marine ones × 0.4 (`weather.visibility.words`: very poor under 400 m, poor to 1 NM, moderate to 2, good above) |
| `AirSources(t, x, y, r, out)` | The Gaussian sources near a place, the nearest four fog banks and six of rain, for the GPU |
| `AirClear(t, x, y, r)` | No fog, rain or mist within r: lines within it see the clear air alone, the same bits |
| `Flashes(t, slot, out)` | **Lightning**: world time cut into slots (`weather.lightning.slot`, 10 s); a squall or storm at or over its kind's `lightning.above` flashes in a slot with a chance by its rate, `lightning.rate` × (s − above) / (1 − above) a minute; its time, place in its kind's ring (`within`), whether it strikes the sea (`sea`, a quarter), its strokes (one in three single, the rest two to `most` evenly, `apart` 60 ms at the geometric mean) and its seed, from a hash of the system's seed and the slot |

`go test ./internal/physics -run FogFile -update` writes
`testdata/fog.json`, which `client/src/predict/fog.test.ts` holds the
module to bit for bit; the GPU's sum of the sources (`render/fog.ts`'s
`airDepth`, its float64 twin) is held to the module's.

**Sighting** (`internal/sight`) looks through `OpticalDepth` of the weather
at the tick, the simulation's own (see Sighting and the chart). **Lights**
are lit while the sun is down at them or while the visibility there is poor
or worse, looked at once a second, and seen by Allard's law through the
depth along the line against night's threshold (`threshold`) or the day's
(`dayThreshold`), blended across the sun's last degree.

**Fog signals**: every lighthouse has one, a pattern of blasts from
`world.lights.fogSignals` (blasts and silences in ms, beginning with a
blast, its notation as charts write it), of its role's device
(`fogSignal.devices`: Port Royal's two-tone diaphone, ports' diaphones, the
edge ring's sirens, hazards' reed horns). Each light takes, in its number's
order, the first pattern of its device that no light within
`fogSignal.apart` (2 NM) has (`light.AssignFogSignals`, at load: the world
file is untouched); the `Light` message carries it as `fog_signal`. A blast
keeps its light's phase (`light.Blast`) and sounds if, as it begins, the
visibility at the light is under `fogSignal.sounds` (1 NM). It is heard
within `fogSignal.heard` (1 NM), its distance over 343 m/s later, from the
light's true bearing, fainter and duller with distance
(`client/src/audio/fogsignals.ts`); the page's copy of the rule is
`client/src/lights/fogsignal.ts`, held to `internal/light/testdata/schedule.json`.
The recipes are art, `art/sound/<device>.json`; `tools/catalog -check` fails
on a device without its recipe, a pattern ending on a blast and a role's
device with fewer than ten patterns.

**Thunder** follows every flash within `weather.thunder.heard` (3 NM), its
distance to the flash's channel over 343 m/s later, rolling for the
channel's spread over the speed of sound (at most 30 s), a crack first
within 1 km; `art/sound/thunder.json` (`client/src/audio/thunder.ts`).

### Drawing it

| File | What |
|---|---|
| `client/src/render/fog.ts` | The sources' closed form along each ray from the camera, a loop of their count (none near: no turns), per vertex in every material's fog, the sea, the clouds' puffs and the stars, joined to the mist band's depth; the sky per fragment along the whole ray, so a bank far off whitens the horizon; a drifting noise varies the drawn fog by a quarter about the rules'; a lit light in a bank lights the fog about it (Sun and others' single scattering) in the sky |
| `client/src/render/scene.ts`, `sky.ts`, `sky/weather.ts` | Each frame the module's sources about the camera into the uniforms (a rain held at the camera as one the same everywhere); the visibility at the camera holds the sea's horizon blend; the fog and rain overhead overcast the sky, 1 − e^(−τ) straight up |
| `client/src/render/lights.ts` | Allard's law through the module's `opticalDepth`; lit by day in poor visibility; looms dimmed by the air to the horizon and beyond |
| `client/src/render/lightning.ts` | Each slot's flashes from the module as it begins (`flashesAt`); a flash lights its cloud's puffs, more by night; one to the sea draws a bolt while its cloud's base clears the horizon, a random walk turning about 16° a segment with two or three dimmer branches, camera-facing ribbons blended by the brightest, one draw. At most three pulses a second (WCAG 2.3.1): a flash's later strokes flicker its cloud by under a tenth, and a pulse within a third of a second of the last joins it; with reduced motion, no pulses |

### Seeing it

```sh
# https://localhost:5173/?sandbox&fog=100              a fog bank of a 100 m core held on the boat
# https://localhost:5173/?sandbox&weather=fog          a fog bank meets the boat three minutes in
# https://localhost:5173/?sandbox&weather=squall&sky=22&flash=200   a squall by night, its nearest cloud flashing to the sea 200 s in
# https://localhost:5173/?sandbox&world=1&fog=100&sky=22   Port Royal's light and fog signal in fog
```

The developer panel reads out the visibility, its word and what makes it,
the fog signals heard (pattern, bearing and delay) and the last flash and
its thunder's delay. Test hooks: `visibility()`, `opticalDepth()`,
`setFog(m)`, `flashes()`, `flashIn(s)`, `fogSignals()`. The world page's
**Fog** layer shades the visibility at the sea by its words and outlines the
very poor; its **Lightning** layer marks each flash of the last minute; the
lights sounding their fog signal and those lit by day are marked; a clicked
point gives its visibility and what makes it (`/owner/api/visibility.json`,
internal listener only).

`TestWeeks` holds a fog bank's wall to its rule: a boat sailing toward a
bank at its strongest at 4 knots sees the horizon toward it whiten (its own
fog's optical depth 1 along the horizontal ray 2 m up) three minutes or
more before very poor visibility at nineteen approaches in twenty; the
warning to a boat lying where a bank grows is tallied beside it.

## The forecast

Every ten minutes of world time from the epoch (`weather.forecast.every`),
off the tick, `internal/forecast`'s issuer makes the world's forecast
(`weather.Timeline.Forecast`, `physics.MakeForecast`). It is **the truth**,
for Keel is not meant to be hard: the week's own records of every system
alive at the issue or born within its ninety minutes and one issue more
(`Forecast.Head.Until`), wobble and throb and all, each with its slot, and
the true spells over its reach, their shifts named, not placed
(`Head.Shifts`). `physics.ForecastAt(w, f, tick)` makes the two keyframes
about any tick it knows from the records exactly as the server makes its
own (`SystemAt` in each slot at the keyframes ten seconds apart,
`Head.Every`), so the chart places every shower where it will be, to the
minute and to the bit (`go test ./internal/weather -run ForecastIsTheWeek`,
`./internal/physics -run ForecastIsTheTruth`). The gusts and the spells'
shifts are still not forecast.

### Gale warnings

Each step's synoptic wind (`physics.Weather.Synoptic`: the spells, the
fronts and the lows, not the domes) is scanned over the water within 4.2 NM
of Port Royal on a grid of 0.25 NM (`physics.GaleScan`). A point blows a
gale where its mean is 34 knots or more, or its typical gust 43 or more:
the mean × (1 + E (q − 0.0821)), the gust field's 0.532 quantile, softened
by the refuge as a gust is. A forecast with a gale at any step carries a
**warning**: its force, the direction it first blows from, when (imminent
within 30 minutes, soon within 60, later), and where, by the nearest
charted island or place to its strongest point: "Gale warning: Northerly
gale 8 soon, north of Galley Packet Cay" (`weather.WarningText`). A warning
keeps its key, the issue it came into force at, for as long as it is
issued again, so it is told once: a notice on the phone (`gale-warnings`,
which the menu can switch off), and the gale hatched on the chart. Neither
a warning nor a storm is in the world's news: the weather is the chart's,
the forecast's and the notice's. Migration 00013 let the news hold items of
subject `gale`; migration 00022 deleted those written (each storm as it
formed) in every world, and nothing writes one now. The subject's check and
the `news_item_gale` index stay, for a build before it.

### On the wire

`Forecast` (`game.proto`, the server message's field 15) carries an issue:
its head, its spells, each system's record and slot, its reach and the
warning; the sample week's busiest, 74 systems, is 7.5 kB. The edge sends the latest after the `Welcome` with
**what has been**: the issue of ninety minutes before and the keyframes at
each five minutes since, 4.8 kB; then each issue as it is made, 0.46 B/s
(`internal/edge/forecast.go`). The phone keeps the issues of the last
ninety minutes and a step, and the keyframe at each five minutes as the
weather is sent (`client/src/predict/forecast.ts`). The forecast is worked
on a second physics module (`Physics.twin()`), so asking of the future or
the past never touches the one that steps the boat: a forecast takes 0.2
µs there, a gale scan 0.65 ms.

### Words

The words of the chart's box, the board and the warnings are the Met
Office's (`internal/weather/words.go` and `client/src/chart/words.ts`, both
held to `testdata/words.json`): the wind by the sixteen points with its
Beaufort force, the gusts, the sky, the visibility, the barometer's reading
and tendency, and an outlook of the next ninety minutes sampled at 0, 30,
60 and 90 ("West 4, backing southwest 5 later. Squalls with heavy rain.
Good.").

### On the phone

- **The chart's weather** is painted on a canvas of 1024 px over the paper
  (`chart/weatherlayer.ts`, `chart/weatherpaint.ts`), every layer on at
  first, each with its switch: the wind as a wash by force (none under F3,
  then three steps darker of one hue, `world.chart.look.weather.wash`), the
  weather chart's barbs every 0.6 NM and 1,200 streaks 2 px wide
  (`chart/view.ts`); the gusts hatched where they are 6.5 knots over the
  mean; the rain stippled; a wash where the fog banks bring the visibility
  under a mile; the isobars every 1 hPa, heavier every 4, with their highs
  and lows; and the systems in a weather chart's symbols by the kind's
  `symbol`: a storm's spiral and a low's lettered L with their rings of
  strongest wind hatched, a squall's cell, a shower's ▽, a squall line's
  dash, dot, dot with its barbs ahead, a trough's dashes, fog and light
  air; cold fronts in blue with triangles and warm fronts in red with
  semicircles, on the side each moves toward; an arrow for where each
  system will be in 30 minutes; and labels with its wind and force
  ("Storm · F9 · 42 kn · E 5 kn"), storms placed first. A **Key** opens
  every symbol drawn as the chart draws it, with its line (`chart/key.ts`,
  a kind's `key`). It is painted afresh when the moment, the issue, the
  layers or what is kept change, and once a second at Now and in the past:
  about 6 ms to sample and 10 ms to paint on a Mac with every kind on the
  disk. Its colours are told apart under each colour vision deficiency
  (`chart/colours.test.ts`, the least ΔE 11.9), and every layer by its
  shape or its lightness in grey.
- **The slider** moves by the minute. **Now** is the live weather, from the
  keyframes the phone holds; ahead, any minute to 90, is the latest
  issue's truth then, made from its records as the server makes its
  keyframes (`chart/weather.ts`), so every system is where it will be;
  What happened, back to 90 minutes, the truth kept. **Play** runs ahead to
  90 minutes and stops. The line under it reads "Now", "In 40 min ·
  4:20 pm" or "40 min ago · 3:40 pm". The past is never shown with what
  came after it.
- **Tapping a system** (or a front, within 0.3 NM of its line) opens its
  box (`chart/systembox.ts`): its name, its wind now with its gusts and
  force, its bearing and distance, its motion, how long it has to live,
  and the course to meet it at the boat's speed, from its track on the
  forecast minute by minute, or "It is faster than you" and the heading to
  its path ahead. **Steer** sets the autopilot's heading mode to it and
  closes the chart.
- **Gale warnings**: the notice is raised only for a gale forecast within
  1.5 NM of the boat within the horizon, or across the course to a system
  the sailor steered for (`chart/gales.ts`); a gale elsewhere is hatched on
  the chart and named in the boxes and on the board.
- **A place's box** gives its weather at the slider's moment and its
  outlook.
- **The barometer** among the instruments (the menu can put it away): a
  reading a second at the boat, its set hand at its own reading of a
  quarter of an hour before, and beneath it its words, "1009 hPa, falling
  quickly". After a load its past is the truth's at its place.
- **The harbourmaster's board**: in the main town's harbour or a port's (as
  the harbour's sounds find it; not a fishing village's), a button opens
  it, named by the nearest charted harbour: the gale warning in force, the
  general situation, the next 90 minutes and now. While a warning is in
  force, the harbourmaster's house's flagstaff hoists the storm cone, point
  up for a gale first blowing from west-north-west by the north to
  east-south-east, down for the rest, as FitzRoy's cones were.
- **The pocket chart** shows the weather now, simplified to its size: the
  wash, the fog, the rain, the fronts, the storms' and lows' rings, the
  squall lines and the troughs; its switch is kept.

### Trying it

```sh
go run ./tools/dev -world 1
# https://localhost:5173/?sandbox&world=1&weather=storm   a storm's forecast on the chart
# https://localhost:5173/?sandbox&world=1&gale=30         a gale reaching the boat in 30 minutes: its warning, a storm to tap and steer for
# https://localhost:5173/?sandbox&world=1&baro=-5         the barometer falling 5 hPa a quarter of an hour
# https://localhost:5173/?sandbox&world=1&board           in Port Royal's harbour, at its board
```

The sandbox issues its own forecast as the server does, from its own
weather (`sandbox/forecast.ts`). With `&dev` the panel gives the issue's
age, its systems with their winds, the warning in force and the barometer.
`e2e/forecast.spec.ts` holds the slider, the layers' switches, the
warning told once, the barometer, the board and the pocket's switch;
`e2e/tapstorm.spec.ts` Now following a storm, the slider at 30 minutes
where the world puts it, Play, and tapping it and steering for it;
`e2e/weatherchart.spec.ts` a chart with every kind of system and both
fronts on it (`keel.everyKind()`), its pictures at phone and desktop
sizes, its paint timed, and the chart's weather under each colour vision
deficiency attached to its report.

## Encounters

Boats are solid, take each other's wind, and are judged by the Articles,
the game's right-of-way rules. The physics package does all of it
(`outline.go`, `contact.go`, `shadow.go`, `articles.go`), so the server,
the client's module and the tests are the same code; the simulation calls
it in the order of the boats' slots. Every number is in
`shared/catalog/encounters.yaml`, and each boat's plan in `boats.yaml`.

### The outline and contacts

A boat's hull is its plan at the sheer: `outline`, its half-beam at 11
stations equally spaced from the transom (`transom` m aft of the centre of
gravity) to the stem (`stem` m forward), a convex polygon of 21 points with
the stem a point. `art/boats/jolly-boat/build.ts` draws the hull from the
same numbers, straight between the stations, so what is drawn is what
bumps; the hull node's `extras.plan.deviation` says how far the drawn sheer
strays (under a centimetre). `tools/catalog -check` refuses an outline that
is not convex, not 11 stations, wider than the beam or not the boat's
length. Heel, the rig, the foils and a swimming sailor are ignored.

After the physics and the grid, the **contacts** phase (`sim/contacts.go`)
finds the boats near each other, each pair once (a boat's own cell and the
four after it), in slot order. Two hulls touch when their bounding circles
overlap and no edge of either separates them (separating axes); the
contact's normal is the axis they overlap least along, its point the
centre of their overlap. A tick's contacts are resolved together by
sequential impulses in surge, sway and yaw, each boat with its added
masses and yaw inertia: `contact.passes` passes, `contact.restitution`
(0.3, a padded knock) and `contact.friction`; then what penetration is left
beyond `contact.slop` is pushed apart, `contact.push` of it, at most
`contact.cap` a tick. Boats a contact moved have their wind and wake worked
out again, and the grid is built again. A pair's first contact after
`contact.apart` ticks apart is a **bump**: one, however long the hulls rub.

### The wake and the shadow

Each boat's step leaves a **wake** (`physics.Wake`): where its sail's
centre of effort is, the way its wake runs and the height of its rig as it
stands (none once capsized). The wake lies along the source's **apparent**
wind, turned `shadow.deflection` (5° close-hauled, 9° on a reach and
beyond) toward its windward side: wind-tunnel studies of two yachts put it
there, not along the true wind. In the next tick each boat looks, in the
current frame's grid, for the `shadow.sources` nearest wakes that reach it,
and sails in the wind at its place times Π(1 − A fᵢ), turned by Σ H fᵢ:
`shadow.deficit` A is the share lost one rig height behind on the axis,
falling as s^(−2/3) and widening as s^(1/3) (`shadow.width`), fading in
over `shadow.near`, out from `shadow.taper` to `shadow.reach` rig heights.
`shadow.header` H turns the wind away from the source's windward side: a
header for a boat behind it on the same tack. Wakes are derived, worked out
again from the states when a world is loaded.

On the phone the step sails in the same shadow, approximated: the
predictor (`predict/wakes.ts`, and its twin `internal/client/wakes.go`)
keeps each near-band boat's two newest samples and, before stepping into
tick t, offers the module the wakes of the 16 nearest, where their samples
put them at t − 1, in the wind there. The difference from the server's
shadow is corrected as any other. The readout shows the wind with the
shadow, as an anemometer at the masthead would; the force is still the
mean wind's.

### The Articles

The Articles are the Racing Rules of Sailing 2025–2028, Part 2, Sections A
and B, and rule 22, numbered as the rulebook numbers them, between every
two boats, racing or not. For each pair within `articles.pairs` hull lengths,
every tick, `physics.Relate` says which keeps clear and by which Article:

| Article | Who keeps clear | How the game decides it |
|---------|-----------------|-------------------------|
| 22 | the boat that is not capsized | a boat is capsized when its sailor is not aboard and sailing, or its heel is past 90°; both capsized: no one |
| 13 | a boat tacking; both: the one astern, or on the other's port side | from passing head to wind until her heading is `closeHauled` off the true wind, whatever her speed |
| 10 | port tack | a boat's tack is the side the true wind at her comes over; aft of the beam with her boom on that side (by the lee), or dead downwind, the side opposite her boom; within `articles.headToWind` of head to wind she keeps the tack she had |
| 12 | the boat clear astern | her bow and transom, projected on the other's heading, behind the other's transom |
| 11 | the windward boat | of two overlapped on the same tack, the one on the other's windward side, across their mean heading |

Each boat's **course** (`physics.Course`: tack, tacking, ticks since her
tack changed, her heading smoothed over `articles.course` seconds) is kept
in the frame. Each **pair** (`bus.Pair`) remembers who keeps clear, since
when and by whose action: a tack or gybe within the room window, or a boat
that was clear astern and is now overlapped with right of way. A pair new
in range, or one a `Place` command moved a boat of, starts with no one's
action.

At a bump, `physics.Fault` judges the relation the pair had the tick
before: the keep-clear boat's fault (a right-of-way boat is exonerated for
a contact without damage, rule 43.1(c)), unless the right-of-way boat
acquired right of way by her own action within `articles.room` seconds
(**15**), or her heading is more than `articles.turn` off her course toward
the other (**16.1**). The fault counts against the account sailing the boat
at fault. `internal/physics/testdata/articles.json` holds the recorded
situations, each naming the Case Book case it follows; Go and the module
must give every one its verdict.

### Bumps on the wire and in the log

A frame keeps the bumps of the last `bus.BumpTicks` ticks, so an encoder
that skips a frame misses none. Each connection is sent a `Bump` for each
bump after the last it was sent (from its Welcome): to the two boats'
sailors with their part (`yours`, `theirs`, `none`) and the Article; to a
connection that sees either boat in its near band, without them. The page
knocks (`art/sound/bump.json`), shakes the camera (not at all under
reduced motion) and, for its own, says the verdict under the readout for
four seconds. The persist queue writes each bump to the `event` table, kind
`bump`, the sailor and boat at fault first (with no fault, the first boat),
the other's, the Article, the fault (`account` or `none`) and where.

### The overlays

**Right of way** (the menu's "Show right of way"): four times a second the
page follows each drawn boat's course in the wind at it, takes the
`overlay.marks` boats within `overlay.range` whose closest approach in
`overlay.ahead` seconds, by their present motions, comes within
`overlay.close` hull lengths, and asks the module's Articles which keeps
clear: a ring with a bar ("Keep clear") over a boat the player must keep
clear of, a diamond ("Right of way") over one that must keep clear of the
player, each with its Article; and the player's tack beside the readout.
The **wind** overlay lays a wedge of dirty air behind each boat within
`overlay.wedges`, along its wake, out to where the loss falls under
`overlay.wedgeDeficit`: pale, broken, wavering streaks, in the true wind's
arrow's white, and the player's own labelled "Disturbed wind". (It was a
dark, even patch until a player took it for the boat's shadow under the
moon.)

### Trying it

With `KEEL_DEV_COMMANDS=1`, on the internal listener:

```sh
curl -X POST 'http://127.0.0.1:9090/debug/wind?knots=12&from=0'
curl -X POST 'http://127.0.0.1:9090/debug/encounter?situation=port-starboard'
```

places a scripted boat to meet the first sailing player's boat (or the
boat given, with `&boat=…`), held on its course and trim for half a
minute: `port-starboard` (10), `windward-leeward`
(11), `overtaking` (12), `tacking` (13), `luffing` (15) and `capsized` (22).
It answers with where it put the boat and the Article the bump should be
judged by; hold your course. The developer panel (`?dev`) shows the wind
with any shadow, how many wakes reach the boat, its course as the Articles
follow it, and the last bump.

### Tuning

Everything is in `shared/catalog/encounters.yaml`, and the outline in
`boats.yaml`. After a change:

```sh
go run ./tools/catalog
go run ./tools/physics
(cd client && npm run art)                               # after a change to the outline
go test ./internal/physics -run 'Golden|EncounterFile' -update
go test ./internal/sim -run Fixture -update
go test ./internal/edge/edgetest -run Traces -update
```

The behaviour tests say what must stay true
(`go test ./internal/physics -run 'BoatsBump|DirtyAir|Shadow|Contact|Articles' -v`):
boats bump at every crossing angle and part, the wake follows the apparent
wind, and dirty air costs a boat a share of its way to windward (logged in
three winds). The snapshot is version 15 (8 with the pilot word, 9 with the
time aground, 10 with each boat's voyage at the edge, 15 with the rig word,
the state's rig and the kind of boat a place in the queue is to have): a
change to the courses, the pairs or the control words is a new version, and
a reset at the deploy.

## The autopilot

Every boat has one, open to every sailor. It only steers: it sets the helm
at the start of a step, the rudder follows at the sailor's rate, and the
sheet and every force stay the step's (`internal/physics/pilot.go`). A boat
on the autopilot heels, slips and capsizes as any other; with its sheet
hauled in it capsizes in a breeze. Because it is part of the step, the server
runs it for every boat and the page predicts it as it predicts everything
else; with it off the step is what it was, bit for bit.

### Modes, the law and its values

- **Wind**: it holds an angle off the **mean** wind (`Env.MeanFrom`, the
  shifts and drift without the gusts, before any other boat's shadow),
  positive with the wind over starboard. It turns with the shifts and lets
  the gusts be.
- **Heading**: it holds a compass heading; upwind, a shift shows in the sail.

The law is a course-keeper's: helm = `gain` × the angle off course −
`damping` × the rate of turn + the standing helm. The standing helm grows by
`gain` / `trimTime` per radian-second while the boat is within `trimBand` of
its course, up to `trimLimit`, and is kept as helm toward the wind, so a tack
carries it over mirrored. It is frozen while the sailor is out of the boat
and forgotten when the autopilot is switched off. Each boat's values are its
catalog's `autopilot` group (`shared/catalog/boats.yaml`).

### Ways, and the gybe inhibitor

The control carries a **way** and an **order count** (0 to 3). A count the
state has not taken is a new order: the state latches its way (`PilotWay`)
until the boat is on its target's side within `onCourse` of it.

| Way | Turns |
|-----|-------|
| Hold | The short way, never through dead downwind; a target across it is reached through the wind |
| Tack | Through head to wind, the helm up to `tackHelm`; from a run it goes all the way round |
| Gybe | Through dead downwind, the helm up to `gybeHelm` (a third, or the boom crosses hard enough to capsize a dinghy in a gale) |

The boat's tack is the side the wind comes over, except within `byTheLee` of
dead downwind, where it is the side its boom is not on. So a boat a little by
the lee steers back up without gybing, and one further by the lee has gybed
(the boom goes over by itself at about 17°). Holding, when the boat and its
target are both aft of the beam on opposite tacks, it holds the same angle on
the boat's own tack rather than gybe back or turn all the way round; the page
then takes that angle as its target, and the readout says so. A heading a
little by the lee is sailed by the lee.

Tack and gybe are not commands: they are part of the held control, stamped
with the input's tick like the helm, so the page predicts them. The page
mirrors the target as it orders the turn: the angle's sign, or in heading
mode the heading about the mean wind.

### The three words, and what the state carries

A control slot is three 64-bit words, each with the input's tick and the
slot's generation: the helm and sheet (`bus.Word`); the autopilot's mode,
way, order count and target in 65536ths of a turn (`bus.PilotWord`); and the
rig's (`bus.RigWord`): the reef, 0 full sail, 1 or 2, in two bits, and 20
spare bits kept 0 for the rig's later controls. The edge stores the rig
word, then the pilot word, then the other; the tick takes the three only
when all carry the same tick, and otherwise keeps those in force a tick
longer: a read between the stores costs a late input, never a mismatch. A
writer that steers by hand stores its word with the autopilot off and the
reefs shaken out (`Controls.StoreHand`). The frames (`Frame.Pilot`,
`Frame.Rig`), the input log, the digest and checkpoints carry every word.
The tick applies the rig word's reef as `Control.Reef`; the autopilot never
reefs.

What the autopilot remembers is in `State`: `PilotTrim`, `PilotWay` and
`PilotOrder`, so a replay from the server's state steers as the server did.
The snapshot sends them, with the pilot word in force, in a block
after the header only while any is not zero. `Out` gives `PilotHelm` (the
helm the step sailed with), `PilotOff` (how far it has to turn) and
`PilotHeading` (the heading it steers for).

### On the page

One button between the helm and the sheet says what it holds ("Off",
"Wind 45° S", "Heading 270°", "Tacking"). Tapped while off it switches the
autopilot on at the boat's angle to the mean wind, on its tack, and opens
the dial: a half-ring of the angle off the wind on the boat's side (no closer
than ten degrees inside close-hauled), or a compass rose, with the target's
mark, dragged along the ring or stepped a degree or ten either way; Tack,
Gybe, the other mode, and Off. A tap elsewhere closes the dial and leaves it
on. Touching the helm (a thumb, ←, →, A, D or C) takes the helm back where the
autopilot left it. The instruments show its state; with the Wind overlay
on, a thin arrow on the water marks the heading it steers for; the developer
panel has a line of its values.

The scripted sailors sail on it, at an angle from 45° to 160° drawn at random
on the tack they were on, the sheet set for where the boat points and eased
for the wind, tacking or gybing every one to five minutes; the staged
encounters steer by its heading mode; and `tools/loadbot -pilot 0.5` puts
that share of its players on it.

### Tuning

The values are in `boats.yaml`. The behaviour tests say what must stay true
(`go test ./internal/physics -run Pilot -v`): in the catalog's spells it holds
its angle within 1° rms and 3° at most, follows the shifts and turns with
under a fifth of the gusts' veer; it tacks and gybes in under 6 s keeping
60% and 75% of the speed; it never gybes unasked; and its helm fed in by hand
gives the same bits. After a change:

```sh
go run ./tools/catalog
go run ./tools/physics
go test ./internal/physics -run 'Golden|EncounterFile' -update
go test ./internal/sim -run Fixture -update
go test ./internal/edge/edgetest -run Traces -update
(cd client && UPDATE_RECORDING=1 npx vitest run src/sandbox)
```

## The world

A world is made from a **seed**: Port Royal's island at the centre, a dozen
or so landmark islands and about a hundred smaller ones, groups of rocks,
coasts, shallows, reefs and beaches, as a height or a depth for every
hexagon of the sea's lattice; every island named; each sea area's fetch,
the land's shelter for the wind, and where boats start. It is made once,
when a world first starts, stored in PostgreSQL as its **bundle**, and read
back at every start after; the same seed and generator version make the
same world on every machine. Boats run aground on it and stop against its
land in the physics step, which the page predicts on the chunks it is
handed, and the page draws it ([Land on the phone](#land-on-the-phone)).

### The lattice and the chunks

The land is made of the sea's hexagons (`client/src/ocean/hex.ts`):
flat-topped, 4 m across the flats, corners east and west, one centred on
the disk's centre, named by axial (q, r). `physics.HexAt` finds the hexagon
that holds a point by exact comparisons, not by rounding, so every machine
and the module agree on its edges; `client/src/predict/hex.test.ts` checks
the drawing's own `hexAt` against it on a million points, and the module
against Go's on edges and corners (`internal/physics/testdata/hex.json`).

For storing, a hexagon is also a column and a row of a grid of 4,864 by
4,224, cut into **16 × 16 chunks of 304 columns by 264 rows** (about
1,053 m by 1,056 m; `physics.ChunkOf`). 32 chunks lie wholly outside the
disk and hold nothing. A hexagon has two values: its **elevation** in
decimetres (an `int16`; the sea bed's depth as negative, stored no deeper
than 40 m; land from 0.3 m to 80 m) and its **surface**, an index into the
catalog's `world.surfaces` (sand, dune grass, grass, forest, rock, ash,
scrub, reef; the first is the open sea's bed). The **shelter** has cells of
8 × 8 hexagons, 38 by 33 to a chunk.

### Making a world

`internal/worldgen` makes it in stages, on one goroutine:

1. **Layout** (`layout.go`). Port Royal's island, 500–600 m across, its
   centre within 100 m of the disk's. The landmarks, 14 of 250–560 m
   across, their sizes spread evenly over the range, at least 1.2 km apart.
   The other islands, 90 of 30–250 m, their areas by **Korčák's law** with
   b = 0.65, stratified so that each world has the law's counts. Groups of
   rocks and islets. Each island takes the best of 16 candidate places, the
   one furthest from the land already placed, with at least 150 m between
   coasts and none in the calm water (1 NM about the centre); then islets
   fill the widest gaps left. Each island's biome is drawn by its zone's
   weights.
2. **Islands** (`island.go`), each on its own piece of the lattice, from
   its own stream, so it comes out the same whatever its neighbours. Its
   shape is a field: overlapping lobes, each an anisotropic
   Euclidean-squared distance, bays bitten into the coast, the first
   octaves of noise added, the whole **domain-warped**, a finer noise added
   after; offset so that its area is a circle's of its radius. Its height
   rises inland by its biome's profile (rolling hills, ridges, a cone and a
   crater); cliffs stand on a share of its coast, beaches on the rest; then
   **thermal weathering** to a talus of 35° and a few thousand **rain
   droplets** wear it. A landmark's shape is tried up to ten times for a
   shore of the validator's indented-ness.
3. **The sea bed** (`seabed.go`): **Dean's profile**, h = A x^(2/3), to 8 m,
   then the shelf at 1:15 to the deep, A by biome; its reach varies along
   the coast so that the shallows are not rings. Tropical islands get a
   **fringing reef** (a crest 0.3–0.5 m deep, a flat behind it, passes
   through it), sandy ones **bars**, rocky and volcanic ones **stacks**.
4. **Raster** (`raster.go`): each chunk from the islands that reach it, the
   higher ground winning where two meet.
5. **Derived** (`derived.go`): each sea area's **fetch** for a wind from
   each of 16 directions (nine radials 3° apart, upwind to the first land,
   capped at `weather.sea.fetchCap`; the rim ends nothing); the **shelter**
   (below); the **roads**: of 16 directions from Port Royal's centre, the
   stretch of water off its coast where the spawn grid's rows, laid along
   the coast, hold all 4,096 places in the fewest rows, each place in 2 m
   of water and 10 m from land. The start itself is laid after the towns
   (below).
6. **Names** (`names.go`), from the names in `namelist.go` (below).
7. **The validator** (`validate.go`): Port Royal's width, height, cliffs
   (at least a third of its coast) and the centre on it; no other land in
   the calm water; the start area's 4,096 places; every landmark reachable
   from the start in 2 m of water; no water inside the mist band further
   than 1.5 km from land; land 0.7–2.5% of the disk; each size class within
   30% of the layout's expectation; every landmark's shoreline development
   index at least 1.4; every island named, none twice; land 0.3–80 m. A
   world that fails a rule is made again from the next seed (a hash of the
   seed and the attempt), up to 20 times; the report lists every attempt
   and rule.

Every random number comes from a stream of its own, a PCG keyed by the seed
and the stage or the island, so a change to one stage moves no other's
draws. The generator follows the physics package's float rules (the
physics package's sines and logarithms, every product added to written
`float64(…)`, floats made integers only through `toInt32`); `tools/physics
-check` holds it to them, its disassembly for arm64 and amd64 v3 included.
**`worldgen.Version`** rises whenever any seed's world changes:
`internal/worldgen/testdata/digests.json` holds eight seeds' digests, and
the tests fail on a change without a new version. CI checks them on amd64
(also built `GOAMD64=v3`) and arm64.

### The biomes

Each biome is an island's terrain, in `shared/catalog/world.yaml`'s
`biomes`, drawn by zone (centre within 1.6 NM, middle to 3.2 NM, the rim
beyond):

| Biome | Height | Shape | Coast | Sea bed |
|-------|--------|-------|-------|---------|
| sandy | 1–5 m | long, curved | beaches all round | wide shallows, Dean's A 0.1, bars |
| tropical | 15–55 m | ridged, high middle | beaches in bays | a fringing reef |
| wooded | 15–50 m | rolling hills, bays | beaches, low cliffs on a tenth to a third | A 0.2 |
| rocky | 10–70 m | steep, lobed | cliffs on 60–90%, stacks | A 0.6, rock |
| volcanic | 30–80 m | a cone, half with a crater | black sand, some cliffs, stacks | A 0.6, rock |

To tune a biome: change its values, look at seeds in the preview, then
raise `worldgen.Version` and write the digests again:

```sh
go run ./tools/worldgen-preview -seeds 6 -from 1
go test ./internal/worldgen -run Digests -update
go test ./internal/worldgen -run '^TestSeeds$' -seeds 100 -v   # what pr.worldgen runs
```

### Names

`internal/worldgen/namelist.go` holds the names, a line each with its
tags: whole names for single islands, names for groups, generics and the
specifics that combine with them, and the names written as a pair. The
tests hold every tag to the world's sizes, biomes, features, zones and
tones, and no name twice; the names are the server's alone and never in
the client's catalog. Their order is part of the generator: a change to
them changes the worlds the seeds make, so it raises `worldgen.Version`.
Port Royal keeps its name; no name is given
twice in a world; a name must fit the island's size class, biome and the
features its terrain shows (`world.names.features`: cliffs, a peak, twin
summits, stacks, a reef, a lagoon; names that need birds, caves or wrecks
wait for later), its zone preferred, then drawn with each tone weighted by
zone (`world.names.tones`), at most one grim name, phantom names only in the
mist band. Whole names come first, then a specific and a generic.
Neighbours may share a name (Great and Little, …), an islet may be the Calf
of its neighbour, and names written as a pair go together.

### Fetch and shelter

The simulation gives each sea area the fetch for its wave wind's direction,
linear between the two nearest of its 16 (`physics.LandSea`), so the sea is
smaller behind land; an area of open water keeps the cap, as before.

The **shelter** is worked out once, from the land's heights, by the physics
package (`physics.ShelterDirection`): in the lee of land of height H the
wind's speed falls to 0.3 within three heights and is whole again at ten;
beside the lee, within two heights of the wind's path, it is up to 30%
faster; land on one side turns it toward the other, up to 20°. A cell's
table holds a factor and a turn for each of 16 directions, and the lee's
fetch for the waves (see [The waves' lee](#the-waves-lee)), in three bytes,
and travels in its chunk. `physics.WindAt(t, x, y, shelter)` applies it
after the gusts and before the refuge, bilinear between cells' centres and
linear between directions; nil, or a chunk not held, is open water, and the
wind is bit for bit what it was.

### Running aground

`physics.Step` takes a `*physics.Ground`, a view of the chunks' elevations,
nil for open water (and a chunk the view lacks is deep water). As a step
begins it reads the bed under the bow, middle, stern, board and rudder:

- where the water is shallower than a foil reaches, the foil is **pushed
  up**, and only what is left of it in the water works: leeway grows;
- where it is shallower than the hull, the hull **drags on the bottom**,
  Coulomb's friction of its surface (`world.surfaces`' `friction`: sand 0.4,
  rock 0.6, reef 0.5) times the weight it carries;
- after the substeps, the hull's outline against each land hexagon about it,
  by separating axes as between two hulls, an impulse against a body that
  does not move (restitution 0.3, friction 0.2) and the hull pushed out:
  after a step no hull is in land.

`Out` gives `Depth` (the water under the board), `Aground` (0 afloat, 1 on
the bottom, 2 against land) and `PushedOff`. A boat aground and slower than
0.2 m/s for 5 s is **pushed off** by its sailor (`State.GroundTimer` counts
the steps): moved to the nearest hexagon within 40 m with 1 m of water and
no land beside it, or on a shore too gentle for that the deepest within
reach, at rest, pointing 10° off close-hauled on the tack that leads away
from where it lay. Every value is in `world.yaml`'s `grounding`. The
scripted sailors do not steer round land: one aground for 30 s leaves and
joins again. `go test ./internal/physics -run 'Beach|Cliff|LeeShore'` sails
onto a beach, into a cliff and off a lee shore.

### In the module

The module holds nine chunks of ground and of shelter (`groundChunk`,
`shelterChunk`: give a slot to a chunk by number and fill its memory),
`groundUse` and `shelterUse` say whether steps and `windAt` read them, and
`hexAt` answers for the lattice; the page fills the slots about its boat
([Land on the phone](#land-on-the-phone)). The golden scenarios
`ground-beach`, `ground-reef`, `ground-cliff`, `ground-pushoff`, `lee` and
`shoal` sail on terrains Go writes to
`internal/physics/testdata/ground/*.terrain` (`go test ./internal/physics
-run Golden -update`), natively, under Node and on the developer page.

### The bundle

A world's bundle is its **records** (the islands, groups, fetch table,
start area, places, lights and towns, as JSON), its **report**, and **256
chunk payloads**: gzip at level 6 of a header (magic, format, chunk,
generator version, world id) then the elevations column by column, each as
its difference from the one before, the surfaces, the shelter (a bitmap of
the cells with a table, and their tables), from format 2 the towns'
buildings and harbour in the chunk (see [Harbours and towns](#harbours-and-towns)),
and from format 3 the features' roofs and parts (see [Features and flora](#features-and-flora)).
From format 4 the shelter's tables hold three bytes a direction, the third
the lee's fetch for the waves (see [The waves' lee](#the-waves-lee)).
A payload of another world, chunk or generator, or of a format not known,
is refused. In PostgreSQL (`00005_world_bundle.sql`): `world.seed` and
`world.generator`; `world_bundle`, one row a world; `world_chunk`, a
payload and its SHA-256 a chunk, stored out of line and not compressed
again; `place`, each island and group with its name. All partitioned by
world.

`keel serve` reads the active world's bundle as it starts. A world with
none gets one first: from its seed, or `KEEL_WORLD_SEED`, or one drawn
from `crypto/rand`; made on one goroutine while the heartbeat beats and
`/readyz` says "waiting for the world's terrain"; stored in one
transaction fenced by the lease, as the world's writes are; then read back.
A world's terrain is never made again. The input log's header names the
world's seed, generator and terrain digest (format 7); `keel replay` makes
the terrain again from them when its generator is the log's, and checks the
digest, or reads it from `-world FILE`.

```sh
go run ./cmd/keel worldgen -seed 7                    # the report's summary; exits 1 if no attempt passed
go run ./cmd/keel worldgen -seed 7 -out .dev/7.bundle  # and the bundle as a file
go run ./cmd/keel worldgen -seed 7 -report            # the full report, as JSON
go run ./cmd/keel replay -world .dev/7.bundle keel.log
```

### The preview

```sh
go run ./tools/worldgen-preview -seed 7             # .dev/worldgen/chart.svg and index.html
go run ./tools/worldgen-preview -bundle .dev/7.bundle
go run ./tools/worldgen-preview -seeds 6 -from 1    # seeds 1 to 6 side by side: seeds.html
go run ./tools/worldgen-preview -seed 7 -island 3   # island 3 at the lattice's resolution
go run ./tools/worldgen-preview -seed 7 -town 0     # Port Royal's town at the lattice's resolution
```

The chart shows land by height and the sea by depth, coasts, the names
(a group's, not its rocks'), the start area, the calm water's, the mist
band's and the edge's rings, and a scale; the page adds the rules, every
island and group, and layers for the surfaces, each area's fetch and the
shelter for a wind from a chosen direction. Its tests hold seed 7's chart
and page to digests (`go test ./tools/worldgen-preview -update` writes them
again).

### Land on and off

`KEEL_LAND=off` makes, stores and loads the terrain, and sails it as open
sea: no grounding, the open sea's fetch, no shelter, no chunks handed, and
the Welcome says so (`land` false), so a phone never draws land the server
does not sail. Land is on everywhere else; the browser tests' keel
(`tools/e2e`) keeps it off, so that their boats start on the spawn grid.
`KEEL_WORLD_SEED` is the seed of a world whose terrain is not made yet; the
local cluster sets 1, and `tools/dev` passes both through from its
environment.

## Land on the phone

The server hands a game connection the address of a chunk of the land
only when its boat could see something in it; the page fetches it, keeps
it, builds it into a mesh of hexagonal columns that rises over the horizon
with the dome, draws the shallows, surf and the lee on the sea's tiles, and
steps its prediction on the same ground and shelter as the server.

### What a boat is handed

`internal/edge/chunks.go`: a chunk is handed when its outline is within
**300 m** of the boat; or one of its cells (the shelter's 8 × 8 hexagons)
holds land H high within **√(2R·80) + √(2R·H) + 100 m**, the dome's sight of
it from the highest the camera goes; or sea bed shallower than **10 m**
within the far sea's reach from there (**696 m**) plus 100 m. The server
cannot know where the camera is, only how high it can go. Each cell's
highest land and shallowest bed are found once at start; the boat is looked
at when it joins and whenever it has moved **20 m**; each chunk is handed
once a connection, nearest first, in a `Chunks` message (numbers and
paths). A look over all 256 chunks takes about a microsecond, and one that
finds nothing allocates nothing. The numbers are `world.handout` in
`shared/catalog/world.yaml`, the dome's radius and the far sea's reach with
them, which the client's tests hold to the page's. A chunk is about a
kilometre square, so a modified client knows of land a few hundred metres,
and at most about 1.4 km, before it could be seen; never further.

### The addresses, and serving them

`/w/<world id>/c/<n>.<mac>.bin`: mac is the first 128 bits of HMAC-SHA-256,
under the world's **chunk key**, of the world's 16 bytes and the chunk's
number (two bytes, little-endian), in unpadded base64url. The key is 32
random bytes in `world_bundle.chunk_key` (`00006_chunk_key.sql`), made with
the bundle; a world stored before keys gets one at its next start, in one
statement fenced by the lease. It is never logged or sent. The server sends
whole paths; the client never makes one.

`GET /w/{world}/c/{file}` (`internal/api/chunks.go`) needs no session and
reads no database: the payloads are held in memory (about 2.1 MB). A good
address answers the payload with `Cache-Control: public, max-age=31536000,
immutable` and no cookie; HEAD, ranges and `If-None-Match` work; any other
address under `/w/` (another world, a chunk off the grid, a mac one bit
wrong, by `hmac.Equal`) answers 404 with `Cache-Control: no-store`.
`robots.txt` keeps crawlers off `/w/`. The access log records the route,
never the address. Cloudflare caches `/w/` as the origin says (a rule beside
`/assets/`), with Smart Tiered Cache on (`infra/tofu/rules.tf`), so the
origin sends a chunk about once. Vite proxies `/w/` in development.

Metrics: `keel_chunks_handed_total`, `keel_chunk_requests_total{result="ok"|"refused"}`
and `keel_chunk_bytes_total`, the origin's bytes, which are Cloudflare's
misses: handed against requested says how well the edge caches.

### The mesh worker

`client/src/workers/mesh`: given a chunk's path, it looks it up in
**CacheStorage** (`chunks-<world id>`, every other world's deleted on a
Welcome of another), else fetches it and keeps it; unpacks it with
`DecompressionStream('gzip')`; checks its header (magic, format, the
world's id, the chunk's number), refusing anything else; builds its mesh;
and transfers the mesh, the elevations, surfaces and shelter to the page.
A fetch that fails is tried again after 1, 2, 4, 8 and 16 s, holding up no
other; a 404 is final. Without CacheStorage, every chunk is fetched. The
page (`client/src/land/land.ts`) asks for at most **four** at once, nearest
first, lets a chunk's mesh go beyond **2 km** and its grids beyond
**1.5 km**, and asks again (from the cache) if the boat comes back
(`world.look.keepMeshes`, `keepGrids`). The worker remembers each chunk's
edges, so a chunk built after its neighbour draws no wall where their land
meets.

### The land's mesh and look

Each chunk is **one mesh**, in the chunk's own coordinates from its
south-western hexagon (exact in 32-bit floats anywhere on the disk): each
land hexagon a column, its top a hexagon of four triangles at its drawn
height, its sides only toward lower neighbours, down to **2 m below the
sea** at the shore. Heights are drawn in **terraces of 0.8 m**, to the
nearest (land under 0.8 m at its own height); the physics never sees them.
Port Royal's chunk is about 82,000 triangles and 3 MB of buffers, built in
about 6 ms under Node. Each vertex carries its surface's colour
(`world.surfaces[].look`, top and side, the side darker toward its foot,
each hexagon shaded a little its own way), and whether it is a top; the
material (`land/material.ts`, from the factory, with the bend) draws the
tops with the sea tiles' dark seam and lit bevel, found in the fragment by
rounding to the lattice, and lights everything by the hour, flat-shaded;
no textures. A mesh is drawn only when it is in the camera's view, its box
widened down by the dome's drop, and its highest land is above the horizon
from the camera. Solid things, land and boats, fade toward the horizon by
**Koschmieder's law**, keeping exp(−3.912 d / V) of their contrast, V = 6 km
(the daylight table's `visualRange`); the sea keeps its own blend.

### The sea against the land

- **The ground window** (`land/ground.ts`): a texture of 448 × 384
  hexagons about the camera (about ±775 m), a texel each: the depth in
  decimetres, the land's height, the bed's surface; filled from the grids
  held, moved when the camera has gone 200 m.
- **Waves feel the depth** (`ocean/shore.ts`, `physics/sea.go`): the boat
  band at a hexagon is scaled by f = min(1, γ h / Hs), γ = 0.5
  (`weather.sea.breaking`; Hs/h of 0.4–0.5 in the inner surf zone), 0 on
  land; where h ≥ Hs/γ f is exactly 1 and nothing changes, bit for bit. The
  physics step scales the effective wave under a hull by f at its hexagon,
  `SeaSample` and `WaveUnder` the same, so the server, the prediction and
  the GPU agree. The tile pass scales each tile's plane by f at its centre
  and writes each tile's depth, f and land to a third block of rows; a tile
  over land is not drawn; the far sea is capped per vertex.
- **The shallows**: the bed's colour (`world.surfaces[].look.bed`) through
  the water by exp(−2 K h), K = 0.15 /m (`world.look.attenuation`).
- **Surf**: where f < 1 the waves break: foam in bands that run shoreward
  once a peak period, placed by the depth so that they follow the coast,
  more on a surface with a `crest` (the reef's), less in the lee, held
  within each tile.
- **The lee** (`land/shelter.ts`): the shelter's factor for the mean wind
  over 64 × 64 cells about the camera, from the module (`shelterGrid`),
  refreshed once a second or when the wind turns 5°; it scales the gust
  patches, the ripples and the whitecaps. The wind readout, the gust ring
  and dirty air read the sheltered wind (`windPoint`, `windSample`).
- **The waves' lee**: the boat band itself is calmed in the land's lee,
  on the server, in the prediction and on the tiles alike (see [The waves'
  lee](#the-waves-lee)).

### The prediction on land

On a Welcome with `land`, the page writes the catalog's grounding into the
module and turns on `groundUse` and `shelterUse`; the **nine slots** follow
the boat's chunk and its neighbours, written from the grids held. A chunk
not held is deep water and open wind, and the server corrects whatever
differs. The snapshot carries `GroundTimer` in a ground block while it is
not zero (layout 7 on), so the phone pushes off on the server's tick:
`internal/edge/edgetest` sails a boat onto a beach and off it with no
correction. On the phone: a **scrape** as the hull first runs onto a soft
bottom, a **knock** against land or rock (`art/sound/scrape.json`,
`audio/ground.ts`), the camera's **shake** against land, **"Aground"**
while it lies there, **"Pushed off"** after a push, and the boat drawn at
once where it was pushed, not slid there. The start screen gives way once
the chunks handed within 300 m are had, or after 3 s. A boat restored from
a checkpoint onto land starts again at the start.

### Looking at it

```sh
go run ./tools/dev -world 7      # writes .dev/worlds/7.world, then:
# https://localhost:5173/?sandbox&world=7   seed 7's world in the sandbox, no server
curl -X POST 'http://127.0.0.1:9090/debug/place?east=500&north=71&heading=270'   # with KEEL_DEV_COMMANDS=1
```

`?sandbox&world=<seed>` sails a world file offline: the boat at its start,
its chunks handed by the server's rule written again in TypeScript
(`land/handout.ts`, held to Go's by `internal/edge/testdata/handout.json`).
`POST /debug/place` (internal listener, `KEEL_DEV_COMMANDS=1`) moves the
first player's boat, or the account's given as `account=`, to a point at
rest. The developer panel lists the chunks handed, held, built and drawn,
fetched and cached, and their times. `client/e2e/land.spec.ts` runs on seed
1's world, which `pr.render` makes in the job.

### The camera against the land

The chase camera keeps out of the land by a **spring arm**
(`render/camera.ts`, as Unreal's spring arm and Cinemachine's deoccluder
do): each frame its line from the point it looks at, 1.8 m above the boat,
out to where the player's view puts it is marched in steps of at most 1 m,
and it stands at the farthest point clear of every solid by **0.5 m** all
the way from the look point. So it is never in the land nor under it, its
0.2 m near plane never cuts a wall, and the land never stands between it
and the boat. It comes in at once, the frame the land comes into its line,
and goes back out by a critically damped spring, settled in **0.6 s**,
never past the view. Where the clear reach is under **4 m** it rises at
the same azimuth, to the first of six elevations up to the highest that
reaches 4 m, or the one that reaches farthest; under a roof that is no
help, and it stays at its reach, however short. The player's view, its
rest and its ease back are never changed by the land: the arm only
shortens and lifts it while it must. It works the same for the opening
view, the descent, another's boat watched and the gaze lifted to the sky;
the camera held going over the lip is left where it is. Away from land it
is not there: the camera stands where it stood without it, to the bit.

The **solids** (`land/solids.ts`) are the land's columns, each hexagon to
the higher of its elevation and its drawn terrace; the roofs, from their
undersides to their tops; the buildings, each a box turned by its heading
from its plot's level to its top and chimney, its eaves a tenth beyond its
walls; and the lighthouses' towers. Trees, bushes, props, boats and the
sailors are not solid. Where no grids are held it is the open sea. Each
chunk's grids are indexed as they arrive, in blocks 16 m square holding
the highest top of anything within 1 m of them and the buildings that
are, and dropped as they are let go; a lookup reads the hexagon under the
point and those beside it within the radius, and allocates nothing. The
arm costs about 1 to 4 µs a frame on the Mac at Port Royal, the camera at
160 m included. The **free camera** keeps 2 m above the highest solid
within 0.5 m of its point, and under a roof 0.5 m below its underside or
over its top, whichever is nearer.

```sh
go run ./tools/dev -world 1                       # then, in a calm on seed 1's world:
# https://localhost:5173/?sandbox&camera=stack     beside the 24.5 m stack south-west of Port Royal, the camera through it
# https://localhost:5173/?sandbox&camera=cliff     under Port Royal's 18 m northern cliffs, the camera into them
# https://localhost:5173/?sandbox&camera=harbour   in the cove on its western shore, the camera among the houses above
# https://localhost:5173/?sandbox&camera=arch      under an arch's span, the camera up along it into its rock
```

Each scene holds the camera at a view that goes into the land without the
arm; drag to swing it round. `client/e2e/camera.spec.ts` swings it round
each scene in 10° steps at its lowest, resting and highest elevations and
at 5, 16 and 80 m and checks every eye and line against a lookup of its
own over the grids read back, sails past the stack, compares the open sea
with the arm off to the millimetre, and flies the free camera at the stack
and into a house.

## The edge

The disk ends at the lip of the falls, `world.disk.radius` (8,334 m, 4.5
nautical miles). The outer waters run toward it: a current carries boats
round the disk and out over the lip, the falls draw the air toward it, a
mist band thickens over the last 556 m so the lip shows only close by, and
the sea pours over it. A boat whose centre crosses the lip goes over: it
falls for five seconds, seen by everyone near, then starts again at the
start.

### The current and the falls' draft

`physics.CurrentAt` (`internal/physics/current.go`): a **circulation** round
the disk, its way drawn per world (1 clockwise seen from above, −1 the
other), nothing within 1 NM, 0.2 kn at 1.4 NM and 0.5 kn from 3.5 NM; and
the **drain** out toward the lip, from 3.5 NM, 0.6 kn at 4.2 NM and 2 kn at
the lip; each linear between its points (`weather.current` in
`shared/catalog/weather.yaml`). Both fall off in water shallower than 3 m,
in proportion to the depth at the boat's hexagon, and are nothing over
land; a chunk the ground lacks is deep water. The refuge's water, with
every start place in it, is still, so every scenario and recording near
the centre steps as before.

The step feels the current (`Env.CurrentEast`, `CurrentNorth`) as it feels
the waves' orbital motion: the hull and foils meet the flow through the
water, the state stays over the ground, and the added masses' share of the
terms of turning is of the velocity through the water (the relative-
velocity model of marine craft in an irrotational current, Fossen 2021).
The wind's height profile grows from the water's surface, which moves: 10 m
up the air is the wind over the ground, and at the surface it moves with
the water. A current of exactly nothing changes no bit. A boat in a
current, in air moving with it, is carried at its speed; a boat sailing in
one is the same boat in still water in the wind over the water, carried
(`current_test.go`).

The **falls' draft** (`weather.disk.fallDraftFrom`, `fallDraft`): from
nothing at 4.2 NM to 4 kn at the lip, linear, blowing toward the lip, added
to `WindAt` after the refuge, in steady spells too, and to the mean wind
the autopilot steers by; not to `MeanWindAt`, the sea's.

The circulation's way is drawn from the seed of the world made, on a
stream of the generator's own, and kept in the bundle's records but not in
its digest: a bundle stored without it is given the same way when loaded.
`Welcome.circulation` tells the page; the current itself is never sent: the
page works it out from the way, the drain and the ground it holds, as the
server does.

### The lip, going over, voyages and approaches

`physics.OverEdge`: x² + y² ≥ R², the products as the module rounds them,
so the server and the phone name the same tick. After the contacts, the
tick's **rules** phase (`internal/sim/edge.go`) sends each boat at or
beyond the lip over it: it is not stepped, touches nothing and casts no
shadow for `world.edge.fall` (5 s, 150 ticks), its state held as it went
over, and every view still holds it (view flag bit 3, falling). In the
inputs of the tick its fall ends, it starts again at the world's start, at
rest, the same boat in the same slot, its autopilot's memory, ground timer
and course cleared and its pairs begun afresh, on the controls it held. A
checkpoint taken mid-fall restores the boat at the start.

A **voyage** runs from a boat entering the water (joined, or started again
after going over) until it leaves, expires or goes over. An **approach**
begins as it enters the mist band and is survived 20 m back out of it
(`world.edge.clear`) or when its voyage ends afloat; going over ends it
unsurvived. Each slot keeps the approach under way and the least of the
voyage's survived ones (`bus.Voyage`, in the snapshot's format 10 and, once
it holds anything, in the digest). Going over writes an **`over`** event
where the boat crossed; a voyage's end writes one **`approach`** event with
its closest survived approach and where it was (`00007_edge.sql`: the two
kinds and a `distance` column). Metrics: `keel_falls_total`,
`keel_approaches_total`, and the `rules` phase in
`keel_sim_phase_duration_seconds`.

The snapshot (from layout 8) carries an **over block**, the tick the boat went
over, while it falls. The page's prediction checks `over()` after each
step: a boat that crosses is held there, unstepped, as the server holds it;
a snapshot after the fall without the block is the boat back at the start,
and the prediction starts again from it, once. `trace-over.json` holds the
Go client's run over the lip, which the page's tests replay.

### The way home, and a boat taken out from the start screen

**`home`** (`Command.home`, `internal/edge/home.go`) lifts the boat a
connection sails, its own, to the start off Port Royal: the menu's
Back to Port Royal, after its question. The edge sends `bus.Lift`, and the
simulation (`sim.lift`) retires the boat from the race it sails in, if
any, ends its voyage with **`EndLifted`** (the log's `lifted`, "Lifted
home to Port Royal", migration 00043), and starts it again as a fall over
the lip ends (`startAgain`): the same boat in the same slot, at the start,
at rest, its course cleared, on a new voyage that is not placed, so it
earns; those aboard stay aboard. The edge answers with **`Lifted{tick}`**,
to the connection and to everyone aboard; the page covers its screen (the
cover and its gate, as a change of boat does) until its first snapshot of
that tick or later is drawn, and the prediction starts afresh from it. An
account is lifted **at most once a minute** (`edge.LiftEvery`, kept by the
edge, not the simulation, so a replay needs nothing of it): a second
inside the minute is answered `Lifted{soon: true}` and nothing is sent to
the simulation ("You were lifted a moment ago."). A connection aboard
another's boat, watching or with no boat is answered `Lifted{}`. A boat
falling over the lip is on its way home already, and is not lifted. The
input log records a Lift as its boat (format 23). Machine sailors have no
`home`: `boat` with `action: "leave"`, then any call that sails, starts
them again at the start.

**Change boat**, under Back to Port Royal in the menu while the player
sails their own boat, asks first ("Your boat comes out of the water and
this voyage ends…", and what else racing or with shipmates aboard), then
takes the boat out by `POST /api/me/ashore`, marks the tab
(`sessionStorage`'s `keel.changeBoat`, read once: `markChangeBoat`,
`takeChangeBoat` in `account/boatchooser.ts`) and reloads: the start
screen opens on the fleet's boats to choose from, and Set sail starts the
one chosen afresh off Port Royal. A boat that could not be taken out is
said in the question, which stays.

**`POST /api/me/ashore`** (`internal/api/me.go`, the edge's `TakeOut`),
behind a session, human accounts only (403 `ai-account`), takes the
account's boat out of the water at once, with no grace, as a watch does:
one in its grace after its page closed, or one sailing on another screen,
whose connection is closed with 4003 and "Your boat was taken out of the
water on another screen." (`edge.ReasonTakenOut`), so that screen shows it
and goes to its start screen. Those aboard go ashore at the nearest port,
as for any boat that leaves. It answers `{"out": true}` once the world no
longer holds the boat, so `GET /api/me` then says it is not at sea (503
after 5 s), and `{"out": false}` with no boat in the water. The start
screen calls it after "Take your boat out of the water?": before a change
of boat or of look is saved, before a watch, and for Start again at Port
Royal, which then sets sail at the start. Set sail alone sails the boat on
where it lies.

### The mist, the lip and the falls, drawn

- **The mist** (`client/src/edge/mist.ts`): over the clear air's haze, a
  density rising linearly across the band from nothing to the lip's
  (visual range `world.edge.mist.range`, 300 m) and thinning with height as
  e^(−z/40 m); beyond the lip the lip's, and below the sea it does not
  thin. A colour keeps exp(−τ) of its contrast, τ the integral along the
  ray from the eye (Beer–Lambert), taken at sixteen points crowded toward
  the eye (`mistAlong`; the light let through within 0.02 of a 4,000-step
  integral's along the rays the game draws), once a vertex, in the scene's
  fog node, the sea's tiles and far sea, and the sky, whose sphere's rings
  crowd toward the horizon. It is worked out only while the camera is
  within 4 km of where the drain begins (`edgeLook.near`, the turns of a
  loop), so far from the edge no shader works it out; and a short loop
  keeps the shaders quick to compile on CI's software renderer. Its colour
  is the light table's `mist`, by the hour, beside the horizon's. The
  weather's fog and rain join its optical depth (`render/fog.ts`), and the
  rules integrate the same density along a lookout's line at the same
  sixteen points (`physics.OpticalDepth`).
- **The lip** (`edge/lip.ts`): the sea's lattice stays fixed; a tile whose
  centre is at or beyond the lip is not drawn, the tiles within a tile of
  it sag and tip outward (`world.edge.look.lip`), and the far sea is cut
  there.
- **The falls** (`edge/falls.ts`), drawn while the camera is within 700 m
  of the lip: the **curtain**, a ribbon of 150 × 40 vertices along the lip
  about its point nearest the camera, by the time since the brink (−3.5 s
  to 10 s), leaving at the waves' height, carried out by the drain and
  curving further, falling at 3.9 m/s², whitening, taking the mist's colour
  and fading; and the **slabs**, two in flight from each lattice cell of
  the ring just beyond the lip within 400 m, riding the curtain until let
  go, then tipping, spinning and falling at 3 m/s² until gone. Both are
  functions of world time and the lattice alone (world time reduced on
  the CPU), so every page draws the same falls (`world.edge.look`).
- **The foam lines** (`edge/lines.ts`): dashes along the drain, about 12 m
  apart, carried out at its speed by its closed-form travel time τ(r) less
  world time, from where it passes 0.3 kn; foam, held in the tiles.

### Going over, on the screen

While the hull overhangs the lip it is drawn pitching over the brink. When
it goes over, **"Over the falls"**, the camera holds where it was and
looks after it, the boat is drawn falling as a slab, and the screen fades
to the mist over the third second; back at the start, **"Back at Port
Royal"**, the autopilot off and the helm centred, the screen fading back.
With reduced motion the fade comes at once and nothing is followed. Other
boats are drawn falling from the frame they are flagged in. An approach
survived on the boat's own track is told: **"Closest to the edge: N m"**.
There is no distance to the edge on the screen: the mist, the lip and the
sound are the warnings.

**The falls' sound** (`art/sound/falls.json`, `audio/voices.ts`): a low
band of noise, a line source whose level falls 3 dB per doubling of the
distance to the lip, heard from 1 km, its highs absorbed with distance (ISO
9613-1's figures), panned toward the nearest point of the lip, loudest
while falling.

### Looking at it

```sh
# https://localhost:5173/?sandbox&dev          the developer panel: "Jump to the rim" (8,300 m)
# https://localhost:5173/?sandbox&edge=off     no mist, lip or falls (tests whose subject is elsewhere)
go run ./tools/polar -edge                     # the line of no return, in flat water and in spells
```

The sandbox keeps the rules itself: a boat over the lip falls, then starts
again at its start (`world.edge.fall`); its current runs the world file's
way, or clockwise. The developer panel shows the distance inside the lip,
the current's drain and circulation, the draft, the mist's visual range at
the boat and the falls drawn. `client/e2e/edge.spec.ts` checks the mist,
the lip, the falls on two pages, going over and coming back, and takes the
pictures. `go run ./tools/polar -edge` finds the **line of no return**: at
each distance inside the lip the best of seventeen courses on the
autopilot, sailed two minutes in that place's wind, current and sea; the
least distance from which it gains ground, in each regime's spells and in
a steady wind in flat water, and a capsize 150 m inside the lip recovered.

## Places and lights

Besides its islands a world has **places**, the catalog's kinds
(`world.places.kinds`): ports, fishing villages, lighthouses, anchorages,
coves, lagoons, reefs, sandbars and wrecks, each put where the land and
the sea bed make it true and each named; and **lighthouses**, each with a
light of its own character. They are made with the world, after its
terrain and its islands' names (`internal/worldgen/hazards.go`,
`places.go`, `lights.go`, `placenamer.go`), and saved in its bundle's
records and the `place` and `light` tables (`00009_places.sql`).

### Offshore hazards

The terrain gains what the lights mark (`world.hazards`): **offshore reefs**,
a platform awash with a fore reef falling outside it, and **sandbanks**, a
low dome of sand with a few metres over it, each an ellipse with a
roughened outline on a grid of its own laid over the sea bed, in deep water
at least 300 m from land and 1 km from each other, two of each beyond
3.6 NM. Each has a **rock** of a few hexagons, 2–3 m high, that its light
stands on, as real hazard lights stand on the hazard; a fringing reef far
enough out to be lit gets a rock on its crest, on the side toward the rim.

### Sites

Each kind has a **site rule** (its kind's `site`; code reads the rule, never
the kind's id), from Smyth's *Sailor's Word-Book*:

- **Port**: on a landmark island outside the mist band, the stretch of its
  coast with the least mean fetch over the 16 directions where water 4 m
  deep lies within 300 m of the shore, reached from the start in 2 m of
  water. Five a world, chosen so that each brings a second light to the
  most water no light but Port Royal's reaches yet (the edge ring and the
  offshore hazards counted, the hardest water first), at least 1.2 NM
  apart.
- **Fishing village**: on a small or larger island without a port, on its
  beach (the biome's beach surface, where it is not bare rock), with the
  most shallows under 10 m off it, its fishing ground; at least 600 m from
  each other and the ports.
- **Anchorage**: on a 40 m grid, water 3–12 m deep near land on a sandy bed
  (the nearest island's biome's bed), no water under 2 m within 60 m (room
  to swing), sheltered: **snug** where the fetch is under 600 m in 6 of the
  16 directions, **good** in 4 (an island off an anchorage covers at most
  about a third of the horizon); the snug first, 500 m apart.
- **Cove**: a bay found by closing an island's coast with a disc of 100 m,
  narrower at its mouth than it runs inland, 40–200 m across, with 2 m of
  water at its mouth.
- **Lagoon**: the water behind each fringing reef 40 m wide or more.
- **Reef**: each fringing reef whose crest runs 300 m or more, and each
  offshore reef. **Sandbar**: each sandy island's bar, and each offshore
  bank.
- **Wreck**: a ship lost on a reef, a bar or a rock, stranded on it
  (heeled) or sunk in 2–8 m of water near it; eight a world, two of them in
  the mist band: her name, rig, cargo and how long she has lain.

What a site **offers** names is kept in its record: its qualities (a cove's
size, a reef's site, an anchorage's shelter, a point's height) and what it
shows (its island's features, a beach, mangroves on a tropical shore, a bed
of sand or rock, deep water, a wreck).

### Lighthouses

Port Royal's, a 60 m tower on its island's highest ground within 100 m of
the coast; each port's, 30 m, on the point nearest it (coast with water
over 55% of the ground within 40 m); **the edge ring**, eight 30 m towers
each on the outermost land within 15° of its bearing (the first drawn per
world), at least 300 m inside the lip; and the hazards', 15 m, on every
offshore hazard's rock and on the rocks and fringing reefs beyond 3.6 NM,
one light for hazards within 400 m of each other (`world.lights`).

Each light has a **character** of its own from `world.lights.characters`:
IALA's classes within the limits of Recommendation E-110, none the buoyage
system keeps for its marks, no fixed light; Port Royal's is the same in
every world (`mainPortCharacter`, Fl(3) W 15s). Lights whose ranges overlap
differ in class, number in a group or colour (IALA G1116), colour only on a
hazard; drawn by backtracking, with a phase each so that lights do not
flash together. A character is its light and dark in turn, in ms; a light
shows its step at (world time + phase) mod period, in whole microseconds
(`internal/light`; the page's copy is `client/src/lights/character.ts`,
held to `internal/light/testdata/schedule.json`, which
`go test ./internal/light -run Golden -update` writes).

**Range and brightness**: nominal ranges (Port Royal 4.5 NM, ports 2.5,
the edge ring 2, hazards 1.5; red and green half), and Allard's law,
E = I e^(−τ) / d², τ the optical depth along the line (IALA R0202): each
light's intensity falls to night's threshold, 2 × 10⁻⁷ lux, at its range in
the clear air (`clearAir`, 4.5 NM, Koschmieder's 3.912 / σ as every
visibility in the game), and the glow drawn grows with E over the
threshold, the day's 1 × 10⁻³ lux by day. A light is lit while the sun is
down at it and while the visibility at it is poor or worse; its loom
vanishes in fog. Each lighthouse also sounds a fog signal (see Fog,
visibility and lightning).

### Names

The namer goes on after the islands, kind by kind (`placenamer.go`, the
lists in `placenames.go`): a whole name that fits the place (its
qualities, its island's biome or `any` offshore, what it shows), preferring
its zone, the tones weighted by zone; then a specific and a generic, no
specific twice on one island; then the island's own name before a generic
(Nevis Road). No name twice in a world. A wreck is named by her ship, the
world's ships mixing their kinds of name; a reef with a wreck may take her
name (`world.names.wreckReef`); a light is named after its site: its port,
its hazard, its rock or group, or a point of its island's coast, with
*Light*.

### On the wire

Places reach a phone **only with the chunk they stand in**: a `Places`
message after that chunk's `Chunks`, each place once (`internal/edge/places.go`).
Lights reach it **by range**: a `Lights` message once the connection's eye
(its boat, or its free camera) is within a light's range, and a drop once
it is 200 m beyond it; Port Royal's comes in the `Welcome`. Neither carries
a name: the world page has the names, and players learn them when they
chart a place.

### On the phone

`client/src/render/lights.ts`: **towers**, stone with an iron gallery, a
glass lantern and a copper cupola, banded by their daymark, one instanced
draw; the dome hides a tower below the horizon as it hides the land. **The
lights**: lit while the sun is below the horizon at the lighthouse, coming
on through its last degree; a flashing light's flash rises and falls over
15% of it, an occulting or isophase light is cut sharply; two faint beams
turn with a flashing light's flash within 1.5 km. A light whose lantern is
below the horizon (further than the eye's horizon and the lantern's
together, √(2 R h) each) shows as its **loom**, a glow on the horizon at its
true bearing, flashing its character; the mist band dims both by the mist
along the ray. Glows, looms and beams are one instanced draw.
`client/src/render/wrecks.ts`: each wreck built from her rig and age, a
fresh one whole with her masts, an old one's masts stumps, of the oldest a
few ribs; stranded on the bottom heeled, or sunk a few metres down, seen as
a shadow on the sea dimmed by exp(−2 K h), a fresh one's masts standing out
of it. Wrecks are not solid. Every wreck is one mesh, every shadow another.

### Looking at it

```sh
go run ./tools/worldgen-preview -seed 7        # places, lights, their names and characters; a ranges layer
go run ./tools/worldgen-preview -seeds 8       # counts by kind, and lights, for each
go run ./tools/dev -world 7                    # then https://localhost:5173/?sandbox&world=7: places and lights offline
# https://localhost:5173/?sandbox&world=7&sky=midnight   at night
```

The sandbox hands a world file's places with their chunks and its lights by
range, as the server does. The world page lists every place and light with
its name, a light's character as charts write it (*Fl(3) W 15s 85m 4.5M*)
flashing beside it by the world's clock, and draws them on the map.

### Beginning a new world

A world's terrain is never made again, so a changed generator wants a new
world. **"Begin the next world now"** on the world page (`POST
/owner/api/world {"number"}`, the active world's number typed) ends the
active world a second later and begins the next in the running process, as
its scheduled end would (see [The weekly world](#the-weekly-world)): the
next world made first if it is not, from a new seed (or `KEEL_WORLD_SEED`).
The new world ends at the schedule's end at least a day away. The ended
world's data stays in its partitions until its keep is over.

## Harbours and towns

Every world's Port Royal has a harbour carved into its island, and a town
on the slope behind it; every port has a smaller town at its quay and
pier, and every fishing village its stages, flakes and huts above its
beach. The towns are the ground the physics knows: streets, quays and piers
are hexagons with surfaces of their own, levelled into the land's
terraces, and a boat meets a quay or a pier as it meets land.

### Port Royal's harbour

`internal/worldgen/harbour.go` carves it into the island's shape before
its heights are raised, so its slopes rise from the harbour's shore as from
any coast: a **basin** whose radius wanders by a few harmonics, its centre
off the island's toward the bearing that leaves the most land round it; a
**narrows** from the basin out to the open sea, widening outward, its
middle third dredged; a **mole** of dressed stone along the narrows' inner
side. Tries of the basin are drawn from the harbour's own stream, each at
16 bearings, and the best kept; if none fits the island's shape, the island
is drawn again from its own stream, up to `harbourShapes` times. The basin
is deep enough for a tall ship (`world.mainPort.harbour`), with a turning
circle clear in its middle. Its cliffs are counted on its outer coast, the
harbour's shore and the 30 m about it left out.

### Sites with room

A port's site needs deep water within a pier's reach of its quay, along
one of the lattice's three axes out from the shore, and gentle land about
it, reached over land from its shore (`roomOf`): not the land across a
bay. A village needs room within its reach. The ports' lights' cover
chooses among each landmark's best site on each of six sides.

### A town's plan

`town.go`, `townplan.go` and `townplaces.go` lay a town out as the
period's harbour towns grew: the **quay** along its water (a quay's height,
dressed stone, its foot dredged), the **square** on it where the town's arc
is middlemost, the special buildings (the harbourmaster's house on the
square, the church on the highest ground near it), **contour streets**
behind the quay at the catalog's spacing, each the shore's shape offset
and wandering, and **lanes** up the slope, each the least-cost path over
the hexagons (Galin and others, 2010). Then the buildings along every way,
both sides, facing it, set back, turned a little, gaps between, a garden
now and then; the larger nearer the water. Short of its buildings, a town
puts the rest on its outskirts, each with a lane of its own to the nearest
way, and short of its least, on steeper ground terraced. Every plot is
levelled to one terrace; the streets eased along their length.

Outside Port Royal's town: the windmill on its highest open ground, farms
on gentle ground, the shipyard's slip into the basin, fishermen's huts above
a beach of its outer coast. A port gets one or two **piers** out to deep
water (planking on piles, a strip along a lattice axis); a village its
**jetty**, stages over the water, flakes behind, sheds and huts scattered
up the slope with paths.

The kinds of building are the catalog's (`world.towns.buildings`): each
with its footprint, storeys, where it **stands** (the code reads that, never
an id), how many each kind of town has, and what it shows (a chimney, a
flag, a lantern by its door, its top's height).

### The start and in port

New boats start in the **roads off Port Royal's harbour mouth**: a fan of
places 20 m apart within 1.2 km of the mouth and no nearer it than 80 m,
outside a fairway 60 m wide straight out of the narrows and out of port,
each in sight of the mouth across no land, nearest the mouth first
(`Start.Fan` places, each facing away from it, `Headings`); then the roads
above to 4,096 places. A new boat takes the place of its slot, so the
first sailors start close in and later ones fan out; the validator holds
the first 256 within 500 m of the mouth. The **moorings** across the basin,
outside the turning circle and facing the narrows (`Start.Moorings`), are
for boats that come in: no boat starts on one.

A new boat starts **ready to sail** (`internal/sim/start.go`): at rest on a
reach 110° off the mean wind at its place, on the side with the more open
water ahead out to 150 m, on that reach and on the close reach its weather
helm rounds it up to, then on the side leading away from the coast; its
sheet its kind's start sheet for the angle (`boats[].startSheet`, chosen by
`go run ./tools/polar -start`), its helm centred, its autopilot off and
its reefs shaken out. A boat takes a place only where it fits by its size
(`World.fits`): the circle about its outline 5 m clear of every other
boat's, and the water there its draught (`physics.Draught`) and a metre
deep; from its slot's place it takes the first that does, so a keelboat
passes places a dinghy takes. A `Join` names the kind of boat a new boat is
(`Command.BoatKind`, kept with a place in the queue): online every sailor's
names none, the world's first, the Jolly boat; tests name others. A boat
back from the edge, or restored onto land, starts the same way, and the
phone takes the controls from the Welcome that follows. A world with no
start area (open sea, or its land sailed off) starts boats on the spawn
grid as they are. `TestUntouchedSailorsSailAway` sails nobody at the helm
from the first 64 places of seeds 1 and 2 (`KEEL_UNTOUCHED_SEEDS=8` for
1–8), from eight directions in a calm and a breeze: each is making 1.5
knots or more 20 s on, and afloat a minute on. The phone's first view of a new boat looks past it at the harbour's
mouth until the sailor's first touch. A town's **harbour**
is kept as discs of water (`Town.Harbour`): `Bundle.InPort` answers "in
port?" from them and the ground, and the phone answers it the same from the
discs its chunks carry.

### Chunks and records

The bundle is **format 2**: each chunk's payload carries, after its
shelter, the buildings and props whose middles are in it (20 bytes each:
kind, kit, middle in dm, heading in 256ths of a turn, level, storeys, its
colours and flag, frontage and depth in fifths of a metre, top, town) and
the harbour's discs whose centres are. Format 1, and a world of generator
2, are still read: a chunk with no town. `Records.Towns` lists each town:
its quay, piers, harbour and counts. The handout counts a building's top in
its cell's height, so a church tower is handed as it rises over the horizon.

### The kits

`art/town/<biome>/build.ts` builds each biome's kit into
`art/town/<biome>.glb` from one builder (`art/town/lib/kit.ts`): a model for
every kind of the catalog, built at its kind's most storeys, each vertex
tagged with its part and role. The page colours walls, roofs and shutters
house by house from the kit's palette, lowers the roof for each storey a
house has fewer, draws the windows of the storeys it has not as nothing,
and lights a share of its windows at night by the house's own number.

```sh
cd client && npm run art     # the boats, the sailor and the five kits
```

### On the phone

`render/town.ts` draws each chunk's buildings with its land: near the
camera (`world.towns.lit.near`) each kind of each kit one instanced draw,
further a box and a roof for every building in one draw, props near only in
one draw, nothing below the horizon. `render/flags.ts` streams each flag
with the true wind where it flies (limp under 3 knots, extended from 7,
flapping at a Strouhal number of 0.2); `render/smoke.ts` puts each puff of
a chimney's smoke where world time puts it, rising straight in a calm and
bent over in a wind (Briggs's two-thirds law). Lanterns ashore, on posts
and by doors, are in the lanterns' draw, warm and all round, lit by the sun
at the camera. `audio/harbour.ts` makes the harbour's voices: water lapping
at the quays, the bell striking the watches by the world's clock, gulls
and the shipyard's mallets by day, each panned and fainter with distance,
heard in port or near a town.

### Looking at it

```sh
go run ./tools/worldgen-preview -seed 1 -town 0     # Port Royal's town at the lattice's resolution: town-0.svg
go run ./tools/dev -world 1                         # then ?sandbox&world=1: the boat moored in the basin
```

The preview's page lists the towns, their buildings, streets, piers and
harbours; the world page (`/owner/`) lists them too, links each to its
plan (`/owner/api/town/N.svg`), and teleports a boat into a town's harbour
(`POST /owner/api/place {"boat": …, "town": N}`). The keel hook
`keel.towns()` reports what is drawn: buildings near and far, props, draws,
triangles, flags, puffs and lanterns lit.

## Features and flora

Every island is planted and has its features, made by the generator
(`internal/worldgen`, since **version 4**, chunk **format 3**) and drawn on the
phone. The kinds are the catalog's (`world.features`, `world.flora`,
`world.score`); code reads their properties (a feature's `site`, a plant's
`form`, a surface's `feature`), never their ids.

### The features

Each island's own are made on its grid from a stream of its own, after its
sea bed and stacks, so a change to one island's features moves no other:

- **Streams, springs and waterfalls** (`drainage.go`): the land drained by
  Priority-Flood (Barnes, Lehman and Mulla 2014); a stream where the land
  drained to a hexagon of the coast passes the biome's `stream` m², from
  its spring at `streams.spring` m². It falls where it reaches a coast
  `streams.fall` m high; on an island given a waterfall whose streams all
  reach beaches, the coast at the largest's mouth is raised into a cliff,
  its last stretch rising gently: a hanging valley. A stream's hexagons are
  the `stream` surface.
- **Caves, arches and blowholes** (`headland.go`): on cliffs `headland.cliff`
  m high, a cave roofed in from the cliff's foot, facing open water; an
  arch through a headland's neck of `headland.arch.neck` hexagons or fewer;
  a blowhole's vent at a thin-roofed cave's back. A **roof** is a hexagon
  drawn from its underside up to its top over **rock awash**, at the sea's
  level: no hull floats there (the Jolly boat draws 0.094 m), so no boat
  sails through an arch, and the physics, which never sees a roof, grounds
  it (`TestUnderAnArch`, the `ground-arch` scenario). The shelter and the
  handout count a roof's top.
- **Cones** (`cone.go`): a volcanic island's cone by Porter's and Wood's
  ratios, height 0.18 and crater 0.40 of its base when fresh, toward 0.10
  and 0.83 with age (Bloomfield), its flanks no steeper than the angle of
  repose, easing into an apron at its foot; a young cone's fumaroles steam,
  with `sulphur` about them.

Ruins (`ruins.go`) and seabird colonies (`colonies.go`) are the world's, a
few of each, chosen from the islands and the water a boat reaches before
any place: a ruined beacon, a ruined chapel or a deserted hamlet from the
island's biome's kit (`stands: hamlet`, `chapel`, `beacon`; laid after the
towns, each plot levelled); gannets, boobies or frigatebirds on stacks,
cliffs, cays or mangroves, whitening rock with `guano`. Ports and villages
keep clear of falls, ruins and colonies; where a town is sited, a cave or
an arch in its reach has fallen in (`collapse`): an arch's roof falls and
leaves a stack. The island then shows each feature's `word`, which names
may need.

### The flora

A hexagon's surface names a community of plants: each surface's `cover`
lists its plants with the share of the ground their crowns cover (the
FAO's canopy cover) and where on it they grow (height, distance from the
shore, slope, hollows); `canopy` is how high they stand, which the shelter
adds to the land's height (a windbreak shelters some ten times its height)
and the handout counts. Tropical low shores by still water are
`mangrove-shore`. Nothing is stored per plant: the mesh worker places them
from the chunk by a jittered grid a crown wide (`workers/mesh/plants.ts`),
the same on every phone. The page draws each kind's model (`art/flora`,
`npm run art`) near (`flora.look.near` by rung) and a far crown beyond, the
nearest first within the rung's triangles (`render/flora.ts`), swaying in
the vertex shader by Beaufort's land scale (`flora.wind`).

### Worth seeing

Each island is scored by the US Bureau of Land Management's seven factors
(`score.go`, `world.score`), counting only what a sailor sees: a feature is
**sighted** from the nearest water a boat reaches within
`validator.features.seen` m from which it is in view. Class A is 19 or
more, B 12 or more. The validator (`validatefeatures.go`) wants a feature
of each of `validator.features.sites`, at least `classA` class A islands
with `middle` and `rim` of them there, each showing a feature from the
water, each biome's qualities, every feature sound, and the ruins' and
colonies' counts.

### Chunks and records

`Records.Features` lists every feature (its kind, island, place, size,
height and sighting point); `Island` carries `Score`, `Class`, `Scenery`
and `Age`. Format 3 chunks add the chunk's **roofs** (8 bytes: the
hexagon's index, its top and underside in decimetres) and **parts** (17
bytes: a fall's lip, a vent, a colony). `testdata/features.json` holds
seeds 1 to 8's features by kind and islands by class:

```sh
go test ./internal/worldgen -run Digests -update   # digests.json and features.json, after a deliberate change
```

### On the phone

`render/features.ts` draws the falls' curtains and spray, the blowholes'
spouts with each wave, the fumaroles' steam and the colonies' birds by day;
`audio/features.ts` the falls' roar, the blowholes' booms and the colonies'
calls (`art/sound/{waterfall,blowhole,colony}.json`). The keel hooks
`keel.flora()` and `keel.features()` report what is drawn.

### Looking at it

```sh
go run ./tools/worldgen-preview -seed 1             # features, worth seeing, the flora's communities; islands by score
go run ./tools/worldgen-preview -seed 1 -island 3   # an island's roofs and features
go run ./tools/worldgen-preview -seeds 6            # each seed's classes and features
```

The world page (`/owner/`) marks the features and rings the islands worth
seeing, lists the islands by score with their features and plants, and
teleports a boat to see a feature (`POST /owner/api/place {"boat": …,
"feature": N}`).

### A thousand seeds a night

`worldgen-nightly.yaml` runs at 03:17 UTC and by hand: five jobs of 200
seeds, a different thousand each night keyed by the date, and seeds 1 to 8
on their first attempt. Each job's tally is in the run's summary; it fails
on a seed that passes no attempt or on more than 25% failing their first.
To make a failing seed's world again:

```sh
go test ./internal/worldgen -run '^TestSeeds$' -v -seeds 1 -seeds-from SEED
go run ./tools/worldgen-preview -seed SEED
```

## Life at sea

The sea has life in it, met from time to time: birds passing, soaring,
skimming the swell and working a patch of water, gulls following a boat
out of harbour, and gulls wheeling over every town by day. What is in the
sea, where and when, is the server's, and every player near is told of it:
two players side by side, and anyone watching either, see the same birds
in the same places. Nothing alive changes how a boat sails.

### The schedule

`internal/life` draws the sea's life from the world's seed, a cell of the
world, a slot of world time, the habitat at a point and the weather there
(`Schedule.Slot`). The world is cut into squares (`life.cell`, 1 km) in its
east/north frame and world time into slots (`life.slot`, 30 s); in each
cell and slot each kind draws from an integer hash of the life seed, the
cell, the slot and its index whether an encounter of it may begin there (a
candidate), when in the slot, where in the cell, its heading, its group's
size, its speed and its own seed. Integer draws decide every whether: the
chance is the kind's `rate` (encounters a km² an hour) times the habitat's
weight at the drawn point, as a draw's threshold. Then:

- **A lull**: a candidate is dropped if a candidate of its family (`birds`,
  `water`, `big`, `night`) began in its cell or the eight about it within
  the family's lull before it (`life.lulls`). Candidates, not the
  encounters kept, are counted, so a slot needs nothing but the slots
  before it within a lull, and the schedule stays a pure function.
- **The conditions** thin what is left: the kind's weight by the sun at the
  point (`when`: by day, at dusk and dawn, at night), nothing outside the
  wind it is met in (`wind`), its share in rain (`rain`, from `life.rainy`
  mm an hour), and, for life in the water (`bySea`), the share seen at the
  sea's Beaufort force (`life.sea`). A kind flying home at dusk
  (`homeward`) heads for the nearest colony, or the nearest island.

The package is held to the physics package's float rules (`go run
./tools/physics -check` checks it with the generator's), to the
simulation's determinism rules (`internal/sim/rules_test.go`), and to
`internal/life/testdata/slots.json`, a seed's slots under the sky, on every
machine.

### The habitat

Read where an encounter is drawn: its depth from the world's ground, and,
from a field of 100 m cells built as the world loads (from its bundle,
whether its land is sailed or not), whether it is within `harbour` m of a
town, within `reef` m of a reef or a lagoon place (and half its length),
and within `colony` m of a colony. A point is in one habitat, the first
that holds of **harbour**, **reef**, **outer** (from `outer` m from the
centre), **shelf** (shallower than `shelf` m) and **deep**; nothing starts
on land. A kind's `habitats` weigh each, and `nearColony` multiplies its
weight near a colony.

### In the simulation

The rules phase draws each slot as it begins, in the weather at that tick
(the mean wind and the rain at a point), keeps the encounters drawn until
each begins, and keeps those alive in `Frame.Life` (`bus.LifeEncounter`:
id, kind, start and end ticks, centre, heading, speed, count, own seed, the
boat it is with and a revision). A kind that follows boats (`binds:
follow`) takes, as it begins, the nearest boat within `life.bind.within` m
of its centre sailing at `bind.speed` m/s or faster on a course steady for
`bind.steady` s, its heading within `bind.turn`° (ties to the lower boat),
and only a boat that has had none for `life.quiet` s after its last; with
none it passes. A group whose boat leaves, falls over the lip, stays or is
made unseen goes on alone from where it was, its revision raised.

A pod that rides bows (`binds: ride`) takes a boat by the same rule, from
within `life.ride.within` m, and shares the boat's one quiet with the
followers; it comes in to the bow itself and keeps there for its stay. It
leaves at once when its boat is slower than `ride.slower` m/s or has turned
more than `ride.turn`° from its heading as the pod reached the bow, going
on from where it is, back toward where it met the boat. A kind that
`brings` others (bait) comes with them: for each bring whose share passes
a draw of its seed, a group of the bring's kind over its patch from its
start to its end, `Over` its id, drawn in the slot's output right after it
(`Schedule.Bring`); a group over another's patch moves by its kind's
`over` path, and takes no boat. Each second a boil of bait with a boat
within its patch (`life.Patch`, from its seed) of its middle breaks up: it
ends a minute later, and the groups over it leave from where they are. A
ground of fish (`binds: flush`) is drawn as any encounter but is kept
apart, never in the frame: every `flush.every` s each boat sailing through
its patch at `bind.speed` or faster flushes some of its fish at
`flush.chance`, by a draw of the ground's seed, the boat's id and that slot
of time (`life.Flush`, a pure function), an encounter of its own over the
ground, ahead of the bow, alive while its fish glide. An encounter's id
says where it came from (`internal/life/schedule.go`): a slot's, one
raised by hand, one that comes with another, or fish flushed.

Nothing is checkpointed: a world opened again draws the encounters still
alive from the schedule, the grounds of fish too, and none is with a
boat; no flush is kept. A tick of 64 boats takes as long with the sea's
life as without it (`BenchmarkTickWithLife`).

### On the wire

`Life` messages (`shared/protocol/keel/v1/game.proto`): each encounter is
sent once the connection's eye (its boat's, or the watched boat's for a
spectator) is within its kind's `reach` and `range` of its centre, or of
the boat it is with; again on a new revision, or when the boat it is with
is seen otherwise; and dropped once the eye is `life.drop` m further
(`internal/edge/life.go`). An encounter that ends is let go with no word.
The boat an encounter is with goes as the connection sees it: none, its
own (or the watched) boat, a view slot, or a boat it does not see, which
is drawn nowhere. A new connection's Welcome drops every one it held.

### On the phone

Every motion is a function of the record and world time, the same on
every phone: `client/src/life/flock.ts` finds a group's middle (the
server's `internal/life/flock.go`, held to
`internal/life/testdata/flocks.json`): through its centre at the middle of
its life for a kind that passes; in along its heading, over its centre for
its stay and out again for one that soars or works; in to a place astern of
its boat, keeping there, and out for one with a boat. Each comes in from
its kind's `range` and goes out to it, so nothing appears near anyone.
`client/src/life/birds.ts` spreads each bird about the middle by its path:
passing in a loose flock (or in a line, `line`), soaring in wide circles,
skimming the swell in banked arcs, wheeling over a patch, hanging astern
of a boat, and plunging (`dives` a bird a minute), always over the water
but in a plunge. `client/src/render/birds.ts` draws every bird, the
colonies', the sea's life's and the towns' gulls, in one instanced draw,
wings flapped at the look's `flap` Hz in the vertex stage; within the
kind's `reach` of the camera, shrinking over its last 15%; half of each
group on the low tier. The towns' gulls (`client/src/life/gulls.ts`, the
server's `internal/life/gulls.go`) wheel by day over each town's square, or
its quay where it has none, and the harbour's gull calls come from them.
The sea's birds call from where their group is (`client/src/audio/life.ts`,
`art/sound/seabirds.json`); the server's twin
(`internal/lookout/sounds.go`) is held to the same cases.

### The life in the water on the phone

Each animal in the water is a function of its group's record, its own
number and world time, as a bird is (`client/src/life/swim.ts`), its
height from the water's surface where it is:

- **a pod** (`form: pod`: dolphins, a school of tarpon) swims a little
  apart, down at its kind's `swim.depth` between breaths, and rolls up to
  breathe, `swim.breaths` at a time every `swim.dive` s; faster than
  3.5 m/s a kind that rides bows porpoises, each leap a ballistic arc
  under gravity; `swim.leaps` a minute one leaps clear, spinning
  `swim.spins` times; staying, it mills about its patch; riding, up to
  eight hold a metre or two ahead of the stem of the boat as the page
  draws it, to either side, the rest alongside, coming in and leaving over
  12 s;
- **a turtle** wanders slowly about its patch, down `swim.dive` s, up for
  `swim.breaths` breaths;
- **a glider** (the fish of a flush) breaks the surface where the flush
  begins, taxis half a second and glides `swim.glide` m, sometimes linked
  to `swim.linked` m, at its speed, under its height;
- **a boil** (`form: bait`) is drawn as white water over its patch on the
  foam map and small fish breaking the surface in the spray, stronger over
  its first half minute and fading over its last minute.

`client/src/render/swimmers.ts` draws every animal in the water in one
draw, whatever its body: the bodies of `art/life/swimmers.glb` (built by
`art/life/build.ts`, one node each, `extras.length` and `extras.bend`)
are laid in one float texture, a row of corners each, padded to the
largest, and each instance reads its body's corners by the vertex's
number. The spine bends in a wave toward the tail (up and down for
flukes, side to side for a fish's tail, not at all for a shell), paddles
stroke and a flying fish's wings fold, all in the vertex stage; painted in
the kind's `swim.back` and `swim.belly` by the vertices' colours. Under
the surface and within 2 m of it an animal is drawn through the water:
each corner under the surface is moved along the camera's line to where
it meets the surface, so the sea's crests, boats and land still hide it,
and it takes the water's colour and fades as it goes deeper. The low tier
(and WebGL 2, whose top tier is low) draws it solid, and the sea hides what
is under it: only what breaks the surface is seen. At most 24 of a group,
half on the low tier. An animal not riding is drawn deeper where it meets
a hull.

What breaks the water (a leap's fall, a flying fish's taxi, a bird's
plunge) is a splash: drops thrown in the spray and a ring of white water
on the foam map (`FoamMap.spot`), and heard within 150 m; a dolphin
rolling within 40 m is heard breathing (`art/sound/swimmers.json`).

A phone with no server (the sandbox) flushes the same fish from the same
inputs as the server: `client/src/life/flush.ts` is `life.Flush`'s twin,
held to `internal/life/testdata/flushes.json`.

A machine sailor's `observe` names the life in sight by day, by bearing
and distance ("a few sooty terns working the water to the SW, ~400 m",
"laughing gulls following your boat", "a pod of spotted dolphins passing
to the NE, ~600 m", "spotted dolphins riding your bow", "flying fish
skittering away from your bow", "a boil of bait to the SW, ~500 m"), a
kind of the water only while the sea at its Beaufort force shows it
(`life.sea`), and in its `Hear` line the calls heard and the dolphins
breathing within 40 m; `wake_on: ["life"]` wakes a wait as a group first
comes into sight, a ground's flushes once (not in the default set). The world page marks each group alive at its
middle (the layer **Life at sea**).

### The big, the rare and the night

- **Whales** (`form: whale`) are seen by their blows. Each whale of a
  group keeps a round of its own (`internal/life/whale.go`, its twin
  `client/src/life/whale.ts`, held to `internal/life/testdata/whales.json`):
  down `swim.dive` s, up for a bout of `swim.breaths` blows `swim.blowEvery`
  s apart, and down again, its flukes raised on `swim.fluke` of its dives;
  in `swim.breach` of its bouts it breaches between two blows, in
  `swim.slap` it slaps the water with its tail. A whale that drifts (the
  sperm whale) is met for its one long bout and flukes up at its end; one
  that `logs` lies awash between blows. The page draws its back rolling
  over after each blow, the breach two thirds out of the water and over
  onto its side, the slap, the flukes going up and over; each blow is
  thrown as mist in the spray from its blowhole (`SprayDrops.blow`:
  rising and hanging where it rises to, bushy at its top, leaning by
  `swim.blow.lean` and `left`, bent by the wind), a breach as a wall of
  white water; its fluke stroke leaves a smooth patch in the foam map's
  track channel (`FoamMap.print`). Blows are heard within 600 m, a breach's
  boom within 1,500 m (`art/sound/swimmers.json`). All are drawn in the
  swimmers' one draw, their bodies within the 320 triangles every body is
  padded to.
- **Rays** (`form: ray`) glide in a loose school under the surface, their
  wings paddles that beat, and now and then leap a metre or two and fall
  back flat; **a shark** (`form: fin`) swims slowly at the surface on a
  weaving course, its fin out.
- **Storm petrels** (`patters: true`) follow a boat as gulls do, fluttering
  low over its wake.
- **A booby that perches** (`binds: perch`) takes, as it begins, the
  nearest boat within its `range`, whatever her speed or course, and only
  one not quiet; with none it is not met. It flies in along its record's
  heading to the boat's `perch` (`shared/catalog/boats.yaml`, a point in
  her model's frame), lands a little clumsily, stands facing the wind,
  sleeps with its head under its wing by night (its `swim.asleep` body),
  and flies on (`client/src/life/perch.ts`, which places a point of a
  boat's model as the page draws her: heeled, pitched and lifted).
- **A flying fish aboard**: every `life.aboard.every` s each boat sailing
  at `bind.speed` with the sun below the horizon where she is (her lights
  lit), over water the `aboard.kind` lives in, has one land on her `deck`
  at `aboard.chance`, by a draw of her id and that slot; it lies there
  `aboard.stay` s, flapping at first, and lands with a thump. Its id has
  both the raised and the flushed bits (`life.Aboard`).
- **Glowing water** (`form: glow`, the night family) is a patch of
  `patch` m; inside it, while the sun is below the horizon and the moon's
  light (its lit share times the sine of its height) is under
  `glow.moon`, the wake's white water, its track and the bow's spray are
  drawn as its light (`Ocean.setGlow`, `SprayView.setGlow`, `glowDark` in
  `render/daylight.ts`): the tint only, the foam's shapes are the wake's
  own. The animals swimming through it lay faint white water where they
  are, which it lights: dolphins trailing light.

A machine sailor sees a whale blowing, breaching, slapping or fluking (and
nothing of one on a dive), a shark's fin, a booby flying in, perched on its
boat or leaving, a fish landed on its deck, the water glowing where its
wake breaks, and by night a pod trailing light through glowing water
within 300 m; `Hear` names a whale blowing within 600 m and breaching or
slapping within 1,500 m. Each kind's `reach` is sent from how far from its
centre it may be drawn too (`Kind.Travel`: its range, the way it drifts,
its patch).

```sh
# https://localhost:5173/?sandbox&life=aboard   a flying fish landed on the boat's deck, 40 s in
# POST http://127.0.0.1:9090/debug/life?aboard=1&at=boat   (KEEL_DEV_COMMANDS=1) one on the first player's deck
```

`keel.raiseAboard()` lands one on the page's own boat; `keel.lifeGlow()`
reports the glow about the camera and the last frame's blows, footprints,
trails and sounds. `go run ./tools/life -tally -lulls 60,600,2400,1200`
tallies with other lulls than the catalog's, s for birds, water, big and
night.

### Adding a kind

A kind is data: add it to `shared/catalog/life.yaml` with its `form`,
`family`, `path` and the rest (the schema's `LifeKind`), run `go run
./tools/catalog`, and the schedule draws it. Code reads a kind's
properties, never its id: a new way of moving is a new `path` (in the
schema, `internal/life/kinds.go`, `flock.go` and `flock.ts` if it moves the
middle, `birds.ts` or a body's own drawing), a new form a drawing of its
own on the phone. A catalog change starts the world empty at the next
promote, and the recorded edge traces must be written again (`go test
-short -run 'TestTraces|TestFleetTraces|TestOverTheLipOnline'
./internal/edge/edgetest/ -update`), with the life's golden files (`go test
./internal/life -run 'Golden|Flocks' -update`, then `GOARCH=amd64 go test
./internal/life` and, from `client/`, `npx vitest run src/life`).

### The tally

Rates are set so that a sailor meets something from time to time and
never constantly. `go run ./tools/life -tally` makes 100 worlds as keel
does, with their weeks of weather, and sails 20 routes in each at 5 kn
through open water at hours spread over the week, the world's life kept
tick by tick as the simulation keeps it: it prints a table of how many
groups of each kind come into sight an hour by day, near the islands and
in the outer water, the gaps between sightings and the longest empty
stretches (`-kinds` by habitat too; `-seeds 20` for a quick look, about 20
s), and for the life in the water the pods of kinds that ride bows in
sight, those at the boat's bow, the grounds it flushed fish from, the
boils of bait and the turtles an hour sailed on a reef. A ground's flushes
are one sighting, and keep it in sight while the boat crosses it; the
groups over another's patch are one sighting with it, and one flock
working the water. Run it after changing a rate, a lull, a habitat or a kind.

### Looking at it

```sh
# https://localhost:5173/?sandbox&life=sooty-tern   a group of that kind by the boat, 40 s in
# POST http://127.0.0.1:9090/debug/life?kind=sooty-tern&at=boat   (KEEL_DEV_COMMANDS=1) one by the first player's boat
# POST http://127.0.0.1:9090/debug/life?kind=2&east=…&north=…        one there, by the kind's index
```

Raised at a boat under way on a steady course, a pod that rides bows takes
it, quiet or not; bait brings the groups that come with it; a ground of
fish is raised reaching its kind's furthest, seen only as the boats in it
flush its fish.

The keel hooks `keel.life()`, `keel.lifeBirds(tick)`,
`keel.lifeSwimmers(tick)`, `keel.lifeWith(id)` and `keel.raiseLife(kindId,
east, north, free)` report what is drawn and raise one on the page (free,
a pod that rides bows passes instead; a ground of flying fish is kept by
the page and flushes fish ahead of its boat as it sails through it);
`client/e2e/life.spec.ts` holds two players and a spectator to the same
birds, and to the same pod at the same boat's bow;
`client/e2e/seabirds.spec.ts` holds sixty birds to the budgets, and
`client/e2e/swimmers.spec.ts` a group of every kind in the water with
sixty birds; `?life=<kind id>` puts one of the water's kinds by the boat
too.

## Sighting and the chart

No player knows any of the world by name until it is charted. The server
decides when a boat **sights** something, by the dome's own horizon; the
first sighting **charts** it for everyone in the world, credited to the
sailor whose lookout saw it; and the phone shows **the chart**, a miniature
of the whole disk with each charted island a model of itself, its pocket
at sea, its list, the notices and the news.

### What a lookout sees

`internal/sight` is the sight table, built once at load from the bundle
(`internal/chart`'s `Build`), never stored. A thing *H* m high shows over
the horizon to an eye *h* m high out to √(2 *R* *h*) + √(2 *R* *H*), *R*
the dome's 2,500 m; within it a thing is seen while the optical depth along
the line from the eye to it, `physics.OpticalDepth` of the weather at the
tick, is at most 3.912 (see Fog, visibility and lightning): an island along
the line to its nearest cell over the horizon or else to its highest, so a
fog bank between hides it and a summit near a bank's edge shows over it;
a place or a feature to its top; a reef to its water. Where no fog, rain or
mist lies within reach of the lookout (`AirClear`), the clear air's
arithmetic, the same bits. A boat kind's lookout is its catalog's
`lookout`, the Jolly boat's 2 m.

| Subject | Sighted when |
|---|---|
| An island | any cell of its land (4 by 4 hexagons) is over the horizon: its ground, trees, roofs and buildings; no line of sight |
| A port, a village | its tallest building or its light over the horizon, along its view |
| A lighthouse | its tower's top along its view by day; its light while it is lit (the sun below the horizon at it, or poor visibility or worse there), within its nominal range and by Allard's law through the optical depth along the line, against night's threshold or the day's |
| A stranded wreck | her masts (the rig's and the age's) along her view; sunk, or her masts gone, as a reef |
| A cove, an anchorage, a lagoon | seen into: within `world.chart.sight.water` (300 m), along its view at the water |
| A reef, a sandbar, a sunk wreck | within `world.chart.sight.awash` (150 m), by the water breaking on it |
| A feature | its top along its view within `world.chart.sight.features` (300 m); one seen from no water is charted with its island |

A **view** is worked out on `sight.rays` (48) bearings from the thing: on
each, from each lookout's height, the nearest and furthest water from which
nothing of the land stands above the line to its top, its own hexagons
aside. The table files every cell, view and reach in squares of
`sight.grid` (500 m); a look reads the boat's square alone, skips what is
charted by a bitmap, and allocates nothing. It follows the physics
package's float rules, so a replay sees what the world saw: the
simulation's `TestRules` and `go run ./tools/physics -check` cover it.

### Charting, and who is credited

In the simulation's rules phase (`sim/chart.go`) each boat looks once every
`sight.every` ticks (15), in turn by its number. The first to see a thing
charts it: of two in one tick, the nearer, then the lower boat number. A
boat placed by the owner's tools in its voyage, one staying while its
owner's free camera roams, and one falling over the lip chart nothing.
`Frame.Charted` carries each charting; what is charted with it (an
island's hidden features) follows, credited to no one. The command `Chart`
charts by hand, credited to no one: keel sends it at start for whatever is
known from the world's start (the main port's island and everything on it)
and not yet charted; `/debug/chart` sends it for tests.

### The rows, the model and the wire

Persist writes each charting in the fenced batch with the events
(`charting`, migration `00010_chart.sql`): the subject's kind and number,
the sailor's name and account kind **copied**, the boat, tick, place and
worth; the key (world, subject, number) leaves a second write as it was.
A charting credited to a sailor, not charted with another, is a candidate
story of the day's news (`news_item`, see [The day's news](#the-days-news)):
a great discovery's, the sailor's first charting ever, or a lesser one's.
The chart's list keeps every place with its credit. The news never tells
the weather.

Only what is written is shown: persist hands each written batch's chartings
to the chart's model (`chart.Model`), which publishes the chart whole by an
atomic pointer. At start keel reads the rows back into the model and the
simulation's bitmap. The game connection sends **`Chart`**, every entry,
after the Welcome, and **`Charted`** to every connection as more are
written. An entry carries the subject's name (names reach a client only
here), who charted it and when, its worth, and, for an island, its bounds,
highest land and its **model's address**, `/w/<world>/i/<n>.<mac>.bin`,
signed as the chunks are and served the same way: a grid of 4 by 4
hexagons, each cell's highest ground and surface, gzipped
(`chart/models.go`; seed 1's 149 models are 22.5 KB).

| Route | What |
|---|---|
| `POST /api/me/notices {"off": [ids]}` | the notices switched off, kept on the account; `GET /api/me` says them |
| `GET /owner/api/charted.json` | the world page's chart: what is charted, by whom, when, its worth |
| `GET /owner/api/accounts.json` | the players' accounts: how many, made in the last seven days, seen in the last day (the world card's "Accounts" line) |
| `POST /debug/chart?all` or `?subject=island:N` | charts by hand, credited to no one (developer's commands) |
| `GET /api/status` | the website's: the numbers, the world's end and the map; behind Cloudflare Access and its token, for the website's Worker alone (see [`/api/status`](#apistatus)) |
| `POST /debug/end?in=90s` | brings the world's end near (developer's commands) |

A discovery's **worth**: an island's size class's (`world.sizes`) times its
zone's and its class of scenery's (`world.chart.worth`); a place's or a
feature's kind's. One worth `worth.great` (20) or more is a great
discovery, told to everyone at sea.

### On the phone

`chart/store.ts` holds the chart; `chart/view.ts` draws it, a scene of its
own in the `chart` material kind (no bend; `checkChartScene`), drawn by the
same renderer **instead of the sea** while it covers the screen
(`SeaScene.cover`): the game ticks on, the sea is not drawn, at most
`chart.look.fps` frames a second and only while something moves. The paper
is painted on a 2D canvas (`chart/paper.ts`): the parallels, which are the
sky's latitudes (the Hub Star's height, 90° less 10° a mile), the meridians,
the mist band hatched, the drain's arrows, a compass rose, and the charted
islands' coasts inked; on it the islands' models as columns, their heights
`chart.model.heights` times, the lighthouses, the boat's pin, the falls and
the mean wind's streaks. Names are the page's own elements, land's upright
and water's sloping, the great islands' lettered from afar and the rest as
the camera comes nearer; the lights' characters close in.

The **pocket chart** (top right at sea) says how far the edge is; the
chart's **list** puts the nearest first; **the news** is the day's
edition, a page of the period. **Notices** (`ui/notices.ts`) are the catalog's kinds
(`notices.kinds`): one shown at a time, three waiting at most, one kind
folded; a status, never an alert, dismissed by a button or by time; each
kind switched off in the menu, on the account.

### Positions

A position is a latitude and a longitude, the same words on the phone, the
world page and the server (`internal/chart/position.go`,
`client/src/chart/position.ts`, both held to
`internal/chart/testdata/positions.json`). The pole is the disk's centre,
under the Hub Star: the latitude is the Hub Star's height, 90° at the pole
falling 10° a nautical mile out, 45° at the rim, every one north; the
longitude is the true bearing from the pole, 000° to 359°. Both are given
to the minute as IHO S-4 writes them, the longitude in three figures and
with no letter: 67°24′N 045°12′; at the pole, 90°00′N. The chart's box,
its list, the pocket's caption and the world page write them so, and the
world page can put a flagged boat at one.

### A course

A sailor sets **a course**: one point to sail for, kept on the phone
(`chart/course.ts`, its words in `chart/coursewords.ts`). It is anything
charted (`kind: 'entry'`, by subject and number), a race course's start
(`'start'`, by the course's number, its point the way's first), or a pin
on open water (`'pin'`, east and north); setting one replaces the last.
Each kind says where its point is now from what the phone holds, so a
kind whose point moves can join them; an island's is the nearest point of
its land's bounds, so a large island is reached at its shore. The course
is a bearing and a distance from the boat, flat-disk `atan2` and `hypot`
as the chart's list has them; **it never steers**. Its aim and arrival
have a Go twin, `internal/chart/course.go` (`CourseAim`, `Arrive`,
`Reached`), which a machine sailor's course uses; both are held to
`internal/chart/testdata/courses.json` (`go test ./internal/chart -run
CoursesFile -update` writes it, `chart/coursefile.test.ts` reads it).

It is set on the chart. A charted thing's box has **Set course** first,
in brass, and for the course set **Clear course**. A tap on the paper that
picks nothing charted (`view.pick`, within 4% of the camera's distance)
and falls in no weather system finds a race course's start within the same
reach (`view.pickStart`), or else drops **a pin** (`Chart.marked`) and opens
its box: "Pin", its latitude and longitude, its bearing and distance from
the boat, Set course and Close; Close takes the pin away. Past the rim the
box says "Beyond the edge." with Close alone. A weather system's box has
**Pin here** for a pin where it was tapped. The course is drawn on the
chart (`chart/courselayer.ts`) as a brass pin in the labels layer, its
name under it, which a tap opens the course's box from, and a faint pencil
line from the boat, a strip of quads like the race's lines.

At sea the compass card carries it (`CompassCard` in `ui/case.tsx`): a
brass chevron outside the ticks (r 43–50 of its −50…50 box) turned to the
course's bearing less the heading (`HudModel.courseMark`, moved each frame
as the wind's mark is), and a window at the card's foot, the heading's
window's twin, reading its distance (`HudModel.courseDistance`, "1.2 NM",
the unit set smaller), with the course in words for a screen reader. The
pocket chart draws it last as a gold dot in a ring; in a race, framed on
the course, a course outside the frame is a gold tick on the frame's rim
the way it lies (`pocketCourse`). In the sea, `SeaScene.markTagOf` gives
the course's name and distance over its point while it is within the
camera's sight over the sea's curve (a race's next mark comes first).

Within 0.1 NM of its point (`ARRIVE`) the course is reached: the
`course-reached` notice ("You've reached Gull Rock", "your pin" for a pin)
and it clears (`Chart.arrive`, from the HUD's writes). In a race the
compass gives way to the race line (`Chart.racing`): the mark and window
are hidden and nothing is reached, and the course is kept for after.
Watching another's boat (`Chart.watching`) it is not shown, and the keys
that set it are not offered.

It is kept in `localStorage` (`keel.course`) with the ID of the world it
was set in (`Chart.atWorld`, from the Welcome's world; the sandbox's is
`sandbox:<seed>`): a reload or a new voyage in that world has it back,
before the chart comes too (its point is unknown until then, and nothing
shows); another world drops it.

**A sailor's boat** is a course too (`kind: 'boat'`, by the sailor's
account, with their name and whether a machine sailor's), set by *Sail
to* behind a shipmate's ⋯ on the shipmates' panel while they are at sea,
and on the menu's machine sailors' panel for each of the player's own in
the water (`client/src/ui/sailto.ts`, the chart its host while the
player's own compass is shown; neither panel offers it while watching
another's boat, nor on the start screen); for the one sailed to, the same
key reads *Clear course*. While the course is a boat the page asks the
server where it is (`Online.courseTo`, `CourseTo{sailor}`, again from
each new connection's first Welcome, and `CourseTo{}` once it is not);
`ShipmateAt` every two seconds is kept in `Chart.boats` (`BoatFixes`),
whose last two fixes move the pin on between them, by the way the boat
made, for up to 4 s. Until the first comes the boat is nowhere and
nothing shows, as after a reload: a boat course kept for the world is
asked of the server again, which may refuse it. Within 0.1 NM the
`course-alongside` notice says "You're alongside Ann" and it clears. A
`CourseEnded` clears it, with the `course-ended` notice in the words of
`courseEndedText` (`chart/coursewords.ts`): "Ann has come ashore", "Ann
is no longer at sea", or for every refusal "You can't sail to Ann now".
Its pin on the chart opens a box with its name, kind, where it is and
*Clear course*. `keel.courseBoatAt(at)` and `keel.courseBoatEnded(sailor,
why)` stand in for the server in the sandbox, whose *Sail to* is always
offered. A shipmate sailing to the player raises `shipmate-course`, "Ann
is sailing to you" (*Shipmates* in the next section has the rules).

### Looking at it

```sh
go run ./tools/dev -world 1     # writes .dev/worlds/1.world and 1.chart
# https://localhost:5173/?sandbox&world=1               the chart charted whole: the menu's Chart
# https://localhost:5173/?sandbox&world=1&chart=sight   charted as the boat's lookout sees it
go test ./internal/chart -run TestRuns -runs 40 -v      # what eight runs from Port Royal chart, 40 seeds
```

The sandbox's chart file holds every entry, the models and the server's
sight table; `?chart=sight` looks by it (`chart/sight.ts`), and
`chart/sight.test.ts` holds its looks to the server's along seed 1's runs.
The world page washes the islands not yet charted paler, rings the places
charted, and lists what is charted by whom.

## The sailors' log

Every sailor has a log that lasts from world to world: what they did at
sea, read in the game by sailors signed in, as its setting allows.

### What a voyage keeps

Each voyage keeps its own log in the simulation (`bus.VoyageLog`, in the
snapshot and the digest; `internal/sim/voyagelog.go`), read once a second
in the rules phase:

- **The odometer**: the straight line from the boat's place a second ago,
  with the square root every machine works out alike. A move farther than
  25 m in a second (the owner's tools moving it, a restart's start) adds
  nothing. On a course of reaches and turns it reads within 0.4% of the
  distance summed tick by tick (`go test ./internal/sim -run Odometer -v`).
- **Gales and storms**: the true wind at the boat (`Frame.Wind`) summed
  into minute means; the mean of the last ten is the wind as Beaufort's
  forces are reckoned. Force 8 (17.2 m/s) meets a gale, Force 10 (24.5 m/s)
  a storm; either is ridden out once the mean falls below Force 7
  (13.9 m/s), or when the voyage ends in port.
- **A landfall in fog**: a port's harbour entered from the sea with the
  visibility at the boat under a nautical mile.
- **A night at sea**: half an hour in the water with the sun below the
  horizon at the boat (the game's night is 59 minutes).
- **Bumps**, at fault and not.

Those aboard another's boat run what it runs and meet what it meets while
aboard (`bus.Aboard`'s `Run` and `Met`). A voyage's end is a record of the
frame (`bus.VoyageEnded`: returned, expired, over, taken, or gone aboard
another's boat), and so is the end of a time aboard (`bus.AboardEnded`:
ashore, landed with the boat, taken). A voyage the owner's tools placed is
marked, and the log leaves it out. `keel replay` reckons the nights by the
catalog's sky at the log's epoch.

### The rows

`internal/logbook`'s `Book` turns each frame into rows of the log, on the
tick, and persist writes them in the same fenced transaction as the
events and chartings they come from (`store.Batch.Log`). The tables
(`00034_log.sql`) are never partitioned and have no `world_id`: they keep
the world's **number** and their own copies of names and places, so they
read after the world is dropped.

| Table | A row |
|---|---|
| `log_voyage` | a voyage, or a time aboard another's boat: the boat's kind and name, when, how it ended and the place named nearest, the distance run (NULL where not logged), the closest approach to the lip survived, bumps, the weather met (flags) and where, a time aboard's skipper, and the others aboard (`crew`, a JSON list of `{id, name, machine, s}`) |
| `log_entry` | a place charted (the skipper's), sighted aboard another's boat (each aboard), a kind of the sea's life met within 300 m (everyone aboard, once a kind a voyage), a bump (both sailors, whose fault from each side, the Article), and the first of a kind found |
| `log_find` | the collection: each kind of each group a sailor has found, how many times, where and when first, the latest world |

Each row is written once by its `source` (the world, the boat, the tick it
began…), and only while its account is: a row of an account deleted
meanwhile is dropped without failing the batch. Every count is a query on
the rows (`store.LogTotals`), never a counter. The collection's groups are
the catalog's lists (the islands' biomes and size classes, the features,
the kinds of place, the sea's life, the boats) and the log's own: the
weather met (`gale-ridden-out`, `storm-ridden-out`, `landfall-in-fog`,
`night-at-sea`) and the edge's ladder (`within-500m` … `within-10m`).

### Who reads a log

Only a sailor signed in reads a log: its sailor always, a player their own
machine sailors' always, anyone else as `account.log_shown` says:
`sailors` (every sailor in the game) or `me`. Unset, it is the age band's
default: an adult's `sailors`, a teen's (or one whose age is not known)
`me`; a machine sailor's is always `sailors` (a check). A block either
way refuses it, and a stopped sailor's is refused to others. A refused
log and one that is not there are the same 404.

The sailors named in a log follow one rule (`logbook.NameOf`, which the
news follows too): by name when they are the reader, a machine sailor
(⚙), or a human whose own log the reader may read and who is in the
reader's age band; anyone else counted ("with two aboard"); "a sailor"
for a block between them and the reader or the log's sailor; "a former
sailor" once their account is deleted, as `ForgetCredits` forgets their
name and account in others' rows.

| Route | What |
|---|---|
| `GET /api/me/log?world=` | the player's own log, the days of a world (the newest by default) |
| `GET /api/log?name=&world=` | a sailor's log by name, as the player may read it |
| `PUT /api/me/log {"shown": "sailors" \| "me"}` | who may read the player's log |
| `GET /api/machines/log?id=&world=` | one of the player's machine sailors' logs |
| `GET /owner/api/log.json?id=&world=` | any log, every name shown; an account's card carries its record, and the search's rows a few figures |

Every route needs a session, and answers `Cache-Control: private,
no-store`. With `?part=ribbons&from=` a log's route answers a page of its
races instead, and with `?part=certificates` its certificates. A log is its header (name, look, since), an abstract of four
figures, the whole record, the worlds, one world's days in the world's
zone (each day's voyages and entries; a kind of life met again the same
day counted on the day's first) and the collection (`logbook.Log`). A
week's page of a sailor sailing fifteen voyages a day, each meeting five
kinds of life, is 29 KB of JSON, read in 4 ms.

### The backfill

Once (the job `log-backfill`), keel copies into the log what the worlds
still kept recorded before `setting.log_from`, the moment the migration
ran: credited chartings, voyages from the events of boats entering and
leaving the water or going over, their closest approaches, and bumps.
Distance and weather were not recorded then and are not made up: those
voyages have none, and a log says from when distance is logged for a week
after. Each row has the source the live log gives it, so the job run
twice writes once.

### Trying it

```sh
go test ./internal/sim -run 'Odometer|VoyageEnds|AboardEnds|Gale|Landfall|Night|VoyageLog' -v
go test ./internal/logbook ./internal/store -run 'Log|Backfill|Book|Name|Read|Collection' -v
```

## The day's news

The news is a daily edition, not a feed: with two hundred boats a feed of
every charting would bury itself. Each day of the world's schedule (its
zone's, New York's) has one edition: **the day in figures**, one sentence
of counts and never a name ("Sailed this day, 212 boats (31 machine ⚙) ·
1,804 NM · 14 places charted · 5 crews in company · 37 over the falls, all
hands home."; "A quiet day on the water." for none); **at most six
stories**, chosen; **from your shipmates**, up to three stories of the
day about the reader's shipmates, the sailors they follow or themselves
that did not make the front page, worked out as they ask; and the
**Notices to Mariners**, the world's own (its end). A world's first edition
opens with **its arrival** ("The chart is blank: 64 islands wait to be
found.") and **the last world in review** (its sailors, distance, islands
charted of how many, the first finders of its three greatest finds, who
came nearest the falls), above the six. The same size with two boats or
two hundred.

### Candidates

Whatever could be news is written as a candidate story, a row of the
world's `news_item` (migration `00035_news_edition.sql`) with its kind,
its score from the catalog (`news.stories`), the day it falls on, the
sailor it is about (`account_id`) and the others it names (`named`), what
it turns on (`amount`) and the facts its words need, as copies (`facts`):

| Kind | Written by | When | Score |
|---|---|---|---|
| `great` | the charting writer | a charting worth `worth.great` (20) or more | 10 |
| `record` | the logbook's recorder | an approach to the lip survived within `news.edition.falls` (100 m), written only if nearer than any this world | 8 |
| `life` | the recorder | a kind of life marked `news` in the catalog (the whales, the rays, a shark, the glowing water, a booby aboard) met, the skipper's, naming those aboard, once a kind a voyage | 6 |
| `crew` | the recorder | a voyage ended with `aboard` (4) or more aboard, each for `together` (30) minutes | 5 |
| `first` | the charting writer | a sailor's first charting ever, unless great | 5 |
| `run` | the recorder | a voyage's run of `run` (1 NM) or more; only the day's longest is told | 4 |
| `milestone` | the log's writer | a sailor's distance passing a multiple of 1,000 NM, their tenth (twentieth…) world, their hundredth place charted | 4 |
| `charting` | the charting writer | any other charting | 1 |

Each is written once, by its `source`, in the world's fenced batch with
the rows that make it. **Falls are counted in the figures only**, never a
story with a name, and the weather is never news (`TestNoStormNews`).

### The choice

`news.Choose` is a pure function of the day's candidates, the sailors of
the last `recent` (3) editions and a time, in integers only, so every
server chooses alike: each story's score eases with its age (halved after
`ease`, 24 hours), times `giveWay` (½) if a sailor it names was in a recent
edition; the heaviest first, then the earliest; **never two stories about
one sailor**, never more than `ofKind` (2) of a kind. Today's front page
is chosen at the time truncated to 10 minutes, so the page moves through
the day; after midnight the `editions` job sets each day's at its end:
the stories' places (`rank`) and its figures, in a row of its own
(`story = 'edition'`), and **a set edition never changes**. A day of two
hundred boats (about 750 candidates) is chosen in about 70 µs.

### Names and words

Every name follows the log's rule (`logbook.NameOf`): a sailor by name to
a reader of their age band who may read their log, a machine sailor always
(⚙), else their boat ("the *Gull*", or with no name its kind's, "a Jolly
boat"); "a sailor" for a block either way; "a former sailor" once the
account is deleted. Others aboard not named are counted ("and two more").
A story's words hold no name: each is a slot, `{0}`, `{1}`, its index in
the story's `names`, each with its kind and, for a sailor, whether the
reader may open their log (`logged`); the phone sets them in, a slot
opening a sentence with a capital. Each kind has several phrasings in the
manner of the old shipping lists (`internal/news/words.go`), picked by the
story's own id, each about two lines on a phone held upright.

### Routes

| Route | What |
|---|---|
| `GET /api/news?day=` | a day's edition (today's by default, `2006-01-02` by the schedule's zone): its number from the world's first, whether set, its figures and their sentence, the lead, the stories, the reader's box, the notices, the world's days; behind a session, `Cache-Control: private, max-age=5`; the day's stories kept 5 s in the process |
| `GET /api/news?name=` | the stories this world naming a sailor, the newest first (five), if the reader may name them; none otherwise, as for no such sailor |
| `GET /api/log…` | a log's answer carries the same, as `news` |
| `GET /owner/api/news.json?day=` | the world page's News tab: the day's edition with every name shown, and its stories struck |
| `POST /owner/api/news/strike {"id", "struck"}` | strikes a story from the news for everyone, or puts it back, in the record (`strike`, `unstrike`) |

A story has `subject` and `number` when it is about a place, which open
its box on the chart (`showAt`), and `x` and `y` when it happened at a
point (`showPoint`). An edition of a day of two hundred boats is about
2.5 KB of JSON. Machine sailors read it with the `news` tool, `day` for
another, and their own log with `log: true`.

### Trying it

```sh
go test ./internal/news ./internal/store -run 'Choose|Edition|Words|Figures|Shipmates|About|News' -v
go test ./internal/api -run 'News|OpenRoutes|LogCarries' -v
go test ./internal/agentapi -run NewsWords -v
```

## Certificates

Deckhand, Helm, Skipper, Captain and Master (`shared/catalog/certificates.yaml`),
earned in that order, each open bigger boats to the sailor who holds it or a
later one (`internal/certs`). Each needs some of its tasks: course tasks,
time trials' runs on its courses to a medal, by hand (the autopilot off
throughout) or the longer venture's runs; and log tasks, a measure of the log
reaching a mark. Only what the sailor sails alone counts, since its last
certificate.

### The judge

Nothing of a sailor's progress is stored: `certs.Judge` counts it from the
rows in the transactions that write them, as a `store.Examiner`. `EndRace`
judges the skippers of trial runs recorded alone (`race_record.alone`,
`piloted` and `course`, from the racer's `Piloted` and `Company`, set by the
committee in any tick of the run); the log writer's batch judges the sailors
of voyages sailed alone and of entries made alone (`log_entry.alone`). The
standing before the rows are written is read first, so only what is new is
told; enough tasks done earns the certificate (`certificate`, once by its
source) with a `log_entry` of kind `certificate`. After the commit each told
item is a `bus.Certify` command, whose event carries `bus.Certified` through
the frame to the machine sailors' events (`certificate`). A course task not
yet done whose venture has a run more than before is told too (`Runs` of
`RunsOf`). An earning writes the news's candidate story, kind `certificate`,
scored by the certificate (`scores` of the story in `notices.yaml`).

### On the phone

The edge reads every frame's `Certify` events as the frame is published
(`Edge.Record`) and sends the sailor's own connection a `Certified` message,
wherever it is; a sailor with none is told nothing (the log keeps it). The
page (`ui/certwords.ts`) puts a course's task on the finish's card and a
trial's results (`Racing.certified`), raises `task-done` (passive) for a task
of the log, or for a course's while no card shows it, and
`certificate-earned` (active, See opening the log's Certificates) with the
harbour's bell rung twice. Once a visit, on going to sea, it says how far
the next certificate has come ("Toward Helm · 2 of 4") as a passing line
under `task-done`'s switch (`Notices.say`: words of the page's own, which a
task done replaces and never folds into).

The log's answer carries the certificate held (`certificate`, read by
whoever may read the log) and, in one's own, `toward`: the next
certificate's tasks, each course task with the code of the Harbourmaster's
course that counts in the sailor's boat (`race.Service.CourseTrials`). The
log's fourth part, Certificates, reads its own page when it is opened,
`?part=certificates` on every log's route (`logbook.Service.Certificates`),
as Ribbons reads the races, so the log's answer stays under its 20 KB:
`certificates`, every one held by its place in the catalog's list, with
when, in which world and whether by hand; and, in one's own log alone, the
tasks that counted, by their places, and `toward` with how far each task of
the log has come (`have` of `at`, the lip's `closest`, the weather `met`:
`certs.Task` keeps what `taskOf` reads). The page (`ui/log.tsx`) shows all
of the catalog's certificates in order with the boats each opens; in one's
own log each opens to its tasks, the next from the start. Another's shows
which are held and opens nothing.

How a task is done is a plain line by its measure or its courses, with the
task's own numbers (`howTo` in `ui/certtasks.ts`, and in
`internal/agentapi/certs.go` for the machine sailors' handbook): words in
code, not in the catalog, so changing them does not begin a new world. Both
are held to one file, `internal/agentapi/testdata/certificates_howto.golden.txt`
(`go test ./internal/agentapi -run TestHowTo -update`), and both tests walk
the catalog: a task with no line fails them. Each line says what the judge
counts, no more.

The ways to the page: See on a certificate earned; the certificate under
the name in one's own log, a key with the next one's count; and a boat that
needs a certificate in the fleet's boats (`ChangeBoat`), on the start
screen, the player's own panel and the harbour's board, which opens the
log on its Certificates (on its own over the start screen). In the sandbox
`keel.certified({...})` tells the page as the server would, and
`keel.towardAtSea({...})` says the line on going to sea.

### Gating

`fleet.MaySail` is the one question: a kind no certificate opens, one the
sailor's certificates open, one in `boat_kept` (filled once by the migration
from skippered voyages and held boats), or any with `account.every_boat`.
`fleet.Take` refuses with `ErrCertificate`; `ForJoin` passes over a closed
kind for the boat each sailor brings; race entry and making refuse with
`certificate`; the clerk withdraws a run, or leaves out an entrant, before
placing. Crew and the helm stay open. `GET /api/fleet` gives each boat's
`needs`.

### The Harbourmaster's courses

The harbour job makes the standing trials, owner none, once each: the reach,
the short windward–leeward, the short triangle and the long windward–leeward
for every kind that races buoy courses, and each island course open for every
kind it is offered to. The board lists those in the sailor's boat, the reach
first, each with the certificate a run counts toward (`toward`).

The reach ("the Harbourmaster's Reach", `race.ShapeReach`, the course
`buoy:reach:short`) is the first certificate's course, and a standing trial's
alone: nobody makes a race or a trial on it. The committee lays its line
along the wind and its one mark straight across the wind from it
(`layReach`), sized by the boat's polar for five minutes or to what the
racing area holds, so both legs are beam reaches and there is no beat. The
boat is placed facing the mark, her sheet her kind's start sheet for a beam
reach (`boats[].startSheet` at 90°). The mark is left to port, and lies to the
side that makes the turn round it a tack: the judge's rounding ray counts
crossings one way, so a boat that rounds it the other way is told she missed
it and goes back.

A trial's run is ended at four times its course's expected time, and a
race too (`committee.TrialLimit`, `RaceLimit`): the expected time is the
polar's, sailed perfectly, and a newcomer's first beat, or first race, takes
longer than twice that. Once a race's first boat is home the rest have as
long again as it took, ten minutes at least (`committee.Window`).

### Races anyone can sail

No race starts upwind. Every harbour race, and every buoy race a sailor
makes, is the Dash (`race.ShapeDash`, `committee.layDash`): its line along
the wind, one mark straight across it, home to a finish line of its own,
two buoys `committee.DashApart` of the boat's lengths up the wind of the
start line's end, no leg closer than 70° to the wind, sized for six
minutes. The triangle and the windward–leeward are made as time trials
only (`race.RefuseUpwind`), and wear the upwind sign wherever they are
listed (`race.UpwindShape`, `certs.UpwindTask`). A race with one boat as
the boats are placed is sailed alone, judged as a trial is (`bus.Race`'s
`Alone`); a race in a storm's mean wind at its warning signal is called off
(`committee.CallOff`, the race written `cancelled` with `called_off`
`storm`), counting toward no one's limits. An island race from Port Royal
is laid with its first leg off the wind where it can be: the course the
other way round, or its line moved near Port Royal to a start the stage
found when the world was loaded (`worldgen.Bundle.RaceStage`,
`committee.Stage.MoveStarts`); else it is marked upwind for the day.

A boat placed for a race lies with her sail set as trimmed to her sheet
(`physics.TrimmedAtRest`), the sheet eased as the wind rises and reefed in
a gale (`sim`'s `placedSheet`, `placedReef`); set down with her boom on the
centreline and her sail hauled in, a Jolly boat in 20 knots turned up into
the wind and stopped there, and the small boats capsized in a gale.

What each choice rests on is measured:

```sh
KEEL_CAREFUL_RUNS=1 go test ./internal/agentapi -run 'TestCarefulDash|TestCarefulFleet' -v
go test ./internal/agentapi -run TestEveryPlacedBoatGetsUnderWay -v
KEEL_ISLAND_STARTS=1 go test ./internal/worldgen -run TestIslandStartsTally -v
```

The first prints careful runs of the Dash in a Jolly boat, a skiff and a
keelboat, and twelve Jolly boats round it for several distances of its
finish up the wind; the second every kind of boat placed in winds to a
severe gale, left alone; the third how often an island race from Port
Royal starts upwind as made and after the committee's tries, over sixteen
winds in each world of seeds 1 to 8.

### No task too difficult

The head of `certificates.yaml` holds five rules every task is checked
against, and `internal/certs`' `TestNoTaskIsTooDifficult` holds the catalog
to them: the first certificate's course is the reach; a beat is first asked
at the second, only to be finished; by hand none before the last asks more
than bronze, the last asks silver once, none asks gold; each can be earned
with no rare thing and at most one medal.

What a medal asks is measured, not guessed: `internal/agentapi`'s
`careful_test.go` sails every standing course through the machine sailors'
tools as a plain, careful sailor would, in a Jolly boat and a yacht in 6, 12
and 20 knots, in seed 1's world, and a Jolly boat to the lip and back, and
prints each run as a multiple of its course's expected time:

```sh
KEEL_CAREFUL_RUNS=1 go test ./internal/agentapi -run 'TestCarefulRuns|TestCarefulEdge' -v
```

`KEEL_CAREFUL_ONLY='the Reach,Jolly boat,12'` sails one, and
`KEEL_CAREFUL_TRACE=1` prints the boat once a second. One run, the Reach in a
Jolly boat in 12 knots, is sailed in every test run and held to bronze.

### Trying it

```sh
go test ./internal/store -run 'BoatsKept|TheJudge|ThreeTasks|ByHand|TheLogReadsCertificates' -v
go test ./internal/race -run 'RacesAskTheCertificates|ATrialsRun|HarbourJob' -v
go test ./internal/race/committee -run 'Reach|ATrialsTimeLimit' -v
go test ./internal/certs -run NoTaskIsTooDifficult -v
go test ./internal/fleet ./internal/owner -run 'Certificates|EveryBoat' -v
go test ./internal/agentapi -run 'CertificateWords|CertificatesHeld|HowTo|HandbookLadder|BoatNeedsACertificate' -v
go test ./internal/edge/edgetest -run CertifiedToTheSailor -v
go test ./internal/logbook -run LogCertificates -v
```

## The weekly world

A world lasts a week. Every world ends on a published schedule, **Sunday
at 6 pm in New York** (`America/New_York`, so 6 pm there all year: 22:00
UTC in US summer time, 23:00 in winter); the next is made a day ahead,
inside keel, and begins at once in the running process, in a pause of
under a second, with every player back at the new Port Royal and a blank
chart.

### The schedule and the states

`KEEL_WORLD_SCHEDULE` is a weekday, a local time and a zone, with how long
before the end a world is **closing** (`notice`) and its successor made
(`ahead`): `Sun 18:00 America/New_York notice=72h ahead=24h`, production's
and the local cluster's, and the default. An hour the zone skips or
repeats when its clocks change (`Sun 02:30 America/New_York`) is refused at
start, as is anything malformed. For tests and a world of minutes it is a
period from an anchor in UTC instead: `every=10m
from=2026-11-01T00:00:00Z notice=4m ahead=3m` (`internal/worlds`).

A world's row is `next` from the day before it begins, `active` while it is
sailed, `ended` after, and `dropped` once its data is gone; `begins_at` and
`ends_at` say when (UTC, like every stored time). Its end is fixed as it
begins: the schedule's first end at least `ahead` after its beginning, so a
world begun late or by hand lasts from one to eight days. **Closing** (the
last `notice`) and **generating** (a `next` world with no terrain yet) are
never stored: they follow from the clock and the rows.

### Jobs

`internal/jobs` runs what falls due, only in the process that holds the
simulation's lease, its writes fenced by its epoch as the world's are; no
job takes a lock of its own. Each run is a row of `job_run`, one for each
job and due time, so a job runs once for each however often keel starts:
a run that fails is tried again in its row after its retry, and one whose
process stopped first is the next process's. The world page lists the
last twenty.

| Job | Due | Does |
|---|---|---|
| `next-world` | `ahead` before the end (Saturday 6 pm in New York) | the next world's row, a seed from `crypto/rand` (or `KEEL_WORLD_SEED`), its terrain made on one goroutine (about 4.5 s and 400 MB at most on the Mac) and stored, then its week of weather for when it is planned to begin (a few ms, [Wind and weather](#the-week-stored)); a world no attempt of which passes the rules is discarded and another seed drawn; tried every 5 minutes until stored |
| `closing` | `notice` before the end (Thursday 6 pm) | the news's Notices to Mariners: the world's end, each reader seeing it in their own time |
| `editions` | daily 00:05 in the schedule's zone | each day of the world sailed before today whose edition is not set (up to eight back) set: its stories in their places and its figures ([The day's news](#the-days-news)) |
| `arrival` | as each world begins | the world's arrival (its islands to find) and the last world in review, written into its first edition, once |
| `switch` | 5 minutes before the end | the next world loaded, the simulation told its last tick, then the switch |
| `sessions` | daily 07:00 UTC | sessions not seen for 400 days, the cookie's life, deleted 1,000 at a time; and the record of the owner's actions older than two years |
| `worlds` | daily 07:15 UTC | ended worlds older than `KEEL_WORLD_KEEP` (four weeks): each partition detached `CONCURRENTLY`, then dropped, with a 2 s lock timeout, an interrupted detach finished first; the row kept, `dropped`; job runs older than 90 days deleted |

### The switch

keel is two halves: the process (configuration, logs, metrics, listeners,
the pools, the lease, the page, sessions, jobs) and the world half
(terrain, chunks, chart and sight table, the simulation and its loop, the
input log, the world's writes, the edge, the world page's view of it),
which `cmd/keel/world.go` opens and closes. The public routes reach the
world half through one pointer each.

At the end's tick (`(ends_at − epoch) × 30`, an `End` command in the input
log, so a replay ends there too) the falls take every boat afloat, each an
event `taken` where it was; the loop stops; the final checkpoint and those
events are written; one fenced transaction ends the old world and makes the
next the active one, its epoch the end; the next world's half opens, loaded
five minutes before; every game connection is closed with **4004**, and a
connection meanwhile is told **1013**. Phones reconnect in 0.2 to 2 s and
launch in the new basin. On the Mac with 200 scripted sailors the switch
took 92 ms, closing the old half 10 ms.

**A world's end missed while keel was down** is switched as keel starts,
after the lease and before the world is loaded or anyone let in: the next
world made first if it was not, the missed ends one switch, the new world
beginning then.

### On the phone

`Welcome` carries the world's end, its closing and the schedule's zone. The
game shows the countdown at all times, by the world clock and never the
device's: under the instruments, on the chart and its list, and on the
pocket chart's caption while the world is closing; in amber then. The menu
says the end in the player's own time and New York's ("Monday 12:00 NZDT
(Sunday 6:00 pm ET)"). Three notices are worked out on the phone, each once a
world: the closing, the end an hour and ten minutes before, and a new world
at its first Welcome (`ui/countdown.ts`). The clock forgets its samples at a
Welcome to another world.

The end is staged by the world clock, the same on every page
(`edge/taken.ts`, `world.edge.end`): from a minute before, the falls' roar
and the mist closing in; from twenty seconds, the near sea breaking off
ring by ring toward the boat, the slabs falling into the mist; at the end
the screen fades to the mist, "The falls take the world"; the new world
rises out of it after its Welcome.

### `/api/status`

`GET /api/status` is the website's, the one route its Worker reads, and
**only that Worker may call it**. Two locks, either of which holds alone:

- **At Cloudflare**, an Access application on
  `play.keelovertheedge.com/api/status` with a Service Auth policy that
  lets through one service token, the Worker's (`infra/tofu/access.tf`). The
  Worker sends the token's `CF-Access-Client-Id` and
  `CF-Access-Client-Secret`; anyone else is refused before the tunnel.
- **In keel**, `internal/access` checks the token Access signs every
  request it lets through with, `Cf-Access-Jwt-Assertion`: RS256 against
  the team's keys (`https://<team>/cdn-cgi/access/certs`, fetched when a
  token names one not held, at most once every 10 s), issued by the team,
  for the application's audience tag, in date. Anything else is 403
  `access`. Its settings, `KEEL_ACCESS_TEAM` and `KEEL_ACCESS_AUD`, are
  written to Infisical by OpenTofu from the application itself; with
  either unset, **the route is not registered at all**, so a cluster
  without Access serves nothing (the local cluster, `tools/dev`).

It reads no session, sends no CORS, and says `Cache-Control: private,
no-store`: the protected address is never in the zone's cache. A caller
that takes gzip gets it gzipped (about a quarter of the size).

What it carries is built by `internal/status` from the newest frame, never
from the simulation, and kept 30 s, so a burst of calls costs one build:

- the numbers: `atSea` (every boat in the water), `machinesAtSea`,
  `queued`, `world`, `endsAt`, `closing`, `turn` (the schedule's weekday,
  time and zone, for the countdown's words and a calendar), `charted` (the
  subjects the world's sailors charted, not Port Royal's island known from
  the start), `hour` (the sky's hour at the centre, noon 12) and `at`;
- `map`: the disk's `lip` and mist `band`; the charted `islands`,
  `places` and `features`, each a table of columns in the order the chart
  letters them, places to 25 m, each island's coast traced from its model
  and rounded to 25 m (worked out once per island per world); the
  `weather`, the whole disk's as every sailor's chart shows it, a 32 × 32
  grid (mean wind and its direction, gust, rain, fog, pressure) sampled
  with the chart's own physics, and its systems and fronts as the chart
  draws them; and up to `KEEL_STATUS_BOATS` boats anyone may watch, the
  watch list's liveliest first with no viewer, to 100 m and 15°, their
  kind and whether a machine sailor sails them, nothing else.

**Nothing uncharted is ever in it**: its subjects and coasts are the
chart's entries alone. `internal/status/testdata/status.md` describes it
field by field and `seed1.json` is one, of seed 1's world all charted at a
busy moment, for the website's tests (`go test ./internal/status -run
TestSeed1 -update` writes it again). Seed 1 half charted is about 35 KB, 8
KB gzipped; all charted, 43 KB, 10 KB gzipped; a build takes a few
milliseconds.

### On the world page

At the top, always in view: the countdown to the end by keel's clock, the
end in New York's time, UTC and the owner's own, the closing's start and
when the next world is made. The lifecycle card holds the next world (its
number, seed, attempts and time) and the jobs' runs. Once the next world is
stored, its tab draws it as the current world is drawn; **Make another next
world** (its number typed) discards it and makes another from a new seed,
until ten minutes before the end. **Begin the next world now** (the active
world's number typed) ends the world a second later and switches, as the
end would.

### A world of minutes

```sh
KEEL_WORLD_SCHEDULE='every=10m from=2026-01-01T00:00:00Z notice=4m ahead=3m' go run ./tools/dev
curl -X POST 'http://127.0.0.1:9090/debug/end?in=90s'     # the world sailed ends in 90 s
```

`/debug/end` (developer's commands) brings the world's end near: stored,
told by the next Welcomes, the jobs due at once. `client/e2e/world-end.spec.ts`
ends the browser tests' world so, and keeps keel down across an end with
`POST http://127.0.0.1:19099/restart?down=25s`.

## The owner's tools

Tools for the owner alone, which no player ever sees: **the world page**, a
map of the whole disk with everything on it and controls beside it, and
**the free camera** in the game, for an account that carries **the
owner's flag**.

### The world page

On keel's internal listener at `/owner/`, which has no route to the
internet. From a phone, or any of the owner's devices on the tailnet,
production's opens with no tunnel at
**https://keel-prod-1.tail2bec2e.ts.net:9090/owner/**
(see [Opening it](#opening-it)). Or reach it through the tunnel to
production, or a port forward on the local cluster, or keel's own address
in the inner loop:

```sh
go run ./tools/ops -tunnel          # production: http://localhost:9090/owner/
kubectl --kubeconfig .dev/cluster/kubeconfig -n keel port-forward deployment/keel 9090:internal
                                    # the local cluster: http://localhost:9090/owner/
cd client && npm run owner          # the inner loop, beside go run ./tools/dev: http://localhost:5184/owner/
```

**The map**: the land, drawn once per world as the world generator's
preview draws it (`internal/worldgen/chart`, 8 m a pixel, 2,100 pixels a
side, cached with the world's digest as its ETag), the coasts, and an
island zoomed into at the lattice's resolution; over it, redrawn each
second, every boat pointing its heading (the owner's orange, players' blue,
AI grey, a boat falling pink, a staying boat hollow, an unseen one dashed)
with a free camera's eye joined to its boat, the mean wind every kilometre,
the gusts (the wind over its mean every 100 m, orange a gust, blue a lull),
the current every 250 m, the calm water's ring, the mist band and the lip,
and the start area. Each layer switches; a drag pans, the wheel zooms about
the pointer. **A click picks a point**: its height or depth, how far inside
the lip, the nearest island, and whether a boat may be put there. Beside
the map: **the world** (its number, ID, seed and generator, when it was
made, its epoch, the tick, world time, the sky's hour at the centre),
**the weather** (the spell's regime, wind at mid-disk, drift, gust factor,
the next change), **the boats at sea and in the queue**, and **the
islands**, by number and name, each taking the map to itself. Each card
folds to its head at a click (`fold.tsx`; what was folded is kept in the
browser).

**On a phone** (under 700 px) the page scrolls, the map above the cards,
which start folded but the world's, the boats' and the queue's; the layers
fold behind a key, what was picked is under the map, and two fingers zoom
it.

The page (`client/src/owner/`, Preact and Canvas 2D, no map library) is
built apart from the game into `dist/owner/` (`vite.owner.config.ts`;
`npm run build` builds both), which the game's listener never serves.

Its data and controls, under `/owner/api/`, are also for tools: `world.json`
(the world now: boats, queue, weather, wind, clock; built by one goroutine
once a second from a copy of the latest frame, so no request holds a
frame), `gusts.bin` (168 × 168 signed bytes, 0.1 m/s a step), `islands.json`,
`places.json` (every place and light, with names), `current.json`,
`land.png`, `coasts.svg`, `island/{n}.svg` and `point?east=…&north=…`.

**The guard** (`internal/owner/guard.go`): every request whose `Host` is not
`localhost` or a loopback address, on any port, or a host the page is
served to the owner's devices at, port and all (`KEEL_OWNER_HOST`: in
production the machine's own name on the tailnet,
`keel-prod-1.tail2bec2e.ts.net:9090`, and its forward's address,
`10.43.0.54:9090`), is refused, so a page the owner has open elsewhere
cannot read the map or work a control by re-pointing a name of its own at
this computer or at that address (DNS rebinding): such a request carries
that page's own name, never the machine's. A control
must also pass `net/http`'s cross-origin protection (`Sec-Fetch-Site`,
`Origin`), be JSON and at most 4 KB. Responses carry no CORS header, forbid
framing and a strict Content Security Policy. The probes and the metrics
are not under the guard.

### The controls

Each a POST of JSON, logged at info with the account, the boat, the point
and the address it came from, and counted (`keel_owner_actions_total`).
They act on the owner's own boats alone: a boat whose account does not
carry the flag is refused, and no other player's boat is ever moved.

- **The owner's flag** (`POST /owner/api/flag {"account", "on"}`, a box on
  a boat's row or the queue's): the account's `tools` column
  (`00008_tools.sql`; a check keeps it off AI accounts), then the sessions'
  cache forgets the account and its open connection is told (a `Tools`
  message), so it takes effect at once. Cleared, its free camera comes back
  and its boat is seen again.
- **Priority** (`POST /owner/api/priority {"account", "on"}`, a box beside
  the flag on a boat's row or the queue's, for a human's account or an
  AI's): the account's `priority` column (`00016_priority.sql`), then the
  sessions' cache and the MCP door's cache of tokens' accounts forget the
  account. A priority account never waits for a boat; the change applies
  from its next join, and a boat at sea keeps the place it was given.
- **Every boat** (`POST /owner/api/every-boat {"account", "on"}`, a box on
  an account's card, human or AI): the account's `every_boat` column opens
  every kind of boat to its sailor whatever its certificates, for testing;
  read as it takes a boat, so nothing is pushed, and a boat it sails that
  closes again is kept until it changes boat or next goes to sea. The card
  shows the certificate held and the next one's count.
- **Teleport** (`POST /owner/api/place`): to the point picked, to the start
  (where a new boat would appear, clear of other hulls), to an island's
  approach (the first water 3 m deep on the line from its highest point
  toward the centre, facing the island), to a place's (the place itself in
  water that deep, else the first such water toward the centre), or under
  the boat's free camera;
  at rest, its heading kept unless given. Refused over land or shallower
  than 2 m (with land sailed), at or beyond the lip, or within 10 m of
  another boat. It is the simulation's `Teleport`, through the owner's
  sender (`bus.Queue.Owner`, which sends `Teleport`, `Stay` and `Unseen`
  alone): the boat's course is cleared and its voyage **placed**, so going
  over the lip or an approach to it in that voyage is counted but written
  as no event; the voyage after it starts clear. The input log replays it.
- **Unseen** (`POST /owner/api/unseen {"boat", "on"}`): the boat is left
  out of every other connection's view, and touches nothing and casts no
  shadow, as a boat falling over the lip does.
- **A new world** (`POST /owner/api/world {"number"}`): see "Beginning a
  new world" above.

`/debug/place` stays the developer's (`KEEL_DEV_COMMANDS=1`), for the
browser tests: it moves any boat and marks nothing.

### Accounts

**The Accounts tab**, always shown beside "World N" (and "Next: world N+1"
while there is one), is the owner's hand on every account, at sea or
ashore. At its head: the counts (`accounts.json`: humans, made this week,
seen today; machine sailors; grants live; accounts stopped). **The
search**, next under them, takes one box: an account's ID; an AI app's
access, refresh or connection token, or a session's cookie, found by its
hash (a token comes only in the POST's body, is never logged and never
echoed back, and the answer says when it has ended, and when nothing is
known of it: an access token's row goes a day after it expires, a grant's
30 days after it ends, a session's after 400 days unused); or a sailor's
name or part of it, compared by its key (`moderation.Key`: case, width,
spacing, separators and letters that look alike make no difference; `%`,
`_` and `\` are themselves), the exact key first. Nothing typed lists
every account. Results are humans, 50 a page, each with its machine
sailors (a machine sailor found shows under its human), sorted by **last
active** (oldest or newest first), made, or the machine sailors' latest
call. A boat's row and a queue place's on the World tab have "Account",
which opens the card.

**The card** shows what the game keeps, and nothing it does not (no
addresses, devices or history of sessions): name, look, made, last active;
passkeys (made on, made, last used, synced, a clone warning); the recovery
code's date; sessions (how many, the latest seen); the machine sailors
with their own cards; the fleet; the machine sailors allowed; its boat at
sea or its queue place; the owner's flag and priority; stopped, when and
why; a machine sailor's apps and connection token, as its player's account
page lists them; and **the record** of what the owner did to it. It is read
again every 5 s while the tab is shown.

**Last active** is `account.last_seen_at`, written at most once an hour:
for a human as an account is made, a session is used (the sessions'
cache), a passkey signs in, a recovery code is used, and a game
connection open over an hour ends (it uses no other route meanwhile); for
a machine sailor with its grant's last use, off the call. It is shown in
whole days of 24 hours from now ("today", "1 day ago", "41 days ago"), or
"never" for a machine sailor not called since it was made, or "at sea now".

**The actions**, each a POST of JSON on the card; with `"check": true`
each answers what it would do, in numbers and words, and does nothing,
which is what the confirmation shows. Each is one transaction with the
account's row locked, then reaches every cache at once, so nothing waits
out the sessions' 30 s or the door's:

| Action | What it does |
|---|---|
| **Stop** (`/owner/api/accounts/stop {"account", "reason"}`) | `stopped_at` and the reason set; every session ended; every live grant of the machine sailors it reaches (its own, or a human's) revoked `operator`, for good. Then the stopped set gains the account (and a human's machine sailors), the sessions' and the door's caches forget them, the game connection is closed with 4003 and "This sailor has been stopped.", every boat leaves the water with no grace and every queue place goes, and each machine sailor's waiting call ends in the stop's words and its helm is dropped |
| **Start again** (`…/start {"account", "reason"?}`) | Clears the stop. Revoked grants stay revoked, ended sessions ended: the player signs in with a passkey or the recovery code, and approves their apps again. A human's machine sailors start with it, but those stopped on their own |
| **Revoke tokens** (`…/revoke {"account", "reason"}`) | Every live grant of an AI account, or of each of a human's machine sailors, revoked `operator`; each machine sailor's waiting call ends and its boat goes into its grace, so an agent approved again within it keeps the boat. Nothing is stopped: the answer to a leaked token |
| **Delete** (`…/delete {"account", "name", "reason"}`) | The player's own deletion, its sailor's name typed again: a human with its machine sailors, or one machine sailor; then the same as a player's (connection closed with 4003 and "This sailor has been deleted.", credits "a former sailor"). An account carrying the owner's flag is refused until it is cleared |

A stop and a delete need a reason (1 to 500 characters), a start does
not. The owner's flag, priority and the machine sailors allowed are on the
card too (the routes above), and the grant lifetime moved here from the
World tab.

**A stopped account** is refused at every door, and why:

| Door | The refusal |
|---|---|
| A session's cookie | `SessionAccount` finds no stopped account's session, so an old cookie, the cache's next miss and a sign-in racing the stop all fail |
| Passkey sign-in (`/signin/finish`) | 403 `stopped`, **after** the passkey is checked and its counters written back, never 404 `unknown-passkey`: that answer lets the browser forget the passkey (WebAuthn Level 3, `signalUnknownCredential`), and a start would find it gone |
| The recovery code (`/recovery`) | 403 `stopped`; the code stays unspent |
| The approval page | 403 `stopped` after the passkey; approving for, or making a connection token for, a machine sailor stopped on its own, 409 `stopped` |
| The code exchange and the refresh | `invalid_grant`, "revoked by the game's operator" |
| The MCP door | 401, "This machine sailor has been stopped by Keel Over the Edge: its tokens no longer work." (`keel_mcp_door_total{result="stopped"}`) |
| The game connection | 403 `stopped` at the upgrade, and 4003 as a connection claims its boat, from **the stopped set** (`internal/accounts`, the accounts stopped in memory, loaded as keel starts and changed only after a stop's or start's commit), which closes the instant between a session read and its connection registering |

A machine sailor is stopped when it, or its human, is. A stopped player
sees the reason's words, not the owner's reason, which may name a report or
another player.

**The record** (`account_action`): every stop, start, revoke and delete,
and every flag, priority, cap and lifetime set, and every switch for
sailing together, with the sailor's name as it was, the reason or value,
`page` or `command` (or `game`, for an account the game stopped because
its player said they are under 13: `young`), and the address. It has
no foreign key, so it outlives a deletion; the `sessions` job deletes
entries older than two years. The logs keep 14 days: a stop's reason must
outlive them. `GET /owner/api/actions.json[?account=…]` lists the latest
100.

**`keel admin`** is the same from the command line, a client of these very
routes (never of the database: one process holds the boats, the
connections and the caches):

```sh
# production, in keel's own pod (distroless: keel is the only program)
tailscale ssh root@keel-prod-1 'kubectl -n keel exec deploy/keel -c keel -- /keel admin search ann'
# or through the tunnel's forward of the internal listener
go run ./cmd/keel admin -addr 127.0.0.1:9090 show 0199…
```

`search [TEXT]` (`-` reads it from the standard input, so a token stays out
of the shell's history), `show ID`, `stop ID -reason …`, `start ID`,
`revoke ID -reason …`, `delete ID -name … -reason …`, `flag ID on|off`,
`priority ID on|off`, `cap ID N`, `lifetime 90d`, `actions [ID]`,
`settings`, `links on|off`, `boarding on|off`, `linklife 24h`, `chat
on|off`, `shipmates on|off`, `spectators on|off`, `countries BR,AU` (`""` clears them),
`newsailors N`, `humancheck on|off`,
`reports`, `report ID` and `act ID ACTION` (see [Reports](#reports)); text,
or `-json` as keel answers. Without `-yes`, `stop`, `revoke`, `delete`,
`lifetime`, `links off`, `linklife`, `chat off` and `act` only say what
they would do. The command's actions are recorded as `command` (the
`Keel-Source` header).

### Links to come aboard

The owner's switches for everyone, on the Settings tab and in `keel
admin`: how long a skipper's link lasts from when it is made (24 hours to
start, 5 minutes to 7 days), whether links work, and whether anyone may
come aboard. They live in the `setting` row and, loaded as keel starts, in
one set in memory (`aboard.Switches`) that the play routes, the owner's
page and the game connection read. `GET /owner/api/settings.json`; `POST
/owner/api/settings {"linkLifetime"?, "links"?, "boarding"?, "check"?}`
answers `{"settings", "words", "ended"}`, the working links it stops. Each
change is written with its record in one transaction, then to memory.
Links off ends every live link for good; a shorter lifetime stops older
links at once and ends nothing, but a longer one never lengthens a link
past the expiry it was made with. The `sessions` job deletes links a day
after they stop working; a deleted skipper's go with the account.

**Chat's switches** sit beside them, on the same card as one group, Chat,
each row its name, its state and its key, and in the same `setting` row:
chat on or off for everyone (off is asked once, "Chat off for everyone?
Every line stops at once"), shipmates' messages on or off (off: every
message between shipmates is refused as resting, at once), spectators
reading machine sailors' chat on or off (`spectator_chat`, on to start;
off: no spectator reads a line from the next one, owners watching their
own machine sailor included, and each is told chat is off, which puts
their strip away; those aboard still talk), then the countries where chat
is off, two letters each as ISO 3166 has them (`BR, AU`; nothing for
none). Chat off for everyone silences spectators too. The settings'
routes take `"chat"`, `"shipmateMessages"`, `"spectatorChat"` and
`"chatCountries"` too; each change is recorded, then every game
connection is told how chat stands for it.

**New sailors' settings** are a group of their own on the same card, New
sailors: the human check on or off (`human_check`, on to start; off is
asked once, "The human check off? New sailors come in unchecked until it
is on again"), and how many new sailors one address may make in 24 hours
(`new_sailors_per_address`, 20 to start, 1 to 1000). The routes take
`"humanCheck"` and `"newSailorsPerAddress"`; `keel admin humancheck
on|off` and `newsailors N` the same. Each change is recorded
(`human-check`, `new-sailors`) and takes effect at the next begin; see
[New sailors](#new-sailors-the-count-and-the-human-check).

### Reports

**The Reports tab**, beside Accounts, is the queue of reports open
(`GET /owner/api/reports.json`, read every 10 s while it shows): a
child's safety first, marked plainly, then the players with the most
reports open, then the oldest. Each row has the reason, who reported whom
(a machine sailor marked), where, the reports open on that player, the
lines it holds, an answer from the player waiting, and how long it has
waited. A row opens **the report** (`GET /owner/api/report.json?id=`):
who reported and who is reported (with a machine sailor's human), where,
who was aboard and their bands, the note, whether it is still taking the
next 10 minutes of the conversation, the lines it holds in time order
(the one reported marked; the players' words shown as text, never
markup), the owner's notes and the player's answer, a notice's details,
and its outcome, hold and referral. The lines are shown here and nowhere
else: a line of chat is only ever written down in a report. An account's
card links the reports open on it and its machine sailors, by name.

**The actions**, each `POST /owner/api/reports/act {"report", "action",
…}`, first with `"check": true`, whose words the confirmation shows, and
then done; the queue is read again after:

| Action | What it does |
|---|---|
| `dismiss` | Closes the report; nobody is told |
| `warn` (`"note"`: what was seen) | A statement of reasons at the player's next entry; every report open on them closes |
| `mute-chat` (`"days"`: 1, 7 or 30) | The player's chat muted, and they are told why |
| `stop`, `delete` (`"reason"`, required) | As on the account's card, on the account reported; the page asks the reported name typed again to delete |
| `remove-line` (`"line"`, `"at"` as `report.json` gives them) | The line goes from the game's memory and every report holding it; its sender is told why |
| `purge` | Every line the report holds goes, from every report holding it |
| `hold`, `release` | Kept a year at least, past its accounts' deletion; or kept as any other |
| `under-13` | The human deleted as under 13 |
| `referred` (`"referred"`: to whom, and its reference) | Recorded as referred |

A machine sailor's words are its human's to answer for: a warning or a
mute reaches the human. `keel admin reports` lists the queue, `keel admin
report ID` writes a report whole with its lines (each with the `-line`
and `-at` to remove it), and `keel admin act ID ACTION [-days N] [-reason
…] [-note …] [-line N -at T] [-referred …] [-yes]` acts, telling first
without `-yes`.

### The free camera

**F** flies it off the boat and back; **Escape** brings it back; on a phone
the menu's "Free camera (F)" goes in. The keyboard flies it level (W A S D
or the arrows, Q and E down and up, Shift three times faster), the mouse
dragged turns it; on a phone one finger looks, two fingers fly it over the
water, a pinch climbs and descends; the wheel scales its speed, which rises
with height from 10 m/s at 2 m to 150 m/s at 500 m. It roams the whole disk
and 500 m past the lip, from 2 m to 500 m above the sea and never into the
land held under it (`render/freecam.ts`). **The screen is clean**: a tap on
the picture shows "Back to the boat" for three seconds. With reduced motion
a flick of two fingers does not glide on.

The scene follows **its focus**: the boat, or under the free camera the
point beneath it. The floating origin, the dome's bend, the tile field, the
land's meshes, the ocean and the sky are about the focus; the boat is drawn
where it is; the module's ground slots stay under the boat.

**Online it is the owner's alone**: `Welcome.tools` and `Tools` say whether
the account carries the flag. The page sends `Command.roam` (the camera's
point and height, in centimetres) as it leaves the boat, at most five times
a second once it has moved 20 m, and as it comes back. The edge honours it
only from a connection whose account carries the flag (any other is
counted, `keel_owner_refused_total{what="roam"}`): **the connection's eye**
becomes the camera's point, and the other boats it is sent, its sea's
window and the land's chunks it is handed (by a second handout made for
500 m) are about the eye. Its boat **stays** (`bus.Stay`): not stepped, kept
in the grid so others see it, touching nothing; the snapshot's flag bit 4
(layout 9) says so, and the prediction holds it as it holds a fall, starting
again once from the server's state when the camera comes back, the flag is
cleared or the connection ends.

**In the sandbox** anyone may fly it (F, or the developer panel's button),
nothing is sent, the boat stays, and the world file's land is handed about
the camera as a server would.

The staying, unseen and placed marks are kept in the input log's snapshots
(an optional trailer, written only when a boat has one) and in the digest
when set, but **not in the checkpoint**: a restart releases them, and the
world's snapshot format (10) is unchanged.

### What it costs

The view's builder takes about 3.6 ms on the Mac with 1,000 boats about the
disk (`go test ./internal/owner -bench Build`), once a second, off the
tick; the tick with 1,000 boats is the same with it running
(`-bench Tick`), and no frame is made for want of one. The land is drawn
once per world, on the first request for it: about 1.3 s.

## Waves

The sea moves boats. The waves longer than about 8 m, which the 4 m tiles can
carry, are the **boat band**: a sum of 256 waves that the physics package
evaluates, so the server, the client's prediction and the tiles on screen
have the same sea. The shorter waves are the detail band, drawn and never
felt (see [The sea's look](#the-seas-look)). An area's band is its wind sea
and a storm's swell, each raised or lowered by the current along its path,
and calmed in the land's lee.

### The waves

Each wave is `a sin(φ + k d·x − ω t)`, with `ω² = g k` (deep water). Its
direction `d`, its frequency and its phase `φ` are **the same over the whole
world and never change** (`physics.PrepareSea`, from the catalog's
`weather.sea`): the frequencies and directions sample the plane of (ln ω, θ)
by the R2 sequence, from the frequency of a 76 m wave to that of an 8 m one
and all the way round the compass, and the phases come from a hash of the
wave's number. Only the amplitudes follow the weather. A wave whose frequency
or direction moved with the wind would sweep its phase through whole cycles:
by `t dω` after `t` seconds, and world time is tens of millions of seconds.

The world is cut into **sea areas** 463 m (a quarter of a nautical mile) on a
side, 37 by 37, the middle one centred on the world's centre. Each area has
the wind that raises its waves and its fetch, in whole steps (`SeaInput`:
0.01 m/s, a 65536th of a turn, a metre), and from them an amplitude for every
wave (`SeaArea`): the JONSWAP spectrum with its fetch-limited fits, limited
to the fully developed sea, spread about the wind as cos²ˢ(θ/2), each wave
carrying the energy of the patch of (ln ω, θ) it stands for. The amplitudes
are then scaled together to the spectrum's own variance over the band, so
the sea is as high whichever way the wind blows, and those under a tenth of
the highest are left out: from 8 waves in a calm to about 100 in a gale are
evaluated. At a point between four areas' centres the **amplitudes** are
blended, not the surfaces, with weights smoothed so that the slope is
continuous: every place sums the same sines, so the sea is one surface and
keeps its height where areas meet.

Each area's wind is its **wave wind**, the mean wind at its centre averaged
over the last minutes (see [The wave wind](#the-wave-wind)), and its fetch
for that wind's direction, which the land shortens (see [Fetch and
shelter](#fetch-and-shelter)); over open water, and with `KEEL_LAND=off`,
it is the cap (`weather.sea.fetchCap`, 6 NM).

**The stretch** is a licence, stated as one in the catalog. Over the fetch
the disk allows, a sea grows only in step with the wind (Hs ∝ U √F, the
Coastal Engineering Manual's fetch-limited growth), while an open sea's
grows with its square (Pierson and Moskowitz): left to the fetch, a gale
would raise a metre at 3.6 s, a trade wind's sea scaled up. A storm that
travels at about the group speed of its own waves keeps them under its wind
and raises them far past the fetch it stands on, the moving or "trapped"
fetch (Kudryavtsev and others; Bowyer and MacAfee), as the game's storms,
at 3–6 knots against a 3.5 s wave's 5.3, do. So above
`weather.sea.stretchFrom` (17 knots) the wind sea's fetch is stretched by
(U / stretchFrom)², at most `stretchMost` (3.5) times
(`physics.Waves.stretch`): the sea grows with the square of the wind, its
period lengthening with it. At and below 17 knots the factor is exactly 1
and every amplitude is what the fetch alone gives, bit for bit (`go test
./internal/physics -run NoStretch`). The factor is capped, not the fetch,
so a short fetch's shelter keeps its ratio to a long one; the lee's table
stretches the lee's fetch the same way (it reaches four times the lee's
reach). A stretched sea's peak is longer and narrower against the band, so
its cull rises with the stretch, to `stretchCull` (0.15) at the most,
which keeps the waves a step sums as many as before. The swell is its own,
and is not stretched.

Over open water, by the wave wind (`go test ./internal/physics -run
SeaStates -v`):

| Wave wind, knots | 10 | 15 | 20 | 25 | 30 | 35 | 40 |
|---|---|---|---|---|---|---|---|
| Hs, m | 0.25 | 0.42 | 0.71 | 1.16 | 1.69 | 2.05 | 2.29 |
| Peak period, s | 2.40 | 2.75 | 3.37 | 4.21 | 5.05 | 5.53 | 5.79 |
| Peak wavelength, m | 9 | 12 | 18 | 28 | 40 | 48 | 52 |

About half the Met Office's Beaufort heights for a well-developed open sea
at forces 6 to 8, and twice the fetch's alone. `go test ./internal/weather
-run TestWeeks -v` tallies the wind sea over the first week (over 24 in the
long run): by the wave wind's force, by regime and within 1.5 NM of the
centre, beside the sea the fetch alone raises. Where force 8 blows the sea
is 1.8 m or more, a stormy spell's 95th percentile 1.3 m or more, and the
trade wind's median and the inner waters' quartiles are within 2% of the
fetch's own.

Time is the tick. A wave's phase from its frequency is the fraction of
`turns × tick`, the product taken exactly (`SeaAt`), so it is the same bits
on every machine and good for ticks to 2⁵³.

### Swell

A storm raises **swell**, a long, low lift that runs ahead of it
(`physics/swell.go`). Its period is a licence, stated as one in the
catalog: a storm the size of the game's raises waves of 2–4 s by the growth
laws, which travel no faster than it does, so its swell is given a peak of
5.5–6 s (drawn per storm from its seed) across a band of 5–6.5 s
(`weather.systems[storm].swell`), and runs at the group speed of those
periods, about twice the storm's own. `SwellAt(record, x, y, tick)` sums
five periods across the band, each weighed by the swell's spectrum about
its peak: each period's waves at the place left the storm at their own time
(three of Newton's steps on |A − P(τ)| = c_g (t − τ),
`weather.sea.swellSteps`), carry its strength then, and are spread beyond
its edge as √(R / d). So a growing storm's longest waves, which left it
last, come first and its swell's period shortens as it nears; its height
at its edge is 0.6–1 m by its peak wind (`swell.height`); a swell under
5 cm is none (`swellLeast`).

The server makes every area's swell at each keyframe boundary, the storms'
of the week (and the developer's) whose swell may be on the disk then
(`weather.Timeline.SwellSources`), a share of the areas a tick through the
seconds before it, and holds it until the next. Behind land it is
shadowed: by the area's open water toward where it comes from over how far
it came, never under a fifth (`shadowLeast`). It is part of `SeaInput`
(height in cm, period in 0.01 s, direction), sent in `SeaAreas` only when it
changed: once a keyframe at most while a storm's swell is on the disk. In
an area the swell is a partition of its own, a Gaussian in frequency 0.07 of
its peak wide (`swellSigma`), spread as cos⁸⁰(θ/2) (`swellSpreading`,
s = 40), scaled to its variance over the band and culled against its own
highest wave, so it never takes a light wind's sea away; the two combine as
√(a_w² + a_s²) a wave. An area's `Peak`, which the surf and the sea's sound
read, is the peak of its partition with more energy.

`go test ./internal/weather -run TestWeeks -v` tallies the swell's lead on
the storms' own wind over three weeks (a hundred in the nightly run):
where a storm's 20-knot wind reaches a place half an hour or more after
the storm is whole, its swell comes first, at 95% of such places by ten
minutes or more. Where a storm forms over a boat its wind grows with it,
and nothing runs ahead.

### Waves on a current

Each wave is raised against the current along its path and lowered with
it, as wave action is kept (Longuet-Higgins and Stewart): a/a₀ =
2 / ((1 + r) √r), r = √(1 + 4U/c₀), capped at 1.6 (`weather.sea.currentMost`),
a wave the current blocks (U ≤ −c₀/4) at the cap. A 3 s wave against a
knot is raised by 1.32. The waves keep their lengths, so the current
steepens them in height alone. An area's current is the open sea's at its
centre (`physics.SeaCurrent`), part of its inputs but never sent: the client
works it out from the world's way round, as the server does. So the outer
waters are roughest with the wind blowing inward against the drain
(`go test ./internal/physics -run AgainstTheDrain -v`: 4.4 NM out in a gale
from the west, Hs 1.46 m against the drain, 0.76 m with it). Whitecaps
rise with the current's raising of an area's waves.

### The waves' lee

Land of any height stops waves, so the shelter's tables hold a third byte a
direction, the **lee's fetch**: the distance upwind of the cell's centre
to the first land, to 800 m (`weather.sea.leeReach`), in 4 m steps, worked
out when the world is made by walking each cell's ray across the cells
(`physics.ShelterLee`). In the lee the wind sea is the one that short
water raises: the boat band keeps √(m₀(F_lee) / m₀) of the area's, m₀ the
band's variance of the spectrum (a table by wind and short fetch, made with
the sea), which over a few hundred metres is all but nothing, since the
waves there are shorter than the band's; it gives way to the area's over
the reach's outer half. The swell keeps 0.2 + 0.8 smoothstep(0, 800 m,
F_lee). The two are weighed by their variances. Each cell's factor is for
the sea of the area its centre is in, bilinear between cells' centres and
linear between directions (`physics.LeeAt`); the step, `WaveUnder` and
`SeaSample` scale the waves by it and cap what is left by the depth. A
chunk of a world made before (format 3) has no lee byte: its lee is open
water, so a world stored before this keeps its waves in the lee until the
next world. On the GPU a float texture of the cells' factors about the
camera (`ocean/lee.ts`, from the module's `leeGrid`) scales the tiles'
plane, the far sea and the surf, the shader doing the bilinear itself so
that the plane is the physics'. Port Royal's moorings keep under a quarter
of the open sea's waves from 13 of 16 directions and under a third from
any (`go test ./internal/worldgen -run BasinIsCalm -v`).

### The boat in waves

A hull feels the surface averaged over its waterplane and the slope of the
plane that fits it best (the effective wave of ship stability; `waves.go`).
For each wave both have a closed form, so the sea under a hull costs three
sine-and-cosine pairs a wave evaluated, and a long hull filters short waves
by itself. From it:

- **Heave and pitch**, in the state: the hull as a mass on the spring of its
  waterplane, toward the surface's height and slope, damped by how fast it
  moves against them.
- **Roll**: the righting lever is read at the heel off the surface, so a beam
  sea rolls the boat.
- **Surge and sway**: the water under a slope accelerates down it and
  carries the hull and its added mass along: the boat surfs.
- **Yaw**: that push, spread along the hull, has a moment which turns the
  hull with the water of an oblique wave, a few degrees each way in a chop.
  A kind takes a share of it, `waveYaw`, and the Jolly boat takes none: see
  below.
- **The water moves**: the hull's resistance and the foils feel the flow
  through the water, and the pitching mast rocks the apparent wind.

The sea is read once a step, where the boat is, and carried across the
substeps by its rates as the moving hull meets them. The new values are in
the boat's `physics.hull`: `waterlineBeam`, `waterplaneArea`,
`waterplanePitch`, `addedMassHeave`, `pitchInertia`, `heaveDamping`,
`pitchDamping`, `waveForce`, `waveYaw`. All but the beam are estimates, each
with its range beside it in `boats.yaml`. `waveForce` is the share of the
Froude–Krylov force; lower it toward 0.6 if the boat surfs too easily.

`waveYaw` is the share of that force's moment along the hull, and it is 0.
A boat left alone with its sheet eased rounds up until its sail is on the
edge of luffing, and all but stops; that is so in flat water too. In a sea,
with all of the moment, the hull is yawed by several times what the rudder
gives under a knot and a half. The sail loses its last drive, the boat stops
and slides to leeward, and with no flow over the rudder the helm does
nothing: steered for a beam reach from there, 70% of getaways failed, where
13% fail in flat water. With a quarter of the moment 29% fail, with none
11%. A boat that is sailing hardly notices: with or without the moment the
polar in waves differs by a hundredth of a knot in 12 knots, and by a tenth
running dead before 20. Raise the share only with the getaway test passing.

`go test ./internal/physics -run JollyBoatInAGalesSea -v` sails the Jolly
boat ten minutes in a gale's stretched sea, at rest and on the autopilot
close-hauled, on a beam reach and on a run with the handbook's trim, beside
the same runs in flat water: the sea adds no capsize, and she pitches under
30°. (On a broad reach, 135° off a gale, the sea rolls her over about once
in ten minutes where flat water does not; at 150° the fetch's own sea did
too.)

`go test ./internal/physics -run 'Waves|Surfing|Heave|BeamSea|Drift|UnderWay|YawMoment'`
checks what physics is sure of (a long wave is followed, a wave as long as
the hull is not felt, a released heave settles, a beam sea rolls the boat at
the wave's period, the boat surfs off the wind and does not gain to windward,
it does not drift away at rest, the moment along the hull is the push's own)
and what the game needs (a stopped boat gets under way in a sea as readily
as in flat water), and `go run ./tools/polar -sea 20` shows the rest. After changing a value: those tests, then the golden file and
`sea.json` (`go test ./internal/physics -run 'Golden|SeaFile' -update`), then
`scenarios.json`'s copy of the catalog's values, as for any parameter.

### The sky

The sun, the moon and the stars stand where one rule puts them,
`internal/sky`, from **sky time** and a place on the disk alone. The server
has the rule and its tests; the client runs the same Go in the physics
module (`skyAt`, `skyStar`), once a frame, so every player sees the same sky
and JavaScript computes nothing of it. Nothing in the game's rules reads the
sky yet.

### The rule

The disk is the polar cap of the sky's sphere, with the disk's centre at the
pole. A place r nautical miles from the centre stands `scale × r` degrees
from the pole, so it sees the real sky of the latitude `90° − scale × r`:
the Pole's at the centre and, at ten degrees to the mile, that of 45° north
at the rim. A body's height is 90° less the angle on the sphere between the
place and the point the body stands over (`At` turns the centre's east,
north and up into the place's, by that angle about the level axis square to
the place's bearing from the centre).

- **The stars** keep their J2000 places in the Bright Star Catalogue and turn
  about the pole once in a sidereal day: `day × year ÷ (year + 1)`, 117 min
  40.7 s for a day of 118 minutes. The Pole Star is moved the 0.74° to the
  pole itself, so it stands still: the Hub Star. Constellations keep their
  shapes from every place, a star whose point lies inside the disk never sets
  for anyone on it, and the Hub Star's height is `90° − scale × r` exactly.
- **The sun** rides a great circle over the centre, rising due east and
  setting due west there, once a day: day and night are equal everywhere,
  and dawn sweeps the disk from east to west (the east rim sees the sun 14.75
  minutes before the centre). The noon sun's height is 90° less the scale's
  degrees for each mile north or south of the line through the centre.
- **The moon** rides the same circle behind the sun by its age, a month of
  29.530589 days; its lit share is `(1 − cos age) ÷ 2`.

`At` gives the sun's and the moon's direction (the place's east, north and
up), height and bearing, the moon's lit share, and the **stars' matrix**,
which turns any star's catalogue vector (`Vector`) into its direction:
`Star` is that matrix on one star. `SunAltitude` is the sun's height alone,
for whatever comes to depend on night and day.

The package is held to the physics package's rules (`tools/physics -check`):
its own sine, cosine and arctangent, no fused multiply-add, no allocation.
Every angle is `2π × frac(t ÷ period)` taken on whole microseconds, the
remainder exact, so none loses precision however old the sky.
`testdata/sky.json` is the sky at 12 places and 40 times, compared bit for
bit by Go on both machines and by the module under Node
(`client/src/sky/golden.test.ts`); after a deliberate change, `go test
./internal/sky -run Golden -update`.

### Sky time

Sky time is whole microseconds of UTC since the sky's epoch, the catalog's
`sky.epoch` (midnight UTC, 1 January 2026), **the same in every world**: it
is the world's epoch plus world time (`sky.Time`). The first world's epoch is
that same moment, so there sky time is world time. `Welcome` carries the
world's epoch (`epoch_us`); the page counts sky time from it and the world
clock it draws the sea by (`client/src/sky/skytime.ts`), so the sky slews with
the clock and never apart from the sea. Offline the sandbox counts from an
epoch that puts world time 0 two hours after sunrise at the centre.

### The numbers

`shared/catalog/sky.yaml` holds the day in minutes (118: not two hours, which
divide the real day and would show a player who sails at the same hour every
evening the same part of the day for ever), the year and the month in days,
the scale in degrees to the mile, the epoch, the three angles at it, and the
**named stars**: name, number in the catalogue, right ascension, declination
and magnitude. `tools/catalog` checks the numbers against `sky.Params`, field
for field, and generates `catalog.SkyParams` and `writeSkyParams`, as for a
boat's physics. A change to any of them changes the catalog's version, and
the world starts empty at the next deploy.

### The stars' table

`tools/stars/bsc5/` keeps the Bright Star Catalogue, 5th revised edition
(Hoffleit and Warren 1991, CDS catalogue V/50), as CDS publishes it, with its
ReadMe; `tools/stars` checks their SHA-256, checks every named star against
the catalogue by its number (within 0.01° and 0.05 of a magnitude; the Hub
Star's declination excepted), and writes `client/src/sky/stars.bin`: the
2,360 stars brighter than magnitude 5.5 and north of −45°, brightest first,
six bytes each (right ascension and declination as 16-bit fractions, the
magnitude in hundredths and B−V in twentieths packed in 16 bits), 14 KB,
loaded with the scene. A device in WebGPU's compatibility mode draws the
first 1,336, to magnitude 5. `go run ./tools/stars` after changing the named
stars or the tool; its test fails if the committed table is not what it
writes.

### Drawing it

| File | What |
|------|------|
| `client/src/render/daylight.ts` | **The light of the hour**: one table keyed by the sun's true height at the boat, read between its rows: the sky's colours and the glow toward the sun, the sun's and the hemisphere's light, the sea's colours and wide highlight, the haze, the clouds, the sail's glow, the faintest star that shows, the lanterns. By night the main light is the moon, by its lit share and height; never both. The night rows keep a floor: a moonless night is readable |
| `client/src/render/sky.ts` | Writes the table into `look` and the two lights each frame, greyed and dimmed by the overcast; the sky's shader: the gradient, the glow, the sun, the moon's disc (1.5°, lit as a sphere by the true sun, so its phase is right), and the weather's sheet cloud over them ([Clouds and rain](#clouds-and-rain)) |
| `client/src/render/stars.ts` | The stars: one draw of quads, each turned by the module's matrix (one 3 × 3 uniform a frame, no trigonometry on the GPU), sized and dimmed by magnitude, tinted by B−V, faded low down, behind the sheets, the heaped clouds and the moon; a tap on a named star shows its name for four seconds, unless the sheets hide it |
| `client/src/render/lanterns.ts` | Navigation lights: one instanced draw of glows for every boat in view and the player's, each over its arc in the boat's own frame (Rule 21: red to port and green to starboard to 22.5° abaft the beam, white over the 135° astern, faded across 4°), on the dome so the sea hides them, lit while the sun is below the horizon at the boat |
| `client/src/render/camera.ts` | The tilt: a drag that would take the camera below its lowest view lifts its gaze toward the sky instead, up to the zenith, and back the same way |

To tune the look, edit the rows of `LIGHT_TABLE`: colours are display
values, as picked from a picture. Its Vitest test fails if a row is out of
order, if anything but the stars, the moon and the lanterns grows brighter as
the sun sinks, or if noon is no longer the day's look.

A boat's lights are the catalog's: `lights`, a list of `tricolour`, `port`,
`starboard` and `stern`, each with a node of the same name in its model where
the lantern is. `tools/catalog -check` fails on a light without its node, on
a tricolour on a boat of 20 m or more, and on lights that do not make the
full circle once. The Jolly boat carries a brass tricolour lantern at the
masthead, with the pennant's staff above it, and the keelboat hers at her
masthead, 9.56 m up. `render/lanterns.ts` places each light of each boat
at its own kind's node, from the model as it loads, up to three a boat.

### Seeing it

`?sky=dusk` (or `dawn`, `noon`, `midnight`, or an hour from 0 to 24, noon at
12 at the centre) draws the sky at that hour from the page's start, and
`?sky=midnight,0.5` with the moon that far through its month (0 new, 0.5
full). The developer panel sets the hour, the moon and the speed the sky runs
at (×1, ×60, held), and reads out the sun's and the moon's height and
bearing, the Hub Star's height beside `90° − scale × r`, and every named
star's height and bearing above the horizon, all by the module. Both move
only the sky this page draws: online nothing is sent, and the server's sky is
unchanged.

### The sea on the server

The frame holds each area's inputs twice (`bus.Sea`): **in effect**, and for
**the next second**. The sea changes only on a second's first tick, to what
was fixed a second before from the wave wind as it then stood. So a change
of weather reaches the waves no sooner than the next second but one, and
every client hears of it before it predicts a tick it applies to. The amplitudes
are not in the frame: the simulation keeps two windows of the whole world
(2.8 MB each), the one in effect and the one being made ready, a share of
its areas each tick, and only an area whose inputs changed costs anything
(`internal/sim/sea.go`). The `sea` phase of a tick does this and sets the
sea's time. In a spell of weather most areas' inputs change every second
(about 1,140 of the 1,369), so the phase now does that work every tick.
Checkpoints and the input log do not hold the sea: it is a pure function of
the tick and the weather, and a world that is loaded makes it again.

On the local cluster `keel` runs with `KEEL_DEV_COMMANDS=1`, so the weather
can be set there, on the internal listener, which no route leads to: forward
its port and post to it.

```sh
export KUBECONFIG=$PWD/.dev/cluster/kubeconfig
kubectl -n keel port-forward deploy/keel 9090:9090 &
curl -X POST 'http://127.0.0.1:9090/debug/wind?knots=34&from=0'
```

6, 12, 20 and 34 knots are a calm, a breeze, a fresh breeze and a gale; the
sea takes some twelve minutes to follow, and what is drawn of it beside the
boat band (the ripples, the foam) half a minute. Production has no developer's
commands: its weather is the sequence's.

### The wire

`SeaAreas` (`game.proto`) is a window of 5 by 5 areas about the boat's own:
the tick it applies from, its first area's column and row, and each area's
inputs: its wave wind and fetch, and its swell when that changed since the
last sent (empty, it is as it was); its current the client works out. The
edge sends it after the `Welcome`; when the next second's sea
differs from the one in effect, a second before it applies; and when the
boat sails more than 60 m into another area, with the areas about that one
(`internal/edge/sea.go`). A client keeps the two with the latest ticks, each
in one of the module's two windows, and steps each tick in the later of
those whose tick has come (`client/src/predict/seas.ts`,
`internal/client/sea.go`). The amplitudes are a pure function of the inputs,
computed by the same code, so a prediction's sea is the server's to the bit
and waves cause no correction.

The own boat's heave and pitch travel in the snapshot's header with the
rest of its state. Other boats' do not travel at all: each client floats
them on the sea it draws under them (`client/src/game/float.ts`), with each
kind's own heave and pitch stiffness, mass and damping, since a boat is
drawn a little in the past and the sea at the present.

### On the GPU

`client/src/ocean/phases.ts` reads the waves and the window's amplitudes
from the module's memory into two small float textures, numbering only the
waves with an amplitude somewhere in the window, and computes each wave's
phase at the floating origin in float64 every frame. `wave.ts` is the sum in
TSL: it blends each wave's amplitude between the four areas about the point
(skipped when the window is one sea), and **brings the sine's argument into
[−π, π] itself**, since a tile 650 m from the origin has an argument of
hundreds of radians and WGSL promises its sine only on that interval, to
2⁻¹¹. The tile pass, its per-vertex fallback and the far sea all use it.
Crests are lit by their height over half the sea's significant height, but
never less than 0.6 m (`SEA_LOOK.crestLight`): a gale's crests glow, a
calm's are faint.

The check against the server: `go test ./internal/physics -run SeaFile
-update` writes `internal/physics/testdata/sea.json`: the waves, and for a
breeze, a gale and a calm that meets a gale, at the world's centre and near
its rim, near the present tick and past 2³¹, the surface at 240 points and
the sea under four hulls. `src/predict/sea.test.ts` loads the same seas into
the module, which must give the same bits. `e2e/sea.spec.ts` gives them to
the page and reads back what the GPU summed at the same points, on WebGL 2
and WebGPU: within the sum of the amplitudes × 2⁻¹¹, a millimetre or two in
a gale. On a phone, **Check the sea** in the developer panel (`?sandbox&dev`)
runs the same file and shows the largest differences.

### No water in a hull

The sea's surface passes through a boat, so its shader leaves out the
fragments inside a hull (`client/src/ocean/hulls.ts`): the fragment is taken
into the hull's own frame, heave, pitch and heel included, and dropped if it
lies above the bottom and within 94% of the hull's width at its depth,
between the stations the model's script measured from the hull's mesh. The
volume has no top, so a crest above the gunwale is not drawn inside the boat
either. It is done for the player's boat and the seven nearest others within
150 m. A tile or a triangle of the far sea with no hull in reach says so from
its vertices, and its fragments skip the test.

### The sea's look

What the sea shows beside the boat band is drawn and never felt: nothing
here moves a boat, and nothing of it is on the wire, in the catalog or in
the checkpoint. Its numbers are in `client/src/ocean/look.ts`.

**The detail band** is the sea's own JONSWAP spectrum, with the boat band's
spreading, for the waves shorter than the boat band's shortest (8 m), at
the wind and fetch of the sea under the boat (`under.ts`: blended between
areas as the boat band is, eased over 2 s). It is Tessendorf's sea: a
square patch, 41 m a side, that repeats over the world; 41 m because tile
rows are 4 m apart, and a patch of 32 m would repeat every eighth row.
Every frequency is a whole multiple of 2π/128 s, so the patch is a function
of world time that repeats every 128 s and the shader needs only the time
within the loop (the worst frequency is 0.9% off). Each wave's phase comes
from a hash of its wave vector, so every device draws the same sea.
`spectrum.ts` has the amplitudes; `field.ts` makes the fields on the CPU in
float64: the height, the two slopes, and the convergence of the horizontal
shift, from which the surface's folding comes (1 − chop × convergence, the
Jacobian to first order).

On WebGPU (`detail.ts`) the band is four compute passes a patch: the
spectrum at the frame's time, the transform of every row, of every column,
and the fields put together with the foam's memory (what folds now, or what
was foam before, spread a little and faded over the force's decay time). A
row is one workgroup: its invocations share the row and run the radix-2
stages between two arrays, with a barrier after each. So a patch of 128
fits compatibility mode's 128 invocations a workgroup, and one of 256 needs
core's 256. The outputs are `rgba16float` with mipmaps, the intermediates
`rgba32float`, never filtered. The high tier has a second patch, 7.3 m a
side, with the ripples of 6 to 32 cm: glitter, almost no height.

On the low tier the band is a loop made on the device as the page starts,
by `field.ts`: 64 × 64 over the same 41 m, the waves of 2 to 6.8 m, 32 frames
over 8 s, for 6 and 20 knots, made in slices of at most 4 ms a frame (about
20 ms in all on the Mac), mixed by the wind, turned to its direction and
scaled to the band's height. The developer panel shows how long it took.

**On a tile** (`seamaterial.ts`) the band is drawn in two parts, so that what
is drawn on a tile stays inside it. Read once a tile, at its centre, from
the mipmap whose texels are about 2.5 m, it tilts and shades the tile as a
whole: every fragment of the tile has the same. Read at the fragment, at a
place shifted by the tile's hash and faded to nothing at the rim, it gives
ripples that are the tile's own. The far sea reads it plainly. Where a tier
leaves the finest ripples out, a shimmer from the pattern's noise stands in
for them.

**The water shows the force**, not the sea's size: what is drawn beside the
boat band follows the wind's Beaufort force on one scale, whatever the
fetch, as a sailor reads the force from the water. `FOAM_BY_FORCE` in
`look.ts` is a row a force, 0 to 10, read at the middle of each force and
between them (the top row at 55 knots, and held above): the whitecaps, the
streaks, the folding foam and its chop, threshold and decay, the detail
band's steepness, the spray off the crests and the spindrift. Each sea area
has its own, by its own wind. And it follows **the larger of the wave wind
and the mean wind where it is**, eased over ten seconds (`under.ts`; the
module's mean wind at each area's centre and at the boat, sampled twice a
second): the short waves answer a wind in some ten of their periods, the
sea's peak in a hundred (Uz and others), so a squall's line roughens and
whitens the water half a minute after it arrives, minutes before its sea
builds.

**The detail band is drawn steeper by force** (`detailSteep`, the rows'
`steep`): its rms slope, the spectrum's and the gain's together, is 2.5
times force 2's at force 8 and goes on rising to force 10 (`look.test.ts`
measures it with `spectrum.ts`). Its height counts in metres, over
`DETAIL.height` (0.25 m), not over its own spread: a calm's ripples barely
lighten the water. The detail band's spectrum is stretched as the boat
band's is.

**Foam** (`foam.ts`) has four sources of the sea's own: folding in the
detail band; whitecaps on the boat band's crests; streaks down the wind,
from force 7; and the surf. (The boats' white water is drawn apart, softer:
see the wake, below.) Their sum sets how much of a pattern of lace shows
(`pattern.ts`: one small texture made at start, lace and noise, read once a
fragment), and the cover fades to a seventh over each tile's rim, so a
patch of foam reads as white tiles. The whitecaps sit where the crest stands
above 0.75 of half the significant height; stronger than 1 (from force 6)
they reach down the crests, 0.15 lower for each unit over, to 0.25, so a
storm's sea breaks over more of each crest. Rain flattens the finest
ripples and greys the water, and takes away a breeze's whitecaps but not a
gale's: its cut fades from whole at force 4's whitecaps to none from force
6's (`RAIN_CUT`). `npx vitest run src/ocean/look.test.ts` checks the table:
a row for every force, nothing falling as the wind rises, no whitecaps under
force 3, no streaks or spray under force 7, no spindrift under force 8. To
tune it, change a row, look at it in the sandbox (`?sandbox&dev&sea=…`, or
the panel's wind), and take the browser tests' pictures again. The browser
tests record the white share of the sea at 6, 12, 20 and 34 knots beside
Monahan and O'Muircheartaigh's whitecap coverage. Measured with time
running, the drawn foam is about a sixth of the fit's up to force 6, half
of it at force 7, about 0.6 at 34 knots, 0.7 in the middle of force 8 and
all of it at forces 9 and 10. `internal/lookout/whitecaps.go` has the
whitecaps' column for the machine sailors' report, held to the page's by
`whitecaps.json`.

**The wake is water, not paint**: the waves a hull makes, the churned lane
it leaves, and white water only where the water breaks. Nothing of it is
felt or sent: no boat rides a wake, and no tile is lifted by one.

**The wake's waves** (`client/src/ocean/wakewaves.ts`, the physics and its
float64 reference in `wakewavescpu.ts`) are a small square of water that
follows the boat, its centre a quarter of its side astern along the
heading (eased over 2 s), moved in whole texels. Every boat drawn in it
pushes on it: a pressure of ρg times the hull's immersion, from the
stations the model's script measured (the hull's dent, which at rest makes
no waves; the own boat's sits deeper or higher by its heave against the sea
under it, so a boat that bobs makes rings). The waves run by deep water's
own dispersion: Tessendorf's eWave (2014), as Grapeshot's Atlas drew its
wakes (Mihelich and Tcheblokov, GDC 2019). For each wave of the square's
transform, u = h + d and the velocity potential turn at ω = √(g|k|) over a
step, exactly, whatever its length. So Kelvin's V at arcsin ⅓ (Thomson,
1887), the waves across the track 2πU²/g long, the V narrowing above a
Froude number of a half (Rabaud and Moisy, 2013; Darmon, Benzaquen and
Raphaël, 2014), the curve of a turn, the waves running on after a stop and
two wakes crossing all follow, none drawn by hand. The square's outer
eighth damps its waves (its solution is periodic), and every wave fades a
little, the shortest most. The water drifts with the current at the boat,
in whole texels as they add up.

| | High | Medium | Low |
|---|---|---|---|
| Square | 256² over 64 m | 128² over 48 m | 64² over 28 m |
| Made by | four compute passes | four compute passes | the reference, on the CPU |

On WebGPU a step is four compute passes, by the detail band's transform:
every row of u = h + d (the height moved and damped, the hulls' pressure
drawn first into a half-float target, one instance a hull), every column
and then each wave turned with the potential's transform (kept between
steps, in two textures that take turns), every row back, every column back:
the height kept, and the slopes, the convergence of the horizontal shift and
the height for the material, `rgba16float` with mipmaps. On the low tier,
and wherever compute passes are not to be had, the reference itself steps
on the CPU at most 30 times a second (about half a millisecond a step on
the Mac), its outputs uploaded as half floats with mipmaps it makes.
Tessendorf's iWave, which the low tier could run as one fragment pass, does
not keep deep water's dispersion over a dinghy's longer waves: with a
13 × 13 kernel fitted by least squares its waves across the track came out
8 to 10% short at 2.5 and 3.5 m/s, and its V too narrow at 2.5 m/s.

On a tile they are drawn as the detail band is: read at the tile's centre
from the mipmap of about 2.5 m texels they tilt the whole tile, read at the
fragment (at its own place: a wake is where it is) and faded to nothing at
the rim they ripple it, and their height lights its crest. Linear theory
gives the Jolly boat waves of 1 to 9 cm, steep at most 0.25, which read
faintly from the chase camera; they are drawn `WAKE_WAVES.gain` (3) times
that.

**The foam map** (`foammap.ts`) is a square 256 m a side that follows the
boat in whole texels, 512 × 512 (256 × 256 on the low tier), two 8-bit
channels, dithered so they fade at the right rate at any frame rate. Each
frame a pass moves it (and drifts it with the current), fades and spreads
it, then stamps every boat in it:

- **the track** (green): every hull under way churns its whole waterline,
  as strong as its speed through the water (another boat's is its drawn
  speed less the current there), full from 2.5 m/s. It fades over 20 s (5%
  is left after a minute) and widens from a beam to about four. Where it
  runs, the wind's ripples, the shimmer and a gust's roughening are smoothed
  by up to 75%, so the lane mirrors the sky as a real wake's slick does
  (Glessmer, "Turbulent wake"), and the water is lightened toward its
  scattering colour by up to 25%, the bubbles under it (`TRACK`);
- **white water** (red): born where the wake's waves fold (the Jacobian of
  their shift, drawn, under 0.72: the bow's wave among them), and behind a
  transom driven past hull speed (look.ts's `transomFrom`: a Froude number
  of 0.39 on each hull's own waterline, 2.4 m/s on the Jolly boat's,
  3.0 on the keelboat's), more the faster; it fades over
  3 s. It is drawn softer than the sea's foam: the lace through a window
  0.35 wide, its cover as thin as its amount, going toward the water's
  colour as it thins, lit by the surface the wake's waves tilt. A boat at
  rest has none.

The developer panel's **Wakes** switch turns the waves, the track and the
white water off. The wake's numbers are in `look.ts` (`WAKE`, `TRACK`,
`WAKE_WAVES`); the tiers' sizes in `quality.ts`. To look at them and tune
them, sail the sandbox's wake scenes, the boat steered on its own:

```sh
# https://localhost:5173/?sandbox&wake=reach&sea=breeze   a steady beam reach
# https://localhost:5173/?sandbox&wake=turn&sea=calm      the reach, then a 90° turn to the south
# https://localhost:5173/?sandbox&wake=stop&sea=breeze    the reach, then head to wind with the sheet let fly
# https://localhost:5173/?sandbox&wake=cross&sea=fresh    a second boat crossing the track 10 m astern
# https://localhost:5173/?sandbox&wake=turn&tier=low      the low tier's
```

`npx vitest run src/ocean/wakewaves.test.ts` checks the physics on the
reference: a wave's speed and energy whatever the step, the drift, a hull
at rest making no waves, Kelvin's angle, the waves' length and the
narrowing. `look.spec.ts` checks the GPU's waves against the reference and
the same physics on every tier (the angle at 2 m/s within 2°, 3° on the low
tier), the stop, the turn, the track's place, fade and drift, and that a
boat at rest wears no foam.

Each kind's hull is its own (`ocean/hulls.ts`, `wakewaves.ts`,
`foammap.ts`): its model's stations keep the sea out of it and press its
wake's waves, its waterline lays its track, up to three kinds at once, each
hull drawn naming its kind's.

**Spray**
(`client/src/render/spray.ts`) is sprites in one draw: from a bow (each
boat's own, half its waterline ahead) the sea
rises against faster than 0.2 m/s, more with speed, whitecaps and the sea's
height, blown down the wind for about a second; torn off the crests near
the camera from force 7, from a drop or so a crest a second to sheets of
larger drops at force 10; and spindrift from force 8, low streaks of small
drops blown along the water at near the wind's speed.

**The view in a big sea** (`client/src/render/camera.ts`): the chase camera
takes a share of the boat's pitch and roll, their swing about their means
over four seconds (so a steady heel does not tilt the horizon), none in a
sea under 0.4 m, rising to 20% of the pitch and 12% of the roll at 2 m,
low-passed over 0.4 s; in a sea over a metre it follows the boat's heave
over 0.3 s, not 0.5 (`SEA_MOTION` in `look.ts`). The menu's **The sea moves
the view** turns it off, and it is off whenever the device asks for reduced
motion. The surf (`shore.ts`) grows with the sea to 1.5 m.

To compare the seas, open the sandbox at each, on a phone or at 360 × 640:

```sh
# https://localhost:5173/?sandbox&sea=breeze            12 knots: 0.32 m, 2.6 s
# https://localhost:5173/?sandbox&sea=fresh             20 knots: 0.71 m, 3.4 s
# https://localhost:5173/?sandbox&sea=gale              34 knots: 2 m, 5.5 s, white water and spray
# https://localhost:5173/?sandbox&sea=gale&tier=low     the low tier's gale
# https://localhost:5173/?sandbox&weather=storm         a storm's ring arriving
```

**Shadows** (`client/src/render/shadows.ts`): one map of the sun's, round the
boat. The boat and its sailor cast and receive; on the high tier the other
boats within 40 m too. The sea receives none.

### Tiers and adaptive quality

A tier is a set of values (`client/src/render/quality.ts`):

| | High | Medium | Low |
|---|---|---|---|
| Starts on | WebGPU, core features | WebGPU, compatibility mode | WebGL 2 |
| Render scale, at most | 2 | 1.5 | 1 |
| Detail band | Transform 256², two patches | Transform 128², one patch; shimmer | The loop; shimmer |
| Compute dispatches a frame | 12 | 8 | 0 |
| Foam map | 512², two channels | 512², two channels | 256², two channels |
| The wake's waves | 256² over 64 m, compute | 128² over 48 m, compute | 64² over 28 m, CPU |
| Shadows | 1,024², 40 m, other boats too | 1,024², 12 m, own boat | None |
| Spray | 512, own boat and 3 nearest, off the crests | 512, own, off the crests | 96, own |
| Clouds' puffs, at most | 1,024 | 768 | 512 |
| Rain's streaks at the boat, at most | 2,048 | 1,024 | 512 |

A page starts on the best tier its back end runs, or where this device
settled last time (kept in `localStorage` with `QUALITY_VERSION` from
`look.ts`: change it when the tiers' values change). The menu's **Detail:
low** starts the ladder at the low tier, to save battery. Adaptive quality
then moves down and up a ladder: the render scale by tenths to 0.7 of the
tier's, then the shadows off, then the second patch off, then the tier
below. A window of frames (2 s; 0.5 s for the first 6 s, which are the
benchmark, behind the start screen) is slow when the 90th percentile of the
intervals between drawn frames is over 1.15 times what the frame cap asks
for. Before a slow window is believed the display is measured again: for
six animation frames nothing is drawn, so a 30 Hz display is not taken for
a slow phone. Two slow windows step down. Ten seconds of windows that are
not slow and have time to spare (GPU time under 70% of the interval where
the device has timestamps, the main thread's work under 6 ms where not)
step up; a step up undone within 20 s doubles the wait, to 320 s at most.
Within a tier no step changes a shader: shadows go off by the boats no
longer casting, the map drawn once empty. A change that needs new shaders
(the detail band, the light casting or not) is compiled off the frame first,
compute kernels too, and swapped in once ready; windows are not counted
until a second after it, nor while the page is hidden.

The page tells the server its tier and render scale in every `Ping`; the
server counts clients by tier (`keel_client_tier`) and keeps the scale's
histogram (`keel_client_render_scale`), beside the frame times on the game
dashboard. The Go client and the load bot send 0, unknown.

`?tier=high|medium|low` holds a tier, no better than the back end's, with
adaptive quality off. `?compat` makes the WebGPU device without
`core-features-and-limits`, so the browser enforces compatibility mode's
limits on any machine: three.js otherwise asks for every feature, and a
desktop always gets a core device. The browser tests' `compat` project runs
the sea's tests that way.

## The server

`keel serve` runs the game. Its heart is the **simulation** (`internal/sim`),
the only writer of the world's state: it steps every boat 30 times a second,
with the same physics package the phone runs. Nothing outside it changes the
world; everything reaches it through the **bus** (`internal/bus`).

### The parts

| Package | What |
|---------|------|
| `internal/bus` | A control slot per boat: two atomic 64-bit words, the helm and sheet in 1/1024 steps and the autopilot's control, each with the input sequence and the slot's generation, stored by the boat's sailor and taken together by the tick (see [The autopilot](#the-autopilot)). A queue of 4,096 commands (`Join`, `Leave`, `Disconnect`; for developers only `SetWeather` and `Place`; and the server's own `Hold`, admission held while the world's writes are behind); `TrySend` never blocks. The frames: the whole world after each tick, with its grid of boats by 64 m cell, each boat's sail byte and the queue for boats, published through an atomic pointer and recycled once no reader holds them (`Acquire`, `Release`). |
| `internal/sim` | The world (4,096 slots, at most `KEEL_BOAT_LIMIT` boats, a queue beyond) and `Tick`: read the control slots, apply the commands, admit from the queue, bring the sea to the tick, step every boat in the shadow of the boats near it, sort the boats into the grid, find the pairs, contacts and bumps, publish the frame. A tick is a deterministic function of the world and its inputs: `rules_test.go` checks the package never imports the clock, I/O or unseeded randomness, never ranges over a map and never uses `sync.Pool`, and `go run ./tools/physics -check` disassembles it for fused multiply-adds as it does the physics. Boats are stepped by long-lived workers, in ranges of at least 32. Snapshots (`snapshot.go`) and digests (`digest.go`) of a frame. |
| `internal/persist` | The world's writer: the lasting events and a checkpoint every 10 s, written behind the tick in fenced batches (see [Restarts and deploys](#restarts-and-deploys)). |
| `internal/sim/loop` | The clock: tick k after the world's epoch (the database's world row; world 1's is 1 January 2026) is due at k/30 s, computed from the tick, never summed. A late tick is followed by up to 3 more back to back; further behind, the loop skips to the present and counts the skip. It times the tick and its phases, updates the metrics and beats the heartbeat, all between ticks. |
| `internal/weather` | The weather's week, made for each world from its seed and stored, and its timeline: the spells in play about a tick, the systems' keyframes, a developer's weathers and systems over it (see [Wind and weather](#wind-and-weather)). |
| `internal/replay` | The input log, `keel replay` and `/debug/replay` (below). |
| `internal/scripted` | Scripted sailors: they join through the bus like players and steer and trim at random, each every 0.2–3 s. |
| `internal/obs` | Logs, metrics, the probes, pprof and the flight recorder. |
| `internal/store` | The database: migrations, queries, the pools, the simulation's lease. The only package that talks to PostgreSQL (a test checks no other imports pgx or goose); see [The database](#the-database). |
| `internal/auth` | Session tokens, the cookie, the session cache and the session middleware. |
| `internal/moderation` | Sailor names: their display form, rules and key, and the word filter. |
| `internal/api` | The `play.` listener's routes and the middleware in front of them. |
| `internal/protocol` | The game connection's wire format: the kind byte, the generated messages (`pb`), the snapshot: the own boat and the other boats' view. |
| `internal/edge` | The game connection, `GET /ws`: the door, one connection per account, the reader and writer, the queue's waiting connections, the encoders and each connection's area of interest; `edgetest` runs it in a test. |
| `internal/client` | The game's client in Go: what the page and its net worker do, for tests, traces and the load bot; and `Lag`, a slow network under TCP. |

### Listeners and configuration

Three HTTP servers, each with a 10 s header timeout, a 120 s idle timeout and
16 KB of headers, and no read or write timeout (they would cut WebSockets):

| Listener | Variable, default | Serves |
|----------|-------------------|--------|
| `play.` | `KEEL_PLAY_ADDR`, `127.0.0.1:8080` | The game's routes (below), with an access log |
| `agents.` | `KEEL_AGENTS_ADDR`, `127.0.0.1:8081` | The MCP address (`POST /mcp`), its server card (`GET /mcp/server-card`) and the resource's metadata; see [Machine sailors at sea](#machine-sailors-at-sea). A request has a 10 s read and a 30 s write deadline; a waiting call moves its own |
| internal | `KEEL_INTERNAL_ADDR`, `127.0.0.1:9090` | `/livez`, `/readyz`, `/metrics`, `/debug/pprof/…`, `/debug/flightrecorder`, `/debug/replay`, the owner's world page and its controls under `/owner/` (see [The owner's tools](#the-owners-tools)), and with `KEEL_DEV_COMMANDS=1` `POST /debug/wind` and `/debug/weather` |
| metrics | `KEEL_METRICS_ADDR`, none | `GET /metrics` and nothing else; not opened unless set |

The internal listener must never be reachable from outside: in
production the tailnet's admins alone reach it, at its forward's address
(see [Opening it](#opening-it)). The addresses must differ. The metrics listener is for the cluster's scraper: a
NetworkPolicy lets it in to a port, not to a path, so on the internal
listener it could read the profiles and the input log too; on a port of its
own (9091 in the cluster) it reads the metrics alone. The other variables:

| Variable | Default | What |
|----------|---------|------|
| `KEEL_PLAY_ORIGIN` | required | The players' HTTPS origin; `http://` only on `localhost`, `127.0.0.1` or `[::1]`, which browsers treat as secure (the browser tests). Its host must be a name, not an IP address, for the passkeys |
| `KEEL_PASSKEY_RP_ID` | the play origin's host | The domain players' passkeys are made for (WebAuthn's relying party ID): the play origin's host or a parent of it, never an IP address. Production's is `keelovertheedge.com` |
| `KEEL_PASSKEY_ORIGINS` | none | More origins of that domain whose pages may make and use passkeys, comma-separated: the browser tests' lagged and WebKit servers |
| `KEEL_DATABASE_URL` | required | The database: a `postgres://` URL or `key=value` pairs, as pgx reads them. It holds the password and is never logged |
| `KEEL_OWNER_HOST` | none | The `Host`s the owner's world page answers, beside `localhost` and the loopback addresses: where it is served to the owner's devices, each a full host name in lower case or an IP address, with its port; two at most, comma-separated (production's: `keel-prod-1.tail2bec2e.ts.net:9090,10.43.0.54:9090`). Unset, the page answers this computer alone (see [The world page](#the-world-page)) |
| `KEEL_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `KEEL_TRACE_DIR` | none | Where traces of overrunning ticks are written |
| `KEEL_REPLAY_DIR` | none (memory only) | Where the input log is written |
| `KEEL_CLIENT_DIR` | none | The game's built page (`client/dist`), served by the `play.` listener (see [Routes and middleware](#routes-and-middleware)); it must hold `index.html`, or the server does not start. Its `owner/` folder, the world page, is served by the internal listener alone, if it is there. The image sets it; in development Vite serves the pages instead |
| `KEEL_PAGE_POLICY` | `enforce` | `enforce`: the pages' Content Security Policy refuses what it does not allow; `report`: sent as `Content-Security-Policy-Report-Only`, refusing nothing (see [The page's policy](#the-pages-policy)). Production's overlay sets `report` until a week of reports leaves nothing unexplained |
| `KEEL_BOAT_LIMIT` | 1000 | The most boats at sea at once, from 1 to 4,096; beyond it players wait in a queue of up to 4,096. A starting value, until load tests on the server's machine set it. Machine sailors sail at most half of them, with half of that kept for them |
| `KEEL_SPECTATOR_LIMIT` | 1000 | The most players watching boats at once, from 0 to 100,000; beyond it they wait in a queue of their own of up to 4,096. A priority account, an owner watching their own machine sailor and a player waiting for a boat never wait (see [Watching a boat](#watching-a-boat)) |
| `KEEL_CREW_LIMIT` | 1000 | The most players aboard boats not their own at once, from 1 to 100,000: each is a connection encoded as a spectator's is. A knock let aboard past it is refused (see [Sailing together](#sailing-together)) |
| `KEEL_AI_SILENCE` | `3m` | How long a machine sailor's boat stays at sea with no call from its agent before its minute's grace begins, from 1s to 1h |
| `KEEL_BELL` | `3s` | How long the world sails on, as the server stops, once every phone has been told it is restarting; from `0s` to `10s`. `tools/dev` and `tools/e2e` set `0s` |
| `KEEL_DEV_SAILORS` | 0 | Scripted sailors, up to 4,096; any beyond the boat limit stay ashore |
| `KEEL_LAND` | `on` | `off` sails the world's terrain as open sea: made, stored and loaded, but no grounding, shelter or fetch (production's, until phones draw land; see [The world](#the-world); `tools/e2e` sets it too, but with `-land`) |
| `KEEL_WORLD_SEED` | none (drawn at random) | The seed a world's terrain is made from when it has none; the local cluster sets 1, as `tools/e2e` does |
| `KEEL_WORLD_SCHEDULE` | `Sun 18:00 America/New_York notice=72h ahead=24h` | When worlds end, how long before a world is closing and its successor made; or a period from an anchor in UTC (see [The weekly world](#the-weekly-world)) |
| `KEEL_WORLD_KEEP` | `672h` | How long an ended world's data is kept before its partitions are dropped |
| `KEEL_ACCESS_TEAM` | none | The Cloudflare Access team's domain the website's status is behind, as `keel.cloudflareaccess.com`. With `KEEL_ACCESS_AUD`, `GET /api/status` answers only requests Access signed for its application; with either unset it is not served at all (see [`/api/status`](#apistatus)). Production's come from Infisical, written there by OpenTofu |
| `KEEL_ACCESS_AUD` | none | The Access application's audience tag |
| `KEEL_STATUS_BOATS` | 12 | The most boats the website's map shows, from 0 to 100 |
| `KEEL_ADDRESS_KEY` | made at start | The key new sailors' addresses are kept under, as an HMAC, for the day they count: base64 of 32 bytes or more; unset, one is made at each start and the counts start again (see [New sailors](#new-sailors-the-count-and-the-human-check)) |
| `KEEL_TURNSTILE_SITEKEY`, `KEEL_TURNSTILE_SECRET` | none | The Turnstile widget's site key and secret, both or neither: with them every new sailor passes the human check; with one alone keel does not start |
| `KEEL_TURNSTILE_VERIFY_URL` | Cloudflare's | Turnstile's `siteverify`: https, or http on a loopback address for a test's stand-in |
| `KEEL_TURNSTILE_SCRIPT` | Cloudflare's, `?render=explicit` | The widget's script the page loads: https, or a path on the page's origin |
| `KEEL_DEV_COMMANDS` | 0 | 1 for the developer's commands on the internal listener: `POST /debug/wind?knots=…&from=…` (a steady wind; degrees it comes from) and `POST /debug/weather?regime=…`, `?front`, `?system=…&in=…` or `?auto` (see [Setting the weather](#setting-the-weather)). `tools/dev` and `tools/e2e` set it |

Every problem in the configuration is reported at once. `go run ./tools/dev`
sets the database's URL, the internal address, `KEEL_TRACE_DIR=.dev/traces` and
`KEEL_REPLAY_DIR=.dev/replays` (keeping the last hour), passes
`KEEL_DEV_SAILORS`, `KEEL_LAND` and `KEEL_WORLD_SEED` through, and prints the
internal URLs:

```sh
KEEL_DEV_SAILORS=1000 go run ./tools/dev
```

The server starts its internal listener first. Then it waits for the
database, trying again with a wait that doubles from 0.5 s to 30 s, beating
its heartbeat and logging at most once a minute: it stays live and not ready
(`/readyz` says "waiting for the database") rather than exiting, which would
earn a restart's back-off. It refuses to start when the database lacks a
migration it was built with ("run keel migrate"), and starts when the
database has newer ones. Then it waits for the **simulation's lease**, so
that only one process ever runs the world (`/readyz` says "waiting for the
simulation lease (held by …)"). It loads the active world, making world 1
(epoch 1 January 2026) when there is none, and the world's epoch sets the
tick clock; reads its terrain, making it first if the world has none
(`/readyz` says "waiting for the world's terrain"; see [The
world](#the-world)); restores the world from its checkpoint when it can; then come
the world, the tick loop and the world's writer, then the public listeners,
and only then is it ready. On `SIGTERM` or Ctrl-C it is no longer ready at
once, rings the bell and stops in the order [Restarts and
deploys](#restarts-and-deploys) gives. A second signal kills it. A panic in
the tick, its workers or the writers ends the process, and the next
restores the last checkpoint. Once open, the database is not part of
readiness: if it goes away, the requests that need it answer 503, the
world's writes wait, and the world sails on.

### Probes, logs and metrics

`/livez` fails once the heartbeat, beaten after every tick (and every second
while waiting for the database), is 10 s old; it looks at nothing else.
`/readyz` passes once the database has answered, the world has ticked and
the public listeners are open, and fails as soon as the server starts
stopping.

Logs are JSON lines on stdout, each with the build. The public listeners log
each request after it is served: a random request ID (also returned as
`X-Request-Id`), the method, the **route pattern** (never the path or query),
the account that made it if any, the status, bytes and duration. No body,
cookie or name is logged. The tick never logs.

The metrics are on their own registry; everything the tick updates is
resolved at start, so updating it allocates nothing:

| Metric | What |
|--------|------|
| `keel_build_info{build,catalog}` | Which version runs |
| `keel_sim_tick` | The latest tick |
| `keel_sim_tick_duration_seconds` | Each tick, in buckets from 0.5 ms to 100 ms with edges at 10, 25 and 33 ms |
| `keel_sim_phase_duration_seconds{phase}` | `inputs`, `sea`, `physics`, `grid`, `contacts`, `rules`, `publish` |
| `keel_sim_grid_duration_seconds` | Sorting the boats into the grid, each tick |
| `keel_sim_ticks_total`, `_late_total`, `_skipped_total` | All ticks; those run back to back to catch up; those skipped |
| `keel_sim_clock_drift_seconds` | World time minus UTC as a tick starts |
| `keel_sim_boats`, `keel_sim_physics_workers` | Boats; goroutines that stepped them |
| `keel_sim_boat_limit`, `keel_sim_queue_length` | The boat limit; players waiting for a boat |
| `keel_sim_admissions_total{result}` | `joined`, `rejoined`, `queued`, `admitted` from the queue, `dequeued` (gave up waiting), `full` (the queue too) |
| `keel_sim_queue_wait_seconds` | How long each player given a boat from the queue waited |
| `keel_falls_total`, `keel_approaches_total` | Boats gone over the lip; voyages ended with an approach to it survived |
| `keel_owner_actions_total`, `keel_owner_refused_total`, `keel_owner_view_seconds` | The world page's controls used, by action; what the owner's tools refused, by what was asked (`roam` from an account without the flag, a control, or a `request` the guard turned away); the view's building, once a second |
| `keel_sim_commands_total{kind,result}`, `keel_sim_commands_refused_total` | Commands applied; refused because the queue was full |
| `keel_sim_frames_allocated_total` | Frames made because every pooled frame was held: flat once running |
| `keel_replay_bytes_total`, `_segments_total`, `_records_dropped_total` | The input log |
| `keel_flightrecorder_snapshots_total{reason}` | Traces written, `overrun` or `request` |
| `keel_db_pool_connections{state}`, `keel_db_pool_max_connections` | The main pool's connections, `acquired`, `idle` or `constructing`, and its limit (17) |
| `keel_sim_lease_epoch`, `keel_sim_lease_wait_seconds` | The simulation lease's epoch this process took it at; how long it waited for it |
| `keel_sim_lease_lost_total{outcome}` | The lease's connection lost and taken back (`retaken`) or not (`lost`); a write refused, another process holding the lease (`fenced`) |
| `keel_world_number`, `keel_world_ends_timestamp_seconds`, `keel_world_next_ready` | The world sailed; when it ends; 1 once the next world is stored |
| `keel_world_switches_total{how}`, `keel_world_switch_seconds` | Worlds begun in the running process, `scheduled`, `late` (on start) or `by_hand`; the last switch's pause |
| `keel_job_runs_total{name,outcome}`, `keel_job_last_ok_timestamp_seconds{name}` | Jobs' runs, `ok`, `skipped` or `failed`; when each last succeeded |
| `keel_sim_restores_total{result}`, `keel_sim_restored_boats`, `keel_sim_restore_gap_seconds` | The checkpoint at start: `restored`, `none`, `too_old`, `incompatible`; the boats restored; the world time between the checkpoint and the first tick |
| `keel_persist_inbox_fill_ratio`, `keel_persist_oldest_seconds` | The share of the world's writes' inbox (300 items) not yet written; the world time since the oldest of them |
| `keel_persist_batch_duration_seconds`, `keel_persist_checkpoint_duration_seconds`, `keel_persist_batches_total{result}` | Each batch's transaction, and those that held a checkpoint; batches `ok`, `failed` (tried again) or `fenced` |
| `keel_persist_events_total`, `keel_persist_checkpoints_total`, `keel_persist_checkpoint_bytes` | Lasting events and checkpoints written; the latest checkpoint's size |
| `keel_persist_overflow_total` | Writes lost to a full inbox: the process stops |
| `keel_db_pool_acquire_wait_seconds_total`, `keel_db_pool_empty_acquire_total` | Time requests waited for a connection; requests that found none idle |
| `keel_db_query_duration_seconds{query}`, `keel_db_query_errors_total{query}` | Each query's time and failures, by its sqlc name (`other` for the rest) |
| `keel_db_schema_version` | The newest migration the database has had |
| `keel_accounts_created_total`, `keel_names_refused_total{reason}` | Accounts made, and new sailors' names refused by reason (`short`, `long`, `characters`, `scripts`, `words`, `taken`) |
| `keel_human_checks_total{result}`, `keel_new_sailors_refused_total{reason}` | New sailors' human checks by result (`passed`, `refused`, `spent`, `unavailable`, `off`), and new sailors refused before their passkey by reason (`address`, `check`) |
| `keel_ceremonies_total{kind, result}` | Ceremonies with the browser's passkey prompt: `create`, `signin`, `add`, `confirm`, `approve`; `begun`, `finished`, `refused` (the answer not accepted), `expired`, `again` (its state gone: used, never begun, or another build's), `stopped` (the passkey good, its account stopped) |
| `keel_signins_total{mediation}` | Sign-ins with a passkey: by the browser's `prompt`, or offered on the name field (`conditional`) |
| `keel_recovery_used_total`, `keel_accounts_deleted_total{by}`, `keel_clone_warnings_total` | Recovery codes used; accounts deleted, by their `player` or the `owner`; sign-ins whose passkey's count did not go up (logged, never refused) |
| `keel_accounts_stopped{kind}` | Accounts stopped by the owner, `human` or `ai` (a stopped human's machine sailors among them), from the stopped set |
| `keel_session_cache_lookups_total{result}` | Sessions found in the cache (`hit`), fetched (`miss`) or unknown |
| `keel_sim_grace_total{result}` | Boats' graces `started`, ended by a join of the account (`rejoined`), or `expired` |
| `keel_edge_connections` | Game connections open |
| `keel_edge_upgrades_total{result}` | `ok`, `no_session`, `ai_account`, `origin`, `bad_request`, `stopped` |
| `keel_edge_hello_total{result}` | `ok`, or what differed: `protocol`, `catalog`, `layout`; or `timeout` |
| `keel_edge_joins_total{result}` | `joined`, `rejoined`, `queued`, `full`, `busy`, `timeout` |
| `keel_edge_queued_connections` | Connections waiting in the queue |
| `keel_edge_closes_total{code}` | Connections ended, by the close code sent or received, `other` or `none` |
| `keel_edge_messages_total{direction,kind}`, `keel_edge_bytes_total{direction}` | Messages and WebSocket frames' bytes each way |
| `keel_edge_messages_dropped_total{reason}` | Over a connection's rate (`rate`); a snapshot replaced before it was sent (`snapshot_replaced`) |
| `keel_edge_encoders` | The encoders: one a core |
| `keel_edge_encode_duration_seconds`, `keel_edge_write_duration_seconds` | An encoder's frame, for its connections; writing one message |
| `keel_edge_view_boats{band}` | Other boats in each snapshot's view, `near` and `far` |
| `keel_edge_snapshot_bytes`, `keel_edge_snapshot_entries_total{op}` | Snapshots' sizes; their entries, `update`, `enter`, `leave` |
| `keel_edge_snapshot_lag_ticks` | Each snapshot's tick less the newest the client had acknowledged |
| `keel_edge_resyncs_total{result}` | Clients' requests for a full snapshot, `honoured` or `ignored` (more than one a second): should stay at 0 |
| `keel_edge_input_margin_ticks` | How many ticks before their tick inputs arrived; negative when late |
| `keel_client_rtt_seconds`, `keel_client_frame_seconds` | The phones' round trips and 95th percentile frame times, from their pings |
| `keel_edge_minute_bytes{role,direction}` | Each game connection's bytes in a whole minute at sea, `sailing` or `watching`: `in`, `out`, `fetched` (what its page fetched over HTTP, from its pings) and `all` (the three together); see [The page's reports and data use](#the-pages-reports-and-data-use) |
| `keel_client_errors_total{build}` | Errors the pages reported, by the build they ran (the first eight builds by name, `other` after) |
| `keel_client_policy_violations_total{directive}` | What the pages' Content Security Policy refused, or would have as a report, as the pages reported it, by directive (`other` for one keel does not know); see [The page's policy](#the-pages-policy) |
| `keel_client_startup_seconds{stage,visit}`, `keel_client_startup_bytes{visit}` | The pages' start-up, from the navigation's start to each stage (`shell`, `cover`, `start`, `tap`, `reveal`), and the bytes they fetched before the reveal, by visit: `first`, `return` (from the browser's cache) or `worker` (served by the service worker) |
| `keel_http_cross_origin_refused_total` | Requests refused as cross-origin |
| `go_*`, `process_*` | The runtime and the process |

```sh
curl -s 127.0.0.1:9090/metrics | grep keel_sim_tick_duration
go tool pprof http://127.0.0.1:9090/debug/pprof/profile    # 30 s of CPU
```

### The page's reports and data use

**Reports.** The page reports what it meets to `POST /api/client-report`
(`internal/api/clientreport.go`, `client/src/boot/report.ts`), a JSON body
of 8 KB at most, `{build, kind, …}`, with its build as `BUILD` has it
(`dev` from Vite):

- `error`: from the page's `error` and `unhandledrejection`, five a page at
  most and the same one once. Its `message` (300 characters at most) is cut
  before the first quote of any kind, and an address in it becomes its
  file's name; its `stack` (2 KB at most) is asset names and line numbers
  only, `index-Bx1.js:12:345`, one a line.
- `startup`, once, at the reveal: each stage's ms from the navigation's
  start, `shell` (the HTML arrived), `cover` (the first paint), `start`
  (the start screen, or the player's own sailor, shown), `tap` (Set sail)
  and `reveal`, a stage not passed through left out; `bytes`, what the
  page fetched over HTTP to the reveal (below); `visit`, from the
  navigation's own timing (`workerStart` set: `worker`; the entry script
  from the browser's cache, nothing of it over the wire: `return`;
  otherwise `first`), which works with or without a service worker; and
  the tier it draws at.
- `policy`: what the page's Content Security Policy refused, or would have
  as a report: `directive`, `blocked`, `source` and `line` (see
  [The page's policy](#the-pages-policy)).

The route needs a session, as every game route does: the page holds its
reports in memory (eight at most) until its sailor is known, a returning
player's at their own panel, a new one's once made, so an error before
then, or from a visitor who leaves, is never sent. A session sends 10 a
minute at most, then 429 `often`; a body over 8 KB is 413, and anything
malformed, unknown or out of bounds 400. keel counts each report
(`keel_client_errors_total`, `keel_client_startup_seconds`,
`keel_client_startup_bytes`) and logs an error at warn, `a page's error`,
with `page_build`, its message (cut before a quote again) and its stack.
Nothing about a report names the account: the access log's line for the
route has none either. No player's words are in any field: names, chat,
the log and notices never reach a report.

**Data use.** The page counts what it fetches over HTTP
(`client/src/net/fetched.ts`): every resource's `transferSize` from a
`PerformanceObserver`, which is 0 for a file the browser's cache or the
service worker served, and the land's chunks, which the mesh worker
counts. After the reveal each `Ping` carries `fetched_bytes`, what was
fetched since the last; what came before the reveal is the start-up
report's. The edge counts each connection's frames each way, and once a
whole minute has passed since the connection's first ping it observes the
minute into `keel_edge_minute_bytes{role, direction}`: `in`, `out`,
`fetched` and `all`, under `sailing` (its own boat, or aboard another's)
or `watching`; a minute queued or idle, and a connection's last part of a
minute, are not observed. Nothing is kept per player.

The Game dashboard shows **Data an hour at sea, by role** (the median and
90th percentile of `all`, as an hour), **Start-up, first and return
visits** and **Errors in the pages, by build**. `ClientErrors` warns when
the pages report more than one error a minute for 15 minutes.

```sh
curl -s 127.0.0.1:9090/metrics | grep -E 'keel_client_(errors|startup)|keel_edge_minute_bytes_count'
```

### The flight recorder

The server keeps the last 10 s or more of its execution trace in memory
(`runtime/trace`'s flight recorder, at most 32 MB). When a tick takes more
than 25 ms it writes the trace to `KEEL_TRACE_DIR` as
`trace-<UTC time>-tick<N>.out`, at most once a minute. Each phase of a tick is
a trace region (`inputs`, `sea`, `physics`, `grid`, `contacts`, `publish`), so a slow tick's trace says
which phase was slow. To take one now:

```sh
curl -o trace.out 127.0.0.1:9090/debug/flightrecorder
go tool trace trace.out
```

A second request while one is being written gets 409.

### The input log and `keel replay`

The tick is deterministic, so what it was given reproduces what it did. The
input log records, tick by tick, what each tick **applied**: the control words
that changed (all three of a slot: format 14) and the commands with their
results (a `Join` with the kind of boat it names), and any ticks skipped. It
is binary, in segments of 30 s, each opening with a snapshot of the whole
world, with a digest of the world every second. The tick hands its records to
a writer goroutine and never waits for it: if the writer falls 10 s behind,
records are lost, the segment is marked broken and a new one starts. The last
four segments (1.5 to 2 minutes) are kept in memory; with `KEEL_REPLAY_DIR`
the log is written to files there too, a new file every 10 minutes.

```sh
curl -o keel.log 127.0.0.1:9090/debug/replay       # the last two minutes
go run ./cmd/keel replay keel.log                   # replayed N ticks: identical
go run ./cmd/keel replay -dump 726794600 keel.log   # the boats at a tick, as JSON
go run ./cmd/keel replay -workers 1 keel.log
```

`keel replay` runs the same `Tick` without a clock, starting from the first
snapshot, and compares every digest, every later snapshot and every
command's result with the log's. It stops at the first difference, which a
digest places within a second, and exits 1; `-dump` at that tick from a good
and a bad run shows which field differs. A log replays faithfully only under
the build, catalog and physics layout that made it, which its header names
(`keel replay` warns when they differ): check out that build to replay a
log from a bug report. The header also names the world's seed, generator
and terrain digest: `keel replay` makes the terrain again when its
generator is the log's, and otherwise needs `-world FILE`, a bundle `keel
worldgen -out` wrote.

`internal/sim/testdata/replays/fixture.log` is a log recorded once and
committed; CI replays it on amd64 and arm64, with one worker and with eight.
After a deliberate change to the physics or the tick, record it again and
commit it:

```sh
go test ./internal/sim -run Fixture -args -update
```

The tests also sail 200 scripted sailors through the clocked loop for five
minutes and replay the log to the same world, byte for byte, and sail the
sandbox's recordings (`internal/physics/testdata/recordings`) through the
tick to the state the browser reached.

### Testing in fake time

The loop, the probes, catch-up and skipping, and `keel serve` from start to
stop are tested inside `testing/synctest` bubbles, where the clock moves only
when every goroutine is waiting: ten minutes of ticks run in a fraction of a
second. A bubble's clock starts at midnight UTC on 1 January 2000, so those
tests give the world that epoch. Code that runs in a bubble waits on channels
or `WaitGroup`s made in it, never on a mutex or a socket: `cmd/keel`'s tests
serve over an in-memory network for that reason.

`TestFullTickAllocatesNothing` (`internal/sim/loop`) requires a whole tick
with 1,000 boats, a third of them changing controls, a join, a leave, the
metrics and the input log to allocate nothing, with and without the race
detector. Benchmarks:

```sh
go test -run '^$' -bench 'Tick|Workers' ./internal/sim
```

### Routes and middleware

| Route | What |
|-------|------|
| `GET /api/version` | The build and the catalog's version |
| `POST /account/begin` | `{"name", "look", "born": {"year", "month"}}` begins making a sailor: 200 with the creation options (`{"publicKey": …}`) and the ceremony's cookie, which keeps the month of birth until finish writes it on the account; 400 `born` for no month of birth or not one; 403 `young` under 13, with nothing made or kept (not even in the log) and the cookie `keel-young` (30 days, readable by the page), which answers 403 `young` before anything else, here and at finish; 422 `{"error": reason}` for a refused name, before any passkey; 409 when the request already has a session; 400 for a malformed body, an unknown member or a look not in the catalog; 415 for anything but JSON; 413 past 16 KB |
| `POST /account/finish` | The browser's answer (`PublicKeyCredential.toJSON()`): 201 `{"name", "look", "recoveryCode"}` and the session cookie, the account made with its passkey; 400 `refused`; 409 `again`; 422 `taken` with `unknown`, the passkey for the browser to forget, when another sailor took the name meanwhile |
| `POST /signin/begin`, `/signin/finish` | A sign-in with any of the game's passkeys the browser holds (`?mediation=conditional` on both for autofill): 200 `{"name", "look", "accepted", "recovered"?}` and a new session's cookie; 404 `unknown-passkey` with `unknown` for a passkey no account has |
| `POST /recovery` | `{"code"}`: 200 `{"name", "look", "addPasskey": true}` and a session held to adding a passkey; 422 `code` |
| `POST /logout` | This session ends: 204, the cookie cleared |
| `GET /api/me` | The session's account, `{"name", "look", "kind", "noticesOff", "addPasskey"?, "machines"?, "born", "rules"}` (how many machine sailors it has; whether its player has given a month of birth and accepted the Rules of the sea), or 401; a session held to adding a passkey is answered too |
| `POST /api/me/born` | `{"year", "month"}`, once, for an account made before the question: 204; 409 `answered`; 400 `born`; 403 `young` under 13: nothing of the answer kept, the cookie set, and the account stopped as the owner's Stop does (recorded `young`, by the `game`), for the owner to review; its player is told only "This sailor has been stopped." |
| `POST /api/me/rules` | The Rules of the sea accepted: 204, again too |
| `POST /api/sail/link` | A new "sail with me" link, the old one ended: 201 `{"url", "expires"}`, at the play origin, `/?s=` and 128 random bits in base64url; the database keeps the token's SHA-256 alone. 403 `born` (no month of birth, or not 13 or over) and `rules`; 409 `links-off`; 429 `often` past 10 an hour (in memory) |
| `POST /api/sail/link/end`, `GET /api/sail/link` | The skipper's link ended (204); whether it works, `{"live", "expires"?}` |
| `GET /api/sail/{token}` | What a link's page shows, with a session: `{"skipper", "look", "kind", "boat", "can"}` (`ok`, `not-at-sea`, `full`, `closed` or `own`, from the world sailed); 410 `ended` for an unknown, ended or expired link, one past the lifetime in force, or links off. A token not of the game's form never reaches the database. It changes nothing |
| `GET /?s={token}` | The game's page, `index.html`, whatever the token: no session read, no referrer sent on, no index kept (`robots.txt` disallows `/?s=`). Links to watch, `/?w=` and `/?f=`, are served as the page always is, so the sites they are posted on can read its card |
| `GET /api/account` | The account page: `{"name", "look", "created", "recoveryMade", "passkeys", "confirmedUntil"}`, each passkey `{"id", "madeOn", "created", "lastUsed", "synced"}` |
| `POST /api/account/passkeys/begin`, `…/finish` | One more passkey; after the recovery code, the session let go and `recoveryCode` in the answer |
| `POST /api/account/confirm/begin`, `…/finish` | One of the account's own passkeys, user verification required: 200 `{"confirmedUntil"}`, the session confirmed for 5 minutes |
| `POST /api/account/passkeys/remove` | `{"id"}`, confirmed: 200 `{"passkeys", "accepted"}`; 409 `last-passkey`; 404 `not-found` |
| `POST /api/account/recovery` | Confirmed: 200 `{"recoveryCode", "recoveryMade"}`, the old code void |
| `POST /api/account/logout-others` | 200 `{"ended": n}` |
| `POST /api/account/delete` | `{"name"}`, confirmed: 200 `{"unknown": [...]}`, every passkey for the browser to forget; 422 `name` |
| `GET /`, `GET /{file}`, `GET /assets/{file}` | With `KEEL_CLIENT_DIR`, the built page, read into memory at start: `index.html` at `/`, the other files of the directory's top level (`dev.html`, the licences notice) by name, and the hashed files in `assets/`. Assets are cached for a year as `immutable`, the rest `no-cache` (the service worker, `/sw.js`, among them, so a browser checks it at every visit). No listings, no other folders, no hidden files (so never the build's manifest, `.vite/manifest.json`); types from a table of the build's extensions (`.wasm` as `application/wasm`, `.glb` as `model/gltf-binary`); `HEAD` too. These routes need no session, so the page loads while the database cannot be asked |

**Nothing is served without a session unless there is a reason it must
be.** The routes that answer without one are listed in `openRoutes`
(`internal/api/api.go`), each with its reason: the page and its files,
`/api/version`, the notice page and its form (anyone may tell of illegal
content), making a sailor and signing in, the game connection (it reads
the session itself), the world's chunks and
islands' models (capability addresses handed out over the game
connection), and `robots.txt`; and the sign-in service's own for AI apps
(`oauth.Routes`). `TestOpenRoutes` finds every route registered without
`auth.Required` or `auth.Signed` and fails on one not listed, so opening a
route is always a decision made in review. `/api/status`, the website's,
is not open: it is behind Cloudflare Access, and `TestOpenRoutes` finds it
registered behind keel's check of Access's token (`accessRoutes`).

Errors are `{"error": "<code>"}`; the client puts codes into words
(`client/src/account/reasons.ts`). A refusal the player can put right
themselves (the Rules of the sea, the age question, a name, the human
check, a lapsed confirmation…) is never shown by its words alone:
`CURES` names what puts each right on every page that can meet it (the
Rules' and the age question's cards open where the refusal arose, and
what was asked goes on once answered; the others' words stand with their
field or key), and `reasons.test.ts` sweeps every page that turns a code
into words and fails on one that is not listed with what it can meet. A session held to adding a passkey is
answered 403 `add-passkey` everywhere but `GET /api/me`, adding a passkey
and `POST /logout`; removing a passkey, a new recovery code and deleting
are 403 `confirm` without a passkey confirmed in the last 5 minutes. Nothing
the API answers is cached. A path with dot segments or repeated slashes is
404, never redirected. Every request passes, in order: the request ID
and the access log; the client's address, `CF-Connecting-IP` or the
connection's, never logged (see [New sailors](#new-sailors-the-count-and-the-human-check));
read and write deadlines of 10 s and 30 s,
except on routes marked long-lived (none yet); a 16 KB limit on the body;
Go's `http.CrossOriginProtection`, which refuses a browser's unsafe request
from another origin (`Sec-Fetch-Site`, or else `Origin` against `Host`);
the session; and limits on how often a client may ask, each in its
route's handler (new sailors from one address, notices, links, the page's
reports).

### Accounts and passkeys

Every account is a human's, made with a passkey from the first sail
(`internal/api`, `internal/auth`): there are no guests. Making it is one
step for the player and two for the browser. `POST /account/begin` checks
the sailor's name (below) and that it is free, and only then asks the
browser to make a passkey: a refused name never costs one. The browser's
prompt (the phone's face, fingerprint or PIN) makes it, and `POST
/account/finish` checks it and makes, in one transaction, the account, its
sailor, the passkey, a recovery code and a session. Nothing is made before
the passkey is, and the name is not held while the prompt is open: a
player who closes it leaves nothing behind, and a name another player took
meanwhile is refused at finish, with the passkey just made named for the
browser to forget (the Signal API's `signalUnknownCredential`, where the
browser has it).

The passkeys are go-webauthn's (`github.com/go-webauthn/webauthn`): a
discoverable credential required; user verification preferred, required
to confirm; no attestation; ES256, EdDSA and RS256; the `credProps`
extension asked for, since browsers commonly return it and go-webauthn
refuses an output it did not ask for. The relying party is
`KEEL_PASSKEY_RP_ID` (`keelovertheedge.com` in production, the play
origin's host elsewhere); the origins are the play origin's. Each account
has a user handle of 64 random bytes, which its passkeys carry and which
names nothing else; the passkey manager shows the sailor's name.

**Ceremonies.** Each exchange with the prompt (`create`, `signin`, `add`,
`confirm`) is begun by the server, whose state is a row of
`webauthn_ceremony`, keyed by the SHA-256 of a random handle in a cookie of
its kind (`__Host-keel-<kind>`, `HttpOnly`, `SameSite=Strict`, 5 minutes).
Finishing takes the row (`DELETE … RETURNING`), so a ceremony is used once;
one expired, or written by another build (go-webauthn's state changes
between releases), answers 409 `again`. One cookie a kind, because the
start screen holds a sign-in open while a sailor may be made. The sessions
job deletes the rows that expired.

**Signing in** asks for no name: the browser offers the game's passkeys it
holds, as the name field is touched (autofill: `autocomplete="username
webauthn"`, a sign-in with conditional mediation begun as the start screen
shows) or on its own prompt ("Sign in with a passkey"), which reaches a
passkey on another device by its QR code. The account is found by the user
handle; what the passkey says of itself (its count, its backup state) is
written back; a count that goes back is logged and counted, never refused,
since passkeys that sync count 0. Each sign-in makes a new session. A
passkey of a deleted account, or one removed, is answered 404
`unknown-passkey`, for the browser to forget; after a sign-in the browser
is told which of the account's passkeys stand
(`signalAllAcceptedCredentials`).

**The recovery code** is 128 random bits in Crockford's base 32, 26
characters in groups of four (`7KQ2-M9XD-0F3H-RB6C-Z1WN-5TPE-4G`), read
without regard to case, spaces or hyphens, with I and L as 1 and O as 0.
It is shown once, after the passkey and before the sea, and kept as its
SHA-256: at 128 bits it needs neither a salt nor a slow hash (NIST SP
800-63B-4, 3.1.2), and the code alone finds its account. An account has one
at a time. Used (`POST /recovery`), it is spent, every other session ends,
and the session made may only add a passkey; the passkey added brings a
new code. The next sign-in is told the code was used. A player with no
passkey and no code cannot be helped: nothing else shows the sailor is
theirs, and the start screen says so.

**What cannot be undone** (removing a passkey, a new recovery code,
deleting the account) needs one of the account's own passkeys, with the
player verified by their device, within the last 5 minutes. Deleting takes
the sailor's name typed again; the account goes with its sailor, passkeys,
sessions and ceremonies, its boat leaves the water at once, its game
connection is closed with 4003, and its name is free (the owner's
deletion, on the world page's Accounts tab, is the same code). What it charted
keeps its place on the chart and in the news, read as "a former sailor's".

**Sessions.** The cookie, `__Host-keel-session`, carries 32 random bytes
in base64url; the database keeps only their SHA-256. It is `Secure`,
`HttpOnly`, `SameSite=Lax`, for `/`, with no `Domain` (the `__Host-` prefix
makes browsers insist), and lives 400 days, the most browsers allow; it is
set again on a request a day or more after it was last set, so a player who
comes back never loses it. "Sign out" ends this one, "Sign out everywhere
else" the others. Chromium counts `localhost` as secure, so the browser
tests use the same cookies over `http://localhost`; WebKit does not, so its
tests use https.

Sessions are looked up through a cache (`internal/auth`): an account found
is kept 30 s, at most 100,000 of them, oldest dropped first; tokens nobody
holds are never kept. A session's last-seen time, and its account's, are
written at most once an hour. An account is kept until its player deletes
it.

**The browser's mark.** A second cookie, `__Host-keel-sailed=1`, says this
browser has had a sailor (`internal/auth/sailed.go`): `Secure`,
`HttpOnly`, `SameSite=Lax`, for `/`, 400 days. It is set with every new
session (a sailor made, a sign-in, the recovery code) and set again
whenever the session cookie is, so it lasts as long; signing out keeps it
(a signed-out browser still made a sailor). The player's deletion clears
it, and so does a sign-in answered `unknown-passkey`, the first moment keel
can tell a browser its account was deleted by the owner. Only keel reads
it: `GET /api/me`'s 401 says `"sailed"` (below), and the start screen leads
with signing in. It is set by the server, so no browser shortens it as
Safari does cookies a script writes (7 days); it is a security cookie,
used for nothing else. The under-13 answer stays its own cookie,
`keel-young`.

**The start screen** (`client/src/account`) leads with making a sailor and
offers signing in beside it; a browser with the mark (above) opens on the
same panel the other way round, "Welcome back" with signing in first
(no name to type: the key opens the passkey prompt, which lists the
browser's passkeys; autofill runs only on the new-sailor form's name field)
and **New sailor** second, which opens the form. A link's line stays at the head of either. Before anything is asked, it checks the
browser can make a passkey (`inapp.ts`): an app's own browser (Instagram,
Facebook, TikTok… by the marks in its user agent, kept in that one module)
is asked to open the game in the phone's browser, with "Try here anyway"; a
browser without WebAuthn is told so; one that offers neither a passkey of
its own nor a phone by QR code is warned, never stopped. The account page
is a page from the menu, "Account", and from the cog at the head of the
start screen's AI sailors.

Signed in, the start screen is for going to sea, and holds no link: the
player's own sailor (its boat, "Let others watch me sail", Set sail,
Watch another sailor) and, with machine sailors, "AI sailors" beside it,
each a row laid out as a grid (`client/src/account/machines.tsx`): its
portrait, its name and one line (at sea with its boat and how many watch
it, not at sea, or the operator's stop), one key (Watch while it sails;
Connect, which shows how, for one no AI app sails yet) and a faint Log;
"Make another" under them. The menu's machine sailors' panel shows the
same rows, with Sail to or Clear course for the key. Their apps, tokens,
links to watch, the fleet's link and how to connect each are the account
page's.

**The menu's pages** (`client/src/ui/sheet.tsx`). Every page and window
the menu opens stands where the menu stood: at the right beside its
button held sideways, across the top held upright, never over the middle
of the screen, where the boat is. Each has its name and a close (✕,
"Close this window") at its top, which stay put while the rest scrolls,
and the menu's margin round what it holds; Escape and a tap beside a page
close it. `Sheet` draws a whole page so (the account, the machine sailors,
Invite friends); `SheetHead` and the class `at-side` put a window that
keeps its own frame there (the shipmates, who is aboard, the sailors to
watch), and `at-side` alone the questions the
menu asks (Back to Port Royal, Change boat). A new page of the menu uses
one of the two. The race's windows and the chart are screens of their
own. `e2e/menu.spec.ts` holds each page to the menu's place, its close and
its margin on a phone held either way and a desktop.

**Tests and tools** make their sailors through the same routes with a
software authenticator: `internal/auth/softkey` in Go (the API's tests,
`cmd/keel`'s, the smoke checks, the load bot, `tools/online`) and
`client/e2e/passkey.ts` for the browser specs (`helpers.sailor()`), which
can hand the same key to Playwright's virtual authenticator
(`context.credentials`, `helpers.holdPasskeys()`). That authenticator is a
script in place of `navigator.credentials`: it answers at once, autofill
too, and checks no origin; one test runs on Chrome's own virtual
authenticator (the DevTools protocol), which is the browser's WebAuthn.

A sailor's name (`internal/moderation`) is shown in its display form, RFC
8266's Nickname profile: spaces trimmed and collapsed, characters
normalised (NFKC), so fullwidth letters fold to ordinary ones. It must be:

- 3 to 20 characters (a letter with its accents counts once), at most 80
  bytes;
- letters and decimal digits, with single spaces, hyphens, full stops or
  apostrophes between them (a full stop may be followed by a space, as in
  "St. Ives"), starting with a letter and ending with a letter or digit: no
  symbols, emoji, controls, zero-width or direction characters;
- of one script, or Latin with Japanese, Chinese or Korean (UTS #39's
  "highly restrictive" level), so Cyrillic letters cannot pass for Latin;
- free of the word lists' words (below).

Two sailors cannot share a name's **key**: the Nickname comparison form
(lowercased), separators removed, then UTS #39's skeleton, which maps each
character to the one it looks like, from Unicode's `confusables.txt`. So
"Sea Wolf", "seawolf", "SEA-WOLF" and "Sea W0lf" are one sailor. The
skeleton also maps "rn" and "m" together, so "Fern" and "Fem" are one too.
Case is folded before the skeleton, so a capital I is not matched with a
lowercase l.

The word lists are in `internal/moderation/lists/`, each entry in key form
(the tests print the right form of one that is not): `anywhere.txt`,
refused even inside a word, only for strings no innocent word contains;
`words.txt`, refused as whole words or words run together ("s h i t");
`reserved.txt`, names that would pass for the game (harbourmaster, Port
Royal, moderator…). Digits and symbols written for letters are read as the
letters (`sh1t`). `innocent.txt` lists names that must pass (Scunthorpe,
Sussex, Arsenal, Dickens…); a test checks each. A refusal never says which
word.

The look-alike table, `internal/moderation/confusables.gen.go`, is
generated from `tools/confusables/confusables-17.0.0.txt`, pinned by its
SHA-256, with Unicode's licence beside it. Its version follows the Unicode
version of `golang.org/x/text`'s tables:

```sh
go run ./tools/confusables          # write the table
go run ./tools/confusables -check   # pr.lint: the table is current
```

The client checks a name's length only, counting as the server does
(`client/src/account/reasons.ts`); `internal/moderation/testdata/lengths.json`
is the server's count of a table of names, written by
`go test ./internal/moderation -run LengthTable -args -update`, and the
client's tests read it.

### New sailors: the count and the human check

`POST /account/begin` lets a new sailor go on to the passkey prompt only
past two limits (`internal/api/newsailors.go`), after the cheap refusals
(the under-13 cookie, a session, the body, the age, the look, the name's
rules) and before the name is looked up:

1. **The count.** How many sailors were made from the request's address
   in the last 24 hours, from the table `new_sailor_from`. At the owner's
   number (20 to start) the answer is 429 `{"error":"often"}` with
   `Retry-After`, the seconds until the oldest of them leaves the day. A
   sailor counts when it is made, at `POST /account/finish`, which writes
   the row in the account's own transaction: a prompt closed costs
   nothing, and ceremonies begun side by side can make a few more than the
   number, each passing its own check. Signing in and the recovery code
   are never limited.
2. **The human check**, Cloudflare Turnstile, while it is set up and the
   owner has it on. The body's `check` is the page's token (at most 2,048
   characters); `internal/humancheck` posts it to Turnstile's `siteverify`
   with the secret, the address and a fresh idempotency key, within 5 s,
   sending once more with the same key after a network error or a 5xx. It
   passes only if Cloudflare says `success`, for the play host, for the
   action `new-sailor`. No token, a refused one or one used before: 403
   `{"error":"check"}`. Cloudflare not answering in time: 503
   `{"error":"check-unavailable"}`, and no new sailor until it answers or
   the owner switches the check off (failing closed). A token is spent
   whatever begin answers next, so the page asks for a fresh one each try.

The order keeps every refusal that costs nothing ahead of Cloudflare's
call: a name refused by its rules, or an address that has made its day's
sailors, spends no check; a name taken is answered after the check.
`keel_human_checks_total{result}` counts the checks (`passed`, `refused`,
`spent`, `unavailable`, and `off` when none is made) and
`keel_new_sailors_refused_total{reason}` the sailors refused (`address`,
`check`) beside `keel_accounts_created_total`.

**The address** is the middleware's second step (`internal/api/address.go`):
`CF-Connecting-IP` when it holds an address, else the connection's own,
which is the honest answer on the local cluster and in tests; an IPv4
address carried in IPv6 is the IPv4 address. keel trusts the header because
only Traefik reaches it and only cloudflared reaches Traefik, and
Cloudflare replaces one a player sends. An IPv4 address counts alone, an
IPv6 address by its /56 (`AddressPrefix`), a household's or office's whole
network; the zone's `pseudo_ipv4` is off, so the header carries the real
IPv6 address. The address is never logged; the notice form's own limit
reads it too. Tests set the header to be many addresses.

**The address key.** The table keeps each address only as the HMAC-SHA256
of its prefix's bytes under `KEEL_ADDRESS_KEY` (base64 of 32 bytes or
more; production's is 44 letters and digits made by OpenTofu,
`infra/tofu/newsailors.tf`, kept in Infisical and the pod alone), and a
time, with no account: a row says only that a sailor was made from
somewhere, then. Unset, keel makes a key as it starts and warns that the
counts start again (tools/dev, tests, the local cluster); a malformed one
stops keel. A new key resets every count, which is harmless. The
`new-sailors` job deletes the rows a day old every hour; backups keep them
30 days.

**Its keys** are `KEEL_TURNSTILE_SITEKEY` and `KEEL_TURNSTILE_SECRET`,
both or neither: neither, no check is made (logged at start: tools/dev and
the Go tests); one without the other stops keel.
`KEEL_TURNSTILE_VERIFY_URL` (siteverify's, Cloudflare's by default) and
`KEEL_TURNSTILE_SCRIPT` (the widget's script the page loads,
`https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit` by
default, or a path on the page's origin) point tests at a stand-in.
Production's widget, `play`, is OpenTofu's (managed mode), its site key and
secret written to Infisical `/keel/` and brought to keel by the
ExternalSecret `keel-new-sailors`. The local cluster uses Cloudflare's
test keys, `1x00000000000000000000AA` and
`1x0000000000000000000000000000000AA`, which pass the test token
`XXXX.DUMMY.TOKEN.XXXX` on any host and load the real script; with a test
secret Cloudflare answers the host `example.com` and no action, which keel
then expects instead. The Go tools that make sailors (the load bot, the
smoke checks) send that token. The local cluster has one address for
everyone, so a load bot run there needs `keel admin newsailors 1000`
first.

**`GET /api/me` without a session** answers 401 `{"error":"session",
"sailed", "check"}`: whether the browser has the mark (above), and the
check a new sailor would pass, `{"siteKey", "script"}`, or `null` when
none is set up or the owner has it off. The page loads the script only for
a new sailor's form.

**On the start screen** (`client/src/account/humancheck.ts`), the script
is added by the page's one script loader, `client/src/boot/scripts.ts`,
its address made by the `keel` Trusted Types policy ([The page's
policy](#the-pages-policy)): never for a player with a session, and for a
browser with the mark only after **New sailor**. The widget is rendered
into a slot under the look picker (`execution: "execute"`, `appearance:
"interaction-only"`, `size: "flexible"`, `action: "new-sailor"`,
`refresh-expired: "auto"`, the page's language) and run at once, so the
token is usually there before the player taps Set sail; if not, Set sail
says "Checking…" and waits. The token goes as `check` in the begin's body,
and the widget is reset and run again after every answer from begin, and
when a token expires. The widget's own failure, or a browser it cannot run
in, shows its line with **Try again**; begin's 429, 403 and 503 have their
lines in `reasons.ts`, the 429's with the sign-in key beside it. With
`check: null` nothing is loaded and begin goes without a token. The slot
reaches a little into the panel's padding, as the widget is 300 px wide at
the least, and Set sail's row stays in view under it.

**In the browser tests**, `tools/e2e` sets keel up with a stand-in for
Turnstile (`tools/e2e/turnstile.go`), on the page's own origin under
`/turnstile/`: on `127.0.0.1:18088`, which is the built page's origin, and
which Vite's dev server sends `/turnstile/` to (`KEEL_TURNSTILE_ADDR`
moves it). Its `api.js` defines `render`, `execute`, `reset`, `remove`,
`getResponse`, `isExpired` and `ready`, and gives the token
`XXXX.DUMMY.TOKEN.XXXX` after asking `POST /turnstile/issue`, which keeps
the page's host and the widget's action; its `siteverify` passes the token
once for each given, and refuses it repeated. `POST
/turnstile/next?answer=refused|spent|unavailable` makes the next check
answer so. `helpers.checkToken()` gets a token through the routes, as
`helpers.sailor()` does. `go run ./tools/e2e -check=false` checks no one.
tools/e2e also sets 1000 new sailors an address a day: every test's
sailors come from the loopback address. No pull request's test calls
Cloudflare: it supports automated browsers only with its test keys.

To try the real widget by hand, run keel with the test keys and the
default script (the local cluster does); `2x00000000000000000000AB` as the
site key always fails, `3x00000000000000000000FF` always asks the visitor
to act, and the secret `2x0000000000000000000000000000000AA` refuses every
token.

### AI apps and machine sailors

A player's AI app sails a **machine sailor**: an AI account
(`kind = 'ai'`) the player's account owns, with a sailor of its own whose
look is `machine` and three choices from the catalog's `machine` sets
(`shared/catalog/sailors.yaml`: a version, a metal finish, a main colour).
A machine sailor has no passkey, session or recovery code. An account may
have `machine_cap` of them (one unless the owner raises it, from the world
page); its name follows every sailor's rules, in the one namespace. Each
sailor brings a boat to the account's **fleet** (`boat`: a Jolly boat for
each sailor, never removed but with the account); every sailor still takes
the catalog's first boat as it joins. Deleting a machine sailor needs a
passkey confirmed and its name typed again, as deleting the account does;
deleting the account deletes its machine sailors first. In this release a
machine sailor goes to sea through the MCP address's tools, as [Machine sailors at sea](#machine-sailors-at-sea) tells.

**The addresses.** The game is the apps' OAuth authorization server, its
issuer the play origin (`https://play.keelovertheedge.com`); the MCP
address is `KEEL_AGENTS_URL` (`https://agents.keelovertheedge.com/mcp` in
production), served by the agents' listener. Outside production the MCP
address is the play origin's host on `/mcp`: the local cluster's routes and
Vite's proxy send `/mcp` and `/.well-known/oauth-protected-resource` to the
agents' listener (`https://<name>.local/mcp`, `https://<name>.local:5173/mcp`
with `tools/dev`, `http://localhost:5181/mcp` in the browser tests).

**The flow**, as MCP's authorization (revision 2026-07-28) has it:

1. The app's call to the MCP address is answered 401, naming the
   resource's metadata (RFC 9728) at
   `/.well-known/oauth-protected-resource/mcp` (and the same at the root),
   which names the authorization server.
2. The app reads `/.well-known/oauth-authorization-server` (RFC 8414):
   PKCE with S256, public clients (`none`) only, client ID metadata
   documents supported, the issuer in every authorization response
   (RFC 9207), one scope, `sail`. No OpenID Connect, no `offline_access`:
   refresh tokens are always issued.
3. The app names itself by a **client ID that is an https URL**, whose
   document the game fetches at `GET /oauth/authorize` (the client ID
   metadata document draft, -02), or by one it was issued at **`POST
   /oauth/register`** (RFC 7591; any secret asked for is answered `none`;
   120 registrations an hour in all, no per-address limit, since hosted
   apps register from their makers' servers; one unused for 30 days with no
   grant left is deleted).
4. `GET /oauth/authorize` checks the client, its redirect URI (https
   exactly; a loopback `http://127.0.0.1`, `[::1]` or `localhost` on any
   port, its path and query exactly), PKCE and the `resource` (absent, the
   MCP address, or it with one trailing slash). What fails before the
   redirect is trusted is said on a page and never redirected; what fails
   after returns to the app with `error`, `state` and `iss`. A good request
   is an `oauth_request` row for 10 minutes under the cookie
   `__Host-keel-authorize` (`SameSite=Strict`), answered with the approval
   page.
5. **The approval page** (`client/approve/`, `approve.html` in the build,
   its own Content Security Policy) shows the redirect's host first, or "an
   app on this computer", the app's name as vouched for by its client ID's
   host or as it calls itself, and asks for the player's passkey: the
   browser's prompt, user verification required (`POST
   /oauth/approve/begin`, `…/finish`, the ceremony kind `approve`). No game
   session is made or read: an app's sign-in window may be shared. The
   passkey confirms the request for its account for 5 minutes; then `POST
   /oauth/approve` (`{"machine"}` or `{"make"}`, which makes one) or `POST
   /oauth/deny` gives the page the redirect back to the app. The same app
   approved again for a machine sailor replaces its older approval; at most
   10 apps a machine sailor.
6. `POST /oauth/token` exchanges the code (60 s, once; used twice, its
   grant ends) for an access token (an hour, or less if the grant ends
   sooner) and a refresh token. A refresh rotates both; the refresh token
   just replaced is accepted once more within 30 s, ending the pair issued
   in between, and any other reuse ends the grant. `POST /oauth/revoke`
   (RFC 7009): a refresh token ends its grant, an access token itself.
   These three routes answer any origin (CORS without credentials) and
   pass the game's cross-origin protection: they read no cookie.

**Tokens** are `keelote_<kind>_`, 43 base62 characters of 256 random bits
and 6 of their CRC-32 (`at` access, `rt` refresh, `ct` connection): a
secret scanner finds them, and the door refuses a mistyped one before any
lookup. The database keeps the SHA-256 of the whole string. Every token,
session and ceremony handle is drawn again on a clash, three times, each
clash logged as an error (`auth.Issue`).

**A grant** (`ai_grant`) is one approval, or one **connection token**: a
machine sailor's, made on the account page after a passkey and shown once,
for programs that take a header and run no OAuth; one at a time, a new one
ending the old. Every grant ends at its making plus **the grant lifetime**
(`setting.grant_lifetime`, 90 days, from a minute to 400 days), reckoned at
each use from the lifetime as it is now, so shortening it on the world
page's Settings tab ends older grants at once. The account page lists each machine sailor's
apps and token with when each ends, and revokes them.

**The door at the MCP address** (`internal/agentapi`) checks, in order: a
preflight answered; the Host the MCP address's own (DNS rebinding; the MCP
SDK's own check is off, since it refuses every proxied local request); an
`Origin`, if sent, https or this computer's; the bearer token's shape, then
the token found (cached 30 s, forgotten at once by every revocation,
deletion, stop and lifetime change), its machine sailor and its human not
stopped, its grant unrevoked and within the lifetime. A refusal is a 401 with `error="invalid_token"` and words for the
player in `error_description` (RFC 6750), and the same words as its body.
What it accepts reaches the official Go SDK (`github.com/modelcontextprotocol/go-sdk`),
stateless, whose bearer middleware hands the machine sailor to the tools.
There is one tool, `handbook`, which names the machine sailor and its
player. A grant's last use is written at most once an hour, off the
request, and its machine sailor's last active with it.

**Fetching a client's document** (`internal/oauth/fetch.go`) is guarded:
the dialer refuses every special-use address by the address it connects to
(`code.dny.dev/ssrf`, port 443 alone), so a name re-pointed at a private
address is stopped too; no proxy; no redirect followed; 200 only; 5 KB; 3 s
in all; one fetch per client ID at a time and 30 a minute in all. A
document is kept by its `Cache-Control`, at least 5 minutes and at most a
day; an error never. The loopback exception the tests need is a test
option only (`FetcherOptions.Loopback`): no setting turns it on. In the
cluster, keel may reach port 443 anywhere but the cluster's ranges.

**The job** `oauth` (daily, 07:30 UTC) deletes requests and codes an hour
past their expiry, access tokens a day past, the used refresh tokens of
ended grants, grants ended 30 days ago with their tokens, and registered
clients with no grant left unused for 30 days.

**Metrics**: `keel_machine_sailors_created_total`, `…_deleted_total{by}`,
`keel_oauth_authorize_total`, `keel_oauth_tokens_total`,
`keel_oauth_refresh_reuse_total`, `keel_oauth_registrations_total`,
`keel_oauth_client_fetches_total` and `keel_oauth_client_fetch_seconds`,
`keel_mcp_door_total` and `keel_mcp_door_seconds`, `keel_grants_live`.

**Tests.** `internal/agentapi`'s tests sign in with the official Go SDK's
own client, by a metadata document served over TLS on loopback and by
registration, approved by `internal/auth/softkey`, and call `handbook`;
they test each rule of the routes above against the test database.
`internal/oauth`'s test the token shapes, the redirects, the client IDs and
documents, and the fetch against every special-use range through a fake
DNS server. The load bot's `-apps 200 -refreshes 1000` times approvals,
refreshes and the MCP address against a running keel; `tools/online`
makes a machine sailor and a connection token, calls `handbook`, and
deletes them.

| Route | What |
|-------|------|
| `GET /api/machines` | The account's machine sailors: `{"mcp", "cap", "machines", "fleet", "looks", "confirmedUntil"}`, each `{"id", "name", "look", "atSea", "stopped", "apps", "token"}` (`stopped`, ms, for one the owner stopped on its own: the page then offers only "Delete") |
| `POST /api/machines` | `{"name", "version", "finish", "colour"}`: 201, the list; 409 `cap`; 422 a name's reason; 400 `look` |
| `POST /api/machines/delete` | `{"machine", "name"}`, confirmed: 200, the list |
| `POST /api/machines/revoke` | `{"grant"}`: 200, the list |
| `POST /api/machines/token`, `…/token/revoke` | `{"machine"}`: a connection token, confirmed, 201 `{"token", "ends"}` shown once; or it revoked |
| `GET /oauth/request` | The approval page's request, by its cookie: the app, where it returns, and once the passkey is in, the account's machine sailors |

### Machine sailors at sea

A machine sailor's agent sails through thirteen tools at the MCP address
(`internal/agentapi/tools.go`, the whole `tools/list` answer held to
`testdata/tools.golden.json`): `observe`, `steer`, `trim`, `chart`,
`course`, `pencil`, `forecast`, `news`, `say`, `race`, `boat`, `bottle`,
`handbook`. `pencil` and `bottle` answer "not yet", as do `say`'s `hail`
and `spectators`: the list changes seldom as the game grows, since apps
cache it (`course` came after the first twelve; an app sees it when it
lists the tools again). A change to a description or a schema is a
deliberate change: run `go test ./internal/agentapi -run ToolsList
-update` and name it in the release notes. The list is held under
`mostToolBytes` compact (9,359 bytes, 2,315 o200k tokens, with `course`),
and each handbook page under an estimate of its tokens
(`TestHandbookPages`); the certificates' page, which lists the whole ladder
from the catalog of the world sailed (each certificate's boats and tasks,
and how each task is done), under its own (`TestHandbookLadder`).

**The helm** (`helm.go`). Each machine sailor whose agent has called since
keel started has one, in memory, shared by every app approved for it: its
connection number (from `1<<63`, so never an edge's), its boat, its last
call, its ring of 500 events, the numbers it gives the boats it sees, its
wind readout, its two budgets and its one wait. It reaches the simulation
only through the bus, as the scripted sailors do. A call takes the helm's
turn (a one-place channel, not a mutex, for synctest); a waiting call gives
it up while it waits. `observe`, `steer`, `trim` and `boat take` put the
boat in the water if it has none (`Join` with `Machine`, and `Priority` from
the token's account); the others read without going to sea.

**Silence.** With no call for `KEEL_AI_SILENCE` (3 minutes; a waiting
`observe` counts), the helm sends `Disconnect`: the boat's minute of grace
begins, then it leaves the water. The next call sails again and is told
why. A helm with no boat and no call for an hour is forgotten.

**Each world** hands the core its `Sea` (`cmd/keel/agents.go`: the bus, the
chart, the forecast, the land, the catalog) and a `Recorder`, handed every
frame. The recorder copies what concerns machine sailors (admissions,
boats leaving, the falls, chartings, the world's end) into a channel and
never blocks; the **hub** (`hub.go`, `waits.go`) puts them in the helms'
rings and, ten times a second, looks at every machine boat: its readout,
capsizes and groundings (and every boat's capsizes, for
`keel_agent_capsizes_total`), the autopilot's turns, and each wait's
conditions. A waiting call's gust ring is looked at twice a second and its
right of way five times, each helm at its own moment.

**The report** (`report.go`, `words.go`) is built from the frame, its
**instruments** (what a machine boat's step read: `Frame.Instruments`,
filled for machine boats only), the chart, the weather at the tick and the
phone's own rules written again in Go (`internal/lookout`: the readout, the
countdown, the gust ring, right of way, dirty air, sounds; each held with
its TypeScript twin to a file of cases in `internal/lookout/testdata`; the
chart's list in `internal/chart/list.go`). Other boats come from the
view's rule (`internal/view`, the edge's own), those whose masts show over
the horizon; land, places and lights from the sighting's own `Look`,
charted or not, named only when charted. Its Sky line (`sky.go`) reads
the sky package and the weather at the boat; the Hear line begins with the
boat's own sounds (`lookout.BoatSounds`, the twin of the phone's voices,
held to `boatsounds.json`, the sea's whitecaps to `whitecaps.json`). A
brief report tells the Sky line and the boat's sounds when they change,
and always the place the last wait watched. Its golden scenes are in
`testdata/scenes` (seed 1 with the world's sky, `-update` rewrites them),
each checked for parity: nothing its phone would not be sent.

**`seq`** is the world's tick of the latest event told: it survives keel's
restarts, as a count kept in memory would not. `observe` tells the events
after its last answer; `since` tells them again.

**Waits.** `observe` with `wait` (0–50 s) holds the call until something in
`wake_on` happens (the course reached among them, by default), or capsizes, groundings, bumps, the falls, a restart,
an admission or the world's end; a second wait ends the first
("superseded"); a closed stream ends it (counted in
`keel_agent_wait_cut_seconds` by app), and the next report says so, once.
The hub also tells the day's moments as events (`sky.go`): sunrise,
sunset and a light in sight lit or put out (`wake_on` sky), rain, fog and
the wind's force held a minute (`wake_on` weather), and the first watcher
coming and the last going (the edge's count, waking no one). The call's write deadline moves to
the wait and 15 s, and a client that sent a progress token is told every 10
s. As keel stops, every wait answers at once with the restart's words.

**Orders** (`orders.go`) write the control slot stamped for the next tick.
They are targets: an order the boat holds answers "already"; a tack or a
gybe raises the autopilot's order count only when the side changes and no
turn is under way or waiting, so a retried tack turns once. A new mode or
target ends a stalled turn (`physics.PilotHeld`), so the answer tells the
order, not the stall; a turn's answer says how far round it goes. `trim`'s
degrees map to the sheet by the boat's own kind's boom range. `trim` and
`steer` take `reef` (0 full sail, 1 or 2), written in the rig word; the
order line and the report's Boat line say how the sail stands in the
boat's words (`controls.reef`: "one reef", or "reefing to two reefs" while
the crew is at work). The full report's Boat line names the boat's kind
and its reef; the brief one its reef while the sail is reefed. The boat a
machine sailor takes is the kind its `Join` gives, the world's first
(`joinedKind`); at sea the tools read the boat's own kind.

**Limits** (`limits.go`): orders 2 a second (burst 5), looks 4 a second
(burst 10). `internal/scripted`'s `TestHandSteeringAgainstTheAutopilot`
measures hand steering in the windiest regime at 1 to 10 corrections a
second against the autopilot. Every refusal is a result marked an error,
in `refusals.go`, saying what to do next.

**Apps** are labelled from the client's name or User-Agent (`hosts.go`,
a fixed set) in `keel_agent_calls_total{tool,result,app,era}`.

**Races** (`races.go`, `raceblock.go`). `race` is a machine sailor's door
to `race.Service`, the same as a person's routes, with `Sailor{Machine:
true}` and its owner (`Sea.OwnerOf`) for blocks: `list` (its own races and
the next harbour races from `Board`, and the courses it may make one on),
`enter` by a code, a link (`?r=`) or a name on that list, `make` (`course`
by its ID, its name, "long triangle" or an island course's number; `boat`
by id or name, its own by default; `in` minutes, 10 by default; `who`
everyone or machines; `trial`; `name` through the word filter) answering
with the link for its owner to pass on, and `retire` (`bus.RaceRetire`
while it races; `Withdraw` before the start). A `*race.Refusal` is put in
words an agent can act on, with when from its `Until`. While its boat
races, `observe` carries the race's lines (`Race`, `Line` before it crosses
the start, `Next`, `Course` once a race in a brief report, `Fleet` — in a
brief report the first and the boats either side — and `Calls`), from the
frame's `Races` and `Racers`, the race's name, code and boats named by
`CardOf` once (in `observe`, outside the helm's lock). The hub reads
`Frame.RaceEvents` at each look and tells each racer's machine sailors,
skipper and crew: placed (wakes any wait: the boat was moved), the
preparatory signal, the gun, its roundings, calls on it, its finish, the
first home, the committee's question (wakes any wait) and the end; the
rest wake `race`. `news` with `log` adds the lasting race records
(`RaceRecordsOf`), and the certificates: each one held with when, in which
world and whether by hand, and the next one's tasks, each not yet done
with how far it has come (`certificateWords`). Tests: `races_test.go` races a machine sailor round a
spar in the sea harness against races kept in memory, and holds the race
block to `testdata/race_block.golden.txt`.

**A course** (`course.go`). `course` sets the machine sailor's one
course, as a person sets one on the chart: `place`, a charted place by its
name or title (folded, as `chart` matches names), or an open course's name
(or "Start of" it) for its start; `position` for a pin, read by
`chart.ParsePosition`; `clear`; with nothing, it tells the course. Never a
boat. A name not charted is refused with the nearest charted names, a
malformed position with `ParsePosition`'s words, one past the lip with the
lip's distance; one within 0.1 NM of the boat is not set. The next replaces
it. It is kept on the core by account (`Core.courses`, a lock of its own),
with the `Sea` it was set in, so a helm forgotten while idle keeps it, and
`Open` lets every course go: a restart or a new world loses it, and the
handbook's charting page tells the agent to set it again when `observe`
shows none. `observe` tells it in brief and full on a `Course:` line after
the race's, "Course: Gull Rock 045° 1.2 NM" (a pin's with " · at" its
position), and `course {name, bearing, nm, position}` in JSON, its aim
`chart.CourseAim` (an island at its nearest bounds). The hub, at each look,
reaches it within `chart.Arrive`: the event "you've reached Gull Rock: the
course is cleared" (`evCourse`), which ends a wait on `wake_on` `course`
(in the default), and the course clears. While the boat races, on the line
or under way, it is neither told nor reached, as on the phone. Tests:
`course_test.go` (pins in the sea harness, short; places, an island's shore
and a course's start in seed 1), and `races_test.go`'s race hides it.

**The helmsman** (`internal/helmsman`, `go run ./tools/helmsman`) sails a
machine sailor to a charted place with no model, by the chart's bearings:
`cmd/keel`'s `TestTheHelmsmanSails` runs it in seed 1.

### The game connection

The page sails its boat through one WebSocket, `GET /ws` on `play.`
(`internal/edge`), opened by a dedicated worker, the net worker
(`client/src/workers/net`), so the times messages arrive are not blurred by
long frames.

**The door.** The session comes first: no session, 401 before any upgrade;
an AI account, 403 (agents sail through their own interface). The
connection's deadlines are cleared, then `github.com/coder/websocket`
accepts it if its `Origin` is the request's own host or `KEEL_PLAY_ORIGIN`'s
(a request with no `Origin` is not a browser's, and passes; Vite does not
check WebSockets' origins, keel does). A message may be 1 KB at most.

**The protocol** (`shared/protocol`). One binary message is one game
message; its first byte is its kind: `1`, a Protocol Buffers envelope
(`keel/v1/game.proto`: `Hello`, `Input`, `Ping`, `Command` from the client;
`Welcome`, `Pong`, `Queued`, `Restart`, `SeaAreas`, `WeatherSystems` from
the server), or `2`, the packed snapshot (`snapshot.txt`, layout 12: a
176-byte header with the own boat's state as float64, its heave and pitch
included; blocks after it only while they are not zero, the autopilot's, the
time aground, and the rig's (the headsails' clew, the yards, the reef the
sail is at, and the reef in force: 56 bytes, which a Jolly boat under full
sail never sends); then the other boats' entries; see [Other
boats](#other-boats)). The own boat's state is sent whole, every field of
`physics.State` (`sim.StateFields`, 34), so the page replays it bit for
bit. `SeaAreas` is the
sea about the boat ([Waves](#waves)) and `WeatherSystems` the spells of
weather its wind is computed from ([Wind and weather](#wind-and-weather)). `go run
./tools/protocol` generates the Go (`internal/protocol/pb`) and TypeScript
(`client/src/net/gen`) with buf and its two generators, and the protocol
version: a hash of the schema and the snapshot's layout. Run it after
changing either; `-check` (in `go run ./tools/dev -lint`) fails on stale
code, and `buf lint` checks the schema. The golden vectors in
`shared/protocol/testdata` pin both sides' codecs.

**A connection's life.** The client's `Hello` carries the protocol version,
the catalog's and the physics layout's; any that differs closes with 4002,
and the page reloads (once a minute at most). No `Hello` in 10 s closes with
1008. Then the edge sends `Join(account, connection)` to the simulation: a
new boat at the start, or the account's own (`Rejoined`). One account sails
through one connection: a newer one stops the older writing the boat's
control slot, closes it with 4001 ("playing on another device", with **Take
over**), then joins. `Welcome` comes with the first frame that holds the
boat; a snapshot follows on every even tick (15 a second). The client sends
an `Input` (the helm, the sheet, the autopilot's control and the reef, 0 to
2) when its quantised controls change, stamped with the tick it
stepped them for; the edge holds it until the tick before that is
published, and the simulation never applies a word before its tick, so the
server steps the boat with the controls the page stepped it with. Each
snapshot carries the lowest **arrival margin** since the last: how many
ticks early inputs came. Every message carries the newest snapshot's tick;
after 100 ms with nothing to send, an empty `Input` does. A client may send
60 messages a second (120 at once); more than 120 over that in 10 s closes
with 1008. 60 s of silence drops the connection, and a write that takes
10 s does too (no close frame: the peer has gone). When a connection ends
its boat sails on on its held controls for 60 s, the **grace**; the same
account joining within it gets the boat back, after it the boat leaves.
As `keel serve` stops it sends every connection a `Restart` (the bell),
then, after the world's final checkpoint, closes it with 1012; the next
`keel serve` restores the boats, and a client coming back within the grace
is welcomed back to its own (`rejoined`). One that finds its boat gone (the
checkpoint too old, or of another build) gets a new one at the start: "Your
boat has returned to port."

| Code | Sent when | The page |
|------|-----------|----------|
| 1000 | The page leaves | nothing |
| 1003 | A text message, an unknown kind, an unreadable message | waits from 1 s |
| 1008 | Over the rate, too many messages waiting, no `Hello` | waits from 1 s |
| 1009 | A message over 1 KB | waits from 1 s |
| 1012 | `keel` stops, after its bell | waits 0.5 to 5 s, keeping the bell's line |
| 1013 | The queue for boats is full (4,096), or the simulation's command queue | waits from 2 s |
| 4001 | Another connection for the account | "playing on another device", **Take over** |
| 4002 | Protocol, catalog or physics differ | reloads |
| 4003 | Removed: the account stopped by the owner, or deleted | the reason ("This sailor has been stopped.", "This sailor has been deleted."), and the start screen |
| 4004 | The world has ended: the falls took it | waits 0.2 to 2 s, to the next world |
| none | 60 s of silence, a 10 s write | waits from 0.5 s |

Waits are drawn uniformly under a ceiling that doubles with each failure, to
10 s. A failure before the `Welcome` asks `GET /api/me`, since a browser
cannot see why an upgrade failed: 401 goes to the start screen. The network
coming back, or the page shown again, ends a wait; no `Pong` for 6 s closes
and reconnects.

**The clock, and running ahead.** After the `Welcome` the worker sends 8
`Ping`s 100 ms apart, then one every 2 s. The clock's offset is the median
of those of the 8 lowest round trips of the last 32 samples; it moves by at
most 1 ms per 100 ms, unless more than 250 ms off. The page steps its boat to
the tick due at the estimated world time plus half the round trip plus *m*
ticks, every step due taken in the frame (up to 30: a slow phone keeps up):
the boat answers the helm on the frame it is moved. *m* starts at 2; a late input (a negative margin) raises it at
once, once a round trip; 5 s of margins of 3 or more lower it by one. Steps
for ticks an input could no longer reach in time (catching up, or before the
first `Pong`) keep the controls the server holds.

**Prediction** (`client/src/predict/predictor.ts`). The module holds every
kind of boat in the catalog (`preparePhysics` with `catalog.boats`), and the
predictor steps the own boat's, `Welcome.kind` (`Predictor.kind`); other
boats' wakes are each their own kind's. The page keeps 64 ticks
of its steps' controls (the reef among them) and states. A snapshot equal to the state predicted
for its tick, bit for bit, changes nothing, as it is whenever the inputs
arrived in time; one that differs puts the boat back to the server's state
and steps it again to the present, and the drawn boat eases the difference
away over 100 ms (at once past 3 m or 20°). A snapshot older than the 64
ticks kept is let go. Behind its target by more than 30 ticks with no
snapshot newer than the boat (a connection lost before its `Welcome`), the
boat is held where it was, the sea with it, rather than stepped 30 ticks a
frame alone; the next snapshot puts it back. `?dev` shows the
clock's offset, the round trip, *m*, margins, corrections and bytes.

**Testing it.** `internal/edge/edgetest` runs a world, the edge and the
routes on `net/http/httptest`'s in-memory network, in `testing/synctest`
bubbles: minutes of connection in milliseconds. `internal/client`'s `Sailor`
is the page in Go (its clock, *m*, prediction with `physics.Step`, the view
decoder, the net worker's schedule) and records traces into
`shared/protocol/testdata`, which the Vitest tests replay through the page's
own code: the same messages out, the same corrections, the same views.
`go test ./internal/edge/edgetest -run Traces -update` records them again.
`internal/client`'s `Lag` models a slow network under TCP: each chunk
written arrives after half the round trip; a "lost" one is held for TCP's
probe timeout (twice the round trip) and, lost again, a second more, and
nothing behind it overtakes it. `go run ./tools/lag` is the same model as a
TCP proxy. On a Mac or an iPhone, Apple's Network Link Conditioner slows and
drops real packets instead (on the Mac from Additional Tools for Xcode; on an
iPhone under Settings › Developer › Network Link Conditioner, with a custom
profile of 100 ms delay and 2% packets dropped each way).

### Other boats

Each snapshot carries, after the own boat, the other boats the player can
see: up to 64, in **view slots** of the connection's own numbering.

**The area of interest** (`internal/edge/aoi.go`). After the physics the
simulation sorts the boats into a grid of 64 m cells (`physics.Cell`, exact
on every machine, so the grid is part of the deterministic tick). For each
connection the encoder looks in the cells around its boat: a boat comes into
view within 700 m and stays until beyond 750 m; of those, the 64 nearest.
Within 300 m a boat is in the **near band**, kept near to 330 m, and sampled
by every snapshot (15 a second); beyond, the **far band**, sampled by every
third (5 a second), on snapshots that depend on the connection's ID, so a
third of the connections sample their far band on each.

**The snapshot** (`shared/protocol/snapshot.txt`). Each boat is quantised to
what can be seen: position to the centimetre, heading, heel, boom and rudder
in 65,536 steps a turn (coarser angles, which change only every few
snapshots, make a boat drawn between them heel and swing its boom in
jerks), the sailor's offset in centimetres, its mode, the reef its sail is
at rounded to a level (flags bits 6–7),
and the **sail byte**, which the physics workers keep for every boat: the
sail's flattening and the flow over its two strips (luffing, drawing,
stalled, aback), which the state cannot tell; and the **rig**: the
headsails' clew (`jib`), the yards and the fore yards' difference from them
while the crew hauls them round apart, each in the same steps, sent only
while not zero. The entries change the view of
a **base**: an `enter` (the boat in full, 20 bytes with its entry's byte;
its kind's uvarint is the kind × 8 plus which rig fields follow, so a
keelboat's jib costs 2 bytes more), an `update` of the
fields that changed (a moving near boat costs about 10 bytes), or a `leave`.
An update of a rig field is op 3, whose change mask has a second byte for
them, so a boat with no rig never pays for it: a Jolly boat's snapshot is
byte for byte what it was before layout 12 (a keelboat's moving update is
about 13 bytes, and its own snapshot carries the rig's block, 56 bytes).
A boat that has not changed sends nothing. The game connection is TCP, and
one writer writes a connection's messages in turn, so the base is the newest
snapshot the writer has **taken** from the mailbox: the client will hold it
when the new one arrives. The client keeps its last 4 views; one whose base
it lacks (a bug) it drops, asking for a full snapshot with
`Command(resync)`, at most once a second. A new connection's first snapshot
is full. Golden vectors, a shared corpus of entry streams (Go writes it,
Vitest must agree refusal for refusal) and fuzzing (`FuzzApplyEntries`, and
`client/src/net/view.fuzz.test.ts`) pin both decoders.

**Encoders** (`internal/edge/encoder.go`). One goroutine a core, each with
its own connections; a connection joins the encoder with fewest. Each frame,
each encoder first stores its connections' held inputs due next tick, then,
on even ticks, encodes. Nothing is allocated per frame:
`TestEncoderAllocatesNothing` encodes 1,000 connections of 64 boats each.

**The page.** The net worker decodes each snapshot's entries into a view
and hands the page one record a snapshot: the header as it came (the own
boat), then the 64 view slots in metres and radians. The page hands each
record back once read, and the worker fills it again. `client/src/game/fleet.ts`
keeps 8 samples a view slot and draws each boat at a **render tick** behind
the newest data: 133 ms for the near band, 400 ms for the far, each growing
up to double with the spread of the snapshots' lateness (the 99th percentile
less the least, over 30 s), since TCP holds everything behind a lost segment
for about two round trips. The render tick runs at most 10% faster or slower
than real time, and never back. Past its newest sample a boat is carried on
its last velocity and turn for 250 ms, then held; when data comes the
difference is eased away over 100 ms. Boats fade in and out over half a
second, dithered (`alphaHash`), so they stay in the opaque pass.

**A hidden page.** A hidden tab draws no frames, so it reads no records,
while the server goes on sending 15 snapshots a second. The page tells the
net worker when it is hidden (`visibilitychange`, `Online.shown`), and the
worker then keeps **one snapshot**, the newest: its record filled again for
each, what every snapshot since the page's last did to each view slot
folded in (`foldHeld` in `client/src/net/view.ts`: a slot whose boat
changed is entered, one a boat left is left, and every boat in view
sampled). Every other message, the names and crews of boats in view among
them, still goes to the page as it comes: nothing else rides in a snapshot.
The worker hands the record over once the page is shown. Shown after more
than **2 s** hidden, or welcomed on a connection made again (Safari, or
Chrome's Energy Saver, freeze a page and its socket may go), the page
**snaps** to it rather than play the missed seconds through: any record
still waiting for a frame handed back, the watched boat's headers or the
prediction started again from it, each other boat's samples, ease and
drawn speed forgotten (no wake flares from the jump), the render ticks set
from it at once with the lateness window moved up to it (the delays stay as
they were, so the render tick runs at real time from the first frame), the
prediction's wakes and the sea's wake and wake waves cleared, the worker's
clock set at once to its estimate, and the next frame timed from now. The
start's cover (`client/src/boot/undercover.ts`, shared with a change of
boat) comes down at once over it and lifts, a short fade, once its gate
passes: the snap's snapshot taken, the camera placed behind the boat two
frames on, the land near and a few frames drawn. Hidden for less, nothing
snaps: the one snapshot comes and the render tick's slew covers it.
`keel.hide(on)` hides a page under test as a tab is hidden, its next frame
timed from the last one drawn; `e2e/watch.spec.ts` hides one for 20 s
watching a machine sailor, then sailing.

**Drawing** (`client/src/render/fleet.ts`, `fleetparts.ts`). Each kind has
its view (`FleetView`), made when a boat of the kind first comes into
view (the first kind's at once: its model seats the fleet's sailors, whose
looks every kind shares). A model's solids are merged into one geometry,
each vertex carrying its material's colour, roughness and metalness and
tagged with the joint it turns on (the hull's frame, the boom, the
rudder), and drawn as one `InstancedMesh`; its sail and its headsail one
each, shaped from per-instance values (the headsail's angle from the
wire's `jib`, the main reefed by its `reef`); the parts' vertex nodes place
each boat themselves from per-instance attributes, since the sail's own
node discards the instance matrix. The full model is drawn for the 12
boats nearest the camera within 60 m, whatever their kind, the **far
model** (the catalog's `art.far`, built by the same script with few
segments) for the rest: 64 Jolly boats in 6 draw calls and about 187,000
triangles; 48 Jolly boats and 16 keelboats in 14 and about 186,000. Other
boats carry the class insignia and no number, and no telltales or pennant.
`e2e/fleet.spec.ts` checks a boat of the fleet looks as the own boat does
at the same pose, the keelboat's with her jib and reefed too.

**The queue.** At most `KEEL_BOAT_LIMIT` boats sail, those in their grace
included. A `Join` that admission would not give the next place waits in
the simulation's queue (world state, in snapshots and the input log); each
tick, while there is room, the next is given a boat. Humans and machine
sailors wait apart, each first come first served, and humans go first:
machine sailors sail at most half the limit (their cap), and while they sail
fewer than half of that (their reserve) the first of them waiting goes
before any human. No boat at sea is ever taken out for another. A
**priority account** (the world page's box) never waits: it gets a boat
beyond the limit and the cap, while a slot is free. A place's kind and
priority are kept with it, and with every boat, in the checkpoint
(snapshot version 15) and the input log, as is the kind of boat it is to
have. The edge tells a waiting
connection its place (`Queued`) when it changes, at most once a second, and
welcomes it when its boat appears. The page shows "The sea is full. You are
12th in line." over the "Back soon" screen; while waiting the net worker
pings every 2 s. A player who reconnects keeps their place; one who closes
the page gives it up. Try it with `go run ./tools/dev -limit 2` and three
tabs.

**The load bot.**

```sh
go run ./tools/loadbot -n 200 -url https://localhost:5173 -for 2m
go run ./tools/loadbot -n 200 -lag 200ms,2% -ramp 30s
```

sails N players with `internal/client` against a server, steering at random,
and reports bytes and messages each way, others in view, corrections,
resyncs and closes, and, from keel's metrics, the tick's and the encoders'
99th percentiles and the frames allocated. After a close with 1012 a bot
waits 0.5 to 5 s, as the page does (a second after any other); each time
one comes back it reports the pause (its last snapshot before to its first
after), whether it got its own boat back, and how far the boat had sailed
meanwhile. Its sailors ("Loadbot 1" …) are made once, as the start screen
makes them, with passkeys of `internal/auth/softkey`; their sessions and
passkeys are kept in `.dev/loadbot/sessions.json` and used again, a passkey
signing in again when its session is gone.

### Watching a boat

A player may watch another sailor's boat rather than sail their own: from
that boat's own place, with the sailor's screen and nothing on it that
steers, trims or acts. A **spectator** has no boat in the world and holds no
place against the boat limit. Watching is a state of the one game
connection an account has, beside sailing and waiting for a boat, never a
second connection; a newer connection, sailing or watching, still replaces
the older with 4001. Only human accounts watch: `/ws` refuses an AI
account, and the MCP interface has nothing for it.

**Who can be watched** (`internal/watch`, `watch.Allowed`, asked by the
edge and by the list alike): a boat in the water, sailed or in its grace,
that is not the viewer's own; a machine sailor always, unless the owner's
tools keep it unseen, with no setting anywhere to change it; a human only
in a voyage they allow spectators for. A player
may **always watch their own machine sailors** while they are in the
water, unseen or not, over the spectator limit and its queue. A refusal
reads the same for a human not at sea as for one at sea who does not allow
it: "Ann Bonny cannot be watched now."

**Allowing spectators** is a human's choice for one voyage, never kept
between voyages and never stored: "Let others watch me sail", a checkbox
above Set sail, unticked whenever the player's boat is not in the water,
and a switch for the voyage under way in the game's menu and on the
account page. The edge holds it with the boat and lets it go when the
boat leaves the water (a boat that goes over the lip and starts again is
the same boat); chosen with no boat in the water, it waits for the next
boat a connection brings in (`voyages.sails`), which is how the checkbox
works: Set sail sends the choice, then opens the game connection.
`POST /api/me/spectators {"allow": "no" | "voyage"}` sets it (anything
else, "always" among them, is `400 allow`); `GET /api/me` says it
(`spectators`), and whether the account's own boat is in the water
(`atSea`). "No" ends every watch of the sailor's boat with the encoders'
next snapshot. There once was an "Always", stored on the account;
migration 00020 dropped it.

**On the wire.** `Hello.watch` opens a connection watching a sailor, named
as players see it (case and look-alikes fold, `moderation.Key`);
`Command.watch`, `Command.sail` and `Command.unwatch` switch on an open
connection. The reader looks the sailor up in the store (`WatchTarget`, at
most 2 s, never on an encoder) and asks the rule; the watch then begins on
the connection's encoder with the next frame, which asks the rule again.
A boat the connection sails, or its account has in the water in its grace,
**leaves the water at once** (`bus.Leave`, no grace); a place in the queue
for a boat is kept, the watch going on while it waits, and when the queue
gives the boat the watch ends and the player sails ("Your boat is in the
water."). `Command.sail` is a `Join` as a new connection's: a new boat at
the start, or a place in the queue. At most one watch a second is honoured.

A watch begins with a **Welcome** whose `watching` names the sailor
(`machine`, `mine`), its `boat` and `kind` the watched boat's; the chart is
sent whole only after a connection's first Welcome, and the chunks handed,
the weather and the forecast carry on. From then the connection is
**encoded as a sailor is**, the watched boat in its place: the header is
that boat (its controls in force, the autopilot word, its fall), with no
margin; the view, the sea's window, the chunks, the lights, the caps and the
bumps (the part seen from that boat) are about it. Each spectator is
encoded on its own: a boat's spectators are not in step (each writer takes
its own snapshots, the far band is sampled on each connection's own ticks),
and an encode costs about what the write after it does. A spectator's
`Input` steers nothing: only its acknowledgement is read, the controls
dropped and counted (`keel_edge_refused_total{what="input"}`), and its
`Roam` is ignored.

A watch **ends** with `WatchEnded{why}` when the boat leaves the water
("Iron Mary has left the water."), when its sailor turns spectators off
("Ann Bonny no longer allows spectators."), when the owner's tools keep it
unseen ("… cannot be watched now."), or when a watch asked for is refused;
the connection stays open, **idle**: no snapshots, pings answered. A
sailor is told how many watch their boat (`Watchers{count}`, on change, at
most every 2 s), never who, and so is a spectator of the boat it watches,
itself among them, as the list of sailors to watch counts; the count
starts afresh at each Welcome and when a watch ends. Agents are told
nothing.

**The spectator limit** (`internal/edge/spectators.go`) is the edge's, in
memory, apart from the boat limit: `KEEL_SPECTATOR_LIMIT`, 1,000 by
default. Past it a connection waits, first come first served, told its
place once a second (`Queued{spectators: true}`: "Many are watching. You
are 12th in line to watch."); past 4,096 waiting it is closed with 1013.
A priority account, an owner watching their own machine sailor and a
player waiting for a boat never wait, and count all the same. A place is
held from the watch's start to its end; an idle connection holds none, and
one that switches boats keeps its own. A restart loses the queue.

**The list**, `GET /api/watch?q=&page=&sort=&who=`: every boat in the
water the viewer may watch now, 50 a page, `q` part of a name, `who` all,
`following`, `machine` or `human`; in every order the viewer's own machine
sailors first, then the sailors they follow, then by `sort`:
`liveliest` (the default), `watched`, `edge`, `weather`, `fast` or `name`.
Each row has the boat's facts: the sky at it as the weather pusher's decal
(`weather.SkyOf`, the phone's `pocketSkyOf` in Go, both held to
`internal/weather/testdata/pocketsky.json`), night or day, the mean wind's
force, the speed through the water, upright or capsized or righting, how
far inside the lip (`edgeNM`); and `lively`, the reasons it ranks high,
each a point for Liveliest: a storm or squalls at the boat, within 1 NM of
the lip, an approach to the lip under way, something charted in the last
15 minutes (`watch.LivelyEdge`, `watch.LivelyCharted`), capsized or
righting. The page says how many boats are in the water (`atSea`), which
names no one. `GET /api/watch?names=a,b` gives the rows of those sailors
that may be watched now, in no order, for the phone's refresh in place.

Everything on a row is what a spectator of that boat would see. **Where**
(the lip's distance, what was charted, the card's Where) is withheld, on
rows, in the reasons and in the order, while the viewer's own boat is in
the water (`withheld`), except for the viewer's own machine sailors:
watching costs a sailor their boat, and the list must not be a free
spyglass.

The facts are made once a cache window (2 s) for every boat in the water,
by the agents' `Sea` (`internal/agentapi/watchfacts.go`, through the
`watch.Sea` interface), with the same functions as the lookout report, so
a spectator and a machine sailor are told the same: about 1.4 ms for
1,000 boats (`BenchmarkWatchFacts`). **The card**, `GET
/api/watch/sailor?name=`, adds the weather at the boat in the report's
words, the nearest charted island, the land its lookout sees now (charted
by name, uncharted by its look, never land it cannot see), its closest
survived pass to the lip and its last charting this voyage (a boat's id is
its voyage's), and for the viewer's own machine sailor whether its AI app
attends; its look is made only for a card, cached 2 s a boat. A sailor
who may not be watched is refused as a watch is: `404 not-at-sea` for a
machine sailor, `404 cannot` for anyone else.

**Following**, `POST /api/watch/follow {"name", "on"}`: a bookmark on the
list, kept on the account (`follow`, migration 00019, gone with either
account), at most 100 (`409 too-many`), and only of a sailor the player
may watch now. By a link's code, `{"code", "on"}`, the sailor is followed
whatever their state, with the same answer (`404 no-link` for a code no
account has, `own` for the player's own), so following by a link never
tells whether a human is at sea. The sailor followed is never told, and no count of
followers is shown. Read once a world into the watch service's cache and
written through; `who=following` lists after the watchable follows those
that cannot be watched now, with `gone` in the refusal's words by kind.
While the game is open the phone asks `who=following` every 30 s
(`client/src/ui/following.ts`, loaded after the sea is shown): a sailor on
the answer who was not on the last has become watchable, and the notice
`followed-sailing` says "Iron Mary has set sail". The first answer raises
none, and a human who sails without allowing it is never on the list, so
never told.

**On the phone.** The start screen shows "Watch" beside each machine
sailor at sea, with how many watch it, and "Watch another sailor"; the
menu has "Watch a sailor" for everyone, asking first, from a boat at sea,
"Leave the water to watch?"; a link to watch (below) signs in or makes a
sailor first, then watches. Watching, the page drives the watched
boat with a third driver, `client/src/game/watch.ts`: interpolated from the
snapshots' headers on the near band's delay, so it and the boats about it
are drawn on one timeline, its instruments from one step of the physics
module from each header, never ahead; no prediction runs, and the page
sends only acknowledgements and pings. The screen loses every control that
acts (helm, sheet, the autopilot's controls, the keys, the free camera);
a bar names the boat and how many watch it ("Watching Iron Mary ⚙ · 3
watching", the name shortening first) with "Watch another" and "Sail";
the chart's Log tab opens the watched sailor's log, with "My log" at its
head and the way back to theirs from the reader's own; the camera does not ease back astern, and "Behind the boat" brings
it there. The list, the bar and the setting are loaded only when needed.
Every word is in `client/src/ui/watchwords.ts`.

**Links to watch** are random codes, never names, so a name freed by a
deleted account never leads an old link to someone else. Every account's
sailor has one (`account.watch_code`) and every human account a second for
its fleet of machine sailors (`account.fleet_code`), ten characters of
lower-case base32 (50 bits) made by the database's `link_code()`
(migration 00029: the column's default, and a trigger for the fleet's), so
an account made any way has its codes; both unique, and gone with the
account. `/?w=<code>` opens a watch of the sailor, `/?f=<code>` of the
liveliest of the fleet's machine sailors at sea. `GET /api/me` and
`GET /api/machines` give the account its own codes (`watchCode`,
`fleetCode`, each machine sailor's `watchCode`); `POST /api/me/link/new
{"which": "me" | "fleet" | "machine", "machine"?}` gives one a new code,
the old one then answering `no-link` (`400 which`, `404 machine` for
another's). A machine sailor's card carries its `code`; a human's never
does, their link being theirs to share.

`GET /api/watch/link?w=` (or `?f=`), behind a session and for humans only,
so codes are not looked up by anyone without a sailor: a sailor's link
answers `{"name", "machine"}` to watch by name over the game connection as
before, or `404 {"error", "name", "machine"}` with `cannot` (a human,
whatever the reason), `not-at-sea` or `own`; a fleet's answers its
rows as the list's, liveliest first and possibly none, never naming whose
they are; a code no account has is `404 no-link`. The boats kept 2 s are
read again before a link is refused, so a boat that has just set sail is
found. `GET /api/watch?fleet=<code>` keeps only that fleet's machine
sailors: the list's "This fleet", first and chosen, on a page opened by a
fleet's link.

**Links into the list**, as the website gives them, name no one:
`/?watch` opens Watch a sailor in place of the player's own panel (with
machine sailors or without), and `/?watch=pick` does what Pick one for
me does, once the list's first page of everyone at sea is read; with
fewer than two to watch it leaves the list as it is. Anything else after
`watch=` is no link. A visitor with no session is told "Make a sailor,
and you will be watching." first; the link is forgotten once seen, so a
reload just sails (`listFromQuery`, `listLink` in `watchwords.ts`).

On the phone (`ui/sharelink.tsx`) no link is shared from the start
screen: at sea, the menu's **Invite friends** page (`ui/invite.tsx`)
shares what is on the screen. In the player's own boat, "Share a link to
watch me" under "Watch me sail", with the spectators switch, "Share with
a picture" and "Your link shows your boat only on voyages you let others
watch." while the switch is off; watching a machine sailor of their own,
"Watch ‹machine› sail", its link to watch with Share and Copy. The account
page shares each machine sailor's link and the fleet's. Each goes through
`navigator.share` with the link at the end of its text, or is copied
("Copied"); "Make a new link" asks first. A visitor opening a link with no
session is told "Make a sailor, and you will be watching." on the start
screen and goes from the recovery code straight on; refused, they land on
their own Set sail with why at its head and, for a sailor's link,
☆ Follow, which asks after the sailors followed while the panel is shown
and says when the sailor can be watched. The link stays in the address
until the player sails or watches another, so a reload tries it again.

**Share with a picture** (`client/src/ui/snapshot.ts`, loaded on the tap):
at sea from the menu, and watching a machine sailor from the bar's Share,
the stage copies the next frame drawn into a 2D canvas in the same task as
the draw (`Stage.capture`): a copy a task later is black on both back
ends, the canvas cleared once shown. It is cut to 16:9 from the middle
(upright, the full width and the middle band), drawn at 1200 × 675 with a
strip naming the game and "Watch *Name* sail", and made a JPEG under 1 MB;
then `navigator.share({files, text})` where `canShare` allows, otherwise
saved as a download with the link copied ("Picture saved, link copied").
Nothing is sent to the server. `e2e/picture.spec.ts` checks it on both
back ends, upright and sideways (`keel.picture(name)`).

**The card** a link shows where it is posted: static Open Graph and
Twitter tags in `client/index.html`, the same for every address, with the
512 px icon at `play.keelovertheedge.com`. No `og:url`: one address for all
would send a site's card to the front page without the code. The server
writes nothing into the page.

**The world page** shows how many watch and wait, against the limit, each
boat's spectators, and on the Accounts card whose boat an account watches.
The game dashboard has a Spectators row: `keel_edge_spectators{state}`,
`keel_edge_spectator_limit`, `keel_edge_watch_total{result}`,
`keel_edge_watchers` (spectators of each boat watched, sampled once a
second).

**Crowds.** `go run ./tools/loadbot -watchers 200 -watch "Iron Mary" -for
2m -url https://macbook.local` has 200 headless spectators watch one boat
(the Go client's `Spectator`), reporting as the sailing bots do;
`BenchmarkEncodeSpectators` encodes 100 and 1,000 spectators of one boat.

### Sailing together

A skipper shares a **link** ("Sail with me" on the menu's Invite friends
page, under the link to watch: Get a link, then share, copy, a new link,
links off, closed to knocks); whoever opens it, signed in or after
making a sailor, **knocks** on the game connection, and the skipper lets
each arrival aboard, every time. Aboard, one person **holds the boat's
controls**, all of them: the skipper unless they hand them on.

**The rules** (`internal/aboard`): a month and a year of birth (`Born`, kept
on the account as year × 100 + month) and the band worked out from it at
each entry (`BandOf`: under 13, 13 to 17, 18 and over, a year older on the
first of the month); the owner's switches in memory (`Switches`: links,
boarding, the link's lifetime); links' tokens (16 random bytes, base64url,
22 characters; only the SHA-256 kept, `TokenHash` refusing anything that
cannot be one before the database is asked); `Live`, a link's validity
under the lifetime in force; and `Refuser`, who keeps whom off their boats
without saying why, which nothing fills yet (`NoBlocks`). A knock needs the
age question answered, 13 or over, and the Rules of the sea accepted.

**Knocks** (`internal/edge/deck.go`, in memory, lost harmlessly at a
restart): `Command.knock{token}` is rate-limited (10 an hour an account),
looked up (`Config.Link`, `Config.Knocker`, at most 2 s, on the reader),
then refused or shown to the skipper as a `KnockCard`, with the knocker
told how it stands (`Knocking`). Refusals: the link ended, expired or links
off (`ended`); the own link; the boat not in the water, a machine sailor's
(no person's knock: see [Machine sailors together](#machine-sailors-together)),
boarding off, the boat closed to knocks, someone put ashore from it this
voyage, or a refusal of the `Refuser`, all `closed`; no room (capacity
counts the skipper), or the crews across the world at `KEEL_CREW_LIMIT`
(1,000); five already waiting (`busy`); the same boat within 10 minutes of
"not now" (`often`). A knock lapses after 2 minutes; a second knock
withdraws the first; a knocker's connection ending withdraws theirs; the
skipper is shown the knocks waiting again at each Welcome. Only the
skipper answers (`Command.answer`), never whoever holds the controls.

**Aboard** (`internal/sim/crew.go`): let aboard, the edge sends
`bus.Board`; the simulation takes the knocker's own boat out of the water
in the same tick (a `Leave` with the result `Gone`), gives up any place it
held in the queue, and adds them to the frame's `Crew` at the lowest free
seat (the skipper's is 0). Crew have no boat and hold no place against the
boat limit. Who is aboard and who holds the controls (`Holder`, the zero
account for the skipper) are world state, in the snapshot (version 17),
the digest and the input log (format 16), so a restart keeps everyone
aboard: each comes back within the grace a boat has. A crew member's
connection is welcomed with `Welcome.aboard` and encoded as a spectator's
is, the boat its eye, with a margin; `Crew` tells those aboard, and the
boat's spectators without names, who is aboard and who holds the controls,
as that changes (the frame's `Deck` counts the changes). Other connections
see one sailor on each boat: whoever holds its controls (`Frame.HelmLook`).

**The controls** pass whole, never in part. `Command.hand{to}` (a seat),
from whoever holds them, offers them for 15 s (`Handed`); only the
receiver's `Command.take` moves them; the skipper's `take` takes them back
at once from anyone, offered or not; `Command.giveBack` gives them back. In
the simulation each change of hands (`bus.SetHolder`) moves the slot's
generation on and stamps the controls in force with it, written back to the
slot: a word the former holder's connection wrote, or is still to write,
carries the old generation and is never applied, however late, and the new
holder starts from the controls in force, so the boat does not jump and an
autopilot engaged steers on. Each encoder reads every frame who holds each
boat its connections sail or are aboard, and lets a connection steer, with
that frame's generation, only while it holds them; the snapshot's flag
`Elsewhere` (bit 6) tells a connection that does not, and the page then
draws the boat from the snapshots as when watching, and predicts it again
from the controls in force when it holds them. A holder whose connection
ends gives the controls back the same tick; a skipper whose connection ends
leaves the boat its grace, the holder sailing on. A swap of boat in port
gives them back too, and puts ashore whoever the new boat has no room for.

**Ashore**: `Command.ashore{who}`, 0 for oneself, a seat from the skipper
(the only one who puts anyone ashore; there are no votes). The simulation
puts the person's own boat in the water at the port nearest where they
were (`portPlace`: the first place from the middle of the nearest port's
harbour outward where a new boat fits, on rings 10 m apart, at bearings
written out so that no trigonometry runs), ahead of anyone waiting, or at
the head of the queue at the limit; a boat leaving the water puts everyone
aboard ashore the same way (an `Ashore` of why 3, which the tick makes
itself). The connection is told why (`Ashore`), then welcomed to its boat.

**The page**: the age question as a sailor is made, and once for an older
account; the link's landing at `/?s=<token>` (`client/src/account/comeaboard.tsx`);
the Rules of the sea and the safety pages (`rules.html`, `safety.html`);
the deck's panels (`client/src/ui/deck.tsx`, `sailwithme.tsx`, their words in
`deckwords.ts`); `Online`'s `aboard`, `crew`, `knocks`, `knocking`,
`handed` and `holding`. `?sandbox&test` and `keel.deckScene(name)` show
each panel with a scene of its own, for the layout's tests and pictures.

**Metrics**: `keel_edge_knocks_total{result}`, `keel_edge_deck_total{what}`
(arrivals, the controls offered, taken, taken back and given back, and
going ashore by why) and `keel_edge_aboard`.

**Testing it**: `internal/sim/crew_test.go` (boarding, room, the
controls changing hands and the former holder's words dropped, ashore, the
grace, the snapshot); `internal/edge/edgetest/aboard_test.go` (two and
three sailors on the in-memory network: a knock, let aboard, handed,
taken, taken back, given back, ashore; knocks lapsing, the sixth refused,
not now, an ended link, closed to knocks, the age question first, a
machine sailor's boat; the holder's connection ending, a crew member who
was not handed the controls taking nothing, the skipper's boat leaving);
`BenchmarkEncodeCrew` (forty aboard one boat, encoded as spectators are).
The load bot sails crews:

```sh
go run ./tools/loadbot -n 40 -crews 5 -for 5m -url https://macbook.local
```

sails 40 players in groups of five: each group's first makes a link, the
others knock with it and are let aboard, and the skipper hands the controls
round and takes them back, reporting the knocks, arrivals and hand-overs.

### Chat aboard

Everyone aboard one boat can chat: text, one line of at most 200
characters, never markup, links or images. **Nothing anyone says is
stored**: a line lives in keel's memory for half an hour, for reports, and
is gone after that or at a restart. The one exception is a report, which
copies what the memory still holds.

**The rule** (`aboard.Rules.Delivered`, `internal/aboard/chat.go`), asked
for every line and every receiver: chat on for everyone and in both their
countries (the owner's switches; the country is Cloudflare's
`Cf-Ipcountry` header); both players' own chat on (`account.chat`, NULL for
the band's default: on for an adult, off for 13 to 17 until they turn it
on, nobody else); the sender not muted from chat by the owner, rested by
reports or resting after refusals, and the Rules of the sea accepted;
neither blocking the other, nor the receiver muting the sender; and the
two aboard the same boat, or shipmates with shipmates' messages on. A
machine sailor's line reaches no human aboard but its owner and the
boat's skipper's human. What machine sailors say is public: while
everyone aboard is a machine sailor, anyone watching the boat reads its
chat and says nothing (`Together.Watches`: a machine sailor's lines only,
never a person's), unless the owner has spectators' reading off. With a person aboard, a boat's chat is its company's
alone, and no spectator reads a word of it, an owner watching their own
machine sailor included (`aboard.SpectatorReads`, the one place that
decides it). A block between a spectator and a machine sailor's owner
hides none of the machine sailor's lines, as it ends no watch of a
machine sailor; the spectator's own mute or block of the machine sailor
does. Mutes and blocks are held
in memory (`aboard.Ties`, loaded as keel starts, changed after the
database), which is also the knocks' `Refuser`: a block refuses knocks both
ways, a human's watch (`watch.Boat.Blocked`, and the watch list leaves the
human out), never anyone's watch of a machine sailor, and a skipper's block
puts the person ashore.

**The filter** (`moderation.CheckChat`, `internal/moderation/chat.go`,
`contact.go`, `fold.go`): the line cleaned (NFKC; controls, bidirectional
and invisible characters out; one line), then matched on folded forms (the
look-alike skeleton, digits and symbols read as letters, repeats and
spaced-out letters joined). A link or bare domain (`mvdan.cc/xurls`, and
"x dot com" spelled out, against `lists/tlds.txt`), an email, seven digits
or more however spaced or spelled, a handle (`@name`, `#name`, `name#1234`)
or another app's name with a contact cue (`lists/apps.txt`) is refused as a
contact: its sender is told "Links and contact details can't be sent
aboard". A listed word is refused silently: the line comes back to its
sender as said and reaches nobody. `lists/innocent-chat.txt` holds sailors'
talk that must pass ("the poop deck", "seamen"). Phone numbers' examples
from `nyaruka/phonenumbers` for every region are tested to be refused; the
module is a test's only, not linked into keel. The first call builds the
matchers (about 10 ms).

**The hub** (`internal/chat`, one each world, `cmd/keel/world.go`): each
door joins its speakers (the game connection a person, the agents' door a
machine sailor) and registers an `Out`; `Hub.Say` finds the sender's boat
in the latest frame (nobody else aboard: "nobody"), takes the line from
the sender's budget (`Limiter`: a line every 2 s, bursts of 5, 30 a
minute; 5 refusals in 10 minutes rest the sender's chat for 10), asks the
filter, keeps it in the rings and hands it to every door with the accounts
the rule lets it reach. A line said while everyone aboard is a machine
sailor, in that frame, is marked `Line.Public`: the edge's door hands it
to every connection watching the boat (`boatWatchers`, kept by the
encoders as watches begin, follow and end) that the rule lets it reach,
encoded once for all of them. No other line, and no message between
shipmates, reaches a spectator, and a spectator's `Say` is refused at the
door, whatever its client sends. A spectator reads the lines said from
the moment they watch: the rings' earlier lines are not sent on arrival.
Delivering a line to 1,000 spectators takes about 116 µs on an M5
(`BenchmarkDeliverPublic`), on the sender's goroutine, not the tick's.
**The rings** (`Rings`): each boat's lines for 30
minutes, 200 a boat, one sender's 200 lines or 64 KiB across every boat
(their own oldest go first), 64 MiB in all (the oldest anywhere go first),
each line counted at its allocation (`Cost`). A boat's lines outlive its
voyage by the same half hour.

**On the wire**: `Command.say{text, id}`; `Command.mute`, `block` and
`report`, each naming someone by `Who` (a seat aboard, or a line the
connection was sent, which the edge checks and the hub still holds: no
account ID reaches the client); `Chat` (a line, or its echo to the sender,
refused or said), `ChatState` (on, off, own off, resting, the Rules to
accept: sent with each `Crew` and as it changes), `Tied`, `Reported`;
`Person.muted` and `blocked`. Nothing of a line's text is logged or
counted: `TestChatAboard` greps the edge's log and metrics for it.

**Reports** (`internal/review`): a report from a line or a name copies the
boat's lines the rings hold (the line it was made from marked), who is
aboard and their bands, then follows the boat's chat for 10 minutes more
(`Rings.Follow`; a restart ends the following). Reports from three players
in a day, or one that a child may be at risk, rest the reported human's
chat and knocks until the owner acts (`account.rested_at`, a `rest` in the
record). The owner's page and `keel admin` act on them (see "Reports").
The tables: `mute`, `block`, `report` (no foreign key: a held report
outlives a deletion; a trigger deletes those not held with the reported
account, and blanks a deleted reporter's name), `report_line` (the only
place a line is ever written), `report_note`, `notice_report`,
`statement`. The `sessions` job deletes reports closed six months ago and
not held. `POST /api/notice` takes a notice from anyone (5 an hour an
address) into the same queue; `/report` is its page.

**Metrics**: `keel_chat_lines_total{result}`,
`keel_chat_deliveries_total`, `keel_chat_ring_lines`,
`keel_chat_ring_bytes`, `keel_chat_dropped_total{why}`,
`keel_chat_say_seconds`, `keel_reports_total{reason}`,
`keel_reports_open{which}`, `keel_reports_oldest_seconds`; the Game
dashboard's "Sailing together and chat" row. **Alerts**: `ChildAtRisk`
(critical, while a report that a child may be at risk waits) and
`ReportsWaiting` (the oldest open a day). Alertmanager sends nothing until
it has a receiver (see "Monitoring").

**Testing it**: `internal/aboard/chat_test.go` (the rule for every pair of
bands and switches, blocks, mutes, machines); `internal/chat` (the rings'
limits, the flood at full rate, the limiter); `internal/moderation`'s
evasions, innocent lines and `FuzzCheckChat`; `internal/store/chat_test.go`
(ties, reports, rests, statements, removal and purge from every copy,
holds through a deletion and the sweep, and no line's text in any column
but `report_line`); `internal/edge/edgetest/chat_test.go` (a line heard by
those aboard alone, refusals both ways, a teen opting in, the owner's
switch, a mute, a report's lines before and after, a skipper's block). The
load bot chats:

```sh
go run ./tools/loadbot -n 40 -crews 5 -chat 2 -for 5m -url https://macbook.local
```

each person aboard says two lines a minute, and the report counts the
lines said, echoed, refused and heard.

### Chat aboard, on the page

**The strip** (`client/src/ui/chat.tsx`, loaded with sailing together's
parts, outside the first download) stands under the case with the other
parts of sailing together, while anyone else is aboard the boat sailed or
aboard, and for anyone watching a boat with company where everyone aboard
is a machine sailor, who reads and has no field (`chatShown`,
`chatReadOnly`). Watching, a person coming aboard takes the strip away
and forgets its lines: it begins again empty once they go ashore. Folded it is one row the keys'
height, the newest line; open, the last lines, a note of what came of the
player's last act, and the field (200 characters, one line) with Send.
Open, it fits itself above whatever stands below it (the helm, the
autopilot's head, the plate at the foot, the watch's bar) and above the
keyboard, which it reads from `visualViewport`; held sideways its fold key
stands at the field's end. It is never over the case; open, it may stand
over the boat, which the player chose. Above the controls, where it was
first meant to go, there is no room upright on a small phone: the
autopilot's head fills the space between the hull and the helm.

**The lines** (`ChatLog`, `client/src/ui/chatlog.ts`) are kept in the
page's memory, the newest 50, and forgotten when the boat in view changes;
nothing of chat goes in the browser's storage. An own line shows at once,
waiting, and is matched to its echo by the `Say`'s id: said (or refused for
a listed word, which looks the same to its sender), or refused, taken back
with why in plain words and its text put back in the field; with no echo in
10 s it is lost. A mute or a block hides the person's lines at once, by
name, before the server's `Tied` confirms it; `Person.muted` and `blocked`
keep it as the server has it. `ChatState` says chat is resting (the
owner's switch), off (the player's own: a key turns it on, the age
question first if unanswered, and for a player of 13 to 17 the card,
`client/src/account/chatcard.tsx`), resting for the player, or that the
Rules of the sea come before a first line (the card from sailing together,
the line held until accepted). Every word is in `client/src/ui/chatwords.ts`.

**Mute, block and report**: a long press on another's line (a right-click,
or the menu key, on a computer) opens a sheet. Each row of who is aboard
shows only the controls' keys (Hand over the controls; Take back and Give
them back on one's own row); Put ashore, Mute, Block and Report are behind
its ⋯ key, opened under the row (`splitActions` in `client/src/ui/deck.tsx`),
and the row says "muted" or "blocked". Block asks once; the
report's form offers the reasons, a child at risk first, and a note for the
owner alone; `Reported` answers "Thanks: the owner will look". The account
page has the switch "Chat with other players" and the list of mutes and
blocks (`client/src/account/chataccount.tsx`). A statement of reasons from
the owner, unread, waits under the case as the player comes to sea
(`client/src/ui/statements.tsx`), with its one answer.

**The pages**: the Rules of the sea (`rules.html`) carry chat's rules,
staying safe (`safety.html`) muting, blocking and reporting, and
`privacy.html` what chat keeps and for how long, what the human check and
the count of new sailors keep, and what the game keeps in the browser. The
notice page,
`report.html`, also at `/report` (`internal/api/client.go`), is for anyone,
signed in or not: its form posts to `/api/notice`. The owner's contact
address is a marked placeholder on the safety and privacy pages.

`?sandbox&test` and `keel.deckScene(name)` show each part: `chat` (folded),
`chat-open`, `chat-crew`, `chat-keyboard` (the keyboard over the foot of the
screen), `chat-refused`, `chat-word`, `chat-list`, `chat-sheet`,
`chat-block`, `chat-report`, `chat-teen`, `chat-rules`, `chat-resting`,
`chat-off`, `chat-own-off`, `chat-owner` and `chat-statement`.
`e2e/layout.spec.ts` holds them on every screen, and `e2e/aboard.spec.ts`
says lines between two browsers: one received, a link refused, a word seen
as said by its sender alone, and a mute.

### Machine sailors together

A machine sailor's agent chats aboard as a person does, and its owner may
come aboard its boat as crew. People and machine sailors never mix
aboard, but for one owner with their own machine sailors
(`aboard.MayJoin`, asked by the owner's coming aboard and by every
machine sailor's knock): a boat's company is people only, machine sailors
only (of any owners), or one owner with only their own machine sailors.
So no machine sailor comes aboard a person's boat; an owner comes aboard a
machine sailor's boat only while every machine sailor aboard is theirs;
and with an owner aboard, another owner's machine sailor is refused as
not taking crew, and its knock never shown. With a person aboard, nobody
who is not aboard reads the chat (`aboard.SpectatorReads`).

**Chat for agents** (`internal/agentapi/chat.go`). Each world's `Sea`
carries its chat hub and a `Talker`, the store's: a machine sailor's
speaker has its human's band, chat switch, Rules of the sea and the
owner's mute, so its owner's choices hold for it. A helm at sea joins the
hub as its machine sailor's speaker (`hub.Join`, the store asked once a
world, again a minute after a failure) and leaves it when the helm is
stopped or forgotten. The core registers an `Out` with each world's hub as
it opens: a line that may reach a machine sailor becomes an event in its
helm's ring, its sender's name and its words as player text, with
"human" or "machine", "your owner" and "skipper" in the game's words, and
wakes a wait on `chat` (on by default). The event's tick is the frame's,
or the last report's seq and one, so the next report always tells it.
`say` with `to` aboard (the default) says the line through `hub.Say`,
under chat's filter and limits, after the looks' budget: "Said aboard."
for a line said or refused for a listed word, "Nobody is aboard to hear
you." with nobody else aboard, and the filter's, the limits' or the
owner's switches' refusals in plain words, each a refusal `chat`.
`hail` and `spectators` answer "not yet". Nothing of a line's text is
logged or counted. The report's Aboard line names everyone aboard,
human or machine, the skipper and the seats, and who holds the controls,
whenever anyone else is aboard; the handbook's page `aboard` says all
this to the agent.

**The owner aboard** (`internal/edge/machines.go`). `Command.come_aboard`,
from a connection watching its account's own machine sailor, brings it
aboard that boat as crew without knocking, as a knock let aboard does
(`bus.Board`): told how it stands in `Knocking`, refused as "closed" for a
machine sailor of another's, "not at sea" for one aboard another's boat,
"full" for no room (a Jolly boat carries its skipper alone), and
boarding off, the crews' limit, and the age question and the Rules of the
sea as a knock is. The watch plate shows "Come aboard" while the player
watches their own machine sailor (`client/src/ui/machinewords.ts`).
Aboard, the owner chats with the agent: chat's rule lets a machine
sailor's line reach its own human and the boat's skipper's.

**Aboard each other's boats.** A machine sailor's owner makes its link
(`POST /api/sail/link {"machine"}`, the machine sailor by its ID or its
name; `GET /api/sail/link?machine=`, `POST /api/sail/link/end
{"machine"}`; the store's `MakeMachineSailLink`, its owner's alone),
under links' rules and lifetime: watching it, in Invite friends, under
"Sail with ‹machine›" (`client/src/ui/machinelink.tsx`), where the age
question and the Rules of the sea are asked on their cards first and the
link made once they are answered, and "Call ashore" while it is crew
aboard another's boat. An agent never
makes a link. `GET /api/sail/{token}` for a machine sailor's link says
`machine`, `can` "closed" for the player (or "own" for its owner), and
`send`: each of the player's machine sailors and whether it may be sent
(`Deck.MachineCan`: "ok", "away" for one not in the water, "aboard",
"full", "closed", "not-at-sea"). The link's page offers "Send ‹machine›
aboard" for each: the page watches that machine sailor, and once the
watch begins knocks with `Knock{token, machine}` on the game connection;
the token never passes through an agent.

The edge's `machineKnock` (`internal/edge/machines.go`) asks a person's
knock's rules, and more: the link a machine sailor's, the one sent the
knocker's own and in the water, nothing between the two machine sailors
nor their owners (the `Refuser`), the owner answering the age question
and the Rules for it. The knock's `approver` is the skipper machine
sailor's owner, `LinkFound.Owner`: its `KnockCard` (with `machine`,
`owner`, the arriving machine sailor's owner's sailor name, and
`skipper`, which of theirs it knocks on) goes to their connection
wherever it is, sailing, watching or idle, and again at each Welcome;
with none open, nobody can let it aboard, and it lapses in 2 minutes. The
agent of the skipper machine sailor has no say. Let aboard, the edge asks
`Config.Machines.Board` (the agents' `Core.Board`): the helm sends
`bus.Board` with its own connection, and the simulation takes the
machine sailor's own boat out of the water in the same tick (a `Leave`
with the result `Gone`, which the agents' recorder does not take for a
boat leaving). A person's knock on a machine sailor's boat is refused
"closed", and so is a machine sailor sent to a person's boat; refusals say
`KNOCK_STATE_AWAY` for a machine sailor not in the water.

**Crew.** A helm aboard another's boat (`helm.aboard`) has that boat's
slot and boat; `locate` finds it in the frame's `Crew` first, and a Join
answered `Crewed` keeps it aboard (after keel restarts, too). The report
is of the boat aboard; its Aboard line names the skipper (by the chat
hub's name) and the seats, and says when the agent does not hold the
controls. `steer` and `trim` are refused "You don't hold the controls"
(refusal `controls`) unless the frame's `Holder` is the machine sailor,
or zero on its own boat; orders are written with the frame's `Gen`, which
moves on at each change of hands, so a former holder's word is dropped.
`boat` gained the actions `hand` (with `sailor`, a name aboard) and
`ashore`; `take` with no `boat`, in company, takes the controls offered,
or as the skipper takes them back at once. They reach the edge through
`Sea.Deck` (the edge's `Hand`, `Take`, `PutAshore`), which keeps the
offer, its 15 s and who was put ashore; an offer to a machine sailor is
told to its agent (`Machines.Handed`, an event that always wakes). The
hub tells each helm, from the frame's `Deck` count, who came aboard or
went ashore and who holds the controls (waking `boat`), a machine crew
its boat's capsizes and groundings, and every `Ashore` event as its own
words. `ashore` takes a crew member ashore, its own boat in the water at
the nearest port; a skipper's puts someone ashore for the voyage, never
its owner. A crew helm silent for its silence goes ashore the same way,
then its boat's grace begins; a stopped one goes ashore and its boat
leaves the water.

**The owners.** Watching their machine sailor as skipper, its owner puts
anyone aboard ashore (`Command.ashore{who}`, the menu's "Who's aboard")
and closes it to knocks (`Command.close_knocks`), and ends its link over
HTTP. The crew machine sailor's owner calls it ashore from its row
(`POST /api/sail/ashore {"machine"}`, 409 `ashore` when it is aboard no
boat; `/api/machines` marks it `aboard`). An owner's watch of their own
machine sailor follows it (`encoder.follow`): aboard another's boat, its
eye is that boat, registered there in `boatWatchers`, so the owner reads
that boat's chat read-only and is told the names aboard; ashore, back to
its own boat. Another spectator sees the crew on deck, unnamed, and reads
the chat while everyone aboard is a machine sailor; their watch of a
machine sailor that goes aboard another's boat ends as its boat leaves
the water.

**Testing it**: `internal/agentapi/chat_test.go` (a line with nobody
aboard; the owner aboard, their line waking the agent, wrapped, and the
agent's reaching them; a link refused) and `aboard_test.go` (two agents
hand the controls, only the holder's orders act, the skipper takes them
back at once, a crew member goes ashore; a silent crew goes ashore after
its silence, its boat leaving at the end of its grace) on the sea
harness, whose boat carries five there, with a stand-in `Deck`;
`internal/edge/edgetest/machines_test.go` (the owner comes aboard,
another player may not, a Jolly boat has no room; a machine sailor sent
aboard, never to a person's boat nor a person to a machine sailor's, let
aboard by the skipper's owner, its owner's watch following it and reading
the chat, another spectator reading it too, put ashore from watching and
knocking in vain after; a knock lapsing with the owner away), with
stand-in helms (`Config.Machines`) and chat (`Config.Chat`);
`internal/edge/edgetest/public_test.go` (a spectator who owns none of the
machine sailors reads them, their lines marked; their line refused; a
block between them and an owner hiding nothing, their mute of a machine
sailor hiding its lines; a report from a spectator, about the machine
sailor, its owner's to answer; a shipmates' message reaching no
spectator; the owner aboard, nothing read, and ashore again, only the
lines said after; a boat of people read by no spectator);
`internal/edge`'s `TestDeliverPublic` and `BenchmarkDeliverPublic`;
`internal/store`'s `TestMachineSailLinks`.

### Shipmates

Two people who have sailed aboard one boat together for five minutes or
more, in the last 30 days, may become **shipmates**: one offers (*Be
shipmates*, from the row of who is aboard or from *Recent crew*), the
other accepts. Shipmates see when the other is in the game, knock on the
boat the other skippers without a link (its skipper still answers), and
message each other anywhere in the game while both are in it. Nothing is
kept for a shipmate who is away. Machine sailors are never shipmates.

**Who sailed together** (`internal/shipmates/tally.go`, one each world):
every 15 s the tally reads the latest frame for the people aboard each
boat with company (a machine sailor is never counted) and records each
pair in `sailed_with` (the lesser ID first): `seen_at` as they are first
seen together, `sailed_at` once they have been together five minutes in
one stretch, and both again every half hour; `boat` is the boat, for a
report from *Recent crew*. A stretch is held in memory, and begins again
after a restart or a break. Rows are kept 30 days (the `sessions` job).
`POST /debug/sailed` (`KEEL_DEV_COMMANDS=1`) counts everyone aboard
together now as having sailed five minutes, for a trial.

**The rules** (`internal/shipmates/shipmates.go`, over `aboard.Ties`, which
hold every pair in memory as keel starts): an offer needs `sailed_at`
within 30 days, both players people, fewer than 200 shipmates and 20 offers
waiting (`store.MaxShipmates`, `MaxOffers`), and lapses after 7 days.
**Shipmates only within one age band** (`aboard.MayBeShipmates`: both
adults or both 13 to 17): an offer between the bands, or with a block
between the two, is kept `silent`. It never reaches its receiver and
cannot be accepted, and its sender sees it waiting as any other, so
nothing on any screen says why or says anything of an age; a teen's
shipmates stay when they turn 18. An offer back makes the two shipmates
at once. *Decline* silences an offer the same way. **No longer
shipmates** deletes the `shipmate` row and every offer between the two,
clears `sailed_at`, so an offer again needs sailing together again, and
takes effect at once for both: the other's connection is told only that
its list changed (`Shipmates`, an empty message). Nothing else records
it. A block ends shipmates, from anywhere (`process.tie`). `Ties.Forget`
drops an account's pairs as it is deleted; the rows cascade.

**Messages** (`chat.Hub.SayTo`): `Command.say{text, id, to}`, `to` a
shipmate's account ID, goes through the same rule (`aboard.Rules.Delivered`
with `Together.Shipmates`, so chat's switch and shipmates' messages'
switch both stop it at once), filter, limits and memory as a line aboard,
in the pair's ring (`chat.Pair`). Refused as `away` ("‹name› isn't in the
game; messages aren't kept for later"), and kept nowhere, when the
receiver is not in the game, not a shipmate (or no longer), or appears
offline, unless they wrote to the sender in the last half hour
(`chat.OfflineAnswers`); `resting` with shipmates' messages off. The
receiver's connection is sent `Chat` with `thread` (the sender's ID), seat
0, wherever it is in the game; a message whose two stop being shipmates
before it is handed out is not delivered. A report of a message (`Who.line`
of a thread) copies the pair's ring and follows it for ten minutes, with
the two and their bands; the review page shows it as "messages between
shipmates".

**Knocking without a link**: `Command.knock{shipmate}` knocks on the boat
the shipmate skippers, asking every rule a link's knock asks (the edge's
`knockOn`, `boardable` through `aboard.MayJoin`); a shipmate who appears
offline, is not skippering a boat at sea, or is no shipmate reads as not
at sea. `KnockCard.shipmate` and `Person.shipmate` mark shipmates (★) on
the skipper's card and in who is aboard.

**Sailing to a shipmate** (`internal/edge/course.go`): `Command.courseTo
{sailor}`, a shipmate's account ID as the list names it, or one of the
account's own machine sailors' (checked once by `WatchByID`), asks where
their boat is; an empty one stops it. The encoder answers at its next
frame and then every two seconds (the race picture's rate), from the
frame: `ShipmateAt{sailor, name, east, north}` while it holds, or
`CourseEnded{sailor, why}` once, after which nothing more is sent. For a
shipmate it holds while `aboard.MayFind` does (shipmates, neither
blocking the other, both of one age band by `MayBeShipmates`, so a teen
turned 18 is no longer found by a teen shipmate, and the shipmate not
appearing offline) and they are at sea, in a boat of their own or aboard
another's, not kept unseen by the owner's tools. Being shipmates is the
consent; appearing offline, or ending being shipmates, is the way out,
and either ends it within two seconds. `why` is `ashore` (still in the
game, out of the water), `gone` (out of the game) or `refused` for
everything else, which never says which; a shipmate not to be found when
first asked is always `refused`, so nothing tells whether one who appears
offline is in the game. The shipmate is sent `ShipmateCourse{name}` the
first time each shipmate sails to them on a voyage (by the boat they are
in, `Edge.sailedTo`), never for a machine sailor; its notice switch,
*Shipmates sailing to you*, stops their being told, not their being found. A player's own
machine sailor is found whenever its boat is in the water, and is told
nothing; out of the water it is `gone`. Nothing is sent to a connection
while it watches another's boat (its compass shows no course), and the
ask is the connection's alone: nothing of it is kept, and a new
connection asks again. Counted in `keel_edge_messages_total{direction="out"}`
as `course`.

**What a shipmate's position gives away**: their boat's place, to the
metre, every two seconds, to one shipmate who asked, while both are at
sea and the rule holds; kept nowhere, neither on the server (in the
connection's memory only while it asks) nor on the phone beyond the last
two fixes in memory (the course kept in `localStorage` names the sailor,
never a place). The watch list and its cards still never give a
position: only a shipmate's course, or an owner's to their own machine
sailor, does.

**The routes** (`internal/api/shipmates.go`, people only): `GET
/api/shipmates` is the account's shipmates by name with where each is
(`game`, `sea`, or nothing for one not in the game or appearing offline;
`skipper` while they skipper a boat at sea, from `edge.Presence`), the
offers waiting for its answer, *Recent crew* (aboard together in the last
24 hours, newest first, with `can`, `offered` and `shipmate`), its own
`offline` and the owner's `messages` switch. Nobody else ever sees a
player's shipmates or where they are. `POST /api/shipmates/offer` (`{"id"}`
or `{"seat"}` aboard: `offered`, `made`, `not-yet`, `full`, `offers`,
`already`), `accept` (409 `gone` or `full`), `decline`, `end` (`{"id"}` or
`{"seat"}`), `block` and `report` (`{"id", "reason", "note"}`: a shipmate's
thread, or the boat last sailed on with someone of recent crew), and `POST
/api/me/offline {"on"}`, *Appear offline*.

**Metrics**: `keel_shipmates_total{what}` (`sailed`, `offered`, `made`,
`ended`); messages are counted with chat's lines,
`keel_chat_lines_total{result}` gaining `away` and `resting`.

**On the page** (`client/src/ui/shipmates.tsx`, loaded with sailing
together's parts): the menu's *Shipmates* opens the list: offers first
(*Accept*, ✕), then shipmates with where they are, then *Recent crew*.
Each row shows its one key (*Message*; *Be shipmates* for recent crew)
and keeps the rest behind ⋯ (*Sail to*, *Ask to come aboard*, *Watch*,
*No longer shipmates*, *Block*, *Report*); ending and blocking ask once in the row.
*Appear offline* is at the list's foot and on the account panel. A thread
(`ShipmateThreads`, `client/src/ui/shipmatelog.ts`) keeps each shipmate's
newest 50 messages in the page's memory only, and closes silently when the
name leaves the list. A message that comes while its thread is shut, and
an offer, show a notice under the case. The list is read when the
connection is first welcomed, at each `Shipmates`, and every 20 s while
it or a thread is open (`client/src/ui/shipmatesview.ts`); every word is
in `client/src/ui/shipmatewords.ts`. `?sandbox&test` and
`keel.deckScene(name)` show `shipmates`, `shipmates-more`,
`shipmates-offered`, `shipmates-made`, `shipmates-thread`,
`shipmates-away`, `shipmates-keyboard`, `shipmates-notice`,
`shipmates-offer-notice`, `shipmates-end`, `shipmates-offline`,
`shipmates-empty` and `chat-list-shipmate`; `e2e/layout.spec.ts` holds them
on every screen, and `e2e/shipmates.spec.ts` sails two browsers together.

**Testing it**: `internal/shipmates` (against the test database: no offer
before five minutes in 30 days, an offer across the bands reaching nobody
and looking waiting, two teens, ending it for both and needing to sail
again, a decline, a block, reports from the lists, deletion and the sweep,
and no message's text in any column); `internal/edge/edgetest/shipmates_test.go`
(messages between two boats, a stranger's and an absent shipmate's
refused and kept nowhere, appearing offline, both switches, a report of a
thread, ending it mid-conversation, knocks without a link and the marks,
the tally's five minutes, and no text in the log or metrics);
`internal/edge/edgetest/course_test.go` (a shipmate sailed to, told every
two seconds and told once a voyage across a new connection; refused for
a stranger, across the bands and for someone else's machine sailor; ended,
refused, by appearing offline, no longer being shipmates and a block
either way; `gone` out of the game and `ashore` watching, refused when
asked so; the own machine sailor found and `gone` out of the water);
`internal/api`'s `TestShipmatesRoutes`; `internal/aboard`'s
`TestMayBeShipmates` and `TestMayFind`; `client/src/chart/boatcourse.test.ts`.

## The local cluster

`go run ./tools/dev` is where almost all work happens. Beside it, the game
also runs **the way it will run for good**: one image holding `keel` and its
page, in a k3s cluster, behind Traefik, in front of a CloudNativePG
database, with Flux's controllers installing charts. On a Mac it runs in a
Lima virtual machine with Ubuntu 26.04, with k3s installed and configured
as on the machines that will run the game. Phones on the same Wi-Fi play
it at **`https://<your Mac's name>.local`**, for example
`https://macbook.local`.

### What to install

- **Lima**: `brew install lima`. It runs the VM on Apple's Virtualization
  framework.
- **Docker** with buildx (Docker Desktop has it), to build the image, and
  **kubectl** (Docker Desktop ships one; or `brew install kubectl`).
- Nothing for Flux or cosign: `go run ./tools/release -tools` puts the
  pinned `flux` and `cosign` in `.dev/bin`.

The VM takes 4 CPUs, 8 GiB of memory and up to 60 GiB of disk.

### The commands

```sh
go run ./tools/cluster -up       # make or start the VM, install k3s, apply everything, deploy the game
go run ./tools/cluster -deploy   # build the image from this tree and put it in place
go run ./tools/cluster -deploy -rebuild   # the same, its database recovered from its backups if it is not there
go run ./tools/cluster -monitoring   # apply the monitoring layer alone
go run ./tools/cluster -release 0123456789ab   # take a published release through Flux; prod for production's
go run ./tools/cluster -smoke    # check the game in the cluster
go run ./tools/cluster -status   # the VM, the pods, the build running, the addresses
go run ./tools/cluster -logs     # follow keel's logs
go run ./tools/cluster -phone    # the phone setup page, and the game's QR code
go run ./tools/cluster -schemas  # write infra/schemas from the cluster's own definitions
go run ./tools/cluster -stop     # stop the VM (-up starts it again)
go run ./tools/cluster -delete   # delete the VM and .dev/cluster (asks first)
```

`-up` the first time takes several minutes: Lima downloads Ubuntu's image
(pinned by digest), k3s is installed, Flux's controllers, the cluster's
controllers (CloudNativePG, External Secrets, cert-manager, the Barman
Cloud plugin, the VictoriaMetrics operator; each chart fetched only if its
signature is its project's own, or checked in CI where Flux cannot) and
Traefik's configuration are applied in that order, each waited for; then
the game is deployed, and the monitoring layer after it. Run again, it
changes only what changed.

The local cluster watches itself as production does, in about half the
sizes: `kubectl -n monitoring port-forward svc/grafana-forward 3000:80`,
then `http://localhost:3000` as `admin`, with the password in the Secret
`monitoring/grafana-admin` ([Monitoring](#monitoring)). Its database is
backed up to a bucket of its own when `.dev/backups.env` holds that
bucket's key, as `KEEL_B2_KEY_ID` and `KEEL_B2_KEY` (the owner copies it
there once, from Infisical's `keel-backups`, `/local`); without the file a
deploy says so and leaves the backups out: the database archives nowhere,
and there is no restore test ([Backups](#backups)). `KEEL_DEV_SAILORS=100 go run ./tools/cluster
-deploy` adds scripted sailors.

`-smoke` checks, over HTTPS at the Mac's name and trusting only the local
root: the page and its scripts with their caching, the physics module as
WebAssembly, `/api/version` naming the build just deployed, a sailor made
with a passkey and read back, the game connection, a second player seeing the first's boat,
`/readyz` and `/metrics` through `kubectl port-forward`, and the database
refusing a connection without TLS (`keel migrate` with `sslmode=disable`,
from a pod of its own).

`tools/cluster` keeps its own kubeconfig, `.dev/cluster/kubeconfig`
(context `keel-local`), and never reads or changes `~/.kube/config`:

```sh
export KUBECONFIG=$PWD/.dev/cluster/kubeconfig
kubectl get pods -A
kubectl -n keel port-forward deployment/keel 9090:internal   # probes, metrics, pprof, replay
```

`go run ./tools/dev` keeps working beside the cluster: their ports never
meet, and they share the local root, so a phone that trusts one trusts the
other.

### On a phone

The cluster's certificate comes from the same local root as `tools/dev`'s
([On a phone](#on-a-phone)): a phone set up once needs nothing more. To set
up a new phone, `go run ./tools/cluster -phone` serves the same setup page
on port 5175. The game is at `https://macbook.local` (your Mac's
`LocalHostName`, in System Settings → General → Sharing → Local hostname);
the Mac's Wi-Fi address works too (`https://192.168.…`), with a cookie of
its own, for a phone that cannot resolve `.local` names, but no passkey can
be made or used there ([Passkeys on a phone](#passkeys-on-a-phone)).

Lima forwards Traefik's ports 80 and 443 to every address of the Mac
(IPv6 included), and the Kubernetes API to `127.0.0.1:16443` alone; no other
port of the VM reaches the Mac. Plain HTTP answers with a redirect to HTTPS.
When the Mac sleeps, the VM pauses with it, and the game with it.

### How a build reaches the cluster

`-deploy` names the build after the commit, `0123456789ab`, with
`-dirty-<UTC time>` when the tree has changes, so no two builds share a tag.
It builds the image for `linux/arm64` (`docker buildx build`, the
`Dockerfile` at the root), saves it, and imports it into k3s's containerd in
the VM; no registry is involved, and the Deployment's `imagePullPolicy:
Never` makes a missing image fail rather than be pulled. The node keeps the
newest three of the game's images. Then it renders `clusters/local/apps`
with that image in place of the registry's, never pulled, and the Mac's
name, applies it, and waits for the database and the new pod. If the
cluster was following a release (`-release`, see [Releases](#releases)),
`-deploy` lets go of it first: the working tree is in charge again. A new build is a restart, and a restart is a pause: see
[Restarts and deploys](#restarts-and-deploys).

The image is built from the repository alone: the page (the physics module
with the pinned TinyGo, then `vite build`) on the building machine's
platform, `keel` cross-compiled with `CGO_ENABLED=0` and the build ID set by
`-ldflags "-X main.buildOverride=…"`, on `gcr.io/distroless/static`, every
base pinned by digest. It runs as 65532 with no shell, `KEEL_CLIENT_DIR`
pointing at the page. `.dockerignore` is an allow list: nothing in `.dev/`,
no `node_modules`, no build output.

### The layout of `infra/`

```
infra/
  MANUAL-STEPS.md        what is done by hand, once: the accounts, the machine, the join
  REBUILD.md             the machine rebuilt from nothing, step by step
  production.yaml        production's identifiers, none secret: the machine's and
                         tailnet's names, the workflows' identities, Infisical's IDs,
                         Cloudflare's account and zone, the state's bucket, the
                         backups' buckets
  vendor.yaml            the release manifests kept as published, each pinned by
                         its SHA-256 (tools/vendored)
  keys/cert-manager.pem  cert-manager's public key, which its chart and images
                         are checked against before a release
  tofu/                  what the accounts workflow manages with OpenTofu: the zone,
                         the tunnel, the secrets they make (see Online)
  bootstrap/join.sh      joins a fresh machine to the tailnet, then closes OpenSSH
  tailnet/policy.hujson  who may reach production's machine, and how
  ansible/               the playbook that configures production's machine
                         (see The machine)
  k3s/
    release.yaml         the k3s release every machine installs, and its commit
    config.yaml          k3s's settings on every machine: kubeconfig root's alone,
                         Secrets encrypted with secretbox, protect-kernel-defaults,
                         and the k3s CIS hardening guide's arguments
    psa.yaml             Pod Security (restricted, but kube-system) and EventRateLimit
    audit.yaml           the API server's audit policy
    prod.yaml            production's drop-in: node name, no ServiceLB
    sysctl.conf          the kernel settings k3s checks, and inotify limits
  schemas/               the JSON schemas of the custom resources the manifests
                         use, written by tools/cluster -schemas
  local/
    lima.yaml            the VM: Ubuntu 26.04 by digest, size, port forwarding
    k3s-local.yaml       the local drop-in: node name
  cluster/
    flux-system/         flux install --export, its images pinned by digest
    infrastructure/
      controllers/       the CloudNativePG operator, External Secrets'
                         controller, cert-manager, the Barman Cloud plugin and
                         the VictoriaMetrics operator: each an OCIRepository and
                         a HelmRelease; and, for production alone, Kured and the
                         system-upgrade controller, from their releases' manifests
      configs/           Traefik's HelmChartConfig: the Gateway API, its timeouts;
                         the default service accounts without tokens; the
                         NetworkPolicies of kube-system, default and kube-public
    apps/keel/           the game: Deployment, Service, ConfigMap, Gateway,
                         HTTPRoute, the limits per address, the database's
                         Cluster, the NetworkPolicies; production's sizes. Its
                         backups: the object store, the daily base backup, the
                         archive's generation, the weekly dump. Its scrapes,
                         alerts and fixed addresses
    apps/keel-restore/   the weekly restore test, in a namespace of its own
    apps/archive/        a component: writes the archive's name where it goes
    apps/rebuild/        a component: the database recovered from its backups
    apps/cloudflared/    production's tunnel connectors, their token's
                         ExternalSecret, their NetworkPolicies, scrape and alert
    monitoring/          what watches the game: VictoriaMetrics' stack (the
                         stores, the scraper, vmalert, Alertmanager, Grafana,
                         node-exporter, kube-state-metrics), VictoriaLogs and
                         vlagent, the dashboards, the machine's and cluster's
                         alerts and their tests, the NetworkPolicies
    clusters/local/      the local cluster's entry points: controllers, configs,
                         apps (half the sizes, HTTPS, the redirect, its own
                         bucket), monitoring (half the sizes); and release,
                         what -release applies to follow a release
    clusters/prod/       production's entry points: flux-system (Flux's
                         controllers, and sync.yaml, what they follow),
                         controllers (Kured and the upgrade controller too),
                         configs (Traefik's Service ClusterIP, External
                         Secrets' two stores, the k3s upgrade plan), apps (the
                         players' host, the passwords and the backups' keys
                         from Infisical, cloudflared), monitoring (Grafana's
                         passwords, Kured's scrape)
    clusters/prod-rebuild/   production rebuilt: the same, its database
                         recovered from the backups (infra/REBUILD.md)
```

The bases hold what every cluster shares; each cluster's folder patches
what differs. k3s installs the Gateway API's standard CRDs itself, with its
Traefik. `tools/cluster` writes k3s's files into the VM before installing
k3s and again when they change, restarting k3s. The k3s release is pinned
in `infra/k3s/release.yaml`, by version and by the commit its tag names:
the release's `install.sh` is fetched at that commit and no other, as a
workflow's actions are pinned, and it checks the binaries it downloads
against the release's checksums. To raise k3s's version, change both
lines together (Renovate does). Lima reads `lima.yaml` only when it makes
the VM: after changing it, `-delete` and `-up`. To raise Flux's, run the
command in `flux-system/kustomization.yaml` with the new version
(`.dev/bin/flux`, after its pin in `tools/internal/pinned` is raised),
update the digests beside it to the images the new manifests name (a test
fails until they match), and run `-schemas` on a cluster that has it.

Secrets are never in the repository (a test fails on any). On the local
cluster `tools/cluster` makes the database's passwords (`keel-db-app`, and
the read-only roles' `keel-db-reader` and `keel-db-grafana`) and Grafana's
admin password (`monitoring/grafana-admin`) once, at random, and never
replaces them; `keel-tls`, the certificate, again when its names change;
and, from `.dev/backups.env`, the local bucket's key (`keel/keel-b2`,
`keel-restore/keel-b2-read`). In production, External Secrets makes them
from Infisical (see Online).

The rules the manifests keep, checked by `go test ./tools/internal/manifests`
on every entry point of both clusters, by a release before it publishes
anything, and by `-up`, `-deploy` and `-release` before applying anything:
no Secret; every image pinned by digest, the game's own included (only a
deploy from the working tree names it by a tag, with `imagePullPolicy:
Never`); every `OCIRepository` fetched only if cosign verifies its
signature, keyless, against identities whose issuer and subject patterns
are anchored at both ends, and the release's own only from the release
workflow on `main`; Flux's `Kustomization`s each applying its layer's
folder of the release for its cluster, with `prune` on, `deletionPolicy:
Orphan`, `wait` on and a `dependsOn` naming the layer before it (the first
of production's, which holds the others, waits for Flux's controllers by
name instead); the database, and the namespace it is in, annotated never
to be pruned; each cluster naming its own players' host alone; the game's
Deployment with one replica, `Recreate`, `keel migrate`
as an init container, probes on the internal listener, the restricted
security context and no service account token; `GOMEMLIMIT` between 80% and
95% of the memory limit; no route to the internal listener; every route on
a listener of the `keel` Gateway, an HTTPS listener with a certificate; no
`LoadBalancer` or `NodePort` Service in production, Traefik's included
(the chart's default is `LoadBalancer`, which opens NodePorts on every
address of the node even without ServiceLB); the
database refusing connections without TLS, with no superuser and the
builtin `C.UTF-8` locale; the database's `smartShutdownTimeout` at most
30 s and its clients' TCP keepalives set; and keel's
`terminationGracePeriodSeconds` at least its bell, the final checkpoint's
and the closes' bounds and 10 s more; every namespace enforcing Pod
Security's `restricted` profile, and holding a NetworkPolicy that selects
all its pods for ingress; no `ipBlock` but `0.0.0.0/0` (with exceptions);
in production, every `ExternalSecret` reading the store `infisical`, in a
namespace the store's conditions name, which name exactly those, and no
store or `ExternalSecret` elsewhere; in production, every Secret a
workload or the database names made by an `ExternalSecret` or by
CloudNativePG; every rule of a route to the game's players' listener
passing through one limit per address, `/ws` through the connections one;
and production's Gateway listener and routes naming
`play.keelovertheedge.com` alone.

And, for what watches and keeps the game: only `monitoring-node`, `kured`
and `system-upgrade` enforce `privileged`, each saying why in an
annotation and holding its own workload alone; the database with one
plugin, Barman Cloud's, archiving to `keel-b2` under the live generation's
name (or, in the rebuild form, recovering from it and archiving under the
next), a base backup daily and at once when it is made, and nothing else
archiving; the restore test restoring the archive the database writes,
with its image and `max_connections`; no object store naming a server,
each writing to its cluster's bucket, the restore test's reading what the
live one writes with a key of its own; one instance having no disruption
budget; nothing fetched at deploy time (the stack's download job and its
own dashboards and rules off, no plugin from Grafana's catalog, the one
fetched from its release checked against its SHA-256, no chart value
naming `raw.githubusercontent.com`); a source with no `verify` being one
of the listed ones CI checks against a key; no route, Ingress or grant
into the monitoring namespaces; the k3s upgrade plan naming the pinned
k3s release and its upgrade image, cordoning and never draining, in a
window; and a Service with an address chosen by hand being one of the
five forwards, at its address. Two more hold across a cluster's layers
together: every scrape's port is let in to the scraper by a NetworkPolicy
beside its pods, by number, and outside the monitoring namespaces nothing
else is; and each forward's Service is there once.

Beside the rules, every rendered object is checked against the schema of
its kind with [kubeconform](https://github.com/yannh/kubeconform)
(`go tool kubeconform`, `-strict`): a field the schema does not know, a key
written twice, or a kind with no schema fails. The schemas of Kubernetes'
own kinds come from `yannh/kubernetes-json-schema`, at one commit, for the
version of Kubernetes the k3s pin holds; they are downloaded once into
`.dev/schemas`. Those of custom resources (Flux's, CloudNativePG's, the
Barman Cloud plugin's, VictoriaMetrics', the Gateway API's, Traefik's,
k3s's) are in `infra/schemas/`, written by
`go run ./tools/cluster -schemas` from the definitions in the local
cluster, which runs exactly the versions the manifests are written for
(the upgrade controller's `Plan`, which only production runs, from the
definition the manifests hold); so is `CustomResourceDefinition`'s own,
which the published set lacks.
After raising a chart, Flux or k3s, run `-up` and then `-schemas`, and
commit what changed.

### The game in the cluster

| Part | What |
|------|------|
| `keel` | One replica, replaced rather than rolled (`Recreate`), `terminationGracePeriodSeconds: 30` (it stops within about 11 s: the bell, the final checkpoint, the closes). `keel migrate` runs first, as an init container. Liveness `/livez` every 10 s, readiness `/readyz` every 2 s, both on the internal listener, `0.0.0.0:9090` in the pod; the metrics alone on `0.0.0.0:9091`, for the scraper. Non-root, read-only root, no capabilities, `RuntimeDefault` seccomp. Locally 1 CPU requested and 3 the limit (so `GOMAXPROCS` is 3, as in production), 2 GiB with `GOMEMLIMIT=1800MiB` |
| `keel-db` | CloudNativePG's `Cluster`, one instance, PostgreSQL 18.6 (`minimal` image), the builtin `C.UTF-8` locale. `pg_hba` refuses every connection without TLS; `keel` connects with `sslmode=verify-full` against the operator's CA (`keel-db-ca`, its `ca.crt` alone mounted), the password from `keel-db-app` as `PGPASSWORD`. `smartShutdownTimeout: 10` (not 180 s: keel never disconnects of itself) and server-side TCP keepalives of 10 s, 5 s, 3 probes. Locally 1–2 GiB and 10 GiB of `local-path` storage |
| `keel` Gateway | In the game's namespace, class `traefik`: `http` on Traefik's `web` entry point and, locally, `https` on `websecure` with `keel-tls`, which is also Traefik's default certificate for clients that name no host. The `play` route sends everything to keel's game listener; locally, plain HTTP is redirected |
| Traefik | k3s's own, with the Gateway API on, Ingress off, and its entry points' timeouts written down: `readTimeout` 60 s (a request must arrive within it; a stalled one is cut), `idleTimeout` 180 s, no `writeTimeout`. A game connection is not cut by them |

Every namespace but `kube-system` enforces Pod Security's `restricted`
profile, on both clusters (`infra/k3s/psa.yaml`); a namespace that needs
more says so with a label of its own, and three do: `monitoring-node`
(node-exporter and vlagent read the host), `kured` (it reboots it) and
`system-upgrade` (its jobs replace k3s's binary).

## Releases

Every push to `main` makes a release, by itself. Nothing in it deploys.
`release.yaml` runs the tests (`ci.yaml`, whole), and only if they pass:
(after a pull request labelled `hotfix`, the tests' short form, and the
whole beside the build: [Hotfixes](#hotfixes))

1. **The image.** One `docker buildx build` for `linux/amd64` and
   `linux/arm64`, on a BuildKit pinned by digest, pushed as
   `ghcr.io/daneelvt/keel:<build>`. The `Dockerfile` builds the page and
   compiles `keel` on the runner's own platform, so neither needs
   emulation, and the page is the same in both. cosign signs the image's
   digest, and GitHub attests how it was built (`actions/attest`; the
   attestation is kept beside the image).
2. **A check on each machine.** A runner of each architecture pulls the
   image by that digest and checks it as `ci.yaml` checks its own build:
   for its machine, 65532, no shell, `keel help`, the page.
3. **The manifests.** First `go run ./tools/release -verify-keyed` checks
   the signatures Flux cannot ([Who signed it](#who-signed-it)). Then
   `go run ./tools/release -render` builds every entry
   point of every cluster with the game's image **by its digest**, checks
   the rules and the schemas ([The layout of
   `infra/`](#the-layout-of-infra)), and writes plain YAML. `flux push
   artifact` pushes the folder as
   `ghcr.io/daneelvt/keel-manifests:<build>`, and cosign signs its digest.
   The artifact is annotated, under the signature, with the **gate** the
   build passed (`com.keelovertheedge.gate`: `full`, or `hotfix`) and the
   three versions keel compares with its checkpoint as it starts
   (`com.keelovertheedge.catalog`, `.snapshot`, `.layout`), which
   `go run ./tools/release -annotations <gate>` prints from the very
   constants.

The **build** is the first 12 characters of the commit, as `/api/version`
reports it. The run's summary names the build and both digests.

```
keel-manifests:<build>            signed; made from main@sha1:<commit>
  local/
    controllers/manifests.yaml    the charts (each one's signature checked)
    configs/manifests.yaml        Traefik's HelmChartConfig
    apps/manifests.yaml           keel by digest, the database, the Gateway (macbook.local)
    monitoring/manifests.yaml     the stack, the logs, the dashboards, the alerts
  prod/
    flux-system/manifests.yaml    Flux's controllers, and what they follow
    controllers/manifests.yaml
    configs/manifests.yaml
    apps/manifests.yaml           keel by digest, the database, play.keelovertheedge.com
    monitoring/manifests.yaml
  prod-rebuild/                   production rebuilt: the same five, the database
                                  recovered from its backups (infra/REBUILD.md)
```

The layers are applied in order, each once the one it follows is ready:
Flux itself, the controllers, their configuration, then the game (`apps`)
and what watches it (`monitoring`) side by side, neither waiting for the
other: a dashboard that fails to apply never holds back a deploy of the
game. No release is rendered until `infra/production.yaml` names the
backups' buckets and the project that holds their keys.

Flux applies exactly what was rendered and checked: a folder with no
kustomization of its own is applied as it is.

**A build is released once.** A second run of the same commit stops at
"already released": the `build` job finds the manifests published and
signed, and nothing is built or pushed. The push is reproducible (the same
commit and image give the same artifact), so if a run fails after pushing
the manifests and before signing them, **Re-run failed jobs** pushes the
same artifact and signs it. *Re-run all jobs* would instead fail at
`build`, which says the manifests are published and not signed: nothing
may deploy them until they are.

The first release makes the packages `keel` and `keel-manifests`, and
GitHub makes a new package private. Each is made public once, by hand
([repository-settings.md](repository-settings.md)): Flux, and
`tools/cluster -release`, read them with no credential.

### Who signed it

The signatures are Sigstore's, keyless: no key is kept anywhere. The
release workflow's run proves who it is to Sigstore with GitHub's OIDC
token; Sigstore issues a short-lived certificate naming the workflow's file
and ref, and records the signature in its public log. Whoever verifies
says which signer they accept. Flux accepts one
(`infra/cluster/clusters/prod/flux-system/sync.yaml`): this repository's
`release.yaml` on `main`, matched whole. Not a pull request's run, another
branch, another workflow, or a fork. Each signing job checks its own
signature against that very identity before it ends, and a test holds the
workflow's copy of the patterns to the manifests'.

To check a release by hand, with the pinned cosign and Flux CLI
(`go run ./tools/release -tools` puts them in `.dev/bin`):

```sh
signer=(--certificate-oidc-issuer-regexp '^https://token\.actions\.githubusercontent\.com$'
        --certificate-identity-regexp '^https://github\.com/daneelvt/keel-over-the-edge/\.github/workflows/release\.yaml@refs/heads/main$')
.dev/bin/cosign verify "${signer[@]}" ghcr.io/daneelvt/keel-manifests:0123456789ab
.dev/bin/cosign verify "${signer[@]}" ghcr.io/daneelvt/keel:0123456789ab
gh attestation verify oci://ghcr.io/daneelvt/keel:0123456789ab --repo daneelvt/keel-over-the-edge
mkdir release && .dev/bin/flux pull artifact oci://ghcr.io/daneelvt/keel-manifests:0123456789ab --output release
```

The same checking applies to what the cluster fetches from others. Each
chart is fetched only if its project's release workflow signed it:
CloudNativePG's and the Barman Cloud plugin's, External Secrets',
VictoriaMetrics' three. Flux checks those itself, and a rule fails any
`OCIRepository` that does not verify.

One cannot be checked by Flux: cert-manager signs its chart and images
with a key of its own, in a form Flux's verification does not read. Its
source is pinned by tag and digest with no `verify`, and
`go run ./tools/release -verify-keyed` checks instead, with cosign: the
chart's digest and each image's digest in its values against
cert-manager's public key, kept in `infra/keys/cert-manager.pem`
(cert-manager's documentation, "Verifying signatures"). The cluster
fetches by those digests, so it runs the bytes that were checked. The same
command checks Kured's image, which comes from a release manifest and not
a chart, against its own release workflow, keyless. It runs on every pull
request that touches `infra/` and in the release workflow before anything
is rendered. The rule allows a source without `verify` only when it is in
that list.

Two things come as files, as their projects publish them, and not as
charts: Kured's manifest and the system-upgrade controller's.
`infra/vendor.yaml` records each one's release, address and SHA-256;
`go run ./tools/vendored -check` (in the tests) fails when a file differs
from its record, and `-pull` fetches them again. Grafana's dashboards from
other projects are kept the same way, each pinned to a commit and a
SHA-256 in `infra/cluster/monitoring/dashboards/index.yaml`
(`go run ./tools/dashboards -pull`, `-check`).

### Promoting, and rolling back

Deploying is tagging. Production's Flux follows the tag **`prod`** of
`keel-manifests`, and looks every minute. `promote.yaml` moves it: Actions
→ promote → Run workflow, with the build, or with none for the latest
release: the newest commit of `main` that has one (a commit whose release
is still being made is passed over, and the run's log and summary say
which build it took). The run waits in the
`production` environment for the owner's approval, and then, before it
moves anything (`go run ./tools/release -promote`):

- the `production` environment must require a reviewer: GitHub makes an
  environment a workflow names and the repository lacks, with no
  protection, and a promotion nobody approved is refused;
- the build must be released, and its signature verify as Flux will
  verify it, so `prod` never names what Flux would refuse;
- the commit it was made from must be on `main`;
- it must not be **older** than the build production follows now;
- if it passed only a hotfix's short checks (its gate is `hotfix`), the
  full suite after them, the `after` job of its release run, must have
  passed.

**Rolling back** is promoting an older build with the *rollback* box
ticked, which lifts only the older-build check; the *hotfix* box lifts
only the last. Promotions never run two at once: a second waits for the
first.

While the run waits for approval, its **check** job runs the same checks
and moves nothing (`-promote <build> -check`): its summary, there within a
minute, says what the promote will do. Both summaries open with **whether
the world starts empty**: the three versions in the build's annotations
against production's build's. "This promote starts the world empty" names
what changed; a build released before the versions were recorded reads
"unknown". Rollbacks are told the same. Then the build, commit and digest
before and after. Flux's own controllers, and what they
follow, are the release's first layer, `prod/flux-system`: once a
machine's Flux has been given it, Flux applies it itself from then on, and
so upgrades itself.

Flux applies a release's layers in order, each once the one before is
ready: Flux itself, the controllers, their configuration, the game. It
removes what a release no longer holds, with two exceptions it never
removes: the database and the namespace it is in (an annotation on each).
Deleting one of Flux's `Kustomization` objects deletes nothing it applied
(`deletionPolicy: Orphan`). Removing the database takes a person.

### Hotfixes

A fault in production: **stop the harm first**, then fix it.

1. **Roll back**, when the last promote brought the fault and going back
   is safe: the promote's check says "The world carries on" (a rollback
   across a reset starts the world empty), and it is one build back (a
   migration is undone safely one release back, not two). About five
   minutes with the approval, Flux's minute and the deploy's pause:

   ```sh
   # the build: the Before row of the last promote's summary
   gh workflow run promote.yaml -f build=0123456789ab -f rollback=true
   ```

   Then fix it the ordinary way.
2. **Switch it off**, when one of the owner's switches covers it: chat,
   shipmates' messages or spectators' chat, the links to come aboard,
   boarding, the human check (the world page's Accounts tab, or `keel
   admin`; see [Links to come aboard](#links-to-come-aboard)). Then fix it
   the ordinary way.
3. **A hotfix**, when production is harmed now, a rollback cannot help or
   would start the world empty, and the fix is small. About half an hour
   from the pull request to production, with no other runs queued.

A hotfix takes the same route as every change: a pull request whose
required checks pass, `main`, the release, the promote. Its checks run in
a shorter form: the label **`hotfix`** on a pull request from this
repository (only the maintainer can label one) makes `ci` and `pr-render`
run

- the Go tests short and without the race detector, every package on
  amd64 over three jobs, and on arm64 the physics' golden files and the
  simulation's committed replay, which hold the two machines together;
- the smoke test beside them, the client, the image, and the built page;
- every other check as ever: lint, CodeQL, zizmor, the secrets, the
  licences, the catalog, the dependencies, infra, physics.

What it leaves out (the race detector, the full lengths, the build for
fused multiply-add, the tick's timing, the fuzzing) runs in the release
beside the build, as its `after` job, on the very commit. The page's, the
scene's and WebKit's browser tests run that night in `render-nightly`. A
`ci` that skipped a short-form job whose files changed fails: a short form
never passes by running nothing.

The steps:

```sh
git fetch && git worktree add -b fix-the-fault ../keel-hotfix origin/main
cd ../keel-hotfix
# the smallest change, and a test that fails without it; no catalog,
# snapshot or migration change unless that is the fix
git commit -am "Fix the fault"
git push -u origin HEAD
gh pr create --label hotfix --fill
```

Labelling cancels every other pull request's runs, queued or running
(`pr.hotfix`), so the hotfix waits for no runner; theirs run again on
their next push. The nights on `main` are not cancelled: at 04:17 UTC
`render-nightly` holds about a dozen runners, and
`gh run cancel $(gh run list --workflow render-nightly.yaml --status in_progress --json databaseId --jq '.[0].databaseId')`
frees them. Labelling a pull request already open runs its checks again in
the short form. Removing the label sends it back to the full checks on its
next run.

Merge nothing else meanwhile: a strict merge would ask the hotfix to be
brought up to date and checked again. Once merged, `release.yaml` finds
the pull request and its label (the `gate` job), checks the short form
again, and builds; its summary says **gate: hotfix**. Then:

```sh
gh workflow run promote.yaml -f build=0123456789ab -f hotfix=true
```

The promote refuses a hotfix's build without the box until `after` has
passed; with it, it promotes at once, and its summary gives `after`'s
state. Watch the game's dashboard, and `after`:

```sh
gh run watch $(gh run list --workflow release.yaml --commit <commit> --json databaseId --jq '.[0].databaseId')
```

**Afterwards.** If `after` fails, an ordinary pull request mends it; what
is promoted stays. The hotfix's pull request says what broke and when, and
how long each step took.

### Connecting an AI on the local cluster

The MCP address here is `https://<name>.local/mcp`, on the play host. The
apps that run on the Mac can sign in to it; those that run in their makers'
clouds (claude.ai, ChatGPT, the Gemini app) cannot reach a `.local` name,
and are tried in production. Each app must trust the local root that
signs the cluster's certificate (`go tool mkcert -CAROOT`):

```sh
# Claude Code (Node): trust the local root, add the address, then /mcp in Claude Code to sign in
NODE_EXTRA_CA_CERTS="$(go tool mkcert -CAROOT)/rootCA.pem" claude
claude mcp add --transport http keel-local https://macbook.local/mcp

# The MCP Inspector, in the browser (Chrome trusts the root through the keychain)
NODE_EXTRA_CA_CERTS="$(go tool mkcert -CAROOT)/rootCA.pem" npx @modelcontextprotocol/inspector
```

The approval page opens in the Mac's browser, at the cluster's name, and
asks for a passkey made there: make the sailor in that browser first. To
see an approval end, set the grant lifetime to a minute on the world page:
the app's next call is refused, with the words in its `WWW-Authenticate`.
A connection token from the account page works with anything that sends a
header:

```sh
curl -s https://macbook.local/mcp -H "Authorization: Bearer keelote_ct_…" -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' -H 'Mcp-Protocol-Version: 2025-06-18' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"handbook","arguments":{}}}'
```

To see one sail: give Claude Code the game's tools without asking and one
line, while you sail beside it on the phone, its sail marked with the cog:

```sh
NODE_EXTRA_CA_CERTS="$(go tool mkcert -CAROOT)/rootCA.pem" \
  claude -p "Sail to the nearest charted island, then come back and sail beside me." --allowedTools "mcp__keel-local__*"
```

or with no model, from a connection token, the helmsman:

```sh
# Go trusts the local root through the keychain; the place is any the chart names
KEEL_TOKEN=keelote_ct_… go run ./tools/helmsman -url https://macbook.local/mcp -place "Table Head Light"
```

### A release on the local cluster

The local cluster stays your own, deployed from the working tree. But a
published release can be taken through Flux on it exactly as production
will take one:

```sh
go run ./tools/cluster -release 0123456789ab   # a build
go run ./tools/cluster -release prod           # what production follows
```

It applies `clusters/local/release`: the release's source at that tag,
with production's signature check, and Flux's layers `controllers` →
`configs` → `apps` on the artifact's `local/` folders. It waits for Flux
to verify and fetch the source, then for each layer to be ready, then runs
`-smoke`, which checks `/api/version` names that build. A source Flux
refuses stops it at once, with what Flux said. The times it prints are
from the moment the release was applied.

The artifact is rendered for a Mac named `macbook` (`clusters/local/apps`
names `https://macbook.local`); on another Mac `-release` stops and says
so, since nothing puts the Mac's own name in, as `-deploy` does. When the
working tree is another commit than the release, `-smoke` checks only what
every build shares (the page, the build, the database's TLS): the sailor
and the game connection are this tree's protocol.

`go run ./tools/cluster -deploy` goes back: it deletes Flux's layers and
their source (which deletes nothing they applied), and applies the working
tree with the image it builds. `-status` says which is in charge.

Two sources Flux must refuse are kept as fixtures, applied by hand and
never by a command: `tools/cluster/testdata/refused-other-signer.yaml`
(the CloudNativePG chart, well signed, but not by the release workflow)
and `refused-unsigned.yaml` (an artifact nobody signed, in a package of its
own, `keel-manifests-check`). Each file says how to apply it and what it
must show: `SourceVerified` False, `VerificationError`, no artifact. The
unsigned artifact is pushed once, by hand, with a token that may write
packages, and its package then made public:

```sh
gh auth refresh --scopes write:packages
gh auth token | docker login ghcr.io --username daneelvt --password-stdin
mkdir unsigned && echo 'apiVersion: v1
kind: ConfigMap
metadata:
  name: unsigned
  namespace: default' > unsigned/configmap.yaml
.dev/bin/flux push artifact oci://ghcr.io/daneelvt/keel-manifests-check:unsigned \
  --path unsigned --source https://github.com/daneelvt/keel-over-the-edge --revision "main@sha1:$(git rev-parse HEAD)"
```

### What keeps the pins current

Renovate (`renovate.json`) updates, each with its digest or commit: the
actions in the workflows; the `Dockerfile`'s images and the CI service's
PostgreSQL; the CloudNativePG chart (tag and digest) together with the
operator's image; Flux's manifests, its controllers' images and its CLI,
as one update; External Secrets' chart (tag and digest) with its image;
cert-manager's chart with its images; the Barman Cloud plugin's chart and
images, with CloudNativePG's; VictoriaMetrics' operator, stack and every
image they run (the stores, the scraper, vmalert, Alertmanager, Grafana
and its sidecar, node-exporter, kube-state-metrics, VictoriaLogs and
vlagent), as one update; rclone's and the upgrade controller's `kubectl`
image; Kured, the system-upgrade controller and `vmalert-tool`, each
waiting for a tick on the dashboard; cloudflared's image; OpenTofu's
providers, at exact versions from
OpenTofu's registry, with the lock file's hashes; k3s's version and commit
(a new minor version waits for a tick on the dashboard), together with
the upgrade plan's version and its image, which a test keeps the same;
cosign, TinyGo,
kube-bench and OpenTofu; BuildKit; Ansible
and ansible-lint, with `pip-compile` and every file's hash
(`infra/ansible/*requirements.txt`); kubeconform and every Go module. An
image in a chart's values, a custom resource or a ConfigMap is found by
the comment above it (`# renovate: image=<name>`), and a test fails when a
pinned image has none. A
test fails if one of its patterns stops finding its pin. Raised by hand:
the vendored manifests' files and the dashboards from other projects
(`tools/vendored`, `tools/dashboards`, after Renovate raises the image
beside them); Grafana's logs plugin (its address and SHA-256 in the
stack's values); cert-manager's key, if the project ever replaces it;
the commit of the Kubernetes schemas (`tools/internal/manifests`), Lima's
Ubuntu image, Tailscale's client for the runners (`go run
./tools/machine -pin <version>`, from Tailscale's own site, which Renovate
does not read), and OpenTofu's `required_version` in `infra/tofu`, raised
with a new minor version of OpenTofu.

## The machine

Production runs on one rented VM, `keel-prod-1`: Ubuntu 26.04, k3s, and
Flux following the release the `prod` tag names. It has no open port. The
owner and the workflows reach it over the tailnet, with Tailscale SSH, as
root; nothing else reaches it at all.

What is made by hand, once (the accounts, the VM, the join), is in
[infra/MANUAL-STEPS.md](../infra/MANUAL-STEPS.md). Everything after it is a
commit and a workflow run, which the owner approves.

### The workflows

**`machine`** (Actions → machine → Run workflow) runs the playbook in
`infra/ansible` on the machine. Its job:

1. Joins the tailnet as a short-lived node tagged `tag:ci-prod`: Tailscale
   accepts the job's own OIDC token, as the identity
   `infra/production.yaml` names, from `machine.yaml` on `main` in the
   `production` environment, and no other job. The node is ephemeral: it
   leaves the tailnet when the job ends (`-leave`, whatever happened). The
   tailnet's own record of the machine's SSH host keys becomes the job's
   `known_hosts`, so SSH checks the machine's key strictly.
2. Signs in to Infisical the same way, and reads the cluster's credential
   from `keel-ops`, `prod`, `/machine`. It is masked in the log first, and
   reaches the playbook in its environment alone.
3. Reads the release `prod` names, checks its signature as Flux will, and
   pulls it by digest: the playbook bootstraps Flux from exactly those
   bytes.
4. Runs the playbook over Tailscale SSH, and writes its recap, what
   changed and each role's time to the run's summary.

Its `mode`:

| Mode | What |
|------|------|
| `check` | What `apply` would change (`--check --diff`); changes nothing. Read its summary: every task listed under "Would change" is drift, or a change waiting in the repository |
| `apply` | Changes the machine, then `verify.yaml` checks it from outside the roles. With **reboot** ticked, it reboots when a change needs it (a new kernel, the kernel's command line, a module in use, the audit rules, which are locked until a boot); otherwise the summary says a reboot is due |
| `apply` with **rebuild** | For a machine reinstalled from nothing: the same, with Flux bootstrapped on the release's rebuild form, whose database is recovered from the backups ([infra/REBUILD.md](../infra/REBUILD.md)) |
| `audit` | Lynis, copied to a folder of its own on the machine, run, and removed; changes nothing. Its hardening index, warnings and suggestions in the summary. It fails on a warning that `infra/ansible/lynis-accepted.txt` does not list with its reason |

There is no schedule: every run logs in as root, so every run waits for
the owner's approval. A second `apply` changes nothing, and that is
checked on every pull request.

Before the playbook, a run reads what Flux follows on the machine and the
name the database archives its WAL under (`infra/ansible/state.yaml`,
which changes nothing), and refuses to move Flux between the release's two
forms when that would point a database at another's archive: **rebuild**
on a machine whose database is not the one a rebuild made; and, after a
rebuild, a run without it until the release production follows has the
rebuilt database's archive as its live one. Its log says what it read
(`flux follows […]; the database archives as […]`), and with **rebuild**
the summary says what is recovered and what it will archive as.

**`tailnet`** writes `infra/tailnet/policy.hujson` to Tailscale when it
changes on `main`, or when run by hand, after approval. It signs in as the
other identity, which only `tailnet.yaml` may use and which can write the
policy and nothing else. Tailscale validates the policy and runs its
`tests` first, and refuses one that fails them; the write names the
policy's ETag, so two runs never overwrite each other. The summary shows
what was live and what replaced it: a change made in the admin page shows
there, and is gone.

The policy: two tags, each owned by `autogroup:admin` (the owner; no
person's login is in the file). `tag:ci-prod` reaches `tag:keel-prod` on
TCP 22 alone, and logs in there as root; the owner's devices reach it on
22 too, and log in as root after a fresh sign-in every 12 hours
(`check`). The machine serves four pages over HTTPS at its own name, each
on a port of its own (3000, 8428, 9428 and 9090), which the owner's
devices reach and `tag:ci-prod` does not. The machine also advertises four routes, approved for it
alone: the fixed addresses of Grafana, VictoriaMetrics' and VictoriaLogs'
pages in the cluster, and of keel's internal listener, where the owner's
world page is (each a /32; see [Opening it](#opening-it)). The owner's
devices reach each on its one port, and `tag:ci-prod` none of them, nor
the database's, which has no route. Nothing else: no rule for `*`. `go run ./tools/tailnet -check`
keeps that shape, offline, the served ports, the routes and their grants the same as
`tools/internal/manifests`' `Forwards`.

### The playbook

```
infra/ansible/
  ansible.cfg                   root, pipelining, strict host keys, the junit callback for the times
  inventory/production.yaml     keel-prod-1, reached at its tailnet address
  inventory/runner.yaml         the same, on a workflow's own runner (pr.machine)
  requirements.txt              ansible-core, every file hashed (pip-compile)
  lint-requirements.txt         ansible-lint, likewise
  site.yaml                     the roles, in order; AIDE's record; the reboot
  verify.yaml                   checks the machine is as site.yaml leaves it
  state.yaml                    reads what Flux follows and what the database archives as
  audit.yaml                    Lynis, run in a folder of its own and removed
  lynis-accepted.txt            the Lynis warnings accepted, each with its reason
  roles/
    base/                       host name; packages up to date; the image's extras
                                purged; UTC; the journal; names resolved through
                                systemd-resolved; k3s's kernel settings; no swap
    hardening/                  the CIS benchmark, below
    access/                     Tailscale from its own repository; the
                                owner's pages served over HTTPS, and
                                their routes; OpenSSH gone
    firewall/                   the table hostfw, and its unit
    updates/                    security updates every day, Tailscale's too; no reboot
    observe/                    the journal uploaded to the cluster's logs; the
                                machine's facts written for node-exporter
    k3s/                        k3s at the pin, with infra/k3s's settings
    flux/                       Flux, from the release prod names
    bootstrap_secret/           the cluster's credential for Infisical
```

Ansible's own modules only (`ansible.builtin`), no collection. Every role
runs again and changes nothing; what takes effect only after something
else (GRUB, the kernel's settings, a mount's options) is read and compared,
not remembered, so a run that stopped half-way is finished by the next.

**The firewall** is the table `inet hostfw`, in `/etc/hostfw/hostfw.nft`,
loaded by `hostfw.service` before the network comes up: no packet arrives
unfiltered, even at boot. Its `input` drops everything but loopback,
established connections, the tailnet's interface, the cluster's own pod
and service networks, DHCP's answers, and the ICMP that keeps a network
working. Its `forward` drops any new connection arriving from the public
interface, so no NodePort or host port is reachable whatever a Service
says, and refuses any connection to a Service's address that would leave
by it: a Service with no ready endpoint, as while a database's primary
restarts, is passed by kube-router's accept before kube-proxy's reject,
and its connections would go out to the internet unanswered for two
minutes rather than be refused. It is written in one transaction that never touches another table:
k3s's and Tailscale's rules are theirs. Ubuntu's `nftables.service` stays
off, as it flushes every table when it starts and stops.

**k3s** is installed from `infra/k3s/release.yaml`'s installer and version
when missing, and upgraded when older, never downgraded. A changed
setting restarts it; running containers survive that. The cluster's
upgrade plan raises it too, in its window ([Reboots and
upgrades](#reboots-and-upgrades)): whichever comes first, the other finds
nothing to do.

**What the machine tells the cluster** (`observe`). `systemd-journal-upload`
sends the journal to VictoriaLogs at its fixed address in the cluster
(`10.43.0.50:9428`), from the machine itself, so the kernel's, k3s's,
Tailscale's, the firewall's and auditd's lines are beside the pods'; it
keeps its place across a restart, and retries while the cluster is down.
And `keel-machine-facts`, every five minutes, writes what no exporter
knows to `/var/lib/node-exporter/textfile/keel_machine.prom`, whole or not
at all, which node-exporter reads: whether a reboot is required and since
when, a kernel newer than the one booted and since when, the security
updates waiting, unattended-upgrades' last run, what AIDE's last check
found, the size of auditd's log, and whether each unit
the machine needs is active (k3s, tailscaled, hostfw, chrony, auditd, the
upload). `sysstat` is purged: node-exporter records what it did.

**Flux** is applied from the release production follows, signed by the
release workflow, never from the working tree: `kubectl diff
--server-side`, and when it differs, `apply --server-side` as the field
manager `kubectl`. Flux takes over those fields when it applies the same
objects, so the playbook and Flux never fight. Running `apply` again
repairs a Flux that broke itself.

**The bootstrap secret** is `external-secrets/infisical-universal-auth`,
with the keys `clientId` and `clientSecret`, piped to `kubectl`: never on
the machine's disk, never in a log. Its namespace is never pruned by Flux.

### The game waits for its database password

Until the `accounts` workflow has written the database's password into
Infisical, production's `apps` layer is applied as released, and waits:
External Secrets reports `keel-db-app`'s key missing and tries again; so
CloudNativePG makes the job that would create the database, whose pod
cannot start without the password, and no instance; `keel`'s pod waits in
`CreateContainerConfigError`, and cloudflared's for its token; Flux
reports the layer's health check failing, and tries again every minute.
Once the Secrets exist, all go on by themselves, and the database is made
with the password kept in Infisical and no other (see Online).

### Looking at the machine

From one of the owner's devices on the tailnet, from any network:

```sh
tailscale ssh root@keel-prod-1
```

Tailscale asks for a fresh sign-in at most every 12 hours. Where UDP is
blocked, Tailscale relays over HTTPS on 443, slower but enough for a
shell; `tailscale ping keel-prod-1` says whether the path is direct.

The Kubernetes API listens on the machine alone. To reach it, forward it
over the same session:

```sh
tailscale ssh root@keel-prod-1 -L 16443:127.0.0.1:6443
# (the machine first: tailscale refuses a flag before it)
# on the machine: k3s kubectl …, or copy /etc/rancher/k3s/k3s.yaml to the
# computer with its server set to https://127.0.0.1:16443
```

Change nothing by hand: `machine check` reports it as drift, and `apply`
undoes it. A change is a commit, and a run.

### Hardening

The machine is hardened to the **CIS Ubuntu Linux 26.04 LTS Benchmark,
Level 1 Server**, and k3s to the **k3s CIS Hardening Guide**. Each control
is taken, by a role, and checked by `verify.yaml` or Lynis; or not taken,
with its reason, below. A few settings beyond CIS that cost nothing are
taken too.

| Area | Taken |
|------|-------|
| Kernel modules | Not loadable: `cramfs`, `freevxfs`, `hfs`, `hfsplus`, `jffs2`, `usb-storage`, `dccp`, `rds`, `sctp`, `tipc` |
| Mounts | `/tmp` in memory, and `/dev/shm`, with `nodev,nosuid,noexec` |
| Boot | `audit=1 audit_backlog_limit=8192 apparmor=1` on the kernel's command line; no memory kept back for crash dumps (`crashkernel=` removed, 512 MB given back); AppArmor on |
| Kernel | ASLR (`randomize_va_space=2`), `ptrace_scope=1`, no core dumps (`suid_dumpable=0`, a hard limit of 0, systemd-coredump storing none). Beyond CIS: `kptr_restrict=2`, `dmesg_restrict=1`, eBPF for root alone and its JIT hardened, `protected_fifos=2`, `protected_regular=2` |
| Network | No redirects sent or taken, no source routing, strict reverse-path filtering, martians logged on the public interface (not through `all` and `default`, which every pod's network copies: a pod hears its own ARP broadcasts back through the bridge's hairpin), SYN cookies, broadcasts and bogus ICMP ignored; IPv6 router advertisements ignored (the machine has no IPv6). Beyond CIS: no multicast DNS or LLMNR |
| Services | About twenty of the image's packages purged (VMware's tools, apport, kdump, snapd, iSCSI, multipath, LVM, mdadm, udisks, thermald, fwupd, rsyslog, ufw, cloud-init …); what Ubuntu's metapackages need is kept with its units masked. No mail server. chrony the only time service, every source authenticated with NTS. cron and at for root alone |
| Access | No SSH server (Tailscale SSH serves SSH); root the only account with a shell, every other locked; `su` for nobody; `sudo` in its own terminal; passwords of 14 characters and 4 classes, yescrypt; 5 failed logins lock an account for 15 minutes, root excepted; `umask 027`; a 15-minute idle shell timeout; banners that name no system |
| Logging | journald on disk, compressed, capped at 1 GB, the only log. auditd with the benchmark's rules (time, identity, network, sudo, logins and sessions, permissions, refused access, mounts, deletions, AppArmor, modules, every set-user-ID program on the disk), locked until the next boot; 10 logs of 50 MB |
| Integrity | AIDE's record of the system, made once the playbook is done, checked every day (`dailyaidecheck.timer`), leaving out what changes by design (k3s's and the kubelet's folders, logs, caches, `/run`, `/tmp`) |
| Files | The account files at the benchmark's modes; world-writable and unowned files reported; root alone with UID 0; no empty password; root's `PATH` absolute |
| k3s | The API server: `NodeRestriction` and `EventRateLimit`, Pod Security's `restricted` enforced for every namespace but `kube-system`, an audit log of every request (metadata, 30 days, 10 files of 100 MB), service account tokens not extended. The controller manager: finished pods removed past 100. The kubelet: idle streams closed after 5 minutes, the guide's six TLS cipher suites, 4096 processes a pod. Its logs folder `0700`, its certificates `0600` on every run. The three default service accounts without a token. Already there: `protect-kernel-defaults`, Secrets encrypted with secretbox |

| Not taken | Why |
|-----------|-----|
| IP forwarding off | k3s routes every pod's traffic through the host |
| `forward` and `output` policies of drop | Pods' traffic crosses `forward`; Flux, images and updates go out through `output`. The firewall drops new connections arriving from outside on `forward`, which is what the policy is for here |
| Separate partitions for `/var`, `/var/tmp`, `/var/log`, `/var/log/audit`, `/home` | Level 2; the image has one root partition, and repartitioning means installing from Ubuntu's ISO, for little gain on a machine with one purpose |
| A bootloader password | The console is behind the provider's panel, and it is the way back if Tailscale fails; a password would only stand between the owner and it |
| Root's password ageing | Root's password is used only at the console, when everything else failed; an expired one would lock the owner out exactly then |
| auditd stopping the machine on a full log | Availability comes first: the log rotates, and a full one is an alert, not a stop |
| `overlay`, `squashfs`, `udf` off | containerd needs `overlay`; the other two are Level 2 |
| SSH server settings | There is no SSH server; who may log in is the tailnet policy's |
| A remote log server | Nothing to send logs to yet; the journal stays on the machine |
| k3s: `AlwaysPullImages` | Every image is pinned by digest, and a restart while the registry is down would stop every pod |
| k3s: NetworkPolicies for `kube-system`, `default`, `kube-public` | They come with the game's own NetworkPolicies |
| k3s: `request-timeout` | The default, 60 s; nothing holds a request open longer |

The audit rules on system calls list only the calls the machine's kernel
has (`ausyscall --dump`), so they load on any architecture.

**Measuring it**: `machine` with `audit` runs Lynis (Ubuntu's own package,
unpacked on the runner and copied over, nothing installed) before and after
a change. Lynis's index is not CIS's score: the gate is "no warning not
accepted with its reason", not a number. `pr.machine` runs Lynis on its
runner, and kube-bench too, as a report: its newest k3s profile is for
Kubernetes 1.29, so its findings are read against the k3s guide, not
obeyed.

### Testing the playbook: `pr.machine` and `machine-test`

Two tiers, as most Ansible projects test. **`pr.machine`**, the required
check, runs on every pull request that touches the playbook, k3s's
settings or their tools, in a couple of minutes: the tools' tests, the
policy's rules, shellcheck, the playbooks' syntax and ansible-lint.

**`machine-test`** runs the playbook itself, on a pull request labelled
`machine` (and on each push while the label stays), or by hand: on a fresh
`ubuntu-26.04` runner, the machine's own system, as root, twice, and **the
second run must change nothing**. Then `verify.yaml` checks the runner as
the machine would be checked: the firewall, the hardening, k3s, and Flux
following the **real** `prod`, its signature verified; then Lynis and
kube-bench. Label a pull request `machine` before merging any change to a
role. What a runner cannot do is left out: the join (no tailnet),
OpenSSH's removal, and the accounts check (the runner has its own user);
the cluster's credential is made up. The runner's image holds tens of
gigabytes of toolchains the machine does not have: they are left out of
the searches of the disk, and the runner gets no AIDE record, which would
take more than ten minutes to make there. The tool is built before the
first run: after it, the runner's `/tmp` holds nothing to run.

### Changing it

- **Tailscale's client for the runners**: `go run ./tools/machine -pin
  <version>` reads the new digests from Tailscale's site and rewrites
  `tools/internal/pinned`. Any client from 1.94 on joins with a federated
  identity. The machine's own client updates itself every day.
- **The cluster's credential**: [infra/MANUAL-STEPS.md](../infra/MANUAL-STEPS.md),
  "Rotating the cluster's credential".
- **A Lynis warning** the machine should keep: a line in
  `infra/ansible/lynis-accepted.txt`, the warning's ID and why. One that
  comes of the runner's image alone goes in `lynis-accepted-runner.txt`,
  which only `machine-test` reads.

## Online

Players reach the game at **https://play.keelovertheedge.com**, through
Cloudflare and a tunnel. The machine still has no open port: cloudflared,
in the cluster, dials out to Cloudflare, and Cloudflare sends `play.`'s
requests down that connection.

```
phone ──HTTPS──▶ Cloudflare's edge ──tunnel (cloudflared dialled out, 7844)──▶ cloudflared ×2
      (TLS, HSTS, WAF, the rate rule,                                         (namespace cloudflared)
       the cache for /assets/,                                                      │ HTTP, Host play.…
       CF-Connecting-IP written)                                                    ▼
                                         keel :8080 ◀── the limits per address ── Traefik :8000
                                            │                                    (kube-system)
                                            ▼
                                         keel-db :5432
```

What is made by hand, once (the Cloudflare token, the B2 key for the
state, the state's passphrase, the `gha-accounts` identity, the DS record),
is in [infra/MANUAL-STEPS.md](../infra/MANUAL-STEPS.md), sections 8 to 12;
and the backups' buckets and keys, in sections 13 and 14, which no
workflow ever makes or reads. Everything else outside the cluster is made
by the `accounts` workflow.

### `accounts`: OpenTofu, planned and applied as read

`infra/tofu` describes what lives at Cloudflare and what the cluster's
secrets are made from:

| File | What |
|------|------|
| `versions.tf`, `.terraform.lock.hcl` | OpenTofu `~> 1.13.0`; the Cloudflare, Infisical and random providers at exact versions, their hashes for Linux on amd64 and arm64 and the Mac |
| `backend.tf` | The state, in the B2 bucket, encrypted with a key made from the passphrase; a run without it fails rather than write plain state |
| `tunnel.tf` | The tunnel `keel-prod`, remotely managed: `play.keelovertheedge.com` → `http://traefik.kube-system.svc.cluster.local:80`, anything else 404. Its token, written into Infisical |
| `dns.tf` | `play` and `agents` (proxied, to the tunnel); DNSSEC; CAA for Universal SSL's authorities, a refused request reported to the contact address; SPF allowing only Cloudflare's forwarding, and DMARC rejecting all mail in the domain's name |
| `mail.tf` | Cloudflare's Email Routing on for the zone (its MX records and DKIM key, which it adds and locks); `contact@keelovertheedge.com` forwarded to the owner's own address, which is `NOTIFY_EMAIL` in Infisical and in no file or DNS record; every other address refused. Nothing is sent in the domain's name |
| `zone.tf` | TLS strict, HTTPS always, TLS 1.2 at least, no 0-RTT, WebSockets; HSTS; nothing that rewrites the page or answers in its place; no bot or AI-crawler blocking |
| `rules.tf` | `/assets/` cached as the game says; the models and other binary assets under `/assets/` (`model/gltf-binary`, `application/octet-stream`) compressed by a Compression Rule, since Cloudflare's own list of types it compresses has neither; methods other than GET, HEAD and POST blocked; `POST /account/begin` at most 10 in 10 s per address (signing in is never limited; the free plan's rule names the path alone, on every host); no script of Cloudflare's added to the game's page or the website's (its Web Analytics beacon, Zaraz); no challenge where servers call (AI apps, GitHub's webhook, the website's Worker at `/api/status`) |
| `access.tf` | The Access application on `play.keelovertheedge.com/api/status`, its Service Auth policy and the website's service token (a year; renewed by raising `website_token_term`, its secret rotated by `website_token_generation`); the team's domain and the application's audience tag written to Infisical's `/keel-access/` for keel; the token's ID and secret as sensitive outputs, for the website's deploy |
| `website.tf` | The website's KV namespace (its ID an output); `www`'s placeholder record (proxied, `100::`); the redirects: `www.` to the apex, the apex's `/play` to `https://play.keelovertheedge.com/`, each keeping the query. No apex record: the Worker's custom domain makes it |
| `secrets.tf` | The database's password: ephemeral, written into Infisical write-only, in no plan or state |
| `notifications.tf` | An e-mail to the owner when the tunnel's health changes, and a week before an Access service token ends |

**Actions → accounts → Run workflow**, `mode`:

| Mode | What |
|------|------|
| `plan` | One job, approved: what `apply` would change. Changes nothing |
| `apply` | The same plan job, approved; then an `apply` job, **approved again once you have read the plan's summary**, applies that plan and nothing else, then deploys the website ([The website](#the-website)) |

Each job signs in to Infisical as `gha-accounts` with its own OIDC token
(only `accounts.yaml` on `main`, in `production`, may), reads
`keel-accounts`/`prod`/`/accounts` (the Cloudflare token, the B2 key, the
passphrase, the owner's address), masks each, and hands them to OpenTofu in
its environment alone. Infisical's provider signs in by itself, with a
second token. The plan travels to the apply job as an artifact of the run,
kept one day, encrypted with the state's key; the apply job refuses one
that names another run or commit, or whose digest is not the one recorded.
OpenTofu itself refuses a plan made against an older state. There is no
schedule: every run reads the state, which holds the tunnel's token.

**Reading the summary.** It lists each resource that changes, its action
(create, update, replace, delete, read), and for an update or a replacement
the names of the attributes that change: never a value. Everything OpenTofu
prints is kept from the log; when it fails, what it said on its standard
error is shown with every IP address replaced by `<address>` (the tunnel's
state holds the machine's address). What a value is, Cloudflare's dashboard
and Infisical show. A second plan after an apply shows "no changes".

Offline, on any computer, and as `pr.accounts` does on every pull request
that touches it:

```sh
go run ./tools/accounts -check   # fmt, init without the backend, validate, the lock file for every platform, website/wrangler.jsonc
go run ./tools/accounts -lock    # write .terraform.lock.hcl again, after changing a provider
```

### Where each secret lives

| Secret | Made by | Kept in | Read by | In OpenTofu's state |
|---|---|---|---|---|
| Cloudflare's API token | The owner | `keel-accounts` `/accounts` | `accounts` | No |
| The B2 key for the state | The owner | `keel-accounts` `/accounts` | `accounts` | No |
| The state's passphrase | The owner | `keel-accounts` `/accounts`, and the password manager | `accounts` | No |
| External Secrets' credential | The owner | `keel-ops` `/machine` | `machine`, which puts it in `external-secrets/infisical-universal-auth` | No |
| The tunnel's secret and token | Cloudflare, for OpenTofu | `keel-cluster` `/cloudflared/TUNNEL_TOKEN` | External Secrets → `cloudflared/tunnel-token` | Yes, encrypted |
| The database's password | OpenTofu, ephemeral | `keel-cluster` `/keel/DB_PASSWORD` | External Secrets → `keel/keel-db-app` | No |
| The password of `reader` | OpenTofu, ephemeral | `keel-cluster` `/keel/DB_READER_PASSWORD` | External Secrets → `keel/keel-db-reader`; the owner, for `psql` | No |
| The password of `grafana`, the database's role | OpenTofu, ephemeral | `keel-cluster` `/keel/DB_GRAFANA_PASSWORD` and `/monitoring/DB_GRAFANA_PASSWORD`, the same value | External Secrets → `keel/keel-db-grafana` and `monitoring/grafana-db` | No |
| Grafana's admin password | OpenTofu, ephemeral | `keel-cluster` `/monitoring/GRAFANA_ADMIN_PASSWORD` | External Secrets → `monitoring/grafana-admin`; the owner, to sign in | No |
| The password of `agreement`, the contributor agreement keeper's role | OpenTofu, ephemeral | `keel-cluster` `/keel/DB_AGREEMENT_PASSWORD` | External Secrets → `keel/keel-db-agreement` | No |
| The agreement App's private key, webhook secret and client secret | GitHub, when the owner registers the App (infra/MANUAL-STEPS.md, section 15) | `keel-cluster` `/keel-agreement/GITHUB_APP_PRIVATE_KEY`, `…/GITHUB_APP_WEBHOOK_SECRET`, `…/GITHUB_APP_CLIENT_SECRET` | External Secrets → `keel/keel-agreement` | No |
| The address the signing page shows for a guardian and for privacy requests | The owner | `keel-cluster` `/keel-agreement/CONTACT_EMAIL` | External Secrets → `keel/keel-agreement` | No |
| The B2 key that writes the backups | The owner | `keel-backups` `/keel/B2_BARMAN_KEY_ID`, `…_KEY` | External Secrets → `keel/keel-b2` | No |
| The B2 key that writes the dumps | The owner | `keel-backups` `/keel/B2_DUMPS_KEY_ID`, `…_KEY` | External Secrets → `keel/keel-dumps` | No |
| The B2 key that reads the backups | The owner | `keel-backups` `/keel-restore/B2_RESTORE_KEY_ID`, `…_KEY` | External Secrets → `keel-restore/keel-b2-read` | No |
| The local bucket's B2 key | The owner | `keel-backups` `/local/B2_KEY_ID`, `…_KEY`; copied to `.dev/backups.env` | `tools/cluster`, on the owner's Mac | No |
| The Turnstile widget's secret, and its site key (not secret) | Cloudflare, for OpenTofu | `keel-cluster` `/keel/TURNSTILE_SECRET`, `/keel/TURNSTILE_SITEKEY` | External Secrets → `keel/keel-new-sailors` | Yes, encrypted |
| The key new sailors' addresses are kept under | OpenTofu, ephemeral | `keel-cluster` `/keel/ADDRESS_KEY` | External Secrets → `keel/keel-new-sailors` | No |
| The website's Access service token, its ID and secret | Cloudflare, for OpenTofu | OpenTofu's state, as sensitive outputs; the Worker's secrets `ACCESS_CLIENT_ID`, `ACCESS_CLIENT_SECRET` | `accounts`' apply, which hands them to `wrangler deploy` on its standard input; the Worker, calling `/api/status` | Yes, encrypted |

The backups' keys are in a project of their own because the `accounts`
workflow's identity may read `keel-cluster`'s values, and a project is the
only fence Infisical's free plan has: no workflow's identity is a member
of `keel-backups`, so no workflow can read, replace or delete a backup.

### The website

`keelovertheedge.com` is one Cloudflare Worker with static files
(`website/`, its own packages and lockfile, pinned as the client's). The
page is built by Vite from `website/site/` into `website/out/` (git
ignores it), whose files are served as they are, free, without running
the Worker; it runs first only for the page and what is live:

| Path | What | Kept in the data centre's cache |
|---|---|---|
| `/` | The page, in the hour's light (below), with the security headers | Never: each answer its hour's |
| `/live` | The game's numbers as JSON: `atSea`, `machinesAtSea`, `queued`, `world`, `endsAt`, `closing`, `turn`, `charted`, `hour`, `at`, and `resting`; `{"resting": true}` alone with nothing to tell | 30 s |
| `/map.svg` | The world's chart now, drawn as the chart screen draws the whole disk | 10 minutes |
| `/share.png` | The share picture, 1200 × 630: the map, the name, the three numbers | 10 minutes |
| `/next.ics` | The world's end every week, in the schedule's zone, an alarm an hour before | |

It reads keel's [`/api/status`](#apistatus) through Access with the
service token, kept 30 s under the apex's keys (the Cache API, one copy a
data centre), and draws the pictures when their 10 minutes run out. A
cron every 10 minutes fetches the status and draws the map into KV: the
last good copy, and its only writer (KV takes a write a key a second at
most). A request reads KV only when keel does not answer, and serves its
map marked "The sea is resting", kept a minute; with nothing in KV, a
map with no world. The compatibility flag `global_fetch_strictly_public`
sends the Worker's fetch to `play.` the public way, through Access.
`site/public/_headers` gives the static files their security headers
(and the hashed files a year's cache); the Worker sets the same on its
own answers (`worker/src/headers.ts`), which `_headers` never reaches. A
test holds the two the same.

**The page** (`site/index.html`, `site/src/page.css`) is plain HTML and
CSS in the game's own look: the instruments' lacquer cases in brass, the
raised keys, the gold Set sail, the log's paper and ink, IM Fell English
SC, Libre Caslon Text and Alegreya Sans. Its order: the boat at the edge
with the name, one line and **Set sail** (`https://play.keelovertheedge.com/`)
in the first screen of a phone and a laptop; Race; Sail together; Pick
your boat; Storms, squalls and fog; The world now (`<img src="/map.svg">`,
the numbers from `/live`, the countdown and the calendar); What waits out
there; Watch sailors live (`/?watch`, `/?watch=pick`) and Put your AI at
the helm (the MCP address with Copy, Add to Claude, Cursor and VS Code);
The sea is open; the foot (the source, a short privacy note, the contact
address). Its one small script (`site/src/page.ts`) does four things the
page is whole without: the countdown, the numbers, Copy, and Google
Calendar's link; each is hidden until it has something to show. It keeps
nothing on the visitor's device: no cookie, no storage, no analytics.

The build (`site/build/site.ts`, a Vite plugin) writes what the page is
made from elsewhere in the repository:

- **The fonts**, the game's (`client/src/fonts/`, OFL), cut to the
  page's letters (the titles' and the log's to its own words, Alegreya
  Sans to whatever the script may write too), with their licences under
  `/fonts/`; only the titles' font is preloaded.
- **The pictures**, from `art/website/manifest.json`: each
  `<keel-picture name=…>` in the page written out as a `<picture>`, AVIF
  then JPEG at the manifest's widths, lazy, with its words; the opening
  (`<keel-opening>`) upright on a phone held upright and wide else, never
  lazy, `fetchpriority="high"`. Their files take their content's hash in
  their names.
- **The AI apps' links** (`site/src/words.ts`) into the keys.

**Colours that follow the hour at sea** (`site/src/sky.ts`). The sky's
hour is the game's, from the clock alone: the catalog's `sky` (its day of
118 minutes, its first moment noon at the centre). Four palettes (night
and dawn and dusk in lacquer and brass, warmer at the sun's ends; day the
log's paper `#EFE4C8` and ink `#2B2118`) blend through the sky's day in
120 steps, a fifth of a sky's hour each, in Oklab; the build writes each
distinct step (about 30) as `:root[data-sky="n"]` in the style sheet.
Every step's words read at 4.5:1 or better on every ground they sit on;
between the dark palettes and the paper the words' ink changes at one
moment, the grounds on each side blended toward the other only as far as
their ink still reads. **The Worker answers `/`** (`worker/src/page.ts`):
it names the hour's step (`data-sky`) and its opening picture
(`data-opening`) on the page and changes the opening's sources to that
hour's, from the data the build wrote into the page (`#openings`), so the
page arrives in its light with no script and never waits for keel; the
script moves both on once a minute. `/?hour=8.5` shows the page at
another hour. The opening's words keep 4.5:1 over every hour's picture
through a veil, darkest at the day's (`--veil`), measured by the checks.

**Budgets**, held by the checks: the page, its style sheet, script and
fonts under 150 KB; the opening picture under 120 KB on a phone and 250 KB
on a desktop; the phone's first screen under 300 KB.

**The map is the chart's own painting.** The Worker runs the chart's
painters, `paintPaper` and `paintWeather` (`client/src/chart/`), on a
2D context of its own (`worker/src/map/canvas.ts`) that writes SVG: each
canvas point carried to the paper and through the chart's camera
(`camera.ts`, the whole-disk view of `view.ts`), a straight line by its
ends, a circle as the ellipse the camera sees, text laid on the paper
foreshortened as the chart's texture lays it. The weather sheet is blended
as the GPU blends it over the paper, in linear light, so its washes and
thin lines are as pale as on the screen. Three things are the Worker's
own, each with a comment in the chart's code pointing here: the islands
lie flat, inked round the coasts keel traces (no heights are sent); the
wind's and the fog's washes are traced as shapes rather than painted as
pictures of the grid; and the boats, which the chart does not show but
for the sailor's own, are small inked boats by their class, a machine
sailor's sail with the cog. The names are lettered as `#placeLabels`
letters them, the whole disk naming rank 3 and up. Its letters are the
game's fonts' outlines (`npm run glyphs` cuts them from
`client/src/fonts/` into `worker/gen/`), so an SVG shown by `<img>` needs
no font and resvg, which draws the share picture, needs none either.

On a laptop (M5, Node, the recorded seed 1 at a busy moment): the map
about 20 ms of CPU and 240 KB (66 KB gzipped); the share picture about
0.4 s and 0.67 MB, so the account is on Workers Paid.

**Deploying.** `accounts`' apply job deploys it after OpenTofu's apply
(`tools/accounts/website.go`): `npm ci`, `npm run glyphs` and
`npm run site` (the page into `out/`) in `website/`, then `wrangler
deploy` with the configuration as kept but for
the KV namespace's id (OpenTofu's output, written into the git-ignored
`wrangler.deploy.json`), the service token's ID and secret as the
Worker's secrets on wrangler's standard input, and the run's Cloudflare
token. No workflow of its own and no identity of its own: the website
changes when the owner runs `accounts` with `apply`.

Locally, in `website/`:

```sh
npm ci
npm test            # the Worker's tests, in workerd; the pictures' and the page's, in Node
npm run typecheck
npm run build       # the page into out/, then wrangler deploy --dry-run into dist/: nothing uploaded
npm run page        # Vite's own server, for writing the page (no /live, no map)
npm run checks      # the page's checks (below), after npm run build
```

To see it as production serves it, after `npm run build`:
`WRANGLER_SEND_METRICS=false npx --no-install wrangler dev --local --port
5293`, then `http://127.0.0.1:5293/?hour=6` (dawn). Without the service
token every live answer rests; `npm run checks` starts the same with
seed 1's recorded status in keel's place (`page/keel.ts`).

**The page's checks** (`page/page.spec.ts`, Playwright, in Chromium;
locally `PW_CHANNEL=chrome` uses the installed Chrome) serve the built
page through the Worker under `wrangler dev` on ports 5295 and 5296, and
take about ten seconds. At 360 × 640, 390 × 844, 1366 × 768 and
1920 × 1080, at each of the four hours: Set sail wholly in the first
screen; nothing wider than the screen; the opening's words over its
picture, measured with the words hidden, at 4.5:1 or better against the
brightest tenth of what is behind each line. Then: each hour's colours
as the steps make them, the titles' and the keys' words readable; every
picture with its words, each loaded once in view; the page whole without
script but for the four; the countdown, the numbers, Copy and Google
Calendar from `/live`; the sea resting; the keys' links; the budgets.

Biome checks it from `client/` (`npx biome ci ../website`, and
`go run ./tools/dev -lint`).

**The pictures** are the game's own, taken by a script from the sandbox
(`website/pictures/`), by hand on a Mac with Chrome, never on CI (CI
draws on a software GPU at the lowest rung). Each picture the page shows
is one of several takes, and each take is its staging: the sandbox's
query, the size, the world time frozen at, and a function the page runs
with the test hooks as the browser tests write them (`takes.ts`).
`pictures.ts` names each picture's pick, its words for those who cannot
see it and its widths; the takes it does not pick stay, so any can be
swapped in. The script starts the client's Vite on a free port from 5290
to 5299 and stops it after, opens every take in Chrome on WebGPU at the
best rung, and screenshots it into `website/pictures/raw/` (git ignores
it); then it encodes the picks to `art/website/`, AVIF and JPEG at their
widths (an AVIF's quality lowered until it fits its picture's budget:
the opening's upright frame 120 KB, its wide one 250 KB), and writes
`art/website/manifest.json`, which the page reads: each picture's words,
files and sizes, the boat at the edge for each hour at sea (wide, and
upright for a phone held upright), the title's contrast over the wide
frames' lower left, and the game's art the page shows as it is (the
inked portraits, the boats' glyphs with how many each takes aboard). The
world's pictures need seed 1's world file (`go run ./tools/dev -world 1`).

```sh
cd website
npm run pictures                          # every take, then encode the picks
npm run pictures -- --only edge-dusk,race # the takes whose id starts so
npm run pictures -- --encode              # encode the raw takes only
npm run pictures -- --takes               # list the takes
```

Take them again when the game's look changes: they are the game's, not a
style of their own.

### External Secrets

Its controller alone (no admission webhook, no certificate controller)
runs on both clusters; on the local one it has no store and reads nothing,
and is there so its definitions are what the manifests are checked
against. Production's `configs` layer holds two stores, both signed in to
Infisical's API at `infisical.host` as `eso-prod`, with the credential the
machine workflow placed. The `ClusterSecretStore` **`infisical`** reads
`keel-cluster`'s `prod` environment (by the slug `infisical.cluster.slug`);
its conditions let only `keel`, `cloudflared` and `monitoring` use it.
**`infisical-backups`** reads `keel-backups` (`infisical.backups.slug`),
and only `keel` and `keel-restore` may use it. A test keeps each manifest
and `infra/production.yaml` the same, and a rule holds every
`ExternalSecret` to a store whose conditions name its namespace, and each
store's conditions to exactly the namespaces that use it. Every
`ExternalSecret` refreshes hourly.

```sh
kubectl get clustersecretstore                    # both Ready, Valid
kubectl get externalsecret -A                     # each SecretSynced
```

### cloudflared

Two replicas of Cloudflare's image, pinned by digest, `restricted`, no
service account token, a rolling update one at a time. Each holds four
connections to Cloudflare's edge, in two data centres. `/ready` on port 2000
answers once a connection is up: not ready, a replica is left out; not
ready for a minute, it is restarted. It is in the `apps` layer, which
nothing waits for: a Cloudflare outage shows as `apps` not ready, and
holds nothing back.

### What may talk to what

k3s's network policy controller enforces the NetworkPolicies. Every
namespace the manifests hold refuses what is not let in; the kubelet's
probes and the API server's calls to webhooks come from the node, which is
always let in.

| To | From |
|----|------|
| keel, 8080 | Traefik |
| keel, 9091 (the metrics alone) | the scraper |
| keel-db, 5432 | keel; CloudNativePG's operator (and 8000); its own instances; the dump's job; Grafana |
| keel-db, 9187 (its metrics) | the scraper |
| the restore test's database, 5432 | the restore test's job; CloudNativePG's operator (and 8000) |
| Traefik, 8000 | cloudflared; kube-system itself (ServiceLB, locally) |
| CoreDNS, 53 | every namespace |
| the Barman Cloud plugin, 9090 | CloudNativePG's operator |
| the metrics store, 8428 | the scraper, vmalert, Grafana, Kured (whether an alert fires) |
| the logs store, 9428 | vlagent, Grafana, the scraper |
| vmalert, 8080 | the metrics store (its rules, shown by its UI and Grafana), the scraper |
| Alertmanager, 9093 | vmalert, Grafana, the scraper |
| every metrics port a scrape names | the scraper, and nothing else outside the monitoring namespaces |
| cnpg-system, external-secrets, cert-manager, monitoring: anything else | nothing |

The owner's forwards ([Monitoring](#monitoring)) arrive from the node, as
the kubelet's probes do, so no policy names them; and node-exporter is on
the host's network, where no policy applies and the machine's firewall
does. A rule fails a scrape whose port no policy lets the scraper in to,
and a policy that lets anything else in to a metrics port.

Out, the pods that face the internet or hold a key are fenced, as none
calls the Kubernetes API (whose address, seen by a policy, is the
machine's public one): **keel** reaches DNS and its database alone;
**cloudflared** DNS, Cloudflare on TCP and UDP 7844 (anywhere but the
cluster's ranges), and Traefik's 8000; **the dump's job** DNS, the
database, and HTTPS outside the cluster's ranges, for B2. The monitoring
pods are not: the operator's configuration reloaders beside vmalert, the
scraper and Alertmanager watch their Secrets through the API. A new pod's first connections can be refused for a
moment while the controller lets its address in; `keel migrate` waits for
the database for up to a minute rather than fail.

### The limits per address

Two Traefik middlewares in `keel`, keyed on `CF-Connecting-IP`, the
address Cloudflare saw: **`per-address-rate`**, 50 requests a second with a
burst of 100, on every route but the game connection; and
**`per-address-connections`**, 200 requests open at once, on `/ws` (a game
connection is one for as long as it is open). Over either, Traefik answers
429. Only cloudflared reaches Traefik, and a player cannot choose the
header: Cloudflare refuses a request that carries its own
`CF-Connecting-IP` (403, error 1000) before it reaches the tunnel, and
writes the header itself on every other. On the local cluster nothing
writes the header, so every request counts as one address's: the amounts
there are 2000, 4000 and 4096, for the load bot's hundreds of boats.

New sailors are counted by keel itself, by an IPv6 /56 rather than each
address ([New sailors](#new-sailors-the-count-and-the-human-check)):
Traefik's grouping of IPv6 addresses works only from the connection's
address, never from a header.

### Checking it from outside

```sh
go run ./tools/online                                   # every check; the game connection held 10 minutes
go run ./tools/online -hold 0                           # without the long one
go run ./tools/online -page client/dist/index.html      # and the page's bytes against the build's
```

It changes nothing lasting: the one sailor it makes, with a passkey of its
own, named `Zz Online …`, it deletes at the end, its game connection open
(closed then with 4003). It checks: HSTS for six months; the page's policy (enforced or a report) and X-Frame-Options; the
asset cached at the edge and the page not; nothing injected into the page,
asked for as a browser asks;
`/api/version` naming the build `prod` holds; HEAD; a PUT blocked by
Cloudflare; `/ws` refusing a request without a session, and one from
another origin; 160 requests at once from one address meeting Traefik's
429, and the same with a different forged `CF-Connecting-IP` on each
refused by Cloudflare or meeting the 429 again; another
host refused; a game connection open for ten minutes, past Cloudflare's
100-second idle limit and Traefik's 60-second read timeout.

Its sailors cannot pass production's human check: Cloudflare refuses the
test token outside its test keys, and supports no automated browser. Switch
the check off for the run and on again after (`keel admin humancheck off`,
then `on`); with it on, the checks that make a sailor fail saying so.

### When something outside is down

- **Cloudflare**: players cannot reach the game; the game and its world
  run on. Cloudflare's tunnel alert e-mails the owner. Nothing to do but
  wait; the owner reaches the machine over the tailnet as always.
- **The tunnel** (cloudflared not connected): `kubectl -n cloudflared
  logs deploy/cloudflared`. A token refused means the tunnel was replaced
  without the secret's version being raised (below).
- **Infisical**: nothing running changes; Secrets once made stay. A new
  machine, or a deleted Secret, waits until Infisical is back. `accounts`
  cannot run.
- **B2**: `accounts` cannot read its state, and stops before changing
  anything. The database keeps the WAL it cannot archive on its own disk
  and sends it when B2 is back; `WALArchivingFailing` fires after ten
  minutes, and `DiskHigh` if it lasts long enough to matter. The dump and
  the restore test fail that week, and say so.

### Rotating

- **Cloudflare's token, the B2 key, the passphrase**: infra/MANUAL-STEPS.md,
  section 12.
- **The database's password**: raise `value_wo_version` in
  `infra/tofu/secrets.tf` and run `accounts` with `apply`: a new password
  is written into Infisical, and External Secrets puts it in `keel-db-app`
  within the hour. PostgreSQL still has the old one: CloudNativePG uses the
  Secret to make the database, and for a role it manages; check how the
  operator's version handles a changed `initdb` Secret before doing this,
  and if it does not, set the new one in PostgreSQL (`ALTER ROLE keel
  PASSWORD …`, from `kubectl exec keel-db-1 -c postgres -- psql`) between
  the apply and the refresh, then restart the game. Not done casually.
- **The read-only roles' passwords, and Grafana's admin password**: raise
  that secret's `value_wo_version` in `infra/tofu/secrets.tf` and run
  `accounts` with `apply`. External Secrets brings the new value within
  the hour; CloudNativePG sets a managed role's password from its Secret
  by itself. Grafana reads its passwords when it starts: `kubectl -n
  monitoring rollout restart deploy/grafana`. The contributor agreement
  keeper's role the same way, then `kubectl -n keel rollout restart
  deploy/keel-agreement`.
- **The backups' keys**: infra/MANUAL-STEPS.md, section 14.
- **The contributor agreement App's key and secrets**:
  infra/MANUAL-STEPS.md, section 15.
- **The tunnel**: raise `tunnel_generation` in `infra/tofu/tunnel.tf` and
  run `accounts` with `apply`: the plan replaces the tunnel (a new ID, a new
  `play` record, a new token) and writes the new token into Infisical.
  External Secrets brings it to `cloudflared/tunnel-token` within the hour,
  or at once with `kubectl -n cloudflared annotate externalsecret
  tunnel-token force-sync=$(date +%s) --overwrite`; then `kubectl -n
  cloudflared rollout restart deploy/cloudflared`. About a minute without
  the game.

## Restarts and deploys

A restart of `keel serve` (a new build, a restart by hand, a pod deleted, a
crash) is a pause, not a reset: the players come back to their own boats,
where they were.

**One simulation.** Before it reads the world, `keel serve` takes the
**simulation's lease**: a session-level advisory lock (key 1866618722),
held on a connection of its own for the process's life, and the row
`sim_lease`, whose `epoch` each new holder raises by one. While another
process holds it, a new one waits, asking every 500 ms, live and not
ready. Every transaction that writes the world first reads the epoch `FOR
SHARE` and gives up if it is not its own (a *fencing token*), so a process
that lost the lease without knowing, paused or cut off, changes nothing
lasting; and the next holder's raise waits for any such transaction still
open. The holder checks its connection every second: lost, the world sails
on while it takes the lock back, for up to 10 s. Taken back with the epoch
unchanged, it carries on; if the epoch moved, or the time ran out, it stops
at once, with no bell and no final checkpoint, and exits 1. A process that
dies frees the lock as its socket closes; one that vanished without closing
it (a frozen machine) frees it when the database's keepalives give up,
about 25 s. To see who holds it:

```sh
psql … -c 'SELECT * FROM sim_lease'
psql … -c "SELECT pid, backend_start FROM pg_stat_activity WHERE application_name = 'keel sim lease'"
```

**Checkpoints.** The world's writer (`internal/persist`) records, from each
tick, the boats launched (joined, or given a boat from the queue), returned
and expired, into the table `event`, within about 200 ms; and every 300
ticks (10 s) a **checkpoint** of the whole world, the simulation's snapshot
(its format, the build, catalog and physics layout beside it), into
`checkpoint`, one row a world, replaced. Neither makes the tick wait: the
tick hands copies and held frames to an inbox of 300 items, and the writer
encodes, batches and writes them in one fenced transaction every 200 ms,
trying again from 0.5 s to 5 s when the database fails, dropping nothing.
Half full, it holds admission (the `Hold` command, in the input log like
any other, so replays agree): newcomers wait in the queue. Below a
quarter, it lets go. Full, the process stops, after a final checkpoint, and
exits 1.

A new process restores the checkpoint if its format, catalog and physics
layout are this build's and it is younger than the grace (60 s of world
time). World time resumes at the present: the boats are where they were,
none connected; each boat still sailed when the checkpoint was taken
begins its grace, and a grace already running keeps its end. A player who
comes back within it gets their boat (`rejoined`); the queue is kept too,
each place for the grace. Otherwise the world starts empty, and
`keel_sim_restores_total` and the log say why.

**The bell.** On `SIGTERM`, `keel serve`:

1. is no longer ready; the public listeners stop taking requests, beside
   the rest (at most 10 s);
2. sends every game connection `Restart` (the page shows "The harbourmaster
   rings the bell: the harbour closes for a moment. Your boat will wait for
   you.", and keeps it until the boat is back);
3. lets the world sail on for `KEEL_BELL` (3 s), so phones see it;
4. stops the scripted sailors, then the loop, after its tick;
5. writes the final checkpoint, of that last frame, and every event left
   (at most 5 s);
6. closes every game connection with 1012 (at most 3 s; a peer that has not
   answered is dropped);
7. stops the encoder, the input log and the flight recorder, closes the
   writer's pool, releases the lease, closes the main pool, and shuts the
   internal listener down.

The page waits 0.5 to 5 s and connects again. With `Recreate` the new pod
starts once the old has gone, restores the checkpoint and is ready within
seconds.

**What a restart keeps and loses.** Kept: every boat, its state, controls
and grace, the queue, a developer's weather, boat IDs. Lost: the connections, which the
pages make again; a crash (`SIGKILL`, a panic) also loses up to 10 s of the
world (the last checkpoint is restored) and the last ~200 ms of events. A
change to the snapshot's format, the catalog or the physics layout makes
the deploy that carries it a reset, as does a rollback across one. The
input log stays in memory; the new process's begins with the restored
world.

On the local cluster, each way a pod can end is one command, and the load
bot reports what it did:

```sh
go run ./tools/cluster -deploy    # a new build: the bell, then the new pod
go run ./tools/cluster -restart   # the same build again (kubectl rollout restart)
go run ./tools/cluster -kill      # the pod deleted by force: its replacement waits for the lease
go run ./tools/cluster -crash     # SIGKILL to keel in its container: no bell, the last periodic checkpoint
go run ./tools/loadbot -n 200 -url https://macbook.local -ca "$(go tool mkcert -CAROOT)/rootCA.pem" -metrics "" -for 3m
```

## The database

The game keeps its players, and later its worlds' data, in PostgreSQL 18.
`go run ./tools/dev` runs it in a container, `keel-dev-db`, from the
official `postgres` image pinned by digest, on `127.0.0.1:5433` (not 5432,
which a PostgreSQL of your own may hold), its data in the volume
`keel-dev-db` and its password, made at random, in `.dev/db.env`. The
container is left running.

```sh
go run ./tools/dev -db         # start the database alone; print its URLs for psql and go test
go run ./tools/dev -db-reset   # remove the container, its data and its password
psql "$(grep ^KEEL_DATABASE_URL .dev/db.env | cut -d= -f2-)"
```

`KEEL_DEV_DATABASE_URL=postgres://…` instead points `tools/dev` at a
PostgreSQL 18 of your own, and no container is started; set
`KEEL_TEST_DATABASE_URL` too, to a database from which the tests can make
databases.

### Migrations

`internal/store/migrations/` holds the schema as numbered SQL files
(`00001_players.sql`), applied in order by goose, each in a transaction,
under a session-level advisory lock so two runs take turns. `keel migrate`
applies them; `keel migrate -status` lists them; `keel serve` refuses a
database that lacks one. A deployment migrates before it starts the new
build, and `tools/dev` does the same before every start.

The rules, since a running build may meet a database a newer build has
migrated:

- **Migrations only go up, and only add.** A table, column or constraint an
  older build reads is removed or renamed only in a later release, once no
  running build reads it (expand, then contract).
- **An applied migration is never edited.** `migrations/SUMS` holds each
  file's SHA-256, and a test fails on a changed or removed file. A new
  migration is added to it with
  `go test ./internal/store -run AppendOnly -args -update`.
- Keys are `uuid DEFAULT uuidv7()`. An account's `kind` and `owner_id` never
  change, which a trigger enforces; an AI account's owner is a saved human
  account.
- **Every table of a world's data has a `world_id` and is
  `PARTITION BY LIST (world_id)`**, one partition per world named
  `<table>_w<number>`. `create_world_partitions(world)` makes a world's
  partition of every such table, found in the catalog; making a world calls
  it, and a migration that adds such a table calls it for the worlds there
  are: `SELECT create_world_partitions(id) FROM world;`. A test checks every
  table with a `world_id` is partitioned on it.

### Queries

Queries are SQL in `internal/store/queries/`, compiled by sqlc against the
migrations into `internal/store/db/` (generated; never edited), and wrapped
by `internal/store` in methods that speak the game's types. No other package
imports pgx or goose: a test checks. After changing a query or adding a
migration:

```sh
CGO_ENABLED=0 go tool sqlc generate -f internal/store/sqlc.yaml
```

(Without cgo, sqlc parses with PostgreSQL's parser compiled to WebAssembly,
so no C compiler is needed.) `pr.lint` runs `sqlc compile` and `sqlc diff`.
One pool, at most 17 connections, serves the API and starting up; the
world's writer has a pool of its own of 2, and the simulation's lease a
connection of its own (`application_name` `keel sim lease`): 20 in all.
Each query is timed by its sqlc name.

### Tests with a database

`internal/store/storetest` gives a test a database of its own:
`storetest.URL(t)` a migrated one, `storetest.Empty(t)` an empty one,
`storetest.Store(t, …)` a store on a migrated one, each dropped when the
test ends. A migrated database is a copy of a template migrated once
(`CREATE DATABASE … TEMPLATE`), named by a hash of the migrations, so a
copy takes milliseconds. The server is `KEEL_TEST_DATABASE_URL`, or the one
in `.dev/db.env`. With neither, these tests are **skipped** locally (`go
test -v` says why) and **fail** in CI. Tests that use a database run in
real time, never in a `synctest` bubble; the server's other tests use an
in-memory stand-in.

### Production's database: roles, access and what it records

Four roles log in. **`keel`** owns the database; the game and its
migrations use it, and its password never leaves the namespace `keel`.
**`reader`** is for the owner and **`grafana`** for Grafana (at most five
connections): each is a member of `pg_read_all_data` and `pg_monitor`,
PostgreSQL's own roles that read every table and every statistic and
write nothing. **`agreement`** is the contributor agreement keeper's (at
most three connections), a member of no role, granted its own two tables
alone by `keel migrate`. CloudNativePG makes and keeps the last three,
with the passwords OpenTofu wrote into Infisical. The superuser, `postgres`, has no password
and no way in over the network.

**To look**, open the forwards ([Monitoring](#monitoring)); the database
is on `localhost:15432`. It accepts TLS alone, and its certificate is the
cluster's own, so fetch its CA once (it changes only when the database is
rebuilt), and take `reader`'s password from Infisical (`keel-cluster`,
`/keel/DB_READER_PASSWORD`):

```sh
tailscale ssh root@keel-prod-1 k3s kubectl -n keel get secret keel-db-ca -o 'jsonpath={.data.ca\.crt}' | base64 -d > keel-db-ca.crt
psql "host=localhost port=15432 dbname=keel user=reader sslmode=verify-ca sslrootcert=keel-db-ca.crt"
```

`verify-ca`, not `verify-full`: through a forward the name is `localhost`,
which the certificate does not carry; the CA is still checked. In Grafana,
**Explore** with the data source **Database** runs SQL as `grafana`.

**What it records.** `pg_stat_statements` counts every statement by its
shape, with its time, rows and blocks: `SELECT … FROM pg_stat_statements
ORDER BY total_exec_time DESC`, or the Database dashboard's table. A
statement slower than 250 ms is logged, and `auto_explain` logs its plan
beside it; both reach VictoriaLogs, and the Database dashboard lists them.
Bound values are never logged (`log_parameter_max_length = 0`,
`auto_explain.log_parameter_max_length = 0`): a player's name or token
never reaches a log. CloudNativePG's exporter (port 9187) gives the
metrics, with three queries of the game's own
(`infra/cluster/apps/keel/database-monitoring.yaml`): each table's size,
rows and vacuum; the blocks read and written; and the locks waited for.

**To change something by hand** (break-glass: a stuck migration, a role's
password, a query to cancel), there is one way in, as `postgres` over the
pod's own socket, from the machine:

```sh
tailscale ssh root@keel-prod-1
k3s kubectl -n keel exec -it keel-db-1 -c postgres -- psql keel
```

Whoever can do that is root on the machine already. Say in the next
commit, or the pull request that follows, what was changed and why: the
journal records the session, not the statements.

## Backups

Production's database is copied off the machine three ways, and one of
them is restored every week to prove it works.

```
keel-db ──WAL, each segment or every 5 min──▶ the plugin's sidecar ──▶ B2 keel-db-backups/keel-db-g1
        ──a base backup, daily 08:00 UTC────▶        (key keel-barman)      (locked 14 days, kept 30)
        ──pg_dump, Mondays 09:00 UTC──▶ the dump's job ──(key keel-dumps, no delete)──▶ B2 keel-db-dumps/prod/
keel restore-test, Tuesdays 09:00 UTC ──(key keel-restore, read-only)──▶ a database of its own, checked, deleted
```

**The archive.** CloudNativePG's Barman Cloud plugin runs beside
PostgreSQL in `keel-db-1` and sends every WAL segment as it fills, or
after five minutes (`archive_timeout`, CloudNativePG's default): what a
lost machine loses is at most the last five minutes. A base backup is
taken daily, and at once when the database is first made. Both are
gzipped. Barman keeps what a restore to any moment of the last 30 days
needs, and removes the rest. The `ObjectStore` `keel-b2`
(`infra/cluster/apps/keel/object-store.yaml`) says where; the bucket, its
endpoint and region are `infra/production.yaml`'s, and a test keeps the
two the same.

```sh
kubectl -n keel get backups.postgresql.cnpg.io         # each base backup, and whether it completed
kubectl -n keel get cluster keel-db -o jsonpath='{.status.conditions}'   # ContinuousArchiving
kubectl -n keel logs keel-db-1 -c plugin-barman-cloud  # the archiver
```

A base backup by hand, before anything risky:

```sh
kubectl apply -f - <<'EOF'
apiVersion: postgresql.cnpg.io/v1
kind: Backup
metadata:
  name: keel-db-by-hand
  namespace: keel
spec:
  cluster:
    name: keel-db
  method: plugin
  pluginConfiguration:
    name: barman-cloud.cloudnative-pg.io
EOF
```

Make one that way too when the plugin is first added to a database that
already runs: the backup made "at once" is asked for before the pod has
its sidecar, fails with `requested plugin is not available`, and is not
tried again until the daily one.

**A change to the sidecar's environment** (the `ObjectStore`'s
`instanceSidecarConfiguration.env`) reaches the sidecar only when the
database's pod is made again. The plugin sets it when the pod is made,
and a changed `ObjectStore` restarts nothing: after the release, the old
sidecar runs on as it was. On the machine, once the release is applied:

```sh
k3s kubectl -n keel delete pod keel-db-1
```

CloudNativePG makes the pod again on the same volume, with the new
environment. The database is away for about half a minute (23 s on the
local cluster) and keel restarts once, as in a deploy. WAL that was
waiting in `pg_wal` is sent by itself afterwards. Check what the sidecar
runs with:

```sh
kubectl -n keel get pod keel-db-1 -o jsonpath='{range .spec.initContainers[?(@.name=="plugin-barman-cloud")].env[*]}{.name}={.value}{"\n"}{end}'
```

**Generations.** CloudNativePG refuses to archive into a folder that
already holds another database's WAL, so each database ever made writes
under a name of its own in the bucket: `keel-db-g1`, then `keel-db-g2`
for the database a rebuild recovers from `g1`, and so on.
`infra/cluster/apps/keel/generation.yaml` holds the two names, `live` and
`rebuilt`, and is the only place they are written: a component copies
`live` into the database's plugin and the restore test, and the rebuild
form recovers from `live` and archives as `rebuilt`. After a rebuild, a
commit moves both on by one ([infra/REBUILD.md](../infra/REBUILD.md)).
From that commit's release on, the rebuild form describes the next
rebuild, not the database the last one made, which Flux follows it for
until the machine workflow moves it back: so in the rebuild form Flux
applies the database and its restore test only while they are not there
(`kustomize.toolkit.fluxcd.io/ssa: IfNotPresent`), and a running
database's archive is never renamed under it. A rule holds each form to
its names, the restore test to the archive its database writes, and that
annotation to those two objects in that form alone.

**The keys.** Three B2 keys, each for one bucket: one writes and deletes
the backups (`keel/keel-b2`), one only reads them
(`keel-restore/keel-b2-read`), one writes dumps and cannot delete
(`keel/keel-dumps`). The backups' bucket and the dumps' hold every file
for 14 days whatever a key asks (Object Lock, governance mode): a stolen
key cannot destroy the last fortnight. The buckets and keys are made by
hand and kept in an Infisical project no workflow can read
([infra/MANUAL-STEPS.md](../infra/MANUAL-STEPS.md), sections 13 and 14).

**The dump.** `keel-db-dump`, a CronJob in `keel`: `pg_dump` in its custom
format, from the database's own image, so of its own version; `pg_restore
--list` to prove the file reads; then rclone copies it to
`keel-db-dumps/prod/<date>.dump`. B2's lifecycle hides a dump after 56
days. It depends on no WAL and no Barman: it restores into any
PostgreSQL 18 with `pg_restore --dbname=…`. Its last line says its size
and time.

```sh
kubectl -n keel create job --from=cronjob/keel-db-dump keel-db-dump-by-hand
kubectl -n keel logs job/keel-db-dump-by-hand --all-containers
```

**The restore test.** `keel-restore-test`, a CronJob in a namespace of its
own, runs `keel restore-test`: through the Kubernetes API, as a service
account that may make, read and delete databases there, read the one
password, and nothing else,
it makes `keel-restore-check`, one instance recovered from the live
archive with the read-only key and with no archiver of its own, so it can
never write into what it reads; waits for it, up to 45 minutes; connects,
trying again for two minutes while it cannot (CloudNativePG calls the
database ready as its primary restarts, and its Service may have no ready
endpoint for a moment after); and
checks, as the role CloudNativePG made for it, that the schema is at
least this build's, every table of the migrations exists, the world, its
lease and its checkpoint are there, and the newest checkpoint is younger
than 24 hours. Then it deletes the database, and exits 0, or 1 with the
reason. Its one line, `restore test`, has the result and the times:

```
{"level":"INFO","msg":"restore test","result":"passed","source":"keel-db-g1","made_s":2,"recovered_s":212,"checked_s":1,"total_s":221,"schema":3,"rows":{…},"checkpoint_age_s":340,"event_age_s":5200}
```

The Backups dashboard shows the last of them, and `RestoreTestFailed` and
`RestoreTestStale` fire on its Job. To run it now:

```sh
kubectl -n keel-restore create job --from=cronjob/keel-restore-test keel-restore-test-by-hand
kubectl -n keel-restore logs -f job/keel-restore-test-by-hand
```

**Restoring to a moment.** To read the data as it was (a player's boat
before a bug, a table before a bad migration), recover a second database
beside the live one, to that time, with the read-only key: the live
database is never touched, and what is needed is copied across by hand.
On the machine, or through the API's forward:

```sh
kubectl apply -f - <<'EOF'
apiVersion: postgresql.cnpg.io/v1
kind: Cluster
metadata:
  name: keel-restore-check
  namespace: keel-restore
spec:
  instances: 1
  imageName: <keel-db's own: kubectl -n keel get cluster keel-db -o jsonpath='{.spec.imageName}'>
  enablePDB: false
  storage:
    storageClass: local-path
    size: 40Gi
  postgresql:
    parameters:
      max_connections: "<keel-db's own>"
  bootstrap:
    recovery:
      source: origin
      database: keel
      owner: keel
      recoveryTarget:
        targetTime: "2026-11-03 14:25:00+00"
  externalClusters:
    - name: origin
      plugin:
        name: barman-cloud.cloudnative-pg.io
        parameters:
          barmanObjectName: keel-b2-read
          serverName: keel-db-g1
EOF
kubectl -n keel-restore exec -it keel-restore-check-1 -c postgres -- psql keel
kubectl -n keel-restore delete cluster keel-restore-check     # when done
```

It has no `plugins` entry, so it archives nowhere. Its name is the
restore test's own: the namespace's NetworkPolicy lets CloudNativePG's
operator reach a database of that name alone, and the weekly test removes
whatever has it when it starts, so not on a Tuesday evening. Its disk is
the machine's: look at the Machine dashboard's free space first, and
delete it when done. To put the whole game back to a moment is a rebuild
with that `recoveryTarget` added to the rebuild form: a decision, and a
pull request, not a command.

**The local cluster** archives to a bucket of its own,
`keel-db-backups-local`, with a key of its own, when `.dev/backups.env`
holds it; its dump goes to rclone's memory and is thrown away.
`go run ./tools/cluster -deploy -rebuild` makes a deleted database again
from that archive, as production's rebuild does.

## Monitoring

The cluster watches itself, and the owner looks in over the tailnet.
Nothing here has a route, a login page on the internet, or a notification
going anywhere yet: the alerts are on the Overview dashboard, for whoever
opens it.

```
keel :9091 ─┐                                    ┌─▶ vmalert ──▶ Alertmanager
keel-db ────┤                                    │        (the rules)   (alerts, silences)
node-exporter (the machine, its facts) ──▶ vmagent ──▶ VictoriaMetrics, 90 days
kubelet, API server, Traefik, cloudflared,  │                    ▲
the operators, Flux ────────────────────────┘                    │
pods' logs ──▶ vlagent ──▶ VictoriaLogs, 14 days or 20 GiB ◀── Grafana (keeps nothing itself)
the machine's journal ──systemd-journal-upload──▶ ┘              │ SQL as grafana ──▶ keel-db
                                                   the owner's Mac ──tailscale ssh -L──▶ ┘
```

Everything is VictoriaMetrics' operator's custom resources, from two
charts (the operator in `controllers`; the stack in the `monitoring`
layer), in the namespace `monitoring`, `restricted`. node-exporter and
vlagent, which read the host, are in `monitoring-node`, `privileged`, and
hold nothing else. Grafana has no disk and no database: its data sources,
dashboards and plugin come from the manifests, so anything changed in its
pages is gone at its next restart, and a change that should stay is a
commit.

### Opening it

```sh
go run ./tools/ops -tunnel
```

One Tailscale SSH session to the machine, as root, forwarding these to
the Mac's loopback until interrupted. Each is a Service with an address
chosen by hand in the cluster, so the command never has to ask for it;
nothing listens for them on the machine itself, and a rule keeps the
manifests and the list the same.

| On the Mac | What |
|---|---|
| http://localhost:3000 | Grafana: `admin`, with the password in Infisical (`keel-cluster`, `/monitoring/GRAFANA_ADMIN_PASSWORD`) |
| http://localhost:8428 | VictoriaMetrics' own page (vmui), with vmalert's rules and alerts under `/vmalert` |
| http://localhost:9428 | VictoriaLogs' own page |
| localhost:15432 | the database, for `psql` as `reader` ([The database](#the-database)) |
| localhost:9090 | keel's internal listener: `go tool pprof http://localhost:9090/debug/pprof/profile`, the flight recorder, the input log, and the world page at http://localhost:9090/owner/ |

`-tunnel -print` prints the command and runs nothing.

From a phone, or any of the owner's devices on the tailnet, the three
pages and the owner's world page open with no tunnel, over HTTPS, at the
machine's own name on the tailnet, each on a port of its own:

| On the tailnet | What |
|---|---|
| https://keel-prod-1.tail2bec2e.ts.net:3000/ | Grafana, the same sign-in |
| https://keel-prod-1.tail2bec2e.ts.net:8428/vmui/ | VictoriaMetrics' own page |
| https://keel-prod-1.tail2bec2e.ts.net:9428/select/vmui/ | VictoriaLogs' own page |
| https://keel-prod-1.tail2bec2e.ts.net:9090/owner/ | The owner's world page and its controls (see [The owner's tools](#the-owners-tools)), and nothing else of keel's internal listener: the profiles and the input log stay behind the tunnel |

The machine's own Tailscale serves them (`tailscale serve`, set by the
access role from `access_tailscale_serve`; `tailscale serve status` on the
machine lists them): it ends the TLS with a Let's Encrypt certificate for
the machine's name, which it fetches and renews by itself (the tailnet's
HTTPS certificates, enabled once by hand), and passes each request on to
the page's fixed address from the machine, as the tunnel does. It listens
to the tailnet alone, and the tailnet policy lets the tailnet's admins
alone reach each port. A browser that refuses plain HTTP, as a phone's
may, opens these. The name is answered by the tailnet's own DNS: a phone
whose Private DNS names a provider does not ask it, so that setting is
automatic or off. `verify.yaml` checks what is served is the list, and
fetches a page through it with its certificate checked.

The same four also answer over plain HTTP at their fixed addresses
(`http://10.43.0.51`, `http://10.43.0.52:8428`, `http://10.43.0.50:9428`,
`http://10.43.0.54:9090/owner/`, where the rest of keel's internal
listener is too), for a device that uses the tailnet's subnets:
the machine advertises them as routes (the access role,
`access_tailscale_routes`), the tailnet policy approves them and lets the
tailnet's admins alone reach them, each on its port, and each page's
NetworkPolicy lets the tailnet's range (100.64.0.0/10) in on that port:
the packets still come from the device's tailnet address when the
cluster's policies see them, as Tailscale masquerades only afterwards.
The database stays behind the tunnel.

The world page has no sign-in of its own: who may work its controls is
who the tailnet policy lets reach that address, the tailnet's admins,
which is the owner. Through the tunnel that took a Tailscale sign-in
within the last 12 hours (SSH's `check`); served or routed, a device of
the owner's on the tailnet is enough, so such a device is kept locked. The
page answers the machine's name and that address as its `Host`, each with
its port, and no other (keel's `KEEL_OWNER_HOST`, which `TestForwards`
keeps the served name and the forward's address), so its guard still
refuses a name re-pointed there.

### The dashboards

In the folder **Keel**, written for this game (`infra/cluster/monitoring/dashboards/keel/`):

| Dashboard | What it answers |
|---|---|
| Overview | Is anything wrong? What fires, how severe, and when each alert fired in the last day; boats, connections and the tick; the database, and the last WAL, base backup, dump and restore test; the machine's CPU, steal, memory and disk, a pending reboot or update; Flux; scrape targets down |
| Game | How the simulation does: the tick and its phases, ticks late and skipped, boats, connections, joins and closes, the queue's wait, bytes a player a second, data an hour at sea by role, phones' round trip and frame time, the pages' start-up times and errors by build, persistence's oldest unwritten change and inbox, checkpoints, the lease, keel's CPU, throttling and memory, restarts and restores, its warnings and errors |
| Machine | The VM: CPU by mode, pressure, memory, the clock; the root filesystem, what grows on it and when it would be full; disk latency; the network and the month's transfer at today's rate; its upkeep (a reboot required, updates waiting, a newer kernel waiting, AIDE, the units, auditd's log); the journal's warnings; each pod against what it asked for |
| Database | PostgreSQL: connections, transactions, locks, the oldest transaction; tables, dead rows and vacuums; WAL, checkpoints and I/O; keel's pool and its queries' times; the statements that cost the most, and the slow ones with their plans |
| Backups | How far back a restore can go: the last WAL archived, segments archived and failed, WAL waiting on the machine, WAL written a day, the base backups, the dump's and the restore test's runs and results, the archiver's log |
| Edge | What players meet: the tunnel's connections, Traefik's requests by route and responses by code, the limits' 429s, open connections, request times, cloudflared's log, keel's refusals |

And other projects' own, kept as published and pinned
(`dashboards/index.yaml` names each one's repository, commit and
SHA-256): **Machine** (Node Exporter Full), **Kubernetes** (four views),
**Database** (CloudNativePG's), **Monitoring** (VictoriaMetrics, vmagent,
vmalert, the operator, VictoriaLogs). `go run ./tools/dashboards -check`,
in the tests, holds each of the others' files to its record, and every
dashboard to a title, an identifier of its own, and data sources that
exist.

To change one of the game's: edit it in Grafana, **Export → Export as
JSON**, and replace the file; the local cluster shows it after `go run
./tools/cluster -monitoring`.

### The logs

Every container's output and the machine's journal are in VictoriaLogs,
for 14 days or 20 GiB, whichever comes first. JSON lines are parsed: keel's
fields (`level`, `msg`, `build`, a request's `status` and `path`) are
fields there. In Grafana's **Explore**, data source **VictoriaLogs**, or
on its own page, in LogsQL:

```
kubernetes.pod_namespace:keel kubernetes.container_name:keel level:in(WARN, ERROR)
kubernetes.pod_namespace:keel kubernetes.container_name:keel status:>=500
kubernetes.pod_namespace:keel kubernetes.container_name:postgres "duration:"
kubernetes.pod_namespace:keel kubernetes.container_name:plugin-barman-cloud
kubernetes.pod_namespace:keel-restore "restore test"
kubernetes.pod_namespace:cloudflared
_SYSTEMD_UNIT:k3s.service
_SYSTEMD_UNIT:* level:in(emerg, alert, crit, err, error, warning)
_SYSTEMD_UNIT:tailscaled.service "ssh"
```

Add `| stats by (kubernetes.container_name) count()` to count, or pick a
time on the panel.

### The alerts

vmalert evaluates the rules and sends what fires to Alertmanager, which
sends it nowhere: **Overview** lists what fires, with its severity and
what it says, and Grafana's **Alerting → Alert rules** shows every rule
and its state. `Watchdog` always fires; if it is missing, the alerting
itself is down. The rules are beside what they watch
(`infra/cluster/apps/keel/rules.yaml`, `apps/cloudflared/monitoring.yaml`,
`monitoring/rules/`), and each has a test
(`infra/cluster/monitoring/rules/tests/`, run by `go test
./tools/internal/manifests -run TestAlertRules` with VictoriaMetrics'
`vmalert-tool`) that makes it fire and makes it stay quiet.

| Alert | Fires when | What to do |
|---|---|---|
| **GameDown** (critical) | keel has no ready pod for 2 minutes | Its pod and logs; then the database |
| **TickOverrun** (critical) | the tick's 99th percentile is over 25 ms for 5 minutes | Game: which phase grew. Machine: steal, throttling |
| **PersistenceLag** (critical) | a change has waited over 10 s to be written | The database: is it up, is the disk slow |
| **DatabaseDown** (critical) | the database's exporter is gone for 2 minutes | `keel-db-1`'s pod and logs, and CloudNativePG's |
| **WALArchivingFailing** (critical) | a segment failed to archive and none succeeded since, or none was archived for 15 minutes; for 10 minutes | The sidecar's log (`plugin-barman-cloud`); B2's status; the key |
| **DiskFull** (critical) | the disk is over 90% full, or on course to fill within a day | Machine: which volume grows. The database stops when it is full |
| **TunnelDown** (critical) | no cloudflared replica holds a connection for 2 minutes | cloudflared's pods and logs; Cloudflare's dashboard |
| **WorldNextNotReady** (critical) | the next world is not stored six hours before the world's end, for 5 minutes | The world page's runs of `next-world`; keel's logs |
| QueueWaiting | players have waited for a boat for 10 minutes | The tick's time, before raising `KEEL_BOAT_LIMIT` |
| MachineSailorsShutOut | the machine sailors' queue's head has waited 10 minutes while they sail fewer boats than their reserve and the sea has room, for 5 minutes: admission is broken | The world page's queues; keel's logs |
| MemoryNearLimit | a container of keel or the database is over 90% of its limit | Its memory over days; raise the limit in a commit |
| CPUThrottled | keel is throttled in over a tenth of its CPU periods | Game: does the tick suffer |
| ClientErrors | the players' pages report more than one error a minute for 15 minutes | Game: which build; keel's log, `a page's error`, for the messages and stacks |
| BackupStale | no base backup completed in 26 hours | `kubectl -n keel get backups.postgresql.cnpg.io`; the sidecar's log |
| DatabaseConnections | over 80% of `max_connections` are held | Database: who holds them |
| LongTransaction | a transaction is open for over 5 minutes | `pg_stat_activity`; cancel it if it is nobody's |
| TransactionIDAge | the oldest transaction ID is over a billion old | What keeps vacuum from freezing: a long transaction, a slot |
| DumpStale, DumpFailed | no dump in 8 days; a dump's Job failed | Its log; run it by hand once fixed |
| RestoreTestStale, RestoreTestFailed | no test passed in 8 days; a test's Job failed | Its `restore test` line says which check; run it by hand once fixed |
| DiskHigh | the disk is over 80% full | Machine: what grows |
| CPUSteal | over 10% of the CPU is stolen for 15 minutes | If it lasts, the provider |
| MemoryPressure | tasks wait for memory over 10% of the time | Machine: who uses it |
| TransferOnCourse | the month's transfer is on course past 80% of 16 TB | Game: bytes per player |
| ClockOffset | the clock is over 50 ms off | `chronyc tracking` on the machine |
| RebootPending | a reboot has been due for a week | `machine` with `apply` and **reboot** |
| UpdatesPending | security updates have waited 3 days | unattended-upgrades' log, in the journal |
| KernelWaiting | a kernel newer than the one booted has waited 14 days | Try it, then move `updates_kernel` ([Reboots and upgrades](#reboots-and-upgrades)) |
| IntegrityChanged | AIDE found files changed | Its report in the journal; an update explains most |
| PodRestarting | a container restarted more than three times in 15 minutes | Its logs; `kubectl describe` |
| JobFailing | one of keel's jobs has failed for half an hour with no run that succeeded | Its runs on the world page, each failure's reason |
| FluxNotReady | a Flux object is not ready for 15 minutes | `flux get all -A` |
| SecretNotSynced | an `ExternalSecret` is not synced for 15 minutes | Its conditions; Infisical |
| CertificateExpiring | a certificate expires within 14 days | cert-manager's `CertificateRequest` |

Each alert's own description, on the Overview and in Grafana, says the
same with the numbers of the moment.

**To silence one** (a known cause, being worked on): Grafana, **Alerting →
Silences**, choose the Alertmanager **Alertmanager**, **Add silence**, with
a matcher on `alertname` and an end. A critical alert that fires hides the
warnings it explains by itself (the game down hides its queue; the
database down hides its other alerts). A silence lasts until its end, or
until Alertmanager's pod is replaced: it has no volume.

**To send them somewhere** later is a receiver and a route in the stack's
values (`alertmanager.config`), its address or token an `ExternalSecret`
in `monitoring`, and a NetworkPolicy letting Alertmanager out. Until
then, `Watchdog` is what an outside check would listen for.

### What it costs

The requests and limits are in the stack's values
(`infra/cluster/monitoring/stack/release.yaml`), halved for the local
cluster. To keep the number of series small, the API server's histogram
buckets are dropped at the scrape, and the scheduler, controller manager,
etcd and kube-proxy, which k3s runs inside one process, are not scraped
apart. The **VictoriaMetrics - single-node** dashboard shows the active
series and what each scrape adds; VictoriaLogs' its disk.

## Reboots and upgrades

The machine installs its security updates every day by itself
(`unattended-upgrades`) and never reboots by itself. Two things in the
cluster finish the job, each in a two-hour window in the US night, UTC,
on different days, both before a world begins closing on Thursday
evening in New York and days from its end. Both are in production alone.

**Kured**, Wednesdays 08:00 to 10:00: when an update left
`/var/run/reboot-required`, and no alert fires but `Watchdog`,
`RebootPending`, `UpdatesPending` and `KernelWaiting`, it drains the node
and reboots the machine. It asks the metrics store, for the series `ALERTS` that vmalert
writes there; an answer it cannot get counts as an alert. The drain stops
keel as a deploy does, with its bell and its last checkpoint, and the
database after it. The game is away for about two minutes (2 min 9 s on
the local cluster, from the drain to keel ready), which is longer than a
checkpoint is good for (60 s, [Restarts and deploys](#restarts-and-deploys)):
unlike a deploy, a reboot starts the sea empty. Accounts and sailors are
untouched; players join again. A drain not done in ten minutes leaves the
machine up. `RebootPending` fires when a reboot has been due
for a week, so through a whole window; why is in Kured's log
(`kubernetes.pod_namespace:kured`). To reboot now: `machine`, `apply`,
**reboot** ticked. To hold reboots for a while (an event), remove the
day from `--reboot-days` in a commit
(`infra/cluster/infrastructure/controllers/kured/kustomization.yaml`).

**The kernel** a reboot comes back on is the one the playbook's updates
role names (`updates_kernel`, in
`infra/ansible/roles/updates/defaults/main.yaml`), not the newest
installed: GRUB is pinned to it. A newer kernel installs itself and
waits. On 2026-11-04 Kured rebooted into 7.0.0-42, whose AppArmor
refused every signal a container sent, even to itself; Postgres's
connections hung and the game was away for 24 minutes. `KernelWaiting`
fires when a newer kernel has waited two weeks. To move to it, boot it
once on the local cluster's VM and check a container can signal itself:

```sh
limactl shell keel-local -- sudo grub-reboot 'Advanced options for Ubuntu>Ubuntu, with Linux 7.0.0-42-generic'
limactl shell keel-local -- sudo reboot
kubectl run sig --rm -i --restart=Never --image=busybox -- sh -c 'kill -URG $$ && echo ok'
```

`grub-reboot` boots it once; the next reboot comes back on the VM's
default. Then name it in `updates_kernel` in a commit and run `machine`,
`apply`, **reboot** ticked.

**The system-upgrade controller**, Thursdays 08:00 to 10:00: a `Plan`
(`infra/cluster/clusters/prod/configs/upgrade-plan.yaml`) names the k3s
version, the same as `infra/k3s/release.yaml`'s, and the upgrade image by
digest; a test keeps them equal, and Renovate raises them together, a new
minor version only after a tick on its dashboard. When the release
production follows names a newer k3s than the machine runs, the
controller cordons the node, replaces k3s's binary and restarts it. The
node is not drained: k3s restarting leaves every container running, so
the game does not pause. The playbook's k3s role upgrades too, whenever
`machine apply` runs first.

```sh
kubectl -n system-upgrade get plans,jobs
kubectl get nodes -o wide          # the version it runs
```

Both need more than `restricted` allows (the host's process and mount
namespaces), so each has a namespace of its own, `privileged`, that holds
nothing else. Both come from their projects' release manifests, kept as
published ([Who signed it](#who-signed-it)).

## The game's page

The game's page, `/`, is the player's boat at sea, sailed with two thumbs or
the keyboard. While the scene and the physics module load, the page asks
`GET /api/me`: a returning player goes straight to sea; a new one gets the
**start screen** over the loading sea, with a name to give, a sailor drawn
at random from the catalog (drawn again with ⟳) and **Set sail**; when the
server cannot answer, the page says "Back soon" and asks again, waiting
longer each time. A refused name is explained in words beside the field;
the page itself checks only its length. The menu shows "Sailing as" and
the name. The controls listen only once at sea, so typing a name steers
nothing. Every name a player wrote is shown as text in a `<bdi>`, so a
right-to-left name cannot reorder what is around it
(`client/src/ui/player.tsx`).

At sea it is still the **offline sandbox**: one Jolly boat, stepped by the physics module in the page, in
weather it makes itself by the server's rules, with nothing to correct it.
It starts at the disk's centre, at rest, heading 090°, the helm centred and
the sheet half out, in a spell of the commonest regime (`trade`), drawn as
the server draws one; with `?wind`, `?sea` or `?test` it is in a steady
wind, 10 knots from the north unless told otherwise, so the tests of other
things and their pictures stay in one wind. The developer page is
`/dev.html`. Query strings:

| Query | What |
|-------|------|
| `?sandbox` | The offline sandbox alone: no server, no session, no start screen. The browser tests of the scene use it |
| `?boat=keelboat` | The sandbox's boat: any of the catalog's boats, by its id (the first if the catalog has none of that id). Every kind is prepared in the module; the developer panel changes it |
| `?crew=5` | That many people aboard the sandbox's boat, its capacity at most, each in a look of their own, the same at every load, every sixth a machine; with more than one, the second holds the controls (below) |
| `?wind=12,45` | The sandbox's wind, steady: knots 10 m up, and the degrees it comes from |
| `?weather=stormy` | The sandbox's weather: one of the catalog's regimes (`settled`, `trade`, `unsettled`, `stormy`), or `steady` |
| `?dev` | The developer panel (a lazy import, outside the first download); see below |
| `?backend=webgl2` | The WebGL 2 back end, even where WebGPU is offered |
| `?tier=low` | A tier held, `high`, `medium` or `low`, no better than the back end's; adaptive quality off (see [Tiers and adaptive quality](#tiers-and-adaptive-quality)) |
| `?compat` | A WebGPU device held to compatibility mode's limits |
| `?sea=gale` | The sandbox's wind by the sea it raises: `calm` (6 knots), `breeze` (12), `fresh` (20) or `gale` (34), from the north |
| `?view=bands` | A camera preset: `chase` (the default), `sea` and `bands` (the waves rendering's "Sea states" and "Two bands" views, for a boat heading 330°), `aboard`, `high` |
| `?test` | The hooks the browser tests drive, on `window.keel` |

### Sailing

| Control | Touch | Keyboard and mouse |
|---------|-------|--------------------|
| Helm | The arc bottom left: drag left to turn the bow to port, right to starboard, relative to where the thumb lands (140 px is the full travel). A double tap centres it | ← and → (or A and D), the full travel in 0.6 s while held; C centres it. Tabbed to, its own ← and → |
| Sheet | The slider bottom right: drag up to trim (haul in), down to ease, relative to where the thumb lands (160 px from hauled in to let fly). Its name and its ends' words are the boat's (the catalog's `controls.sheet`: "Sheet", Trim and Ease on the Jolly boat and the keelboat) | W trims and S eases, the whole range in 2 s while held. Tabbed to, → and ↑ trim, ← and ↓ ease, Page Up and Page Down a tenth at a time |
| Reef | The brass Reef key at the sheet's top (held sideways beside it, toward the boat): a tap reefs one more, its face the reef asked for in the boat's words (`controls.reef`: Full sail, One reef, Two reefs); once reefed a second key, Shake, beside it (upright over it) shakes one out. The crew takes the catalog's `reefTime` a reef; the case's last line names the reef the main has. On a boat whose main does not reef, no key | R reefs one more, F shakes one out |
| Autopilot | The button between them: on at the boat's angle to the wind, and its dial; touching the helm takes the helm back | P on or off; Q and E turn its target a degree to port or starboard, ten with Shift; T tacks, G gybes; the helm's keys take the helm back |
| Reef | The Reef key (`Game.reef.set(level)`) | R takes one more reef, F shakes one out (Shift and R too, since F flies the free camera where it may); the crew takes the boat's reef time a level, and the reef goes out in each `Input` |
| Camera | Drag on the sea to swing it round and up or down; pinch for its distance (5 to 80 m). It eases back behind the boat 5 s after the last touch | Drag with the mouse; the wheel for the distance |

Both controls take a thumb each at once. Each shows its target (the knob)
and, faintly, where the rudder and the sheet really are, since they follow
at the rates the catalog gives (the rudder 0.25 s for its full travel, the
sheet 2.5 s to haul in and 1.0 s to ease). The tiller on the model moves the
real way: to port when the bow turns to starboard. The helm stays where it is
let go; the menu's "Centre the helm when let go" returns it to the centre.
While the sailor is out of the boat after a capsize, the physics ignores the
controls: they are dimmed, a line under the instruments says what the sailor
is doing, and the targets set meanwhile apply once the sailor is back.

Each control is rounded to 1/1024 of its range before the physics sees it
(`src/input/quantise.ts`), the resolution the server will receive.

The menu (☰) holds this device's settings, kept in `localStorage`: the frame
rate (60, or 30 to save battery), sound, the beginners' overlays (**wind**:
the true wind's arrow on the water upwind, the apparent wind's above the
masthead, and a dashed ring round each gust heading for the boat; **sail forces**: drive and side force at the sail's centre of
effort, and a clinometer), and the helm's release.

On a small phone held upright the sheet is 150 px tall (160 on a screen
420 px tall or less, 196 otherwise), so that the Reef key and its Shake
stand over it below the keys under the pocket chart; a drag moves the
sheet as far whatever its track's length. `e2e/layout.spec.ts` holds the
keys at 44 px, on the sheet's top or beside it, covering nothing, on its
five phone screens and the tests' (and the keelboat framed on every one).

### Reading the screen

What a keyboard, a screen reader, a reader's larger text and less motion
get of the game; `e2e/a11y.spec.ts` checks it in the browser.

**Keys go to what has the focus** (`client/src/input/focused.ts`). Typing
in a field, the game's keys are not heard. The helm and the sheet are
sliders (`role="slider"`, a tab stop each): focused, they answer their own
arrows (table above), and the other keys do as anywhere. On a key, a list
or a window the keyboard reached, the game's keys stand aside, so the
arrows, Space and Enter do what they do there, and Escape still closes
what is open. On the scene or the page, and on a key a pointer pressed
(which keeps the focus but not its ring, `:focus-visible`), the game's keys
work as everywhere. The helm's `aria-valuetext` is the rudder asked for
("Helm 12° to port", "Helm amidships", from the boat's `rudderAngle`),
written as the whole degree changes; the sheet's, its percentage and what
the sail wants ("Sheet 50%, luffing: trim in").

**Questions and windows** (`client/src/ui/modal.ts`, one rule for all):
each is `aria-modal`, takes the focus as it opens (a window on its first
key or field; a question, `role="alertdialog"`, on the key that changes
nothing: Stay, Stay aboard, Keep it, Cancel), closes on Escape (the one
opened last, so a window over a window closes alone) and gives the focus
back to what opened it, or to the menu's button or the pocket chart where
that is gone. While a question is asked, the rest of the page is `inert`:
the scene, the case, the controls. The menu, the full chart (Escape puts
away a box open on it first), the race's windows and races ashore's are
windows; the way home, leaving the water to watch, going ashore, a block
and taking the boat out are questions. A component tested by calling it
as a function stays free of hooks: `Modal` (drawn beside it) or
`modalRef` (made by its owner) apply the same rule.

**Live words.** The race line's live words are its events alone, each
once, in a hidden status line: the start, over the line, every call (a
mark rounded, over early, a bump) and home (`RaceLive` in
`racelinewords.ts`). The countdown, bearing and distance change every
moment and are not read out. Every other status line (the sailor's, a
bump's verdict, the connection's, the notices, the clock's hour) changes
only on an event.

**Less motion** (`prefers-reduced-motion`): the camera does not sway or
shake at a bump, the lightning does not pulse, the cover, the case and the
chart's streaks keep still, the pushers, keys and controls change at once
with no turn or fade, and the crews keep their clips still
(`render/sailors/still.ts`, read every frame, so a change made while
playing is followed).

**Text size.** The screens for reading follow the browser's text size:
the start screen, the menu (and the account page in its place), the
windows (the log, the news, races ashore's and the race's windows, the
list of sailors to watch and its card, sailing together's windows), the
questions and the notices. Their words are in `rem` from the page's root,
which is left at the browser's 100%; at its default 16 px every size is
what it was in px. The case, the control head, the helm, the sheet, the
pocket chart, the race line and bar, the plates and the chart's own parts
keep their px. A rule shared by both writes its size in `--text`: `1px`
in `.hud`, `0.0625rem` on each screen for reading (the plate's keys, the
menu's and a window's, sailing together's). Keys stay the head keys'
40 px tall whatever their words. `e2e/layout.spec.ts` runs its checks of
the screens for reading again at 20 px (Chromium's `Page.setFontSizes`
over the DevTools protocol), on a small phone held either way and the
tests' screen. To look at one: Chrome's settings, Appearance, Font size,
or `chrome://settings/fonts`.

**The automated check** (`e2e/a11y.spec.ts`, a page project's file):
`@axe-core/playwright` on the start screen, the screen at sea (the
barometer out, the control head open), the menu, the question before going
home, the log and the news, under reduced motion, failing on any serious
or critical finding; and the instruments read by name and state with
`getByRole` (the case's pushers, the helm and the sheet with their words,
the control head, the night light's slider). No rule is turned off;
`label-content-name-mismatch` is checked apart without the dials (their
drawn figures are a picture) and the control head's levers (their halves'
legends mark positions; the state is `aria-pressed`). A rule turned off or
a part left out is named in the spec with why.

### The frame

| File | What |
|------|------|
| `client/src/game/cap.ts` | Draws on every n-th animation frame, n the smallest whole number that brings the display's measured rate (the median of the last 30 intervals) within the cap: 120 Hz draws at 60, 90 Hz at 45, 144 Hz at 48. Every drawn frame stays on screen for the same number of refreshes |
| `client/src/game/loop.ts`, `clock.ts` | Fixed steps of 1/30 s taken out of real time, at most four a frame (the rest of a stall is dropped); world time is steps ÷ 30 plus the fraction drawn |
| `client/src/predict/blend.ts` | The state before and after the latest step; the boat is drawn between them, the heading the short way round |
| `client/src/game/driver.ts`, `client/src/sandbox/` | The boat driver: controls in, states and `Out` to draw. The sandbox is the offline driver |
| `client/src/game/game.ts` | The frame: keys, steps, the pose, the instruments, the sound. Input events only move targets; the frame reads them. The frame allocates nothing |
| `client/src/render/camera.ts` | The chase camera: its yaw follows the heading through a critically damped spring (ω = 4 s⁻¹, 12 with reduced motion); it rises and falls with the boat's heave, over half a second, but not with its heel or pitch, and stays 1.6 m above the sea under the boat; its distances and the height it looks at scale with the boat's size |
| `client/src/render/boat.ts`, `sailshape.ts`, `telltales.ts`, `pennant.ts`, `sailor.ts` | The boat from the physics, as its kind's model: lifted by its heave, pitched and heeled about its centre of gravity; the boom, rudder and tiller; the sail's twist from `Out.Twist`, camber from `Out.Flattening`, rippling where a strip luffs; a headsail (the model's `jib`, its node at the tack, `extras.rake` how far aft of it the head is) shaped the same way from `State.Jib`, `Out.JibTwist` and its flows, each height's chord turned about its point on the raked stay; a reefed main drawn to `Out.ReefShare` of its luff (below); the telltales from each strip's flow (attached: both stream aft; luffing: the windward one lifts; stalled: the leeward one droops; aback: both stream forward); the pennant downwind of the apparent wind at the masthead; the sailor by mode |
| `client/src/render/overlays.ts` | The beginners' arrows, each its own shape with a label |
| `client/src/ui/` | The screen at sea in Preact: instruments, sailor line, helm, sheet, menu. Words and numbers are signals written at most ten times a second; what moves every frame moves by `style.transform` |
| `client/src/audio/` | Sound, synthesised with Web Audio from the recipes in `art/sound/` (below) |

**A reefed main** is drawn short. Where its model has a row of vertices at
each reef's height (`1 − reefs[n]` of the luff: the keelboat's slab reefs
at 0.15 and 0.30), the cloth above the row comes down to the boom keeping
its shape, the cloth below gathered along the boom in a fold, and the
cloth carries its reef points painted along each row. Where it has none
(the Jolly boat's reefs are the ILCA 6 and ILCA 4 rigs) the whole sail is
drawn smaller, its luff and chord alike. The own boat's share is
`Out.ReefShare`; another boat's, the catalog's `reefs` at the level the wire
sends. At full sail the shape is the one it was.

**Every kind** (`client/src/render/scene.ts`): the own boat is drawn, and
the predictor and the sandbox step it, as the kind its Welcome names (the
sandbox's `?boat=`, or the panel's); a change of kind goes through the
cover, as any other change of boat, the gate waiting for the new boat's
sailor. Each kind's lanterns, hull and wake are its own (below); the chase
camera's distance and the height it looks at, and the shadow map's box,
scale with the boat's length or its masthead's height, whichever is the
more, against the catalog's first boat's (`sizeOf` in `camera.ts`): about
1.4 for the keelboat.

**People aboard** (`client/src/render/sailors/crew.ts`): when others are
aboard the boat in view (the connection's `crew`), whoever holds the
controls is its sailor at the helm, in their look, as the one sailor is
drawn otherwise; the skipper, while another holds them, stands at that
one's station; everyone else at their seat's (the catalog's `stations`).
The sail's machine mark stays the skipper's. The people are posed once and
drawn still and rigid, each level in one instanced draw however many looks:
the nearest 12 within 60 m of the camera as their looks' deck level,
skinned once on the CPU (the clips' `helm` seated, `standing-idle`
standing); the rest as their looks' far level, stood up for a standing
station by moving each of its vertices with the bones of the deck level's
vertex nearest it seated. Each level's figures are triangle lists in a
float texture its vertex stage reads by vertex and instance, so an
instance runs its level's largest figure's vertices, those past its own
folded away. The fleet's looks' layered atlases colour them. From the
tall ship's chase camera her forty are all far: one more draw (and its
shadow's), some 11,500 triangles.

```sh
# https://localhost:5173/?sandbox&boat=tall-ship&crew=40   forty aboard the tall ship
# https://localhost:5173/?sandbox&boat=keelboat&crew=5     five aboard the keelboat
# https://localhost:5173/?sandbox&boat=keelboat        the keelboat in the sandbox: R reefs her, F shakes a reef out
# https://localhost:5173/?sandbox&boat=keelboat&dev    with the panel, to change the boat
# https://localhost:5173/?sandbox&boat=keelboat&sky=midnight   her tricolour lit at the masthead
# https://localhost:5173/?sandbox&boat=skiff           the skiff: bear away past 105° and her crew sets the gennaker
# https://localhost:5173/?sandbox&boat=beach-cat       the beach cat: her windward hull flies in a breeze; bear away in a gust and her bows bury
# https://localhost:5173/?sandbox&boat=yacht&crew=8     eight aboard the yacht: her helm at the windward wheel, three on her bench, four on her rail
```

### The developer panel

`?dev` adds a panel: the sandbox's weather (steady, or one of the catalog's
regimes, as a server's developer holds one), its wind at mid-disk (knots and
the direction it comes from), a regime's gusts and its shifts each on or
off, and the wind at the boat (the mean, the wind with its gust, the gust
factor, the gust field and the veer); the sea follows over minutes, as the
server's does;
the sea at once in one of four states (the buttons set the wind to 6, 12, 20
or 34 knots and raise its sea); another fetch than open water's; a second
wind to the east of the boat, so that two seas meet and blend; flat water;
a swell of its own (`?swell=height,period,from`, e.g. `?sea=breeze&swell=0.6,6,270`;
`?weather=storm` brings a storm 45 minutes off, whose swell comes first);
the sea's parts at the boat (the wind sea's and the swell's Hs and period,
the current's factor and the lee's);
the boat: any of the catalog's (sailed from the start), reset to the start,
placed at a position and heading, or jumped to the rim; time, paused, stepped once or slowed to ½ or ¼; the live
`State` and `Out`; camera presets; the back end, render scale,
tile pass and antialiasing; the quality: the rung of the ladder (any can be
chosen), adaptive quality on or off, the detail band, the foam and the
wakes each on or off, and the last steps adaptive quality took; and the
frame statistics: the interval between drawn frames (median and 90th
percentile over 2 s), the main thread's work per drawn frame, the display's
measured rate and the divisor drawn at, GPU time where the device has
timestamps, draw calls, compute dispatches and triangles; the detail band
and the wind under the boat it follows; and the sea under the boat: its
significant height, its peak period and how many waves are summed. **Check
the sea** runs the server's sea file through the page's module and GPU and
says how far each is from it (see [Waves](#waves)). Its sky part sets the
hour, the moon and the sky's speed, offline and online (see
[The sky](#the-sky)).

### Recording a sail

While the panel is open the sandbox records the sail, from the moment the
panel opened or the last reset or placing: the starting state, the spells of
weather in play, and each change of control, weather or sea with the step it
applied to, in the sea the wind had raised when the recording began. **Download the sail** saves
it as a scenario file in the golden tests' format, with `end`, the state the
sandbox reached. To make it a test, put it in
`internal/physics/testdata/recordings/`: `go test ./internal/physics -run
Recordings` replays every file there and must reach `end` bit for bit, and
`go test ./internal/sim -run SandboxRecordings` sails it through the server's
tick (unless its sea was set by hand: another fetch, two winds, or flat
water, which the server's sea cannot be). Or
copy its scenario into `scenarios.json` and rewrite the golden file.
`sandbox-sail.json` there is a scripted sail the client's tests record and
compare (`UPDATE_RECORDING=1 npx vitest run src/sandbox` rewrites it after a
deliberate change to the physics).

### The screen kept on, and the home screen

**The wake lock** (`client/src/boot/wakelock.ts`). From the reveal, while
the connection is at sea (sailing, aboard or watching) and the page is in
sight, the page holds a screen wake lock, so a boat on the autopilot or a
sailor watched keeps the screen on. The browser lets it go when the page
is hidden; it is taken again when the page is back in sight, and looked
at every 5 s. It is let go while the connection is not at sea (the
world's end, a connection lost) and when the full chart or the menu (or a
panel it opened) has stood open and untouched for two minutes; a touch or a key takes it
again. The start screen never holds it. A refusal, or a browser without
the API, is silent. There is no setting.

**The home screen** (`client/src/boot/homescreen.ts`,
`account/homeoffer.tsx`). A day of play is a Set sail on a local date not
counted before, kept in `localStorage` as `keel.homeScreen`
(`{"days":2,"last":"2026-11-16","done":false,"shown":""}`). From the
third day, when
the game is not installed and the browser can install it (Chrome has
fired `beforeinstallprompt`, which the page keeps and whose own banner it
holds back; or Safari on an iPhone), the player's own panel shows "Play
from your home screen, without the browser's bars." under Set sail, with
**Add Keel** (Chrome's own question; on an iPhone, the menu's three
steps in its place) and **Not now**. Either, or the game installed
(`appinstalled`), puts it away for good (`done`). It is offered once:
the date it is first shown is kept (`shown`), it stays for a reload that
day, and, left unanswered, it is not shown on a later day. In the menu, once
Chrome has offered, an **Install** key asks its question; it goes once
answered, until Chrome offers again. To see the offer, set
`keel.homeScreen` to two days before today from the browser's console
(on a phone, through remote DevTools) and reload; in desktop Chrome a
test can dispatch its own `beforeinstallprompt` (`e2e/lifecycle.spec.ts`
does).

**The back/forward cache.** Nothing keeps the page out of it: there is no
`unload` handler, the page is `no-cache`, not `no-store`, and `pagehide`
closes the game connection, which `pageshow` opens again when the page
comes back from the cache. `e2e/lifecycle.spec.ts` goes to the rules and
back at sea and finds the same page sailing the same boat (Playwright
turns Chromium's cache off; that file turns it on).

### How it is drawn

| File | What |
|------|------|
| `client/src/render/renderer.ts` | `WebGPURenderer` on WebGPU, on WebGL 2 otherwise; the render scale and output buffer by back end; a lost device or context makes a new renderer on a new canvas |
| `client/src/render/stage.ts` | The camera, the frame and its cap, the post-processing (the output transform, then FXAA or SMAA) |
| `client/src/render/coords.ts` | World (x east, y north, float64) to scene (x east, y up, z south); the floating origin, always on a tile centre, moved when the boat is 500 m from it |
| `client/src/render/materials.ts` | **The material factory. Every material is made here**, so every one carries the dome's bend: the world drops by d²/2R from the boat, R = 2,500 m. The sky is the one kind without it. A browser test walks the scene and fails on any other material |
| `client/src/ocean/hex.ts` | The lattice: hexagons 4 m across the flats, corners east and west, one centred on the disk's centre, named by axial (q, r); the field of 5,101 tiles within 150 m; the tile hash, the same on the GPU |
| `client/src/ocean/phases.ts`, `wave.ts` | The boat band: the physics module's waves and the amplitudes of the sea areas about the boat, laid out for the GPU; their phases at the floating origin reduced in float64 on the CPU each frame; the sum on the GPU, blended between areas (see [Waves](#waves)) |
| `client/src/ocean/tilepass.ts`, `tiles.ts` | Each tile's plane (height and slope at its centre, with the dome's drop and slope) computed once a frame into a float target, one texel per tile; every vertex of a tile reads the same texel, so the tile is a rigid flat slab. Without float render targets the vertex stage computes the same plane |
| `client/src/ocean/seamaterial.ts`, `far.ts`, `client/src/render/sky.ts` | The sea's look (seams, bevels, tint, the detail band and the foam held in each tile, crests lightened by their height against the sea's own, Fresnel, sun, haze), the far sea out past the horizon, the sky |
| `client/src/ocean/spectrum.ts`, `field.ts`, `detail.ts`, `under.ts` | The detail band: its spectrum, its fields on the CPU, the transform in compute passes or the low tier's loop, and the sea under the boat it follows (see [The sea's look](#the-seas-look)) |
| `client/src/ocean/look.ts`, `foam.ts`, `pattern.ts`, `foammap.ts`, `turn.ts` | The look's numbers and the foam by Beaufort force; the foam's sources, cover and margin; the lace and noise texture; the wakes; patterns laid over the world and turned to the wind |
| `client/src/render/quality.ts`, `shadows.ts`, `spray.ts` | The tiers, the ladder and adaptive quality; the sun's shadow map; spray |
| `client/src/ocean/hulls.ts` | No water inside a hull: the sea's fragments within a hull's volume are left out |
| `client/src/game/float.ts` | The other boats' heave and pitch, from the sea drawn under them |
| `client/src/render/boat.ts` | Loads a boat's model and its sailor from the catalog's art, replaces their materials with the factory's |

### The build's id

The image's `BUILD` (the commit's first 12 characters, `release.yaml`)
reaches the page: the `Dockerfile`'s client stage sets `KEEL_BUILD` from
it, and Vite defines it in the page (`client/src/boot/build.ts`, `"dev"`
from the development server or a build without it). The page's hello sends
it, so keel's logs name the page's build, and the service worker names its
caches by it. `GET /api/version` answers the server's.

### The service worker

A built page keeps the game on the phone with a small service worker of
its own, `client/src/sw/` (no library), built by Vite to `dist/sw.js` by
`client/build/sw.ts`. The build writes in its build's id and the files
the page can reach from `index.html`, lazy ones too, read from Vite's
manifest (`build.manifest`, written to `dist/.vite/`, which keel never
serves): the **code** (scripts, workers, WebAssembly, style sheets and
fonts, about 320 files and 1.7 MB gzipped) and the **art** (models,
portraits, images, sounds).

It answers only what it knows:

| Request | Answer |
|---------|--------|
| A navigation to `/`, with any query but `s` | The network first; after 3 s, a failure or a server error (5xx), the page this build kept, which says "Back soon" itself until the server answers |
| A navigation to `/?s=…` (a skipper's link) | Never from the worker: the server's own answer, with its `no-referrer` header |
| `GET /assets/*` | The caches first (this build's code, the previous build's, the art), else the network, and kept: a file of the build's code with its build, anything else in the art cache. A request for a range goes to the network |
| The icons and `manifest.webmanifest` | The kept copy at once, a fresh one fetched and kept for next time |
| Everything else | Untouched, as if there were no worker: `/api/`, `/ws`, `/w/` (the mesh worker keeps the land's chunks itself, `chunks-<world>`), `/oauth/`, `/passkey/`, `/account/`, `/signin/`, `/mcp`, `/report`, `/sw.js`, the other pages, other sites, anything but `GET` |

Its caches:

| Cache | Holds |
|-------|-------|
| `keel-code-<build>` | The page at `/`, its icons and manifest, and every file of the build's code, fetched when the worker installs, at low priority (most from the browser's own cache, since the page has just loaded them). A file the previous build kept under the same name is copied, not fetched. The page at `/` must name the build's entry script, or a deploy is under way and the install fails, leaving no cache, to be tried at the next visit |
| `keel-art` | The art, as it is used, for every build |

**When.** The page registers `/sw.js` once the world is revealed, or after
20 s on the start screen, whichever comes first, so it never competes with
the first download; only in a built page, never under Vite, `?test` or
`?sandbox` (`client/src/boot/sw.ts`, one function, `register()`, its
address made by the page's Trusted Types policy: see
[The page's policy](#the-pages-policy)). Where the game runs installed (from
its icon), the page asks once for persistent storage
(`navigator.storage.persist()`), granted there without a question.

**Updates.** A new build's worker installs at the next visit, takes over
at once (`skipWaiting`, `clients.claim`) and, as it activates, keeps the
previous build's code cache (the one made last before its own) and
deletes older ones; the art cache drops what the new build does not name.
So a page open across a deploy keeps opening its lazy screens from the
previous build's cache, and its next load is the new build. A page closed
with 4002 (an older protocol, catalog or physics) tells a waiting worker
to take over before it reloads. A page with no worker, or two deploys old,
whose lazy screen (the log, the news, a race's window, a sailor's look, a
watch) fails to load asks `/api/version`: if the server's build is not its
own, it shows **"The game was updated. Reload to carry on."** with
**Reload**, where the notices are at sea and at the top of the start
screen (`client/src/ui/updateline.tsx`, its words in `updatewords.ts`). It
never reloads by itself while the player sails. With the network down it
says nothing, and the screen asks again when next opened.

**The off switch.** A broken worker stands between players and the fix,
so it can be switched off by a build: `KEEL_SW=off` (the image's build
argument `SW=off`: change its default in the `Dockerfile` to release one)
builds a `sw.js` that takes over at once, every open page with it (so the
worker before answers nothing more), deletes every `keel-` cache (again
3 s later, after what the worker before was answering), and unregisters
itself; and a page that registers nothing and takes every registration
and `keel-` cache away itself, whether or not a worker still answers it.
The page does not wait for the new `sw.js` to take over: a browser lets a
worker take over only once the one before has no work in hand, and one
answer that never ends keeps the worker before for minutes. The new
`sw.js` is for a page the worker before still answers from its kept copy.
Browsers check `/sw.js` at every visit, past their HTTP cache
(`updateViaCache: 'none'`), so it reaches every phone that comes back. Building with the worker again later turns it back on.

**Seeing it.** In Chrome, DevTools' Application panel: Service workers (the
worker and its state; "Update on reload" for trying changes) and Cache
storage (the `keel-` caches). On a built page served by keel (below), a
second visit's Network panel shows the page's files "(ServiceWorker)".
Safari deletes a site's workers and caches after seven days without a
visit (apps on the Home Screen keep theirs), so a weekly player may
download the game again.

**Testing it.** Vitest holds the worker's routing table (a skipper's link
never from the cache, `/api/` and the rest never touched), its install,
its answers and the clean-up keeping the previous build, against a fake
CacheStorage and `fetch` (`client/src/sw/worker.test.ts`); the lists the
build writes in (`client/build/sw.test.ts`); and the update line. In the
browser, only a built page has the worker: `kept.spec.ts` in the `built`
project (see [The built page and its first download](#the-built-page-and-its-first-download))
sails one sailor through a return visit (served through the worker, under
100 KB on the wire before the reveal, the land's chunks and the game's
connection apart; both visits' tables in the job's summary), a deploy
(keel restarted on the next build, `e2e/nextbuild.ts`: a copy of `dist/`
with every asset renamed and the build's id changed, since a second build
of the same tree names most files as the first did; the open page opens
the log and the news from the worker, and its reload runs the next build
with the first's code kept) and the off switch (keel restarted on a build
made with `KEEL_SW=off`, the worker before held busy by a file the test
never answers: after a navigation no worker and no `keel-` caches). By hand: `npx vite build`, then `go run ./tools/e2e -client
client/dist` and `http://localhost:18088/` in Chrome, DevTools open as
above.

### The page's policy

Every page the `play.` listener serves by name sends a **Content Security
Policy** and `X-Frame-Options: DENY` (`internal/api/policy.go`). The
policies are built when keel reads the page's files at start
(`api.OpenPage`, `Page.register`): each inline `<style>` (today the
game's cover, in `index.html`) is allowed by the SHA-256 of its text as the
build wrote it, so an edit to the cover changes its hash with it. Nothing
else inline is allowed: no inline script, no `style` attribute, no
handler. Each page gets one of three:

| Page | Policy |
|------|--------|
| The game, `/` (`index.html`) | `default-src 'none'; script-src 'self' 'wasm-unsafe-eval' <check>; worker-src 'self' blob:; connect-src 'self' wss://<play host> blob:; img-src 'self' blob: data:; style-src 'self' 'sha256-<cover>'; font-src 'self'; manifest-src 'self'; frame-src <check>; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; require-trusted-types-for 'script'; trusted-types keel default` |
| `sailors.html`, `sounds.html`, `dev.html`, `report.html` (and `/report`) | The same without the human check's origin and `frame-src` |
| `rules.html`, `safety.html`, `privacy.html` (no script) | `default-src 'none'; style-src 'self' <hashes>; img-src 'self' data:; font-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'` |

A page is one with script when it holds a `<script>` element. `<play
host>` is `KEEL_PLAY_ORIGIN`'s host, `ws://` for an `http://` origin
(tests); `<check>` is the human check's origin (`api.Config.CheckOrigin`),
left out with no check. `worker-src blob:` is for workers the page makes
from `blob:`s of its own (the capability probe's); `connect-src blob:` for
the textures inside the sailors' models; `'wasm-unsafe-eval'` for the
physics, meshopt's decoder and the Basis transcoder. No `'unsafe-eval'`:
three.js's `KTX2Loader` builds its transcoder's worker as a `blob:`, which
would keep the page's policy, and the transcoder (Emscripten's embind)
makes its functions from strings, so every sailor's texture would fail.
`client/src/render/sailors/transcoder.ts` has the loader start each worker
from a file of the page's own instead, `transcoderworker.js`, which runs
that `blob:` (only a `blob:` of this origin, named in the page's first
message to it) under no policy, as every worker started from a file of the
page's is. The `blob:` is not named in the `#` of the worker's address: a
worker whose file the service worker answers from its cache has the kept
answer's address, without the `#`, and that is every visit after the
first. The approval page (`internal/oauth`), the world page
(`internal/owner`) and the agreement page (`internal/agreement`) keep
policies of their own; `Page.Serve`, which serves the first two, sends
none. The page's other files (assets, icons, `sw.js`) send none either: a
worker started from a file of its own has no policy, and one started from a
`blob:` has the page's.

**Trusted Types.** The pages with script enforce Trusted Types: no plain
string may reach a sink that loads script (a `<script>`'s `src`, `new
Worker`, the service worker's `register`) or writes HTML
(`innerHTML` and the rest). `client/src/boot/policy.ts`, imported first by
every page's entry (`boot/main.ts`, `boot/sailors.ts`, `boot/sounds.ts`,
`boot/dev.ts`, `pages/report.ts`), makes the two policies the header
allows:

- `keel`, through `scriptURL(address)`: this origin's `/assets/` and
  `/sw.js`, the human check's script at
  `https://challenges.cloudflare.com/turnstile/`, and its stand-in under
  `/turnstile/` on this origin (tools/e2e's). It throws for anything else.
  `boot/sw.ts`'s `register()` uses it, and so must any code of the game's
  that adds a script.
- `default`, which the browser asks for any plain string reaching a sink,
  as libraries pass them: a script address of this origin (Vite's
  workers), a `blob:` this origin made (three.js's transcoder), or the
  check's path at Cloudflare (its script reloading itself). It refuses
  every other address, and every string of HTML or script.

A browser without Trusted Types gets plain strings, and the policy's other
directives still hold. A worker started from a `blob:` keeps the page's
policy, and what the policy refuses there is heard by the worker, not the
page: no report reaches keel from it, so a new `blob:` worker is tested
under the enforced policy (below), never left to the reports. The capability probe (`boot/capabilities.ts`)
starts an empty worker from a `blob:` of its own, not `data:`, which
`worker-src` refuses.

**Adding a source.** A new origin, path or kind of address is three
changes, each tested: the directive in `internal/api/policy.go` (and its
text in `policy_test.go`), the address in `policy.ts`'s `keelAllows` or
`defaultAllows` if script loads from it (and `policy.test.ts`), and a run
of `policy.spec.ts` on the built page. Prefer a file of the page's own
under `/assets/` to another origin, and never write HTML as a string (the
Biome rule `build/no-html-sinks.grit` holds that too).

**Report mode.** `KEEL_PAGE_POLICY` is `enforce` (the default: tests, the
local cluster) or `report`, which sends every policy as
`Content-Security-Policy-Report-Only`: the browser refuses nothing and
tells the page what it would have. Production goes out with `report`
(`infra/cluster/clusters/prod/apps/kustomization.yaml`); once a week of
reports leaves nothing unexplained, that line is taken out and the policy
is enforced.

**Reading the violations.** Each page listens for
`securitypolicyviolation` from its first moment (`policy.ts`) and sends
each as a page's report of kind `policy` (see
[The page's reports and data use](#the-pages-reports-and-data-use)): the
directive, what was refused (an address's origin and path, never its
query; `data` or `blob` for those; the browser's word for what has no
address, `inline`, `eval`, `trusted-types-sink`), and the asset and line
that asked, never the sample the browser quotes. Five a page, each once.
The game's page holds them until it has a session; the other pages send
theirs at once, which keel takes only from a browser signed in. keel
counts them by directive, `keel_client_policy_violations_total{directive}`
(any directive it does not know as `other`), and logs each at info, `a
page's policy`, with `page_build`, `directive`, `blocked`, `source` and
`line`: in production, in Grafana's Explore on VictoriaLogs (see
[The logs](#the-logs)),
`kubernetes.pod_namespace:keel msg:"a page's policy" | stats by (directive, blocked, source) count()`. In a browser, DevTools' console
shows each refusal (or `[Report Only]`) with the code that asked.
`go run ./tools/online` checks the live page carries its policy, enforced
or reported, with Trusted Types and `X-Frame-Options: DENY`.

**Testing it.** Go: each page's policy word for word, the hash of the
cover in `client/index.html` (and `client/dist/index.html`, if built), the
report mode's header, `X-Frame-Options`, no policy from `Page.Serve` or
for assets (`internal/api/policy_test.go`); the reports' kind
(`clientreport_test.go`). Vitest: every address each policy allows and
refuses, HTML and script refused, the report's fields
(`client/src/boot/policy.test.ts`). In the browser, the policy can only
be tested on the built page (Vite's development server injects `<style>`
tags and sends no policy): `policy.spec.ts` in the `built` project, with
the policy enforced and a listener that fails the test on any violation,
makes a sailor on the start screen and sets sail, opens the chart's tabs
and the menu's race window, sees the service worker register and a string
of HTML refused; opens the dressing room (sailors in a boat, their
textures transcoded); and the developer page, the sound room, the notice
page and the pages without script. By hand: `npx vite build`, then
`KEEL_PAGE_POLICY=report go run ./tools/e2e -client client/dist` and
`http://localhost:18088/` with DevTools' console open.

## Art

`art/` holds the game's models and the scripts that build them. It is art,
all rights reserved and not covered by the AGPL (`art/README.md`); its source
files carry `SPDX-License-Identifier: LicenseRef-All-Rights-Reserved`, and
`tools/licences` checks that they do.

A boat is a script that reads its dimensions from the catalog, so the model
is the boat the physics sails, pennant and telltales included. The sailors
are made in Blender (`art/sailors/`):

```sh
go run ./tools/catalog   # after changing a boat's numbers
cd client && npm run art # rebuild every model's .glb (gltfpack, meshopt)
```

The script also measures the hull's volume from its mesh, eight stations
from the transom to where the stem leaves the water, each the half-beam at
the waterline and the depth of the bottom, and writes it into the model as
the `hull` node's `extras`: the sea is not drawn inside it
([Waves](#waves)). A boat of two hulls' volume is one hull's, measured about
its own centreline, with its `offset`, half the hulls' spacing: the sea is
kept out of each hull and drawn between them. Her pose is drawn heeled
about her lee hull (`client/src/game/hullpose.ts`: her heave lifted by half
the spacing times the sine of her heel, for the own boat and every boat of
the fleet), and each hull makes its own wake, foam track and bow spray,
none while it is lifted clear. Each rudder (`rudder-starboard`,
`rudder-port`) turns on its own stock, the crossbar (`tiller`) carried
across by their arms.

Commit the rebuilt `.glb`. `npm test` checks each boat's model against the
catalog: its hull's volume against its waterline's length, beam and draught; its named parts sit where the physics puts them, within 1 cm, its
telltales at each sail strip's height, its jib's tack and head where the
headsails' are, and each level within the catalog's `art.budget`; and
each sailor's model has its parts and is under 2,000. The sailors' clips
are placed in the Jolly boat; another boat's model says how far its seat is
from it (`art/README.md`), and `render/sailors/restage.ts` moves them there; on a boat with a
wheel (its `wheel` node's data) the sailor stands at its `sailor` node instead, the hands
kept on the spokes as the wheel turns (`render/sailors/runtime.ts`). A kind's `art.model`
must name a file that exists (`go run ./tools/catalog -check`). The catalog's
`sailors` list names the figures; the first is drawn.

The sailors to come are made in Blender by script (`art/README.md`), each
look into `art/sailors/<look>/`. The game loads none of them yet; the
**dressing room** draws them in the game's renderer, with its sky, light,
fog, shadows and material factory: `/dev.html#sailors`, which sends the
browser on to `/sailors.html`, a page built apart from the game's
(`client/vite.sailors.config.ts`), so the game's first download does not
change. Its views: `lineup`, every look and version on a quay, front or
back, and in a dinghy each when the clip seats them; `face`, a head
close; `deck`, a fleet at the game's chase camera, the near sailors at the
deck level and the far at the far one; `picker`, a sailor on a disc of
planks. The **Room** button opens the rest: the light (noon, morning,
dusk, night), the level, the clip, the boat the sailors sit in (`boat=1`,
the catalog's second), the skin, hair and main colour, the silhouettes in
black, and a phone's 360 × 640. All of it is in the hash
(`#sailors&view=deck&light=dusk&clip=helm-idle&black=1`), so a view can be
linked to; `?backend=webgl2` and `?compat` as in the game. Drag turns the
camera, the wheel or a pinch sets its distance. `e2e/sailors.spec.ts`
checks the test sailor there on each back end: skinned, posed by the GPU
where its skeleton says, standing and seated, bent by the dome, and
recoloured.

### Sound

Sound is synthesised in the browser with Web Audio; there are no sound
files. The recipes are art, in `art/sound/*.json` (each names the art
licence in its first field): **wind**, noise through a band-pass whose
centre and level rise with the apparent wind, full at 34 knots, so it
swells with the gusts the boat feels; in a gusty wind it breathes too, as
deep as the wind's gust factor (none in a steady wind), and in a storm it
howls, its centre rising by a third from 23 to 39 knots; **rigging**, a narrow band at
the sheet's Aeolian tone, 0.2 × apparent wind ÷ its diameter, 10 mm on a
main of 7 m² and thicker as the fourth root of the main's area (12 mm on
the keelboat); **flogging**, the
cloth's band beaten softly at a flap rate, only while a sail strip luffs;
**water**, low-passed noise rising with speed and a bow wave's hiss past the
hull speed, 2.4 m/s on the Jolly boat's waterline and faster as the square
root of a longer one's; **sea**, a wide, low band that rises and brightens with the
significant height of the waves under the boat, louder with its whitecaps
and with the boat's speed through the water, and silent on flat water. `client/src/audio/voices.ts` maps them onto the physics;
`engine.ts` plays them, setting parameters at most every 50 ms, each voice
reading its own long noise (`audio/noise.ts`: pink for the wind, brown for
the water and the sea). Audio starts on the first tap (a touch's
`pointerup`, a mouse's `pointerdown`, a key), never while the sound is off,
and fades in; it fades out and is suspended while the page is hidden or
the sound is muted. The page's audio session is set to ambient first, so
the game mixes with the player's own music, and on an iPhone with the
silent switch on the page plays no sound.

**The mix** (`client/src/audio/mix.ts`, its numbers in
`art/sound/mix.json`, which the page alone reads): every voice plays into
its family's bus (the sea, the world, the boat, the races, notices), each
bus balanced against the others, into the master (the mix's own level,
`master`, under the player's volume), a fade and a safety limiter (−6 dB,
20:1, staged to stay idle). The bed's levels as the recipes give them,
which the server's lookout tells machine sailors in words, are played on a
curve that brings a calm, a breeze and a gale nearer; above a fresh breeze
a storm's weight, a deep roar under the wind (`storm`), makes a gale stand
over it, heavier rather than brighter; and a drifting boat hears the
calm's lapping at her hull. The menu's Sound block
holds the switch (the mute; M on a keyboard), **Volume**, **Sea and wind**
and **Sounds**, each heard as its cube and kept in `keel.settings`; Volume
starts at 70%, 9.3 dB down.

**The loudness budget** is a test: `e2e/audio.spec.ts` renders the real
engine offline (`e2e/audio.html`, an `OfflineAudioContext`, no GPU) at the
scripted scenes of `e2e/audioscenes.ts` (a calm, the harbour, a gentle and
a fresh breeze, a gale, fog with a horn, a squall with thunder and rain,
near the edge, a race's guns and cheers) and measures each with
`audio/loudness.ts`, a meter after ITU-R BS.1770-4 tested against EBU Tech
3341's cases: typical sailing at −26 ±2 LUFS at full volume, each step of
weather at most 6 LU louder and a gale at most −22 yet at least 3 LU over
a fresh breeze from its first seconds, a calm at least −42 and the harbour
at most −30, every true peak at most −1 dBTP, the limiter at most 1 dB in
typical weather, at most 15% of the bed's energy above 2 kHz, and in a
tack the luffing sail and the sheet well under the bed, the sail beating
without a buzz. `KEEL_AUDIO_OUT=<folder> KEEL_AUDIO_SECONDS=120` writes each scene's
rendering there to listen to, with the table.

**The bed as layers, and the recordings.** Each family of the bed (the
wind, the hull's water, the sea, rain, the flogging sail, the lapping, the
halyards in port, the surf near a shore) is a set of layers crossfaded at
equal power by the physics (`audio/layers.ts`, the numbers in `mix.json`'s
`layers`): the wind's light, moderate, strong and gale by the apparent
wind; the hull's chuckle, wash and bow wave by the speed over the hull
speed; the sea's calm, moderate and rough by its height and whitecaps;
rain's light and heavy by its rate. A layer plays its recording once one
has loaded, as two copies half its length apart whose gains are arches at
equal power (no seam is heard), taking over from the synthesis over 3 s;
the synthesis plays the share the recordings leave. Each family's `match`
puts a recording normalised to −23 LUFS at its synthesis's loudness, as
`audio.spec.ts` measures. The boat's motion plays once (`audio/motion.ts`):
a slap as the bow turns up from a fast fall (its pitch rate, weighed by the
hull's heave rate), the sheet running out through its block in a tack (a
soft, short, low rush and the block's knock) and the boom's thump in a
gybe as the boom crosses; synthesised until recorded. The slap's threshold
is set from the boats' own pitch in the sandbox's seas: none in a light
air, a few a minute for the small boats at 12 knots, about one a wave in
four or five at 20 knots, and never closer than 2 s in a gale; the yacht,
the catamaran and the tall ship, slower to pitch, seldom or never.

**The sounds played once** (`audio/oneshots.ts`): the gulls, the sea's
birds and the colonies, the bell, the fog signals, thunder near and far,
splashes, a dolphin's breath and a whale's blow, knocks and the scrape,
the gun and the crowd each play one of their recordings where they have
some, else their synthesis. Several recordings of one voice are its takes:
the event's own seed (which every phone hearing it has alike) picks one,
never the one played last, and varies it, by up to a semitone for knocks,
slaps and splashes, two for birds, and 2 dB, the synthesis too; the
signals (the fog signals, the gun, the bell) are never varied. At most 24
play at once, and of a family at most its number (`mix.json`'s `voices`:
gulls 3, seabirds 3, knocks 4, splashes and slaps 4, fog signals 2,
thunder 2); one more lets the quietest go, faded out fast. The gun, a fog
signal within 1,000 m and the crowd's cheer dip the sea's bus 4 dB for
1.5 s (`duck`). A fog signal is its device's own recording, or one horn's
recording played at each device's note as its pitch moves (its numbers'
`note`, and the `loop` it holds to sound as long as the blast). The
crowd's small, medium and large recordings are crossfaded by the number of
cheers and low-passed from the quay; the player's own cheer is its own.

The recordings (`audio/recorded.ts`) are listed by their numbers' files,
`art/sound/recorded/*.json`; none is listed yet, so nothing is fetched.
Once the game is under way (never in its first download) a probe of a
twentieth of a second chooses WebM (Opus) or `.m4a` (AAC) by decoding, then
the recordings are fetched one at a time, beds before shots and what is
heard most first, each decoded between frames; one missing or refused
leaves its synthesis. `art/sound/SOURCES.md` lists every master (CC0 or the
owner's own) and says how to add one; `go run ./tools/sounds -check` (in
lint) checks the list, the files and the budgets (3 MB fetched, 40 MB
decoded, 25 MB of masters), and `cd client && npm run sounds` encodes the
masters with ffmpeg.

**The sound room** (`client/sounds.html`, `dev.html#sounds`, built apart
by `vite.sounds.config.ts`) plays the engine with sliders for the apparent
wind, the speed, the sea, rain, the distance and the hour, switches for
port (with its gulls), a shore, a luffing sail, fog (a horn of the device
chosen) and the sea's birds and a colony, keys for a tack, a gybe and each
sound played once (a new seed each time, so its variation is heard), a
race's guns and cheers and a storm's thunder played through, and A and B
for every recorded voice between its synthesis and a file: the game's
recordings, the masters, or anything dropped into `art/sound/candidates/`
(not committed; the development server lists it). A sound played once
takes more files as more takes (+), and the horn's `fog` voice a note. Its meter reads the integrated,
short-term and momentary loudness, the true peak, the share above 2 kHz of
the mix and of the bed, the limiter, the sounds played once and let go,
the dips, and the last take played. It needs no game server, only Vite:
`cd client && npx vite`, then on the Mac
`http://localhost:5173/sounds.html`, and on a phone on the same network
the Network address Vite prints, with `/sounds.html`.

## Browser tests

`client/e2e` holds Playwright tests that run the game in Chromium, on the
WebGL 2 back end and on WebGPU where the browser offers an adapter (without
one the WebGPU tests are skipped). The
page loads the physics module, so build it first (`go run ./tools/physics`).
Playwright starts four servers: `keel`, which `go run ./tools/e2e` builds from
the tree and serves on a database of its own on the test database's server
(so start it first: `go run ./tools/dev -db`), on ports 18080, 18081 and
19090, dropping the database when it stops, with developer commands on and land off (the terrain made from seed 1; `-land` turns it on), the
lag proxy on 18090 (200 ms, 2%) and, on 19099, `POST /restart`, which
restarts `keel`; Vite on `http://localhost:5181` in front of it; a second
Vite on `http://localhost:5182` whose traffic goes through the lag proxy;
and a third on `https://localhost:5183` with a throwaway certificate, for
WebKit; and the world page's Vite on `http://localhost:5184/owner/`, in
front of keel's internal listener.

The tests are of two kinds. The page's (the `page` and `page-serial`
projects, the files `pageFiles` in `playwright.config.ts` names) check
keel, the account and the screen's words on the game's page opened with
`?test&draw=off` (`GAME` in `e2e/helpers.ts`), which draws nothing: no
renderer and no canvas, the scene updated every animation frame (the
game's tick, the camera, the boats, the words) and never drawn, and
`keel.info().backend` is `none`. They need no GPU, so three run at a time
against the one keel (`npx playwright test --project page`); those tagged
`@world` change what every sailor shares (the wind, the weather, the
world's end and life, keel itself), and those tagged `@alone` time the
page and keel and need the machine to themselves: both run after the
rest, one at a time, against a keel of their own (`--project page-serial`
runs `page` first, which `--grep` does not filter; `--no-deps` runs them
alone, as the workflows do).
Every new boat starts in the same roads, beside the boats of the tests
sailing at the same time: a test that needs clean air or room beside its
boat puts it in water of its own first (`alone(page)`). The scene's (the
`webgl2` and `webgpu` projects) are every other file, on the offline
sandbox (`?sandbox`), drawing. A page under test that draws updates every
frame but draws only what a test asks for (`keel.render()`, `keel.show()`)
until it is thawed (`keel.thaw()`): a test of the loop itself (adaptive
quality, the frame's allocations, the bake) thaws first.

`owner.spec.ts` opens the world page:
its layers switching, an island in the list, the owner flagging their
account from a boat's row and their page's boat put where they click, the
page reading nothing while its tab is hidden, and a request with another
Host refused. `roam.spec.ts` sails two players, one flagged: its free
camera roams while its boat stays, the other's is not offered and a Roam
it sends anyway is refused, and the flagged boat teleported beside the
other, hidden and shown. `freecam.spec.ts` flies the free camera in the
sandbox, the scene about it 2 km from the boat. `connect.spec.ts` sails online: the sea with the server's boat, a
sail with no correction, the server's wind reaching the boat, the same boat
after a reload, the bell and the same boat after a restart, and a second device
taking the boat and being taken back from. `lag.spec.ts` sails through the
lag proxy (or, in CI where the runner has it, through netem): no correction
over the snap thresholds, and the helm answering at once. `together.spec.ts`
sails two players in contexts of their own: each sees the other's boat
where the server has it at the tick it is drawn at, sees it turn, and still
sees it through its grace after its page closes; and, through the lag proxy
(or netem), for a minute no near boat held in more than 1% of frames but in
retransmission timeouts, which it reports, and no correction drawn at once.
`crew.spec.ts` puts people aboard at a phone's 360 × 640: forty aboard the
tall ship, each at their station on her deck and one at the wheel, in a
draw or two more than her one sailor, her frames, each drawn and waited
for, little dearer than with her one sailor and, on a real GPU, within a
frame at 60 Hz, from the chase camera and close (`@long`); and the
keelboat's five on her deck. `crew-cruisers.spec.ts` holds the yacht's and
the catamaran's people, apart so that the two files run on two runners.
`fleet.spec.ts` draws other boats in the sandbox: a boat of the fleet as
the own boat at seven poses, and a keelboat as the own keelboat with her
jib and reefed, 64 boats within 22 draw calls and 200,000 triangles, a
mixed 64 of every kind, skiffs with their gennakers set and one half way
up, within 36 and 320,000 (bagged, every gennaker is two draws fewer), the
own skiff's gennaker set, rising and in beside the fleet's, the materials
dithered, and a picture. `sky.spec.ts` finds each
named star where the GPU draws it, within 0.1° of where the module's rule
and the camera put it, from the centre, half way and the rim; no star by day
and the brightest first at dusk; a moonless night with nothing bright and
nothing black; a full moon's light on the sea toward it; looking up from the
rim and tapping the Hub Star; the lanterns' colours from the bow and astern,
none by day and none beyond the horizon; 64 boats by night within 150 draw
calls; and pictures of the hours. `worker.spec.ts`,
on Chromium and WebKit (`--project webkit`, `npx playwright install
webkit`), opens `e2e/net.html`, which runs the net worker alone. The scene's tests open `?sandbox`.
`start.spec.ts` makes a new sailor: the start screen
and its autofill request, names refused in words before any passkey (too
short, a symbol, a reserved name, mixed scripts, a name taken and
look-alikes of it), a sailor made with a passkey by Playwright's
authenticator, its recovery code shown once, the cookie's attributes, the
sailor kept across a reload without the start screen, and a second
browser refused the same name. `passkeys.spec.ts`, on Chromium and WebKit
(WebKit up to the session), signs in by the prompt and by autofill, comes
back with the recovery code, adds and removes a passkey on the account
page, signs out the other devices and deletes the sailor; one test runs
on Chrome's own virtual authenticator.
`sea.spec.ts` reads back what the GPU computed and checks it against the
server's sea: the boat band at the points of `sea.json`, which Go wrote,
within what the GPU's sine is good for, in six seas, places and ticks; every
tile a rigid plane with the exact hexagon's outline, at the height and slope
the physics module gives; no sea inside a hull and no hole outside it,
sailing in a gale for ten seconds, heeled 30°, and in seven other boats; the
lattice fixed as the boat moves and the origin jumps, the tile hash, the
scene walk, recovery from a lost device, and pictures.
`wind.spec.ts` is the wind on the water: the gust field the GPU computes at
every tile against the server's (`wind.json`), a gust's tiles darker and
rougher at noon and under a full moon and none in a steady wind, the gust
ring drawn round a gust heading for the boat and travelling with it, and the
wind readout with its Beaufort force (see [Wind and weather](#wind-and-weather)).
`look.spec.ts` is the sea's look: the detail band the GPU transforms, read
back and compared with `field.ts`'s at the same time and sea (within a
thousandth of each field's size, on a core and a compatibility device, and
after a lost device); foam forming where the surface folds and fading over
its time; the low tier's loop made in slices; every fragment of a tile with
the same whole-tile tilt, the tile's own ripples gone at its rim and unlike
its neighbour's, the far sea without seams; no foam in a calm but round the
hull, whitecaps only on the crests, lower down them in a gale, streaks only
from force 7 and long down the wind, foam's margin at each tile's rim, the white share rising with the
wind (recorded beside Monahan's, a fresh breeze's a fraction of it and a
gale's near it); a wake that stays on the water as the map
follows the boat and fades in 30 s, a stopped hull's ring, the arms at
19.5°, eight boats in the draw calls of one; spray in one draw; shadows on
the boat and nowhere else; the starting tier by device, `?tier`, every rung
drawn without error; 64 boats under 150 draw calls on every tier, with the
dispatches and texture memory recorded; adaptive quality stepping a slowed
page down to the low tier and, on the Mac, back up without a frame over
100 ms (`@long`); and pictures of the four sea states from the waves
rendering's "Sea states" and "Close aboard" views. The `compat` project
(`--project compat`) runs `sea.spec.ts` and `look.spec.ts` on a WebGPU
device held to compatibility mode's limits.

On Linux, as on CI's runners, there is no GPU: the browser draws on a
software one, the CPU's Vulkan (`client/e2e/gpu.ts`). The WebGL 2 tests
draw on Mesa's lavapipe (`sudo apt-get install mesa-vulkan-drivers`), as
three.js's own do: a frame of the sea at 960 × 600 takes 22 to 36 ms there
on a runner, against 105 to 162 on Chrome's SwiftShader, which Chrome has
deprecated for WebGL. `SOFTWARE_GPU=swiftshader` draws them on SwiftShader
instead, to compare. The WebGPU tests draw on SwiftShader: Chromium offers
WebGPU no other CPU adapter, whatever the flags, and under lavapipe's
flags its pictures are composited differently for no time saved. Without
lavapipe's driver Chromium does not fall back to SwiftShader, it runs with
no WebGL at all, so the workflows run `node e2e/gpu.ts` first: it prints
what each back end draws on, and fails if it is not where it should be.
Every pixel and compute pass is the CPU's there, and the sea's best tiers
take seconds a frame. So the pages there open on the low tier (`?tier=low`), which is what the tests of
geometry, hulls, sailing and the network need; `look.spec.ts` keeps the best
tier for the device, the transform, the rungs and the memory, and runs its
pixel probes and pictures on WebGL 2 alone. On the Mac every page opens on
its device's best tier and every test runs on every back end: run the
browser tests on the Mac before merging a change to the sea's look.
`SOFTWARE_GPU=1` takes CI's paths on any machine.
`sail.spec.ts` sails: the page's steps are the module's under Node, bit for
bit; two touch pointers move the helm and the sheet at once; a held key
turns the boat; a capsize in 20 knots, the sailor's line and the dimmed
controls, and sailing again within 45 s; a frame the cap skips leaves the
picture on screen; every new material is the factory's; sound starts on a
tap and stops while hidden; pictures of the boat heeled with the overlays,
and capsized; and the heap over 1,000 frames of sailing with the controls
moving.

```sh
cd client
npx playwright install chromium   # once
npx playwright test               # or PW_CHANNEL=chrome to use your installed Chrome
```

The reference pictures are kept per back end and platform in
`client/e2e/pictures/<back end>-<platform>/`, and are changed only by hand,
after looking at the new ones: `npx playwright test --update-snapshots`
writes this machine's. CI runs on Linux; a failing picture test uploads the
pictures it took in the `playwright-*` artifacts of `pr.render`, beside each
a `-diff.png` of where it differs. `go run ./tools/pictures -run <run id>`
downloads them (through your `gh` login), writes the last try's picture of
every test that failed at a picture over the expected one in
`client/e2e/pictures/<project>-linux/`, and lists each with the share of its
pixels that differed; `-n` lists them and writes nothing, `-dir` takes
artifacts already downloaded. Look at them, then commit. A dependency
update that changes the pictures (three.js's releases do) is fixed so. A
test that draws more than one picture without `expect.soft` stops at the
first that differs: run the tool again on the next run.

A test that takes minutes on CI's software GPU is tagged `@long`
(`test(title, { tag: '@long' }, ...)`), and one that is short but belongs
to the night `@nightly`: `pr.render`, which blocks a merge, leaves both to
`render-nightly`, which runs them every night on `main` with the compat
device, the real TCP loss and the flake hunt (`pr.render`'s suite five
times over), and on a pull request labelled `render`. No test is retried,
in either. A test that passes in one run and fails in another is a flake,
and a fault like any other: fixed within the week, or else tagged
`@nightly` with an issue naming its fault, no more than three tests at
once. Each job writes its runner's CPU and speed, its tests' outcomes, the
ten slowest, every flaky or failed test and each file's time to its
summary on the run's page (`e2e/runner.ts`, `e2e/summary.ts`).

The scene's tests are split over runners by spec file, three for WebGL 2
and five for WebGPU: each shard but the last runs the files `shardFiles`
in `playwright.config.ts` names for it, and the last every other scene
file, so a new file always runs; a new file that draws nothing goes in
`pageFiles` instead (`e2e/projects.test.ts` checks that each name is a
file, in one place). The groups are chosen by the files' measured times on
CI, which the jobs' summaries list. To balance them again, move files
between the groups, and change the number of shards in `pr.render.yaml`'s
and `render-nightly.yaml`'s matrices with the number of groups;
`PROJECT=webgl2 SHARD=2 SHARDS=3 npx playwright test --project webgl2 --list`
shows a shard. `pr.render` runs the page's tests and the scene's each only
when a file they read changed: a change to the server alone runs the
page's, to the shaders alone the scene's (`tools/e2e/filters_test.go` holds
the two filters to what each reads). A new folder under `client/src` is
both kinds', unless it only draws or only keel's pages use it.

### The built page and its first download

Every project above runs against Vite in development. The `built` project
(`playwright.built.config.ts`, its files named in `builtFiles` there, which
the other projects leave out) runs against the page as players load it:
built by Vite, served by keel (`go run ./tools/e2e -client client/dist
-land`, `KEEL_CLIENT_DIR`), with the world's land on, and opened at `/`
with no `?test`, so that the page draws and its cover lifts only once the
world under it is ready. In front of keel, tools/e2e runs a stand-in for
Cloudflare's edge on `http://localhost:18088`, the page's origin, which
gzips what Cloudflare would: the types on Cloudflare's list, and the
models and binary assets under `/assets/` that the zone's Compression
Rule adds (`tools/e2e/edge.go`). So the bytes the browser receives are
those of the wire players have, at gzip's size (Cloudflare sends zstd, a
little smaller), though over HTTP/1.1, where Cloudflare speaks HTTP/2 and
3. Chromium draws on the GPU the `webgl2` project does (lavapipe on
Linux), at a phone's 360 × 640 at 3×, with no WebGPU.

```sh
cd client
npx vite build
PW_CHANNEL=chrome npx playwright test -c playwright.built.config.ts
```

A test that needs a second build served (a deploy) builds it into another
directory (`npx vite build --outDir dist2`) and restarts keel on it:
`POST http://127.0.0.1:19099/restart?client=client/dist2`, the directory
from the repository's root; keel serves it from then on.

`critical.spec.ts` is the critical download's check. A new player opens
the start screen, makes a sailor with Playwright's authenticator, keeps the
start screen's look, and sets sail from Port Royal, on a network throttled
to DevTools' Fast 4G (`CRITICAL_NETWORK=slow4g` for Slow 4G). Every
response from the first request to the reveal is counted as it came over
the wire (its headers and its encoded body): the page, its code, fonts,
models, portraits, the sky and the land's chunks. Not counted: the game's
connection (`/ws`, which is data use), and the passkey's own requests
(`/account/`, `/signin/`). The reveal is the html element losing its class
`covered`, which the cover drops only as it lifts at sea
(`client/src/boot/cover.ts`); the start screen is its name field
appearing. **It fails over 4 MB** (4 × 1024 × 1024 bytes). Its table goes to
the job's summary and the log: the total, what it would be without the
Compression Rule and as keel sends it, the bytes by kind, the times from
the navigation's start to the start screen, each Set sail, the sailor made
and the reveal, and every response with when it was asked for and ended.
The look shown on the start screen is drawn at random, so the total moves
by a look's size from run to run. CI's runners are not phones: the bytes
are the check there, and the times are only told. `pr.render`'s `built`
job builds the page and runs the project whenever the page's tests or the
scene's would run, beside them, on one runner.

`client/build/size.ts`, in the `client` job, keeps the budgets of the
parts loaded apart: the approval page (30 KB), the log's chunk (60 KB) and
the news sheet's (20 KB), gzipped.

## The contributor agreement

Before an outside pull request is merged, everyone who wrote it signs the
contributor agreement ([CONTRIBUTING.md](../CONTRIBUTING.md) says why and
how). Its keeper is **`keel agreement`**: the same binary, run as a process
of its own (the deployment `keel-agreement`), the server of a GitHub App
the owner registered (infra/MANUAL-STEPS.md). It holds the App's private
key, which may set commit statuses and comment on pull requests; keel's own
pod never does. It reaches the database as the role `agreement`, which may
touch the agreement's two tables and nothing else (`keel migrate` grants
them, on every run, once the role exists).

**The texts.** `legal/agreement-N.md`, one file a version, and
`legal/privacy.md`, embedded by the `legal` package; the page serves those
exact bytes, and a signature records the SHA-256 of the version signed.
`legal/SUMS` holds each version's SHA-256, and a test fails when one
changes: once anyone has signed a version, it is never edited. A new version
is a new file, `agreement-2.md`, and a new line in SUMS; it is current at
once, and everyone signs it before their next pull request passes. The
plain-words summary at the top of the current version and the one in
CONTRIBUTING.md must be the same (a test checks).

**The check.** GitHub sends the App's webhook each pull request opened,
pushed to, reopened, labelled or closed (`/agreement/webhook`, verified by
HMAC-SHA256 before anything in it is read, at most 1 MB, a delivery's ID
taken once). One worker checks one pull request at a time: who must sign
(`internal/agreement/who.go`: whoever opened it, every commit's author and
committer as GitHub links them, every `Co-authored-by` trailer; the
repository's owner, Renovate, Dependabot, GitHub Actions and AI tools'
addresses passed), whether each has signed the current version, then the
status `pr-agreement` (`success`, `pending`, or `error` when GitHub or the
database failed) and one comment, edited in place, never a second. An
author it cannot match to an account that can sign (an unlinked e-mail, a
co-author by a private address, an unknown bot) holds the merge until the
owner puts the label `agreement-checked` on the pull request. Every open pull
request is checked again at the start and every hour, so a lost webhook
mends itself.

**The page**, `/agreement` on the players' host: the text, *Sign in with
GitHub* (the App's web flow: a `state` cookie, the token used once to ask
who signed in and revoked at once), then a form (full name, the age, the
employer, the agreement) whose token is the session's. Signing queues the
signer's waiting pull requests at once. No script; its own style and the
game's heading font.

**The owner's tools**, on its internal listener, run in its pod:

```sh
kubectl -n keel exec deploy/keel-agreement -- /keel admin agreements list
kubectl -n keel exec deploy/keel-agreement -- /keel admin agreements export > signatures.csv   # keep it off the repository
kubectl -n keel exec deploy/keel-agreement -- /keel admin agreements add ann \
  -name "Ann Smith" -guardian "Carol Smith" -guardian-email carol@example.com -note "by e-mail, 14 November 2026"
kubectl -n keel exec deploy/keel-agreement -- /keel admin agreements void <ID> -reason "entered for the wrong account"
```

`add` and `void` say what they would do until given `-yes`. A voided
signature is kept, marked void.

**Locally**, it runs "not set up" without the App's settings: the page shows
the agreement to read, and the webhook answers 503.

```sh
set -a; . .dev/db.env; set +a
KEEL_PLAY_ORIGIN=http://localhost:8082 KEEL_INTERNAL_ADDR=127.0.0.1:9095 \
  go run ./cmd/keel agreement        # http://localhost:8082/agreement, beside a keel on 9090
```

The App's whole flow is tested against a fake GitHub
(`internal/agreement`'s tests); a real one is tried on a throwaway
repository, as infra/MANUAL-STEPS.md says. Its metrics:
`keel_agreement_webhooks_total{result}`, `keel_agreement_checks_total{result}`,
`keel_agreement_signatures_total{how}` and
`keel_agreement_github_errors_total`.

## What protects the game

Every limit on what a player, a machine sailor or an AI app may do, and
every threat to the game and its machine, with what stops it and what
checks that it still does. A change that moves a value, or the check that
holds it, changes its row here too. "Test" is a Go test, or a Vitest or
Playwright test by its title; "rule" is one of the manifests' rules
(`tools/internal/manifests`, run on every entry point by `pr.infra` and
before every release); "online" is a check of `go run ./tools/online`, run
by hand against production ([Online](#online)); "verify" is a task of
`infra/ansible/verify.yaml`, run by `machine.yaml` after every apply and by
`machine-test.yaml`.

### The limits

| Limit | Where | Value | Held by |
|---|---|---|---|
| Requests per address | Traefik `per-address-rate`, keyed on `CF-Connecting-IP` (each address alone, IPv6 too) | 50 a second, burst 100 (local cluster 2,000 and 4,000) | `TestLimitsPerAddress`; rule "the game's routes limited per address"; online "one address is limited, and cannot forge CF-Connecting-IP" |
| Game connections open per address | Traefik `per-address-connections`, on `/ws` | 200 (local cluster 4,096) | the same |
| New sailors' bursts | Cloudflare's rate rule `accounts` (`infra/tofu/rules.tf`), per address and data centre, counted over 10 s only | 10 `POST /account/begin` in 10 s, blocked 10 s | `tools/accounts -check` (valid OpenTofu) and the owner's plan; nothing calls it |
| New sailors per address | keel, at `POST /account/begin`, counted at `/account/finish`, by a keyed hash of the IPv4 address or IPv6 /56 | 20 in a rolling 24 hours, a setting on the world page (1–1,000); signing in never counted | `TestNewSailorsPerAddress` (the 21st refused with `Retry-After` and no check spent, another address let in, the owner's number taking effect, a new server still refusing, a day later let in again), `TestSigningInNeverLimited`, `TestNewSailorsFrom`, `TestNewSailorsJob` (rows a day old deleted), `TestAdminNewSailors`, `owner.TestNewSailorSettings`, `TestAddress`, `TestAddressKeyed`, `FuzzAddress` |
| A human check on every new sailor | keel, at `POST /account/begin`, Cloudflare Turnstile verified by `siteverify` | every new sailor; fails closed; a switch on the world page | `TestHumanCheck` (no token, too long, refused, spent, wrong host, wrong action, Cloudflare down or slow, the switch off with the count still held), `TestBeginsOrder`, `TestMeWithoutSession`; `humancheck.TestAnswers`, `TestRetry`, `TestUnreachable`, `TestSlow`, `FuzzAnswer`; `TestTurnstilePair`; `TestTurnstileStandIn` |
| New sailors in total | an alert | over 60 an hour warns (`NewSailorsSurge`); the check unavailable more than 3 times in 10 minutes warns (`HumanCheckUnavailable`) | `infra/cluster/monitoring/rules/tests/sailors.yaml` (`TestAlertRules`) |
| A request's body, and its time | keel's play mux | 16 KB; 10 s to read, 30 s to answer (not on `/ws`) | `TestNewSailorRefusesMalformed` ("too large"), `TestBodyCutAtItsDeadline` |
| A session before a game connection | the edge | always; an AI account's session refused | `TestNoSessionNoUpgrade`, `TestAIAccountRefused`; online "/ws refuses a request without a session" |
| One game connection per account | the edge | a new one closes the old with 4001, "You are playing on another device." | `TestTakeover`; `connect.spec.ts` "another device takes the boat, and Take over takes it back" |
| A game message's size | the edge (`SetReadLimit`) | 1 KB; one byte more closes with 1009 | `TestMessageTooBig` |
| Game messages' rate | the edge, a token bucket per connection | 60 a second, burst 120; closed (1008) after 120 dropped in 10 s | `TestRate` |
| Idle and slow connections | the edge | closed after 60 s without a message; a write's deadline 10 s | `TestIdle`, `TestStalledWriteDropped` |
| Boats in the world | admission | 1,000 until load tests set `KEEL_BOAT_LIMIT`; past it a queue of at most 4,096, its place shown | `TestFull`, `edgetest.TestQueue`; `src/ui/queue.test.ts` (the line, gone when admitted) |
| Machine sailors' boats | admission | at most half the limit, a quarter kept for them; people first when both wait | `TestAdmissionByKind`, `agentapi.TestMachineSailorsQueue` |
| Spectators | the edge | 1,000 (`KEEL_SPECTATOR_LIMIT`), a queue of their own of at most 4,096 | `TestSpectatorQueue`, `TestSpectatorLimit` |
| Priority accounts | admission | admitted at once, past the limit and the half | `TestPriorityNeverWaits`, `TestPriorityWaitsOnlyForASlot` |
| A chat line's length | moderation, in chat's hub | 200 characters (code points); at most 4 KB of a line read | `TestCheckChatLengths`; `TestChatAboard` (201 refused as long, reaching nobody) |
| Chat's rate | chat's limiter, per account | one every 2 s, burst 5, 30 a minute; refusals rest the sender | `TestBurstAndRefill`, `TestPerMinute`, `TestRest` |
| Sailors' and boats' names | moderation | 3 to 20 characters, at most 80 bytes; one script; the word filter | `TestCheckName`, `TestLengthTable`, `TestChatWords` |
| Notices from outside (the notice form) | keel, per address | 5 an hour | `TestNoticesAnHour` |
| Sail-with-me links | keel, per account | 10 an hour | `TestLinksOften` |
| The page's reports | keel, per session | 10 a minute, 8 KB each | `TestClientReports` |
| A machine sailor's calls | agentapi, two token buckets per sailor | orders 2 a second, burst 5; looks 4 a second, burst 10; refused in the tool's result with the time to wait, never as HTTP 429 (an MCP client would read that as a failed call) | `TestBudgets`, `TestOverBudgetInTheResult` |
| A machine sailor without calls | agentapi, then the simulation's grace | leaves after 3 minutes and a minute's grace | `TestAMachineSailorSails`, `TestASilentCrewGoesAshore`, `TestGrace` |
| Machine sailors per owner | keel | one; the owner can raise an account's to 50 | `store.TestMachineCap`, `owner.TestMachineCap`, `TestApprovalRules` |
| AI apps' registrations | oauth | 120 an hour in all | `TestRegistration` |
| Client metadata documents | oauth | 30 fetched a minute in all, one at a time per client, cached; 5 KB, 3 s, no redirects, public HTTPS only | `TestDocumentCache`, `TestFetch`, `TestDeniedRanges`, `TestClientIDs` |
| OAuth's token and revoke routes | Traefik's per-address rate only | 50 a second: an app refreshes every one of its users' tokens from its own servers, so a tighter limit per address would throttle every owner of that app; a stolen refresh token is bounded by rotation with reuse detection | `TestRefresh`, `TestCodeExchange` |
| The play host's pages | keel | a Content Security Policy with Trusted Types on every page, `X-Frame-Options: DENY`; reported first, then enforced (`KEEL_PAGE_POLICY`) | `TestPagePolicies`, `TestPagePoliciesReported`, `TestCoverHash`, `TestStyleHashes`, `TestClientPolicyReports`; `src/boot/policy.test.ts`; `policy.spec.ts` (every page with the policy enforced, nothing refused); online "the page answers, with HSTS, and is not cached at the edge" |
| HSTS | Cloudflare (`infra/tofu/zone.tf`) | 180 days, subdomains included, no preload | online "the page answers, with HSTS, and is not cached at the edge" (at least six months) |
| The browser that made a sailor | keel, the `__Host-keel-sailed` cookie | 400 days, renewed with the session, cleared on deletion and on a sign-in with a passkey no account has | `TestSailedMarker` (set at finish, sign-in and recovery; renewed with the session; kept on sign-out; cleared on deletion and on an unknown passkey) |

Traefik counts each address on its own, IPv6 ones too: its grouping of
IPv6 addresses works only by the connection's address or
`X-Forwarded-For`, never by a header such as `CF-Connecting-IP`, and its
limits are generous enough that a household's addresses do not matter.
keel's own count of new sailors groups by /56, where it matters.

### The threats

| Threat | What stops it | Checked by |
|---|---|---|
| Traffic floods | Cloudflare in front; no inbound web port, the tunnel alone | online "a PUT is blocked at the edge", "another host is not served", "one address is limited…"; verify "Check the firewall drops what is not let in, and lets the tailnet in" |
| Finding and attacking the machine | its address in no DNS record; no open port: web traffic by the tunnel, administration over Tailscale | verify "Check the firewall drops…"; the tailnet policy (`go run ./tools/tailnet -check`, `TestRepositoryPolicyKeepsItsRules`); `TestCloseOpenSSHOnlyFromTheTailnet`; rule "no address range but the internet" |
| Reaching the Kubernetes API or the kubelet | the firewall; the tailnet grants the machine's port 22 alone (and the owner's devices the three monitoring pages and the world page, each on the one port the machine serves it at, and on its route's), its own tests denying 6443 and 10250 | the tailnet policy's tests (run by Tailscale on every apply, and by `tools/tailnet -check`) |
| A node port or host port | ServiceLB off; no NodePort service; the forward chain drops new connections from outside | rules "nothing exposed on production's node", "fixed addresses for the forwards alone"; `TestProductionTraefik`; verify "Check the firewall drops…" |
| Secrets in the repository or GitHub | none kept there: Infisical and Tailscale reached with GitHub's short-lived tokens, External Secrets brings the rest | rules "no Secret in the manifests", "production's Secrets from Infisical", "every Secret a workload needs is made"; `TestNoSecretInInfra`; gitleaks (`pr.secrets`); push protection (`tools/github -check`); `TestPlanGivesTheCredentialsOnlyToTofu`, `TestPlanShowsNoValue` |
| A stolen GitHub session changing production | production's jobs in the `production` environment, approved by the owner, `main` only; Infisical and Tailscale trust that environment's identity alone | `TestLoadRepositorySettings`, `TestEnvironmentDrift`; `TestPromoteRefuses`. The identities' bindings are set by hand (infra/MANUAL-STEPS.md) |
| A fork's pull request reaching production | no `pull_request_target`; outside contributors' workflows approved; the release's signer is `release.yaml` on `main` | rule "every source's signature checked"; `TestReleaseIdentity`; `TestRunRefusesAReleaseNotFromMain`; zizmor (`pr.actions`) |
| CI reaching more than it should | Tailscale tags: CI reaches only its machine's port 22 | the tailnet policy's rules and tests |
| OpenTofu's state revealing secrets | state and plans encrypted by OpenTofu with a passphrase from Infisical (`backend.tf`); the bucket private and versioned | `tools/accounts -check`; `TestBackups`. The bucket's settings are set by hand |
| Secrets on disk | k3s encrypts Secrets at rest (secretbox) | verify "Check k3s is ready, encrypts secrets, and keeps its audit log" |
| Compromised CI pushing a bad image | Flux applies only artifacts signed by `release.yaml` on `main`; images by digest; production moves only on an approved promote; actions pinned by hash; minimal permissions | rules "every source's signature checked", "every image pinned by digest", "nothing fetched at deploy time"; `TestPinnedDigests`, `TestWorkflowsVerifyAsFluxDoes`; verify "Wait for Flux's source, and its first three layers"; zizmor and the repository's pinned-actions setting |
| Pods attacking each other or the database | NetworkPolicies, default deny in `keel`; the database reached by the game, the operator and the few listed in [What may talk to what](#what-may-talk-to-what) | rules "every namespace fenced for ingress", "no address range but the internet"; `TestClustersKeepTheirRulesTogether` |
| A container breaking out | Pod Security Admission `restricted` everywhere but the listed exceptions: no root, read-only root filesystem, no capabilities, RuntimeDefault seccomp | rules "every namespace enforces restricted", "keel's Deployment"; verify "Check it refused none" |
| Account takeover | passkeys only; sessions and recovery codes kept as SHA-256 (256 and 128 random bits: no slow hash or pepper needed); sessions revocable | `TestMakeAnAccount`, `TestSignIn`, `TestTokens`, `TestForgetAccount`, `TestSignOut`, `TestRecoveryCode`, `TestRecovery`, `TestHashTokenRefusesMalformed`; fuzzed (below) |
| A player's cookie used across sites | `__Host-` cookies on the play host alone, Secure, HttpOnly, SameSite=Lax; the origin checked on the WebSocket upgrade and every state-changing request | `TestSessionCookie`, `TestOrigins`, `TestCrossOrigin`; online "a game connection from another origin is refused…" |
| An AI token against the game, or a session against MCP | separate hosts; MCP accepts only tokens issued for its exact address and reads no cookie; the game reads no bearer token | `TestDoor`, `TestCodeExchange` and `TestAuthorizeRefusals` ("another resource"); `TestLoadRejects` (the agents' listener apart). That MCP reads no cookie and the game no `Authorization` header is held by the code alone |
| A rogue AI app tricking an owner | a fresh passkey for every approval (5 minutes); the page shows the host the app returns to; exact redirect match; PKCE; `iss` in every answer; grants revocable at once | `TestApprovalRules`, `TestApprovalPage`, `TestRedirects`, `TestAuthorizeRefusals`, `TestMetadata`, `TestDoor`, `TestRevoke`; `approve/page.test.ts`; `oauth-approve.spec.ts` |
| Stolen AI tokens | kept as SHA-256; access tokens an hour; refresh tokens rotated, a reuse ending the grant; every grant ending 90 days after approval; the owner stops or revokes from the world page | `TestTokenShape`, `TestCodeExchange`, `TestRefresh`, `TestGrantsEndedBy`, `owner.TestLifetime`, `TestStopAndStart`, `TestEveryDoorRefusesAStoppedAccount`, `TestAStopAtSea` |
| Requests forged through client metadata documents | public HTTPS addresses only, checked at connect; no redirects; 5 KB and 3 s; the pod's egress policy | `TestClientIDs`, `TestDeniedRanges`, `TestFetch`; fuzzed |
| Development passkeys or tokens online | no development environment: a local game's passkeys are made for its own host, its tokens for its own issuer and MCP address (`KEEL_PLAY_ORIGIN`) | `TestLoadValid`, `TestLoadRejects` |
| Cloudflare's bot checks blocking AI apps | Bot Fight Mode and the AI bot rules off; a configuration rule `ai-apps` with no challenge at the MCP address and the token routes | `tools/accounts -check` and the owner's plan; online "a machine sailor's connection token calls handbook at the MCP address…" |
| Cheating clients | outcomes decided on the server; controls clamped to each boat's range; only what the player could see sent | `TestControlsClamped`, `TestPackClamps`, `TestOrdersOutOfBounds`, `TestModifiedClient`, `TestAreaAndBands`, `TestChunksSecret`; fuzzed |
| A player's text run as code in another's page | text only ever inserted as text, never markup (the Biome rule `build/no-html-sinks.grit`); names isolated for bidirectional text; the pages' policy with Trusted Types | `npx biome ci`; `chatwords.test.ts` "never markup…", `account.test.ts` "is text inside a <bdi>"; `TestPagePolicies`, `policy.spec.ts` |
| Spam and abuse | the limits above, at Cloudflare, Traefik and keel; the human check; the filter; mute, block and report | the limits' rows; `TestChatAboard`, `TestBlockAboard`, `TestReportsAct` |
| A bot farming accounts | the human check, the count per address and the total's alarm | `TestNewSailorsPerAddress`, `TestHumanCheck`; `TestAlertRules` |
| Backups deleted with a stolen key | keys scoped to their bucket; Object Lock on the backups' buckets; a weekly dump to a second bucket | rules "the object stores", "the database's archive"; `TestBackupsAreProductions`, `TestQuietWindows`; the keys and the lock are set by hand (infra/MANUAL-STEPS.md) |
| An unpatched machine | daily security updates; Kured's reboots; k3s upgraded from the repository; Renovate for the rest | rule "the k3s upgrade plan"; `TestK3sPin`, `TestRenovateFindsEveryPin`; `machine.yaml`'s `audit` (Lynis, kube-bench) |

### Fuzzing

Every decoder of what a client sends has a fuzz target, its seeds the
tests' own bodies, run with every test:

- the game connection: `FuzzDecodeClient`, `FuzzApplyEntries`
  (`internal/protocol`); the page's own of the other boats' views
  (`client/src/net/view.fuzz.test.ts`);
- making a sailor and signing in: `FuzzBegin` (the body, the month of
  birth, the look and the name, in the order begin checks them),
  `FuzzPasskeyMade` and `FuzzPasskeyUsed` (the browser's answers, as
  go-webauthn reads them), `FuzzClientReport` (`internal/api`);
  `FuzzRecoveryCode`, `FuzzSessionCookie` (`internal/auth`);
- AI apps: `FuzzAuthorize`, `FuzzTokenForm` (the token and revoke
  forms), `FuzzRegister`, `FuzzRedirect`, `FuzzClientDocument`,
  `FuzzParseToken` (every token's shape and checksum, the connection
  token's among them) (`internal/oauth`); `FuzzToolArguments`, every
  tool's arguments (`internal/agentapi`);
- the rest: `FuzzParse` (the catalog), `FuzzRead` (the input log),
  `FuzzCheckName`, `FuzzCheckChat`.

`ci.yaml` fuzzes six of them for 30 s on every pull request (see
[Checks](#checks)). `security.yaml`'s `fuzz` job fuzzes every one, found
by `go test -list '^Fuzz' ./...` so a new target joins by itself, for a
minute each, weekly and by hand; a failing input is kept as the run's
`fuzz-failures` artifact. To replay one, put it in the package's
`testdata/fuzz/<target>/` and run `go test -run '<target>/<file>'` there; to
fuzz one here:

```sh
go test -run '^$' -fuzz '^FuzzAuthorize$' -fuzztime 60s ./internal/oauth
```

## Commits

Changes reach `main` only through pull requests, merged by squashing. Every
commit must be signed; the `main` ruleset refuses unsigned ones. To sign with
an SSH key:

```sh
git config gpg.format ssh
git config user.signingkey ~/.ssh/id_ed25519.pub
git config commit.gpgsign true
git config tag.gpgsign true
```

and add the same key on GitHub as a **signing** key (Settings → SSH and GPG
keys). Every source file starts with `SPDX-License-Identifier: AGPL-3.0-only`.

## Repository settings

GitHub's settings for this repository are kept in `.github/settings/`: the
repository's own, Actions', the rulesets, and the `production` environment
(`environments.json`: who must approve a job that runs in it, and that
only `main`'s workflows may).

```sh
go run ./tools/github -check   # print every difference
go run ./tools/github -apply   # make the repository match
```

Both use your own `gh` login. Settings GitHub has no API for are listed in
[repository-settings.md](repository-settings.md).

## Troubleshooting

- **The phone cannot load the page.** Guest and office Wi-Fi often stop
  devices on the network reaching each other. Use the phone's hotspot with
  the computer joined to it, or `tailscale serve`.
- **The phone says "not secure".** The certificate is not trusted yet, or
  only half-way: on an iPhone, check that the switch in Certificate Trust
  Settings is on. Do not tap through the warning; the game needs a real
  secure context.
- **The setup page does not load.** The phone cannot reach the computer.
  Check both are on the same Wi-Fi, and that macOS allowed incoming
  connections when `tools/dev` first started (System Settings → Network →
  Firewall → Options).
- **"node is …; this repository needs …".** Run `nvm install && nvm use`.
- **"client/node_modules has no wasm-opt".** Run `npm ci` in `client/`;
  `tools/dev` does it for you.
- **TinyGo will not download or unpack.** Delete `.dev/tinygo` and run again.
  A digest mismatch means the archive is not the one pinned: do not work
  around it.
- **`tools/polar -check` fails after a change to the physics.** Run
  `go run ./tools/polar` and read the table: a capsizing row or a sudden
  change in the best sheet points at the part that moved. Recalibrate in the
  order above.
- **The developer page says the physics differs from the server.** Note the
  phone, browser and first difference shown, and open an issue: the golden
  tests should have caught it.
- **Port 5173, 5174 or 8080 is in use.** Another copy of `tools/dev`, or
  another Vite, is running.
- **"neither docker nor podman is installed" or "… is not running".**
  Install or start Docker Desktop (or Podman: `podman machine start`), or set
  `KEEL_DEV_DATABASE_URL` to a PostgreSQL 18 of your own.
- **"the database's container or volume exists but .dev/db.env is
  missing".** The password is lost with the file: `go run ./tools/dev
  -db-reset` removes the container and its data, and the next start makes
  them again.
- **Port 5433 is in use.** Another PostgreSQL holds it; stop it, or use it
  through `KEEL_DEV_DATABASE_URL`.
- **"the database is behind this build: run keel migrate".** `tools/dev`
  migrates before every start; a `keel serve` started by hand needs
  `keel migrate` first.
- **`tools/cluster`: "limactl is not installed".** `brew install lima`;
  the message names whatever else is missing.
- **`tools/cluster`: the phone cannot open `https://macbook.local`.** Some
  Android phones cannot resolve `.local` names (on a VPN, or without the
  updated resolver); use the Mac's Wi-Fi address shown by `-status`, where
  it plays but makes no passkey. Check the Mac's name with `scutil --get
  LocalHostName`.
- **`tools/cluster`: port 80 or 443 is in use on the Mac.** Something else
  holds it; Lima cannot forward Traefik's ports until it is stopped.
- **`tools/cluster`: a step waits and then fails.** `go run ./tools/cluster
  -status` shows the pods; `kubectl describe` and `kubectl logs` (with the
  kubeconfig above) say why. `limactl shell keel-local sudo journalctl -u
  k3s` has k3s's own log.
- **`tools/cluster`: start again from nothing.** `go run ./tools/cluster
  -delete`, then `-up`. Lima keeps Ubuntu's image in its cache.
- **`tools/cluster -release`: "the release could not be fetched by Flux".** The
  build has no release (look for its `release` run on `main`), or the
  package `keel-manifests` is still private: Flux reads it with no
  credential ([repository-settings.md](repository-settings.md)).
- **`tools/cluster -release`: "the release was refused by Flux".** Its signature
  is not the release workflow's on `main`. Nothing of it was applied; the
  message is Flux's, and names the signer it found.
- **`tools/cluster -release`: the game's pod cannot pull its image.** The
  package `keel` is still private: the node pulls it with no credential.
- **kubeconform: "could not find schema for …".** A kind the manifests did
  not use before: `go run ./tools/cluster -up`, then `-schemas`, and commit
  the new file in `infra/schemas/`.
- **`promote`: "requires nobody's approval".** The `production`
  environment is missing or has lost its reviewer: `go run ./tools/github
  -apply`.
- **Tests say "no test database".** Run `go run ./tools/dev -db` once; the
  tests read `.dev/db.env`.
