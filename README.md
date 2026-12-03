# orangebeard-report

A dependency-free CLI that lets a coding agent (or any script) report a whole
test run — suites, tests, steps, and logs, arbitrarily nested — into
[Orangebeard](https://orangebeard.io) with one JSON document and one HTTP
call, instead of hand-rolling the real-time start/finish REST sequence.

It's a thin wrapper around Orangebeard's bulk test-run import endpoint:
`POST /listener/v3/{projectName}/test-run/bulk`
(orangebeard-io/team-soju#4781).

**You can also use this as an effortless way to set up Orangebeard reporting
in a project you haven't wired up yet.** Just ask your agent to set up
Orangebeard reporting — the skill (`SKILL.md`) checks whether the project's
existing test framework already has a dedicated Orangebeard listener
published at `github.com/orangebeard-io` (jest, cypress, playwright, JUnit,
and more) and offers to configure that instead, since a real listener
reports automatically from inside the framework with no per-run JSON to
author. It only falls back to this CLI when no dedicated listener exists for
that framework — so one request gets you the right integration, not
necessarily this one.

## Getting started

Two separate things get installed: the `orangebeard-report` **CLI binary**
(does the actual HTTP call) and the **skill** (`SKILL.md` — instructions that
tell your coding agent when and how to use the CLI). Both are needed.

### 1. Install the CLI

**Download a prebuilt binary** (no Go toolchain needed) from the
[latest release](https://github.com/orangebeard-io/orangebeard-agent-cli/releases/latest) —
a zero-dependency static binary for linux/darwin/windows (amd64+arm64).
Extract the archive and put `orangebeard-report` (or `orangebeard-report.exe`
on Windows) on your `PATH`.

**Or build from source** (requires Go 1.27 or newer). `go install` names the binary
`orangebeard-agent-cli`; rename it to `orangebeard-report`:

```sh
go install github.com/orangebeard-io/orangebeard-agent-cli@latest
```

```sh
git clone https://github.com/orangebeard-io/orangebeard-agent-cli
cd orangebeard-agent-cli
go build -o orangebeard-report .
```

Every merge to `main` cuts a new release automatically (`.github/workflows/release.yml`).

`report` checks for a newer release automatically — at most once every 24h
(tracked in a small cache file under your OS user-cache directory, not
`.orangebeard/`), so it costs nothing on every invocation. If you're behind,
it prints a one-line notice to stderr; it never blocks or fails the command,
and a release binary built without a version tag (a `go build`/`go install`
from source, i.e. `--version` prints `dev`) skips it entirely since there's
nothing meaningful to compare.

### 2. Install the skill in your agent

**Claude Code** loads skills from a `SKILL.md` file under a `skills/`
directory — user-scoped (`~/.claude/skills/`, available in every project) or
project-scoped (`.claude/skills/` inside one repo, shareable with your team
via version control). Pick one:

`SKILL.md` refers to `README.md` for the full JSON contract, so fetch both
into the same directory — Claude Code only auto-loads `SKILL.md`'s content
up front, but the agent can read sibling files in its own skill directory on
demand, which is what makes that reference resolve at all:

```sh
# User-scoped — available in every project on this machine
mkdir -p ~/.claude/skills/report-all-tests
for f in SKILL.md README.md; do
  curl -fsSL "https://raw.githubusercontent.com/orangebeard-io/orangebeard-agent-cli/main/$f" \
    -o ~/.claude/skills/report-all-tests/"$f"
done
```

```sh
# Project-scoped — commit this so the whole team gets it
mkdir -p .claude/skills/report-all-tests
for f in SKILL.md README.md; do
  curl -fsSL "https://raw.githubusercontent.com/orangebeard-io/orangebeard-agent-cli/main/$f" \
    -o .claude/skills/report-all-tests/"$f"
done
```

Restart Claude Code (or start a new session) and it picks up the skill
automatically — no further registration step.

**Codex** can install skills using the skill installer. Run `$skill-installer https://github.com/orangebeard-io/orangebeard-agent-cli` in codex to install the cli and the report-all-tests skill.

**Other agents** that don't share a common skill-loading
mechanism: The pragmatic equivalent is pointing whatever custom-instructions
file your agent supports (e.g. Copilot's `.github/copilot-instructions.md`)
at this repo's `SKILL.md`, or pasting its contents in directly — the
instructions themselves don't assume Claude Code, only the CLI they wrap.

### 3. Configure your project

```sh
# Once per project — writes .orangebeard/config.env (gitignore this: it holds a token)
orangebeard-report init --endpoint https://app.orangebeard.io/[organization] --token obp_YOUR_TOKEN --project my-project
```

Configuration is per-project, not global — run `init` again for every
separate project/repo you want to report from. The endpoint is your
Orangebeard address including the organization
(`https://app.orangebeard.io/[organization]`) — the server routes on it, so
shortening it to a bare host will break.

The token is a personal access token with the `Listener` scope (`obp_...`),
with access to the project. The older listener token (UUID) still works, but
is deprecated and stops working on 1 April 2027.

### 4. Try it

Ask your agent to do something and report it — e.g. *"check that the login
page loads, then report the result with the report-all-tests skill"*. Or ask
it to set the whole thing up for you — e.g. *"set up Orangebeard reporting
for this project"* — and it'll find the right integration for whatever test
framework is already here (see above). Or submit a document directly:

```sh
orangebeard-report report path/to/run.json
```

A `201` means the run was validated and **enqueued**, not that it has
finished processing — Orangebeard's V3 API is asynchronous end to end. The
CLI's success message reflects that ("submitted", never "done").

## The JSON document

Field names mirror Orangebeard's real-time API 1:1. No IDs are supplied by
the caller — the server mints every UUID.

```jsonc
{
  "idempotencyKey": "…",                    // optional — the CLI generates one if omitted
  "testSetName": "My App Manual Validation", // required, static (see below)
  "startTime": "2026-09-03T10:00:00Z",       // required
  "endTime": "2026-09-03T10:05:00Z",         // required
  "description": "optional",
  "attributes": [                            // see "Required attributes" below
    { "key": "reference_url", "value": "…" },
    { "key": "Agent", "value": "Claude" },
    { "key": "stage", "value": "regression" }
  ],
  "suites": [                                // at least one suite; tests never live directly on the run
    {
      "name": "Checkout",                    // required per suite
      "description": "optional",
      "attributes": [],
      "suites": [ /* nested sub-suites, recursive */ ],
      "tests": [
        {
          "testName": "Guest can complete purchase", // required
          "testType": "TEST",                // TEST | BEFORE | AFTER, default TEST
          "status": "PASSED",                // required unless the test has steps; one of PASSED|FAILED|SKIPPED|STOPPED|TIMED_OUT
          "startTime": "…", "endTime": "…",
          "description": "optional",
          "attributes": [],
          "logs": [{ "logTime": "…", "message": "…", "logLevel": "INFO", "logFormat": "PLAIN_TEXT",
                     "attachments": [] }],  // optional — see "Attachments" below
          "steps": [                          // optional, ordered, recursive
            { "stepName": "Fill shipping form", "status": "PASSED",
              "startTime": "…", "endTime": "…", "logs": [],
              "steps": [ /* nested sub-steps */ ] }
          ]
        }
      ]
    }
  ]
}
```

`logLevel` is one of `DEBUG | INFO | WARN | ERROR`. `logFormat` is one of
`PLAIN_TEXT | HTML | MARKDOWN` — use `MARKDOWN` to log source code as a
fenced code block.

### Required attributes

Every run should carry these three run-level `attributes`:

- **`reference_url`** — a link back to the agent session that produced this
  run, if the environment exposes one. Omit if none exists; never fabricate
  one.
- **`Agent`** — an identifying value for which agent produced the run (e.g.
  `"Claude"`, `"Copilot"`, `"Codex"`).
- **`stage`** — where in the process these tests ran, e.g. `"building"`
  (mid-build checks on work in progress), `"regression"` (regression
  testing), `"feature"` (testing one specific feature). Free-form — pick
  whatever value best describes the moment.

### Documenting intent, not just outcome

A run should be legible to someone who wasn't there when it ran:

- Use `description` fields and/or self-evident suite/test/step naming to
  convey what was being checked and why.
- If a test is coded, log its source (`logFormat: "MARKDOWN"`, fenced as a
  code block).
- Log the expected outcome, what was observed, and the actual outcome for
  each test/step that did real work.
- A `FAILED` test requires at least one `logLevel: "ERROR"` log stating,
  in terms a human can act on, what broke and why — not a bare stack trace.

See `SKILL.md` for a worked example combining all of the above.

### Attachments (screenshots, video, Playwright traces)

Requires an Orangebeard instance running orangebeard-io/team-soju#4784 or
later — see "Errors" below for what happens against an older instance.

Declare a local file on any `log` entry:

```jsonc
"logs": [{
  "logTime": "…", "message": "checkout failed", "logLevel": "ERROR",
  "attachments": [
    { "attachmentRef": "shot1", "fileName": "checkout-fail.png", "path": "screenshots/checkout-fail.png" }
  ]
}]
```

- `attachmentRef` — required, a short string you make up, **unique across
  the whole document**. The server echoes it back so the CLI knows which
  minted UUIDs each declared file belongs to.
- `fileName` — required; shown if the attachment never arrives (see below).
- `path` — required; a local filesystem path, resolved relative to the
  CLI's working directory.
- `contentType` — optional; guessed from the file extension if omitted.

After a `report` call that declares attachments succeeds, the CLI
automatically uploads each file via a follow-up call, using the UUIDs the
server returned, and prints per-file success/failure. **The server holds the
run open only for a bounded window while waiting for declared attachments**
(not indefinitely) — if a file never arrives (upload failed, agent crashed
before uploading, network dropped), the run finishes anyway once that window
elapses, minus that attachment, with a warning logged server-side. A run
that declares no attachments behaves exactly as before — no waiting, no
behavior change.

Attaching directly to a test or step (without an intermediate log) isn't
supported through this JSON path yet — anchor the attachment to a `log`
entry instead (e.g. the `ERROR` log describing the failure).

### Static-naming discipline — read this before generating a document

Orangebeard's history/trend continuity keys on
**`(project, testSetName, ordered suite-name path, testName)`**. If any of
those change between runs, that test's timeline breaks — Orangebeard sees a
brand-new test, not a continuation. When an agent generates this document
across multiple sessions or runs for the "same" logical test suite:

- `testSetName`, suite `name`s, and `testName`s must be **byte-identical**
  across runs — not paraphrased, not re-derived per run. Plain readable
  strings are fine (`"Manual QA Checkout"`, spaces and normal
  capitalization included) — there's no need for dashed/kebab-case; the
  only requirement is consistency, not a particular format.
- **Never embed a date, time, version number, or build tag in any of these
  identity fields** — not even for a run that seems like a one-off. Doing so
  guarantees a fresh history line the moment a similar run happens again,
  which defeats the point of static naming. That information belongs in
  `startTime`/`endTime` or `description`, not the name.
- `BEFORE`/`AFTER` items are the one exception: reusing the same name (e.g.
  `BeforeAll`) across genuinely different instances is expected and normal —
  Orangebeard does not collapse them.

#### The reported-structure ledger

An agent has no memory of what it named things in a prior session, so
"byte-identical" is hard to guarantee from intent alone. After every
successful `report`, the CLI merges the submitted testSetName/suite-path/
testName tree into `.orangebeard/reported-structure.json` — a per-project
ledger of everything reported so far. Unlike `config.env` (gitignored, holds
a token), this file has no secret in it and is meant to be **committed**, so
every session and every teammate's agent sees the same history of exact
names to reuse. `SKILL.md` instructs the agent to check this file before
inventing a name for what might be a recurring check.

### Errors

- **400** — the whole document was rejected; every violation is listed
  together (`path` + `message`), not just the first.
- **409** — the `idempotencyKey` was already used with a different request
  body (a genuine retry always resends the identical body).
- **404** — the CLI distinguishes an ordinary business 404 (e.g. unknown
  project — printed as-is) from a 404 that means *this Orangebeard instance
  predates the bulk-import endpoint* (printed as "this Orangebeard instance
  doesn't support bulk import yet").
- **Declared attachments against an older server** — if the document
  declares attachments but the response comes back in the old bare-UUID
  shape, the run is still reported as submitted (an older server creates
  the run fine, it just silently ignores the unrecognized `attachments`
  field) — the CLI prints a warning that declared attachments were not
  uploaded, instead of failing the whole command over a decode mismatch.

## Development

TDD: `internal/orangebeard` has full unit-test coverage of the HTTP
response-handling branches (`client_test.go`, via `httptest.Server`) and the
config round-trip (`config_test.go`). Run:

```sh
go test ./...
```

## Scope / out of scope

Current scope is `init` + `report`, matching the approved design's 48-hour
cut. Explicitly deferred: a `junit` subcommand (thin wrapper around the
pre-existing `POST /v3/test-tool/junit/import`), attachments, and
package-manager publishing. Tracked in orangebeard-io/team-soju#4783.

Distributed from [github.com/orangebeard-io/orangebeard-agent-cli](https://github.com/orangebeard-io/orangebeard-agent-cli),
vendored by pinned git ref or a tagged release — see #4783.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
