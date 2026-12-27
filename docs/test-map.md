# Legacy test map (plan Task 9)

This is the table the plan's Task 9 asks for: every test of the legacy commsgun, mapped to its home on the `kit`
branch. It covers all 507 legacy tests at the golden revision `8298d23`: the 289 Go `Test*` functions and the
218 UI unit tests and Playwright specs. Each test is listed by its exact name, once. A test inside a loop or an
`it.each` counts once, by its title as written in the source (`${name}`, `%s`), and its cases are named in the note
where they matter.

## How to read it

- **Kind** is one of these:
  - `kept`: the same test, by name, in the same file. Fixtures changed only where an app's key moved to `SERVICE_KEYS`
    (`enqueue/helpers_test.go`, `submission/*_test.go`, `worker_test.go::TestInstanceScopesByteIdentical`);
  - `moved`: the same test, by name, in another file;
  - `renamed`: the same test in the same file under a new name;
  - `rewritten`: a different test that carries the property, usually against the Connect RPCs, the kit listeners or
    the real API instead of the legacy stub;
  - `replaced`: a contract that spec §4.2 replaces (`replaced (§4.2)`), with the kit test that covers the kit's side
    where there is one;
  - `dropped`: the property no longer exists, with the basis in the note;
  - `gap`: nothing at HEAD covers the property. No row has it now; the [Gaps](#gaps) section says what closed the
    earlier gaps and what is still only partly covered.
- **New home** is one or more of these, separated by `;`:
  - a Go test, as `path::TestName` (or `path::TestName/subtest`);
  - a UI test, as `path::describe › title`, the title path Playwright and Vitest report;
  - a golden file together with the test that replays it;
  - `replaced (§4.2)`, `dropped`, or `— (gap)`.
- **Paths:**
  - `api/…` and `ui/…` are the `kit` branch of commsgun. The Go module moved to the repository root in Task 5; the
    `api/internal/…` paths did not change. Tests whose first line is `// tenantkit: generated, do not edit` are the
    kit's, generated into this repository (`api/cmd/commsgun-api/main_test.go`, `api/internal/service/service_test.go`,
    and `ui/e2e/{a11y,account,admin,api-down,auth,health,nojs,palette,shell,sso,targets,theme}.spec.ts`).
  - `kit/go/…` is the kit module `github.com/davcs86/homelab-tenant-kit/go` at the version `go.mod` pins (`v1.3.3`).
  - `goldens/…` is `testdata/goldens/…`.
- **The replaying tests:** `TestEveryGoldenReproduced` (all 101 goldens) and `TestRoutingGoldensReproducedByRun` (8 of
  them, against `run serve`) are in `api/cmd/commsgun-api/goldens_test.go`.
- **Bases for replacements and drops** (spec §4.2 and PR #23):
  - **K2.** The admin JSON on 9201 becomes Connect RPCs on 9201. The Connect codec and the kit chain own the HTTP
    methods, the routes and JSON decoding, so the legacy method, route and decoding cases are dropped. Times are typed,
    so `invalid_instant` is dropped.
  - **K3 and U2.** The env becomes the kit's (`AUTH_MODE`, `DATA_DIR`, the listen addresses, `INTERNAL_API_TOKEN` and
    `SESSION_SEAL_KEY` for `ADMIN_API_TOKEN` and `SESSION_SECRET`).
  - **U4.** The cookies and the sign-in, sign-out, account and SSO routes become the kit's (`/login`, `/auth/login`,
    `/auth/callback`). The `users`, `identities` and `sessions` tables become the kit's identity tables; sessions are
    not carried (§4.3.6).
  - **U1.** The UI's start-up admin import becomes the kit CLI, and its `/healthz` body changes (§4.3.10).
  - **The legacy stub API.** The legacy e2e specs ran against a stub with scenarios (outages per endpoint, hostile
    data, final outcomes). The specs now run against the real API with the fake provider, which stops at `sent`.
- Every cited test was found by grep, and its body was read to confirm that it asserts the behaviour. The plan's
  Golden exceptions table is empty, so no row is an exception.

### The mechanical check

`testdata/legacy-tests.txt` lists every legacy test id, one per line: `path::TestName` for Go and `path::title path`
for the UI. `api/cmd/commsgun-api/testmap_test.go::TestTestMapCoversEveryLegacyTest` reads it and this file. It fails on:

- a legacy id with no row, or with more than one;
- a row whose id is not in the list, or whose section's count is wrong;
- a row with an unknown kind, an empty new home, or (for `replaced`, `dropped` and `gap`) no note;
- a cited `api/…` or `kit/go/…` test whose file does not declare `func TestName`;
- a cited `ui/…` test whose file does not hold its title, or a cited golden that does not exist.

It logs each `gap` row. The list is generated from the legacy revision, in a checkout that has it:

```sh
rev=8298d23
(git grep -n '^func Test' "$rev" -- '*.go' |
	sed -E "s/^$rev:([^:]+):[0-9]+:func (Test[A-Za-z0-9_]*).*/\1::\2/" | LC_ALL=C sort
	python3 -I /tmp/ui_titles.py "$rev" $(git ls-tree -r --name-only "$rev" ui | grep -E '\.(spec|test)\.ts$' | LC_ALL=C sort)
) > testdata/legacy-tests.txt
```

`/tmp/ui_titles.py` is this script. It prints each `test(…)`, `it(…)` and `.each(…)(…)` call whose first argument is a
string, under the titles of the `describe` calls around it:

```python
import re, subprocess, sys
# Usage: python3 ui_titles.py REV FILE...  -> prints FILE::describe › … › title, one per test()/it() call.
rev, files = sys.argv[1], sys.argv[2:]
CALL = re.compile(r'(?m)^([ \t]*)(test|it|describe)((?:\.(?:describe|only|skip|fixme|serial|parallel|concurrent))*)(\.each)?\s*\(')
def skip_str(s, i):
    q = s[i]; i += 1
    while s[i] != q:
        if s[i] == '\\': i += 1
        elif q == '`' and s.startswith('${', i):
            i = close(s, i + 1, '{', '}')
        i += 1
    return i
def close(s, i, o, c):  # s[i] == o; returns index of the matching c
    depth = 0
    while True:
        ch = s[i]
        if ch in '\'"`': i = skip_str(s, i)
        elif s.startswith('//', i): i = s.index('\n', i) - 1
        elif s.startswith('/*', i): i = s.index('*/', i) + 1
        elif ch == o: depth += 1
        elif ch == c:
            depth -= 1
            if depth == 0: return i
        i += 1
def title_at(s, i):  # first argument at s[i:], if a string literal
    while s[i] in ' \t\r\n': i += 1
    if s[i] not in '\'"`': return None
    j = skip_str(s, i)
    return s[i + 1:j].replace("\\'", "'").replace('\\"', '"')
for f in files:
    s = subprocess.run(['git', 'show', f'{rev}:{f}'], capture_output=True, text=True, check=True).stdout
    stack = []
    for m in CALL.finditer(s):
        name, mods, each = m.group(2), m.group(3), m.group(4)
        open_paren = m.end() - 1
        end = close(s, open_paren, '(', ')')
        t = title_at(s, end + 2) if each else title_at(s, open_paren + 1)
        if t is None: continue
        while stack and stack[-1][0] < m.start(): stack.pop()
        if name == 'describe' or '.describe' in mods:
            stack.append((close(s, end + 1, '(', ')') if each else end, t)); continue
        print(f + '::' + ' › '.join([d for _, d in stack] + [t]))
```

## Go tests (289)

### `api/cmd/commsgun-api/admin_test.go` (9)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAdminAdd` | replaced | replaced (§4.2) | U1: the kit CLI. Legacy `add` is the kit's `create`: `kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly` ("existing user"). |
| `TestAdminCreate` | replaced | replaced (§4.2) | U1: the kit CLI. Covered by `kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly` (creates with a role, refuses an existing user). The legacy "users already exist" first-user guard has no kit counterpart: `create` takes `--role`. |
| `TestAdminDisableEnable` | replaced | replaced (§4.2) | U1: the kit CLI. `kit/go/admincli/admincli_test.go::TestDisableRevokesSessionsAndEnableRestoresLogin`. |
| `TestAdminNeedsOnlyDataDir` | replaced | replaced (§4.2) | U1: the kit CLI. The kit CLI runs with `DATA_DIR` alone for the verbs that need no directory: `api/cmd/commsgun-api/main_test.go::TestAdminRefusesDirectoryVerbsWithoutTheDirectory` (kit-generated). |
| `TestAdminNeverPrintsPassword` | replaced | replaced (§4.2) | U1: the kit CLI. `kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly` checks every run and refusal; `kit/go/admincli/cli_audit_test.go::TestCLIAuditLinesLeaveStdoutAsItWas`. |
| `TestAdminRefusesBadInput` | replaced | replaced (§4.2) | U1: the kit CLI. `kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly` (short password, empty stdin, extra argument), `kit/go/admincli/admincli_test.go::TestUnknownVerbAndUsage`, `kit/go/identity/local/local_test.go::TestCreateAndSetPasswordRules`. |
| `TestAdminResetPassword` | replaced | replaced (§4.2) | U1: the kit CLI. `kit/go/admincli/admincli_test.go::TestResetPasswordAssignRevokeGrantUngrant`; the sessions end: `kit/go/identity/adminsvc/service_test.go::TestResetPasswordRevokesSessions`. |
| `TestAdminUnlink` | replaced | replaced (§4.2) | U1: the kit CLI. `kit/go/admincli/directory_test.go::TestCLIUnlinkAndRelink`; `kit/go/useradmin/unlink_test.go::TestUnlinkNothingEndsSessionsOnly`. |
| `TestAdminWhileServerRuns` | replaced | replaced (§4.2) | U1: the kit CLI. Disable beside a running server: `kit/go/admincli/admincli_test.go::TestDisableRevokesSessionsAndEnableRestoresLogin`, and the session is refused on its next call: `kit/go/identity/sessionsvc/service_test.go::TestSessionLosesAccessOnTheNextCall`. |

### `api/cmd/commsgun-api/instance_test.go` (1)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestInstanceIDDiffersFromTypeName` | moved | `api/internal/service/runtime_test.go::TestInstanceIDDiffersFromTypeName` | Next to the runtime (Task 7), over a provider in the database. |

### `api/cmd/commsgun-api/main_test.go` (9)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAddressesFromEnv` | rewritten | `api/cmd/commsgun-api/main_test.go::TestServeBindsFromTheVariable` | Kit-generated. `ENQUEUE_ADDR` and `ADMIN_ADDR` are honoured, and smtp stays off while `SMTP_ADDR` is unset (`when_unset: off`). A host name or another port is refused, naming the variable. |
| `TestBuildProvidersOneCheckerPerChannel` | rewritten | `api/internal/pool/pool_test.go::TestSameIDOnTwoChannels`; `api/internal/pool/pool_test.go::TestEnabledBuildsEachClientOnce` | Clients come from the providers in the database: one per channel and id, which the poller shares. |
| `TestBuildProvidersRefusesEmptyInstanceID` | dropped | `dropped` | The API makes every id (`api/internal/service/providers_test.go::TestCreateProvider`); an imported provider's is its type's name. |
| `TestBuildProvidersUnknownType` | rewritten | `api/internal/pool/pool_test.go::TestUnusable`; `api/internal/pool/pool_test.go::TestRealClients`; `api/internal/config/config_test.go::TestProviderErrorTextPinned` | An unknown type in the database is an unusable provider; in the configuration it still refuses to start. |
| `TestEndToEndWithFakeProvider` | moved | `api/internal/tasks/tasks_test.go::TestEndToEndWithFakeProvider` | Under the kit's `app.Run` serve loop with commsgun's tasks and listeners. The 9200 cases (backlog 200, unknown path 404 JSON) are kept. "Admin path on enqueue listener": 9200 answers every path it does not route with the JSON 404, pinned by `goldens/enqueue/not_found_unknown_path.json` + `api/cmd/commsgun-api/goldens_test.go::TestEveryGoldenReproduced`. "Admin API without token": `api/internal/service/admin_test.go::TestAdminMethodsNeedASessionAndTheirPermission` and `api/cmd/commsgun-api/main_test.go::TestEveryNonPublicMethodRefusesAnonymousCallers`. "Enqueue path on admin listener" and "backlog on admin listener": `api/cmd/commsgun-api/goldens_test.go::TestRoutingGoldensReproducedByRun` posts both paths to the kit API's 9201 under `run serve` and requires 404. |
| `TestGracefulShutdown` | moved | `api/internal/tasks/tasks_test.go::TestGracefulShutdown` | Serve returns nil within a lease, and every message is left sent or queued. |
| `TestLogsCarryNoSecretsOrAddresses` | moved | `api/internal/tasks/tasks_test.go::TestLogsCarryNoSecretsOrAddresses` | App key, recipients, sender, subject, body and provider text. The admin token, password and session token are the kit's now (§4.2 K2, U4): `kit/go/identity/sessionsvc/service_test.go::TestNoSecretInLogs` and `kit/go/identity/adminsvc/service_test.go::TestAuditLinesAndNoSecretsInLogs`. |
| `TestRefusesToStartOnBadConfig` | rewritten | `api/internal/listeners/listeners_test.go::TestStartRefusals`; `api/internal/config/config_test.go::TestLoadRejects` | Serve's service refuses to open, naming the app and never a key (6 cases); `{}` (no apps) is `TestLoadRejects`'s "no apps" row. Nothing binds first: the kit runs `tasks.List`, which opens the service, before any listener (`kit/go/app/app_test.go::TestTasksStartBeforeListening`). |
| `TestSMTPOnWithCertificate` | rewritten | `api/internal/listeners/listeners_test.go::TestSMTPRefusesBelowTLS12` | The greeting, `EHLO` and `STARTTLS` on the kit-served listener with a test certificate. The second half (an unreadable certificate or key refuses start-up naming `SMTP_TLS_CERT_FILE, SMTP_TLS_KEY_FILE` before any bind): `api/internal/listeners/listeners_test.go::TestSMTPRefusesAnUnreadableCertificate`. |

### `api/internal/admin/account_test.go` (15)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAccountBodiesStrict` | replaced | replaced (§4.2) | U4: the kit's sessions. The account routes are gone; the kit's session RPCs are decoded by the Connect codec. |
| `TestAccountLogsCarryNoSecrets` | replaced | replaced (§4.2) | U4: the kit's sessions. `kit/go/identity/sessionsvc/service_test.go::TestNoSecretInLogs`, `kit/go/identity/adminsvc/service_test.go::TestAuditLinesAndNoSecretsInLogs`. |
| `TestAccountMethods` | replaced | replaced (§4.2) | U4: the kit's sessions. The account routes are gone; a unary RPC is a POST. |
| `TestAuthRoute` | replaced | replaced (§4.2) | U4: the kit's sessions. `AUTH_MODE` is the kit's: `api/cmd/commsgun-api/main_test.go::TestUnknownAuthModeIsRefused`, `kit/go/identity/sessionsvc/service_test.go::TestSignInRefusedInOIDCMode`. |
| `TestBootstrapImport` | replaced | replaced (§4.2) | U1: the UI's start-up admin import becomes the kit CLI's `create` (`kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly`); migrate creates no user (`api/cmd/commsgun-api/main_test.go::TestMigrateCreatesNoUser`). |
| `TestBootstrapImportRace` | replaced | replaced (§4.2) | U1, as above. Concurrent creates of one user make one: `kit/go/identity/identity_test.go::TestConcurrentCreatesOfOneUsernameMakeOneUser`. |
| `TestEveryRouteNeedsSessionButFour` | rewritten | `api/internal/service/admin_test.go::TestAdminMethodsNeedASessionAndTheirPermission`; `api/cmd/commsgun-api/main_test.go::TestEveryNonPublicMethodRefusesAnonymousCallers` | Every admin RPC needs a session; the four exempt account routes are replaced (§4.2 U4). `GetStatus` is the only public method (`api/internal/service/service_test.go::TestGetStatusIsPublic`). |
| `TestIdentities` | replaced | replaced (§4.2) | U4: the kit's sessions. `kit/go/identity/sessionsvc/oidc_test.go::TestLinkAttachesToTheSignedInUserAndReplacesTheSession`, `kit/go/identity/sessionsvc/oidc_test.go::TestLinkRefusals`, `kit/go/identity/sessionsvc/oidc_test.go::TestUsernameCollisionAsksToLink`. |
| `TestModeSwitchEndsRefusedSessions` | replaced | replaced (§4.2) | U4: the kit's sessions. No kit counterpart: a kit session is not tied to `AUTH_MODE`, so a session made before a switch keeps working until it expires or is revoked. Listed under [Gaps](#gaps) for the owner. |
| `TestReauth` | replaced | replaced (§4.2) | U4: the kit's sessions. The kit links without a password re-check: the provider is asked for a fresh sign-in (`ui/e2e/sso.spec.ts::linking asks the provider for a fresh sign-in and attaches it to the signed-in user`). Repeated wrong current passwords are limited: `kit/go/identity/sessionsvc/service_test.go::TestWrongCurrentPasswordsAreRateLimited`. |
| `TestSessionGetDelete` | replaced | replaced (§4.2) | U4: the kit's sessions. `kit/go/identity/sessionsvc/service_test.go::TestWhoAmIListsRolesAndPermissions`, `kit/go/identity/sessionsvc/service_test.go::TestSignOutRevokesTheSession`, `kit/go/session/session_test.go::TestSessionExpiresAndRevokes`. |
| `TestSessionStoreFault` | replaced | replaced (§4.2) | U4: the kit's sessions. Session lookup is the kit's. commsgun's own store faults are opaque `internal` with the cause logged: `api/internal/service/service_test.go::TestStoreFailureIsLoggedNotLeaked`, `api/internal/service/fail_test.go::TestAdminFailBusyAndInternal`. |
| `TestSessionsLocal` | replaced | replaced (§4.2) | U4: the kit's sessions. `kit/go/identity/sessionsvc/service_test.go::TestSignInReturnsASessionThatWorks`, `kit/go/identity/sessionsvc/service_test.go::TestWrongPasswordUnknownUserAndDisabledUserLookTheSame`, `kit/go/identity/sessionsvc/service_test.go::TestSignInRefusedInOIDCMode`; through serve: `api/cmd/commsgun-api/main_test.go::TestSignInGivesASessionForTheAPI`. |
| `TestSessionsOIDC` | replaced | replaced (§4.2) | U4: the kit's sessions. `kit/go/identity/sessionsvc/oidc_test.go::TestCreateOIDCSessionRefusals`, `kit/go/identity/sessionsvc/oidc_test.go::TestExistingAccountsAdmitOnlyLinkedPeople`, `kit/go/identity/sessionsvc/oidc_test.go::TestDisabledUserIsRefusedWhateverTheGroups`. |
| `TestUnknownUsernameUsesDummyHash` | replaced | replaced (§4.2) | U4: the kit's sessions. `kit/go/identity/local/local_test.go::TestWrongPasswordUnknownUserAndDisabledLookAlike`, `kit/go/identity/local/dummy_test.go::TestDummyHashIsBuiltWithTheSource`. |

### `api/internal/admin/handler_test.go` (6)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAdminAuth` | rewritten | `api/internal/service/admin_test.go::TestAdminMethodsNeedASessionAndTheirPermission` | Every admin RPC refuses an anonymous caller (unauthenticated) and a user without the permission (permission_denied). The `ADMIN_API_TOKEN` bearer shapes are replaced (§4.2 K2/K3): the UI's token is `INTERNAL_API_TOKEN`, `kit/go/session/session_test.go::TestAuthenticateNeedsTheInternalToken`. |
| `TestAdminBadParams` | rewritten | `api/internal/service/admin_test.go::TestAdminBadFilters` | Every refusal by name and field, for `GetStats` and `ListMessages`, including the first of several too-long fields and exactly 31 days. `invalid_instant` is dropped: times are typed `Timestamp`s (PR #23, Task 8). |
| `TestAdminEndpointsShape` | rewritten | `api/internal/service/admin_test.go::TestAdminAnswers` | Each read RPC over one seeded message: the default range, totals, `source_ip`, the detail, `not_found`, facets and overview, never the body. |
| `TestAdminFailBusyAndInternal` | rewritten | `api/internal/service/fail_test.go::TestAdminFailBusyAndInternal` | Busy is `unavailable` with a 1 s `RetryInfo` and not logged; anything else is opaque `internal` with the cause logged. |
| `TestAdminOnlyServesAdminPaths` | dropped | dropped | K2: the Connect codec and the kit chain own methods, routes and decoding. 9201 serves the Connect handlers and the kit's `/healthz`; 9200 keeps the JSON 404 (`goldens/enqueue/not_found_unknown_path.json`). |
| `TestAdminRejectsNonGET` | dropped | dropped | K2: the Connect codec and the kit chain own methods, routes and decoding. A unary Connect RPC is a POST by protocol. |

### `api/internal/admin/probe_test.go` (12)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestProbeIdempotent` | rewritten | `api/internal/service/admin_test.go::TestSendProbeIdempotent` |  |
| `TestProbeKeyCannotCollideWithAnOpsKey` | rewritten | `api/internal/service/admin_test.go::TestSendProbeKeyCannotCollideWithAnOpsKey` |  |
| `TestProbeKeyIsNamespaced` | rewritten | `api/internal/service/admin_test.go::TestSendProbeKeyIsNamespaced` |  |
| `TestProbeKeyLengthFollowsEnqueue` | rewritten | `api/internal/service/admin_test.go::TestSendProbeKeyLengthFollowsEnqueue` |  |
| `TestProbeLogHasNoDestination` | rewritten | `api/internal/service/admin_test.go::TestSendProbeLogHasNoDestination` |  |
| `TestProbeMethods` | dropped | dropped | K2: the Connect codec and the kit chain own methods, routes and decoding. The unauthenticated case is `api/internal/service/admin_test.go::TestAdminMethodsNeedASessionAndTheirPermission`. |
| `TestProbeOptions` | rewritten | `api/internal/service/admin_test.go::TestListProbes` | With sms, without sms, and without app ops. |
| `TestProbeRateLimited` | rewritten | `api/internal/service/admin_test.go::TestSendProbeRateLimited` | The window is in `QuotaFailure`, the 30 s in `RetryInfo`. |
| `TestProbeRejects` | rewritten | `api/internal/service/admin_test.go::TestSendProbeRefusals` | The 14 refusals that remain on the RPC, each by code, name and field, none queueing a message. Too large, not JSON, trailing data, unknown field and wrong type (`to`, `provider`) are dropped: the Connect codec decodes the request now. |
| `TestProbeSendEmail` | rewritten | `api/internal/service/admin_test.go::TestSendProbeEmail` | Also asserts the forwarded address as `source_ip`. |
| `TestProbeSendSMSHeld` | rewritten | `api/internal/service/admin_test.go::TestSendProbeSMSHeld` |  |
| `TestProbeStoreFailureLogsCauseWithoutText` | rewritten | `api/internal/service/admin_test.go::TestSendProbeStoreFailureLogsCauseWithoutText` |  |

### `api/internal/clock/clock_test.go` (2)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestFake` | kept | `api/internal/clock/clock_test.go::TestFake` |  |
| `TestRealIsUTCAndCurrent` | kept | `api/internal/clock/clock_test.go::TestRealIsUTCAndCurrent` |  |

### `api/internal/config/config_test.go` (10)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAuthModeConfig` | replaced | replaced (§4.2) | K3: `AUTH_MODE` is the kit's. `api/cmd/commsgun-api/main_test.go::TestUnknownAuthModeIsRefused` refuses an unknown mode naming the variable; `kit/go/identity/sessionsvc/service_test.go::TestSignInRefusedInOIDCMode` and `kit/go/identity/sessionsvc/oidc_test.go::TestChangePasswordRefusedWithoutPasswordSignIn` pin what each mode allows. |
| `TestAuthenticate` | rewritten | `api/internal/config/config_test.go::TestAuthenticate` | On kit keys (`SERVICE_KEYS`, class `app`); adds "class smtp" (Assumption 8: an smtp app gets 401 on 9200, also `goldens/enqueue/unauthorized_smtp_submission_app.json`). |
| `TestAuthenticateSMTP` | rewritten | `api/internal/config/config_test.go::TestAuthenticateSMTP` | On kit keys (class `smtp`). |
| `TestListenerAddressConfig` | renamed | `api/internal/config/config_test.go::TestSMTPListenerConfig` | The SMTP and TLS-file rules. The address defaults and formats (`ENQUEUE_ADDR`, `ADMIN_ADDR`, `SMTP_ADDR` bare port, three parts) are the kit's `bind`: `api/cmd/commsgun-api/main_test.go::TestServeBindsFromTheVariable`. |
| `TestLoadDataDirAndFake` | renamed | `api/internal/config/config_test.go::TestLoadFake` | `COMMSGUN_ALLOW_FAKE` and a fake sms provider. `DATA_DIR` is the kit's: serve and migrate run on the `DATA_DIR` given (`api/cmd/commsgun-api/main_test.go::TestServeRefusesLegacyData`, `api/cmd/commsgun-api/main_test.go::TestImportStatusNeedsOnlyDataDir`). |
| `TestLoadRejects` | kept | `api/internal/config/config_test.go::TestLoadRejects` | The "key of 31 chars" row is replaced by "a key left in the config", "an empty key left in the config" and "app id not a service name" (keys are `SERVICE_KEYS`' now). The two `ADMIN_API_TOKEN` rows are replaced (§4.2 K3): the kit's `INTERNAL_API_TOKEN` is refused when short by `api/cmd/commsgun-api/main_test.go::TestServeRefusesAShortInternalToken`. |
| `TestLoadValid` | kept | `api/internal/config/config_test.go::TestLoadValid` | Without the `DATA_DIR` default (`/data`) and `ADMIN_API_TOKEN` checks: both are the kit's now. The default: `api/cmd/commsgun-api/replayed_test.go::TestDataDirDefaultsToData` (the settings' `default:"/data"` and the image's `ENV DATA_DIR=/data`). |
| `TestProviderErrorTextPinned` | kept | `api/internal/config/config_test.go::TestProviderErrorTextPinned` |  |
| `TestProviderTypes` | moved | `api/internal/provider/mailgun_test.go::TestProviderTypes` | The table of types moved to `api/internal/provider/types.go`. |
| `TestSMTPAppConfig` | kept | `api/internal/config/config_test.go::TestSMTPAppConfig` |  |

### `api/internal/enqueue/handler_test.go` (32)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAccepted` | kept | `api/internal/enqueue/handler_test.go::TestAccepted` |  |
| `TestAuthBeatsKeyCheck` | kept | `api/internal/enqueue/handler_test.go::TestAuthBeatsKeyCheck` |  |
| `TestAwkwardAddresses` | kept | `api/internal/enqueue/handler_test.go::TestAwkwardAddresses` |  |
| `TestBodySizeBoundary` | kept | `api/internal/enqueue/handler_test.go::TestBodySizeBoundary` |  |
| `TestChannelNotAllowed` | kept | `api/internal/enqueue/handler_test.go::TestChannelNotAllowed` |  |
| `TestDuplicateIs200` | kept | `api/internal/enqueue/handler_test.go::TestDuplicateIs200` |  |
| `TestEveryDocumentedFieldAccepted` | kept | `api/internal/enqueue/handler_test.go::TestEveryDocumentedFieldAccepted` |  |
| `TestHeldWhenNoProvider` | kept | `api/internal/enqueue/handler_test.go::TestHeldWhenNoProvider` |  |
| `TestIdempotencyConflict` | kept | `api/internal/enqueue/handler_test.go::TestIdempotencyConflict` |  |
| `TestIdempotencyKeyValidation` | kept | `api/internal/enqueue/handler_test.go::TestIdempotencyKeyValidation` |  |
| `TestInFlightGate` | kept | `api/internal/enqueue/handler_test.go::TestInFlightGate` |  |
| `TestJunkForwardedForFallsBackToRemote` | kept | `api/internal/enqueue/handler_test.go::TestJunkForwardedForFallsBackToRemote` |  |
| `TestLogCarriesNoSecrets` | kept | `api/internal/enqueue/handler_test.go::TestLogCarriesNoSecrets` |  |
| `TestLookupRequestErrorsMapLikeStoreErrors` | kept | `api/internal/enqueue/handler_test.go::TestLookupRequestErrorsMapLikeStoreErrors` |  |
| `TestMalformedBodyForDisabledChannelIs422` | kept | `api/internal/enqueue/handler_test.go::TestMalformedBodyForDisabledChannelIs422` |  |
| `TestOnlyPostAllowed` | kept | `api/internal/enqueue/handler_test.go::TestOnlyPostAllowed` |  |
| `TestOversizeBodyBeats401` | kept | `api/internal/enqueue/handler_test.go::TestOversizeBodyBeats401` |  |
| `TestQueueFullIs503` | kept | `api/internal/enqueue/handler_test.go::TestQueueFullIs503` |  |
| `TestRateLimited` | kept | `api/internal/enqueue/handler_test.go::TestRateLimited` |  |
| `TestRepeatAfterExpiryIsOriginalResult` | kept | `api/internal/enqueue/handler_test.go::TestRepeatAfterExpiryIsOriginalResult` |  |
| `TestRepeatSkipsValidationAfterConfigChange` | kept | `api/internal/enqueue/handler_test.go::TestRepeatSkipsValidationAfterConfigChange` |  |
| `TestSMTPAppRefusedOnHTTP` | kept | `api/internal/enqueue/handler_test.go::TestSMTPAppRefusedOnHTTP` |  |
| `TestSameKeyDifferentBodyAfterExpiryIs409` | kept | `api/internal/enqueue/handler_test.go::TestSameKeyDifferentBodyAfterExpiryIs409` |  |
| `TestStoreBusyIs503` | kept | `api/internal/enqueue/handler_test.go::TestStoreBusyIs503` |  |
| `TestStoreFailureLogsCauseWithoutText` | kept | `api/internal/enqueue/handler_test.go::TestStoreFailureLogsCauseWithoutText` |  |
| `TestStoreFailureLogsNoErrorText` | kept | `api/internal/enqueue/handler_test.go::TestStoreFailureLogsNoErrorText` |  |
| `TestStoreInputIsFilled` | kept | `api/internal/enqueue/handler_test.go::TestStoreInputIsFilled` |  |
| `TestTooManyRecipientsForLimitIs422` | kept | `api/internal/enqueue/handler_test.go::TestTooManyRecipientsForLimitIs422` |  |
| `TestUnauthorizedIsIdenticalForEveryCause` | kept | `api/internal/enqueue/handler_test.go::TestUnauthorizedIsIdenticalForEveryCause` |  |
| `TestUnexpectedStoreErrorIs500` | kept | `api/internal/enqueue/handler_test.go::TestUnexpectedStoreErrorIs500` |  |
| `TestUnknownFieldIs422` | kept | `api/internal/enqueue/handler_test.go::TestUnknownFieldIs422` |  |
| `TestValidationIs422WithField` | kept | `api/internal/enqueue/handler_test.go::TestValidationIs422WithField` |  |

### `api/internal/enqueue/submit_test.go` (4)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestCauseClass` | kept | `api/internal/enqueue/submit_test.go::TestCauseClass` |  |
| `TestSubmitFailures` | kept | `api/internal/enqueue/submit_test.go::TestSubmitFailures` |  |
| `TestSubmitQueues` | kept | `api/internal/enqueue/submit_test.go::TestSubmitQueues` |  |
| `TestSubmitRepeatReportsHeld` | kept | `api/internal/enqueue/submit_test.go::TestSubmitRepeatReportsHeld` |  |

### `api/internal/enqueue/validate_test.go` (7)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestValidateBodyHashIgnoresKeyOrderAndWhitespace` | kept | `api/internal/enqueue/validate_test.go::TestValidateBodyHashIgnoresKeyOrderAndWhitespace` |  |
| `TestValidateDefaults` | kept | `api/internal/enqueue/validate_test.go::TestValidateDefaults` |  |
| `TestValidateExpiresBoundaryAccepted` | kept | `api/internal/enqueue/validate_test.go::TestValidateExpiresBoundaryAccepted` |  |
| `TestValidateNoDefaultSender` | kept | `api/internal/enqueue/validate_test.go::TestValidateNoDefaultSender` |  |
| `TestValidateRecipientsAboveLimit` | kept | `api/internal/enqueue/validate_test.go::TestValidateRecipientsAboveLimit` |  |
| `TestValidateRejects` | kept | `api/internal/enqueue/validate_test.go::TestValidateRejects` |  |
| `TestValidateSMS` | kept | `api/internal/enqueue/validate_test.go::TestValidateSMS` |  |

### `api/internal/health/health_test.go` (3)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestBacklog` | kept | `api/internal/health/health_test.go::TestBacklog` |  |
| `TestHealthz` | kept | `api/internal/health/health_test.go::TestHealthz` |  |
| `TestNonGetRejected` | kept | `api/internal/health/health_test.go::TestNonGetRejected` |  |

### `api/internal/model/model_test.go` (3)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestEnumerations` | kept | `api/internal/model/model_test.go::TestEnumerations` |  |
| `TestEnumerationsAreCopies` | kept | `api/internal/model/model_test.go::TestEnumerationsAreCopies` |  |
| `TestMessageJSON` | kept | `api/internal/model/model_test.go::TestMessageJSON` |  |

### `api/internal/password/password_test.go` (7)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestHashIsPHC` | kept | `api/internal/password/password_test.go::TestHashIsPHC` |  |
| `TestOneHashAtATime` | kept | `api/internal/password/password_test.go::TestOneHashAtATime` |  |
| `TestValid` | kept | `api/internal/password/password_test.go::TestValid` |  |
| `TestVerify` | kept | `api/internal/password/password_test.go::TestVerify` |  |
| `TestVerifyDummy` | kept | `api/internal/password/password_test.go::TestVerifyDummy` |  |
| `TestVerifyMalformed` | kept | `api/internal/password/password_test.go::TestVerifyMalformed` |  |
| `TestVerifyReadsParamsFromHash` | kept | `api/internal/password/password_test.go::TestVerifyReadsParamsFromHash` |  |

### `api/internal/provider/fake_test.go` (4)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestFakeConcurrent` | kept | `api/internal/provider/fake_test.go::TestFakeConcurrent` |  |
| `TestFakeDefaultsAndIdempotency` | kept | `api/internal/provider/fake_test.go::TestFakeDefaultsAndIdempotency` |  |
| `TestFakeScriptInOrderThenAccepts` | kept | `api/internal/provider/fake_test.go::TestFakeScriptInOrderThenAccepts` |  |
| `TestFakeStatus` | kept | `api/internal/provider/fake_test.go::TestFakeStatus` |  |

### `api/internal/provider/resend_test.go` (20)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestParseRetryAfter` | kept | `api/internal/provider/resend_test.go::TestParseRetryAfter` |  |
| `TestResend2xxWithoutIDIsRetryable` | kept | `api/internal/provider/resend_test.go::TestResend2xxWithoutIDIsRetryable` |  |
| `TestResendAuthFailurePausesProvider` | kept | `api/internal/provider/resend_test.go::TestResendAuthFailurePausesProvider` |  |
| `TestResendClassification` | kept | `api/internal/provider/resend_test.go::TestResendClassification` |  |
| `TestResendClientTimeout` | kept | `api/internal/provider/resend_test.go::TestResendClientTimeout` |  |
| `TestResendConnectionDropAfterWriteIsRetryable` | kept | `api/internal/provider/resend_test.go::TestResendConnectionDropAfterWriteIsRetryable` |  |
| `TestResendConnectionRefusedIsNetwork` | kept | `api/internal/provider/resend_test.go::TestResendConnectionRefusedIsNetwork` |  |
| `TestResendMessageRedactsAddressesAndTruncates` | kept | `api/internal/provider/resend_test.go::TestResendMessageRedactsAddressesAndTruncates` |  |
| `TestResendNameAndDefaultBaseURL` | kept | `api/internal/provider/resend_test.go::TestResendNameAndDefaultBaseURL` |  |
| `TestResendNonJSONErrorBody` | kept | `api/internal/provider/resend_test.go::TestResendNonJSONErrorBody` |  |
| `TestResendOmitsEmptyTextAndReplyTo` | kept | `api/internal/provider/resend_test.go::TestResendOmitsEmptyTextAndReplyTo` |  |
| `TestResendProseClassificationContract` | kept | `api/internal/provider/resend_test.go::TestResendProseClassificationContract` |  |
| `TestResendRequestShapeAndAccepted` | kept | `api/internal/provider/resend_test.go::TestResendRequestShapeAndAccepted` |  |
| `TestResendResponseBodyIsCapped` | kept | `api/internal/provider/resend_test.go::TestResendResponseBodyIsCapped` |  |
| `TestResendSendSanitisesProviderErrorName` | kept | `api/internal/provider/resend_test.go::TestResendSendSanitisesProviderErrorName` |  |
| `TestResendStatusBodyIsCapped` | kept | `api/internal/provider/resend_test.go::TestResendStatusBodyIsCapped` |  |
| `TestResendStatusErrors` | kept | `api/internal/provider/resend_test.go::TestResendStatusErrors` |  |
| `TestResendStatusMapping` | kept | `api/internal/provider/resend_test.go::TestResendStatusMapping` |  |
| `TestResendThrottled` | kept | `api/internal/provider/resend_test.go::TestResendThrottled` |  |
| `TestSafeMessageRedactsUnicodeAddresses` | kept | `api/internal/provider/resend_test.go::TestSafeMessageRedactsUnicodeAddresses` |  |

### `api/internal/store/accounts_test.go` (11)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAddUserNamesArePermanent` | kept | `api/internal/store/accounts_test.go::TestAddUserNamesArePermanent` |  |
| `TestCreateFirstUserOnlyWhileEmpty` | kept | `api/internal/store/accounts_test.go::TestCreateFirstUserOnlyWhileEmpty` |  |
| `TestCreateFirstUserRace` | kept | `api/internal/store/accounts_test.go::TestCreateFirstUserRace` |  |
| `TestDisabledUserSessionRefused` | kept | `api/internal/store/accounts_test.go::TestDisabledUserSessionRefused` |  |
| `TestEndingAccessDeletesSessions` | kept | `api/internal/store/accounts_test.go::TestEndingAccessDeletesSessions` |  |
| `TestLinkUniqueness` | kept | `api/internal/store/accounts_test.go::TestLinkUniqueness` |  |
| `TestLinked` | kept | `api/internal/store/accounts_test.go::TestLinked` |  |
| `TestMarkReauth` | kept | `api/internal/store/accounts_test.go::TestMarkReauth` |  |
| `TestReauthFailures` | kept | `api/internal/store/accounts_test.go::TestReauthFailures` |  |
| `TestSessionLifetime` | kept | `api/internal/store/accounts_test.go::TestSessionLifetime` |  |
| `TestValidUsername` | kept | `api/internal/store/accounts_test.go::TestValidUsername` |  |

### `api/internal/store/dispatch_test.go` (23)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestChannelsDoNotMix` | kept | `api/internal/store/dispatch_test.go::TestChannelsDoNotMix` |  |
| `TestClaimDueOrderFiltersAndBody` | kept | `api/internal/store/dispatch_test.go::TestClaimDueOrderFiltersAndBody` |  |
| `TestClaimDueSkipsHeld` | kept | `api/internal/store/dispatch_test.go::TestClaimDueSkipsHeld` |  |
| `TestClearWindowPausesKeepsProviderPauses` | kept | `api/internal/store/dispatch_test.go::TestClearWindowPausesKeepsProviderPauses` |  |
| `TestExpireClaimed` | kept | `api/internal/store/dispatch_test.go::TestExpireClaimed` |  |
| `TestExpireDue` | kept | `api/internal/store/dispatch_test.go::TestExpireDue` |  |
| `TestExpireDueAtIdempotencySafetyMargin` | kept | `api/internal/store/dispatch_test.go::TestExpireDueAtIdempotencySafetyMargin` |  |
| `TestExpireDueDeadLeaseOfRemovedProvider` | kept | `api/internal/store/dispatch_test.go::TestExpireDueDeadLeaseOfRemovedProvider` |  |
| `TestLeaseBlocksSecondClaim` | kept | `api/internal/store/dispatch_test.go::TestLeaseBlocksSecondClaim` |  |
| `TestPauseUpsertOverwrites` | kept | `api/internal/store/dispatch_test.go::TestPauseUpsertOverwrites` |  |
| `TestProviderReleaseKeepsProviderPause` | kept | `api/internal/store/dispatch_test.go::TestProviderReleaseKeepsProviderPause` |  |
| `TestProviderReservePause` | kept | `api/internal/store/dispatch_test.go::TestProviderReservePause` |  |
| `TestProviderReserveWindows` | kept | `api/internal/store/dispatch_test.go::TestProviderReserveWindows` |  |
| `TestRecordAttemptAcceptedDeletesBodies` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptAcceptedDeletesBodies` |  |
| `TestRecordAttemptEmptyErrorTypeIsUnknown` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptEmptyErrorTypeIsUnknown` |  |
| `TestRecordAttemptNonAcceptedNeverSchedulesPoll` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptNonAcceptedNeverSchedulesPoll` |  |
| `TestRecordAttemptPermanentFails` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptPermanentFails` |  |
| `TestRecordAttemptRequiresSending` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptRequiresSending` |  |
| `TestRecordAttemptRetryableExhaustedFails` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptRetryableExhaustedFails` |  |
| `TestRecordAttemptRetryableRequeues` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptRetryableRequeues` |  |
| `TestRecordAttemptSchedulesFirstPollAtomically` | kept | `api/internal/store/dispatch_test.go::TestRecordAttemptSchedulesFirstPollAtomically` |  |
| `TestReleaseHeld` | kept | `api/internal/store/dispatch_test.go::TestReleaseHeld` |  |
| `TestUnclaim` | kept | `api/internal/store/dispatch_test.go::TestUnclaim` |  |

### `api/internal/store/enqueue_test.go` (14)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestCountersSurviveReopen` | kept | `api/internal/store/enqueue_test.go::TestCountersSurviveReopen` |  |
| `TestEnqueueCreatesOneMessagePerRecipient` | kept | `api/internal/store/enqueue_test.go::TestEnqueueCreatesOneMessagePerRecipient` |  |
| `TestEnqueueDayLimitAtWindowEdge` | kept | `api/internal/store/enqueue_test.go::TestEnqueueDayLimitAtWindowEdge` |  |
| `TestEnqueueHeld` | kept | `api/internal/store/enqueue_test.go::TestEnqueueHeld` |  |
| `TestEnqueueIdempotencyConflict` | kept | `api/internal/store/enqueue_test.go::TestEnqueueIdempotencyConflict` |  |
| `TestEnqueueIdempotentRepeat` | kept | `api/internal/store/enqueue_test.go::TestEnqueueIdempotentRepeat` |  |
| `TestEnqueueKeyScopedToApp` | kept | `api/internal/store/enqueue_test.go::TestEnqueueKeyScopedToApp` |  |
| `TestEnqueueLimitIsAllOrNothing` | kept | `api/internal/store/enqueue_test.go::TestEnqueueLimitIsAllOrNothing` |  |
| `TestEnqueueMinuteLimit` | kept | `api/internal/store/enqueue_test.go::TestEnqueueMinuteLimit` |  |
| `TestEnqueueQueueFull` | kept | `api/internal/store/enqueue_test.go::TestEnqueueQueueFull` |  |
| `TestOpenPragmas` | kept | `api/internal/store/enqueue_test.go::TestOpenPragmas` |  |
| `TestRealBusyIsErrBusy` | kept | `api/internal/store/enqueue_test.go::TestRealBusyIsErrBusy` |  |
| `TestSchemaCreationIsAtomic` | kept | `api/internal/store/enqueue_test.go::TestSchemaCreationIsAtomic` |  |
| `TestTranslateBusy` | kept | `api/internal/store/enqueue_test.go::TestTranslateBusy` |  |

### `api/internal/store/lookup_test.go` (2)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestLookupRequest` | kept | `api/internal/store/lookup_test.go::TestLookupRequest` |  |
| `TestLookupRequestNotFoundAndOtherApp` | kept | `api/internal/store/lookup_test.go::TestLookupRequestNotFoundAndOtherApp` |  |

### `api/internal/store/migrate_test.go` (7)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestConcurrentOpensMigrateOnce` | kept | `api/internal/store/migrate_test.go::TestConcurrentOpensMigrateOnce` |  |
| `TestFailedMigrationRollsBack` | kept | `api/internal/store/migrate_test.go::TestFailedMigrationRollsBack` |  |
| `TestFreshDatabaseReachesLatest` | kept | `api/internal/store/migrate_test.go::TestFreshDatabaseReachesLatest` |  |
| `TestMigratesTodaysSchema` | kept | `api/internal/store/migrate_test.go::TestMigratesTodaysSchema` |  |
| `TestMigrationGapRefused` | kept | `api/internal/store/migrate_test.go::TestMigrationGapRefused` |  |
| `TestMigrationsApplyOnceInOrder` | kept | `api/internal/store/migrate_test.go::TestMigrationsApplyOnceInOrder` |  |
| `TestNewerDatabaseRefused` | kept | `api/internal/store/migrate_test.go::TestNewerDatabaseRefused` |  |

### `api/internal/store/poll_test.go` (1)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestDuePollsReadsCommittedAttemptFromReadPool` | kept | `api/internal/store/poll_test.go::TestDuePollsReadsCommittedAttemptFromReadPool` |  |

### `api/internal/store/query_admin_test.go` (17)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestBucketFor` | kept | `api/internal/store/query_admin_test.go::TestBucketFor` |  |
| `TestFacets` | kept | `api/internal/store/query_admin_test.go::TestFacets` |  |
| `TestFilterTextIsLiteral` | kept | `api/internal/store/query_admin_test.go::TestFilterTextIsLiteral` |  |
| `TestGetMessage` | kept | `api/internal/store/query_admin_test.go::TestGetMessage` |  |
| `TestListMessagesErrorTypeMatchesAttempts` | kept | `api/internal/store/query_admin_test.go::TestListMessagesErrorTypeMatchesAttempts` |  |
| `TestListMessagesNonPositiveLimit` | kept | `api/internal/store/query_admin_test.go::TestListMessagesNonPositiveLimit` |  |
| `TestListMessagesPaging` | kept | `api/internal/store/query_admin_test.go::TestListMessagesPaging` |  |
| `TestListMessagesSameMillisecondTieBreak` | kept | `api/internal/store/query_admin_test.go::TestListMessagesSameMillisecondTieBreak` |  |
| `TestListNeverReturnsBodies` | kept | `api/internal/store/query_admin_test.go::TestListNeverReturnsBodies` |  |
| `TestOverview` | kept | `api/internal/store/query_admin_test.go::TestOverview` |  |
| `TestOverviewShowsWindowPause` | kept | `api/internal/store/query_admin_test.go::TestOverviewShowsWindowPause` |  |
| `TestStatsCountsByEventTime` | kept | `api/internal/store/query_admin_test.go::TestStatsCountsByEventTime` |  |
| `TestStatsCountsPollRejectedOnce` | kept | `api/internal/store/query_admin_test.go::TestStatsCountsPollRejectedOnce` |  |
| `TestStatsFilters` | kept | `api/internal/store/query_admin_test.go::TestStatsFilters` |  |
| `TestStatsQueuedNowIgnoresRange` | kept | `api/internal/store/query_admin_test.go::TestStatsQueuedNowIgnoresRange` |  |
| `TestStatsRetriesAreAttemptsBeyondFirst` | kept | `api/internal/store/query_admin_test.go::TestStatsRetriesAreAttemptsBeyondFirst` |  |
| `TestStatsSeriesIsDense` | kept | `api/internal/store/query_admin_test.go::TestStatsSeriesIsDense` |  |

### `api/internal/store/sweep_test.go` (6)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestBacklog` | kept | `api/internal/store/sweep_test.go::TestBacklog` |  |
| `TestPing` | kept | `api/internal/store/sweep_test.go::TestPing` |  |
| `TestSweepDeletesAfter30Days` | kept | `api/internal/store/sweep_test.go::TestSweepDeletesAfter30Days` |  |
| `TestSweepDropsStaleCountersAndPauses` | kept | `api/internal/store/sweep_test.go::TestSweepDropsStaleCountersAndPauses` |  |
| `TestSweepExpiresUnfinishedFirst` | kept | `api/internal/store/sweep_test.go::TestSweepExpiresUnfinishedFirst` |  |
| `TestSweepSentDeletedUnfinishedKept` | kept | `api/internal/store/sweep_test.go::TestSweepSentDeletedUnfinishedKept` |  |

### `api/internal/submission/message_test.go` (11)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestBuildPlainAndAlternative` | kept | `api/internal/submission/message_test.go::TestBuildPlainAndAlternative` |  |
| `TestCharsets` | kept | `api/internal/submission/message_test.go::TestCharsets` |  |
| `TestDuplicateMessageID` | kept | `api/internal/submission/message_test.go::TestDuplicateMessageID` |  |
| `TestHeaderFromMustMatchEnvelope` | kept | `api/internal/submission/message_test.go::TestHeaderFromMustMatchEnvelope` |  |
| `TestRecipientsFromEnvelopeOnly` | kept | `api/internal/submission/message_test.go::TestRecipientsFromEnvelopeOnly` |  |
| `TestRefusedContent` | kept | `api/internal/submission/message_test.go::TestRefusedContent` |  |
| `TestReplyFor` | kept | `api/internal/submission/message_test.go::TestReplyFor` |  |
| `TestReplyForCodesAreProducedByEnqueue` | kept | `api/internal/submission/message_test.go::TestReplyForCodesAreProducedByEnqueue` |  |
| `TestSendWindowExpiresBodies` | kept | `api/internal/submission/message_test.go::TestSendWindowExpiresBodies` |  |
| `TestSubjectRFC2047` | kept | `api/internal/submission/message_test.go::TestSubjectRFC2047` |  |
| `TestTransferEncodings` | kept | `api/internal/submission/message_test.go::TestTransferEncodings` |  |

### `api/internal/submission/server_test.go` (10)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAuthOneReply` | kept | `api/internal/submission/server_test.go::TestAuthOneReply` |  |
| `TestDataLongLineRefused` | kept | `api/internal/submission/server_test.go::TestDataLongLineRefused` |  |
| `TestEnvelopeReplies` | kept | `api/internal/submission/server_test.go::TestEnvelopeReplies` |  |
| `TestMailBeforeAuth` | kept | `api/internal/submission/server_test.go::TestMailBeforeAuth` |  |
| `TestSMTPLogsCarryNoSecrets` | kept | `api/internal/submission/server_test.go::TestSMTPLogsCarryNoSecrets` |  |
| `TestSMTPStoreFailureLogsCauseWithoutText` | kept | `api/internal/submission/server_test.go::TestSMTPStoreFailureLogsCauseWithoutText` |  |
| `TestSTARTTLSRequired` | kept | `api/internal/submission/server_test.go::TestSTARTTLSRequired` |  |
| `TestSessionCaps` | kept | `api/internal/submission/server_test.go::TestSessionCaps` |  |
| `TestSubmitQueues` | kept | `api/internal/submission/server_test.go::TestSubmitQueues` |  |
| `TestTLS11Refused` | kept | `api/internal/submission/server_test.go::TestTLS11Refused` |  |

### `api/internal/worker/poller_test.go` (16)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestEmailWithoutStatusCheckerIsNotScheduled` | kept | `api/internal/worker/poller_test.go::TestEmailWithoutStatusCheckerIsNotScheduled` |  |
| `TestFailedSendsAreNotScheduled` | kept | `api/internal/worker/poller_test.go::TestFailedSendsAreNotScheduled` |  |
| `TestPollBatchCap` | kept | `api/internal/worker/poller_test.go::TestPollBatchCap` |  |
| `TestPollClearsRowWithoutChecker` | kept | `api/internal/worker/poller_test.go::TestPollClearsRowWithoutChecker` |  |
| `TestPollErrorKeepsSchedule` | kept | `api/internal/worker/poller_test.go::TestPollErrorKeepsSchedule` |  |
| `TestPollFailureLogsStatusWithoutAddress` | kept | `api/internal/worker/poller_test.go::TestPollFailureLogsStatusWithoutAddress` |  |
| `TestPollLogsIDsOnly` | kept | `api/internal/worker/poller_test.go::TestPollLogsIDsOnly` |  |
| `TestPollOutcomes` | kept | `api/internal/worker/poller_test.go::TestPollOutcomes` |  |
| `TestPollPendingToEnd` | kept | `api/internal/worker/poller_test.go::TestPollPendingToEnd` |  |
| `TestPollScheduleOffsets` | kept | `api/internal/worker/poller_test.go::TestPollScheduleOffsets` |  |
| `TestPollScheduledAtSend` | kept | `api/internal/worker/poller_test.go::TestPollScheduledAtSend` |  |
| `TestPollStoreErrorDoesNotAbortBatch` | kept | `api/internal/worker/poller_test.go::TestPollStoreErrorDoesNotAbortBatch` |  |
| `TestPollUsesStatusTimeout` | kept | `api/internal/worker/poller_test.go::TestPollUsesStatusTimeout` |  |
| `TestRecordPollOnlyFromSent` | kept | `api/internal/worker/poller_test.go::TestRecordPollOnlyFromSent` |  |
| `TestSMSIsNeverPolled` | kept | `api/internal/worker/poller_test.go::TestSMSIsNeverPolled` |  |
| `TestUnknownStatusAdvancesSchedule` | kept | `api/internal/worker/poller_test.go::TestUnknownStatusAdvancesSchedule` |  |

### `api/internal/worker/worker_test.go` (27)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `TestAttemptsExhausted` | kept | `api/internal/worker/worker_test.go::TestAttemptsExhausted` |  |
| `TestBackoff` | kept | `api/internal/worker/worker_test.go::TestBackoff` |  |
| `TestClaimedMessageExpiredAtIdempotencySafetyMargin` | kept | `api/internal/worker/worker_test.go::TestClaimedMessageExpiredAtIdempotencySafetyMargin` |  |
| `TestCrashBetweenSendAndRecord` | kept | `api/internal/worker/worker_test.go::TestCrashBetweenSendAndRecord` |  |
| `TestExpiry` | kept | `api/internal/worker/worker_test.go::TestExpiry` |  |
| `TestHealthStaysOkWhileSlowSendsProgress` | kept | `api/internal/worker/worker_test.go::TestHealthStaysOkWhileSlowSendsProgress` |  |
| `TestHeldSMSNotClaimed` | kept | `api/internal/worker/worker_test.go::TestHeldSMSNotClaimed` |  |
| `TestHeldSMSReleasedWhenProviderConfigured` | kept | `api/internal/worker/worker_test.go::TestHeldSMSReleasedWhenProviderConfigured` |  |
| `TestIdleTickWritesNothing` | kept | `api/internal/worker/worker_test.go::TestIdleTickWritesNothing` |  |
| `TestInstanceScopesByteIdentical` | kept | `api/internal/worker/worker_test.go::TestInstanceScopesByteIdentical` | The config document has no `key` and no `ADMIN_API_TOKEN`. |
| `TestNewRejectsInstanceIDMismatch` | dropped | `dropped` | The worker takes providers and their clients from one place, the pool, so the two cannot differ. |
| `TestNewRejectsMismatchedProviders` | dropped | `dropped` | As `TestNewRejectsInstanceIDMismatch`. |
| `TestNoSendAfterDeadline` | kept | `api/internal/worker/worker_test.go::TestNoSendAfterDeadline` |  |
| `TestPermanentFails` | kept | `api/internal/worker/worker_test.go::TestPermanentFails` |  |
| `TestProviderAuthFailurePausesWithoutFailing` | kept | `api/internal/worker/worker_test.go::TestProviderAuthFailurePausesWithoutFailing` |  |
| `TestProviderDailyLimitPauses` | kept | `api/internal/worker/worker_test.go::TestProviderDailyLimitPauses` |  |
| `TestProviderMinuteLimit` | kept | `api/internal/worker/worker_test.go::TestProviderMinuteLimit` |  |
| `TestQueuedMessageSurvivesConfigRemoval` | kept | `api/internal/worker/worker_test.go::TestQueuedMessageSurvivesConfigRemoval` |  |
| `TestRetryableThenSuccess` | kept | `api/internal/worker/worker_test.go::TestRetryableThenSuccess` |  |
| `TestSameProviderNameOnTwoChannels` | kept | `api/internal/worker/worker_test.go::TestSameProviderNameOnTwoChannels` |  |
| `TestSendStopsAtIdempotencySafetyMargin` | kept | `api/internal/worker/worker_test.go::TestSendStopsAtIdempotencySafetyMargin` |  |
| `TestSendSuccess` | kept | `api/internal/worker/worker_test.go::TestSendSuccess` |  |
| `TestShutdownStillRecordsAccepted` | kept | `api/internal/worker/worker_test.go::TestShutdownStillRecordsAccepted` |  |
| `TestShutdownUnclaimsWithoutAttempt` | kept | `api/internal/worker/worker_test.go::TestShutdownUnclaimsWithoutAttempt` |  |
| `TestThrottleCleanupSurvivesShutdown` | kept | `api/internal/worker/worker_test.go::TestThrottleCleanupSurvivesShutdown` |  |
| `TestThrottled429PausesWithoutAttempt` | kept | `api/internal/worker/worker_test.go::TestThrottled429PausesWithoutAttempt` |  |
| `TestThrottledPauseFor` | kept | `api/internal/worker/worker_test.go::TestThrottledPauseFor` |  |

## UI tests (218)

### `ui/e2e/account.spec.ts` (13)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `mode both with a local session shows the form, reached from the header` | replaced | replaced (§4.2) | U4. Linking is on `/account`: `ui/e2e/nojs.spec.ts::Link single sign-on posts to the provider, and its outcome shows on /account`. |
| `${name}: no form and a one-line reason` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/oidc_test.go::TestLinkRefusals`. |
| `a wrong password says "Incorrect password" and starts no link` | replaced | replaced (§4.2) | U4. The kit links without a password re-check; the provider is asked for a fresh sign-in. |
| `5 failures share /login's budget: a 6th POST to /login or /account is 429` | replaced | replaced (§4.2) | U4. The edge limits `POST /login` and `POST /account` with today's windows (OQ-8, `platform-tenant.yml`); the API limits failures: `kit/go/identity/sessionsvc/service_test.go::TestSixthFailureIsRateLimited`, `kit/go/identity/sessionsvc/service_test.go::TestWrongCurrentPasswordsAreRateLimited`. |
| `the right password goes to the IdP with prompt=login and max_age=1; a live IdP session is not reused` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::linking asks the provider for a fresh sign-in and attaches it to the signed-in user`. |
| `the callback request carried no commsgun_session (cross-site) and still rendered the confirmation` | replaced | replaced (§4.2) | U4. The kit's link has no confirmation step. |
| `without preferred_username the confirmation says "your SSO account"` | replaced | replaced (§4.2) | U4. The kit's link has no confirmation step. |
| `${name} is refused at the callback: no confirmation, cookie cleared, no identities call` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/oidc_test.go::TestLinkRefusals`. |
| `Confirm links with the session and clears the transaction cookie` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::linking asks the provider for a fresh sign-in and attaches it to the signed-in user`. |
| `Cancel calls nothing and clears the transaction cookie` | replaced | replaced (§4.2) | U4. The kit's link has no confirmation step. |
| `Confirm from another session is refused by the binding` | replaced | replaced (§4.2) | U4. The identity goes to the session named: `kit/go/identity/sessionsvc/oidc_test.go::TestLinkAttachesToTheSignedInUserAndReplacesTheSession`. |
| `the API's ${refusal} is shown on /account` | replaced | replaced (§4.2) | U4. `ui/e2e/nojs.spec.ts::Link single sign-on posts to the provider, and its outcome shows on /account`. |
| `POST /auth/link from a foreign Origin is 403 and calls nothing` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::a cross-origin POST starts no sign-in and no link, even with the session`. |

### `ui/e2e/healthz.test.ts` (2)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `/healthz returns 200 {"status":"ok"}` | replaced | replaced (§4.2) | U1: the body changes (§4.3.10). 200 without a cookie: `ui/e2e/health.spec.ts::/healthz and /healthz/api answer 200 while the API is up`. |
| `the UI imported the admin before /healthz answered` | replaced | replaced (§4.2) | U1: the start-up admin import becomes the kit CLI (`kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly`). |

### `ui/e2e/login.spec.ts` (18)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `unauthenticated GET / redirects to /login with next` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::an anonymous visitor is sent to /login, with the page asked for as next`. |
| `GET /healthz works without a cookie` | rewritten | `ui/e2e/health.spec.ts::/healthz and /healthz/api answer 200 while the API is up` | The request carries no cookie. |
| `GET /logout is 405` | replaced | replaced (§4.2) | U4. Signing out is a POST form: `ui/e2e/nojs.spec.ts::signing out is a form: it returns to /login and removes the session cookie`. |
| `login page fits a phone without horizontal scroll` | rewritten | `ui/e2e/targets.spec.ts::${view.title} at 390 px: targets 44 × 44 px, text 12 px, no horizontal scroll at 100 and 200 % text` | Kit-generated; its views include `/login`. |
| `wrong password stays on /login and sets no cookie` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::a wrong password shows the error and keeps the username` (no session cookie). |
| `another username with the right password gives the same message` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/service_test.go::TestWrongPasswordUnknownUserAndDisabledUserLookTheSame`. |
| `right credentials land on next and set a hardened cookie` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::signing in lands on the home page, as the person who signed in`, `ui/e2e/auth.spec.ts::signing in returns to the page asked for, and never leaves the app`. The session cookie is the kit's. |
| `an API that refuses the bearer is an API error, not a credentials message` | replaced | replaced (§4.2) | U4. The UI's token is `INTERNAL_API_TOKEN`: `kit/go/identity/sessionsvc/service_test.go::TestSignInRefusedWithoutTheInternalToken`. |
| `a mode that refuses password sessions says password sign-in is off` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/service_test.go::TestSignInRefusedInOIDCMode`. |
| `an external next is ignored` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::signing in returns to the page asked for, and never leaves the app`. |
| `logout clears the cookie and / redirects to /login` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::signing out returns to /login and removes the session cookie`. |
| `logout clears the cookie even when the API does not answer` | replaced | replaced (§4.2) | U4. Sign-out is the kit's. |
| `a cookie the API refuses redirects to /login and is deleted` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::signing in again ends the session the browser held` (the old cookie goes to `/login`). |
| `logout still revokes a well-formed cookie the hook could not validate` | replaced | replaced (§4.2) | U4. Sign-out is the kit's. |
| `a junk cookie (${name}) is signed out without an API call and deleted` | replaced | replaced (§4.2) | U4. The session cookie is the kit's; `ui/e2e/sso.spec.ts::the provider signs a person in, with a session token the browser did not hold` plants one. |
| `with the API down a valid cookie gets a 503, keeps the cookie and is not redirected` | replaced | replaced (§4.2) | U4. The session check is the kit's; `ui/e2e/api-down.spec.ts::/healthz/api fails while the API is down; /healthz still answers`. |
| `the 6th attempt within a minute is rate limited` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/service_test.go::TestSixthFailureIsRateLimited`; the edge limits `POST /login` (OQ-8). |
| `unauthenticated ${method} ${path} is never served` | replaced | replaced (§4.2) | U4. `ui/e2e/auth.spec.ts::an anonymous visitor is sent to /login`, `ui/e2e/probe.spec.ts::POST /probe refuses another origin and a signed-out caller`. |

### `ui/e2e/messages.spec.ts` (22)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `at 390 px each message is a card with state, channel, recipient, app and time` | rewritten | `ui/e2e/messages.spec.ts::on a phone each message is a card with state, channel, time, recipient, app and error` | The card adds the error; it has no sender and no attempts. |
| `at 1280 px the list is a table that adds sender, attempts and error type` | rewritten | `ui/e2e/messages.spec.ts::from 768 px the list is a table, and no address makes it scroll sideways`; `ui/src/lib/components/MessageList.test.ts::MessageList › the table has a column for each thing that is compared` | A table from 768 px; from 1280 px it adds app, attempts and error. The sender is on the message. |
| `state badges always carry a text label` | rewritten | `ui/e2e/messages.spec.ts::on a phone each message is a card with state, channel, time, recipient, app and error`; `ui/src/lib/components/MessageList.test.ts::MessageList › marks an outcome with its colour beside the word, and keeps the space for the others` | The state is a word everywhere; a colour stands beside it. |
| `the list honours the URL filters and sends them to the API` | kept | `ui/e2e/messages.spec.ts::the list honours the URL filters and sends them to the API` |  |
| `range chips keep the list path and drop the cursor` | kept | `ui/e2e/messages.spec.ts::range chips keep the list path and drop the cursor` |  |
| `the header Messages link does not carry the cursor` | rewritten | `ui/src/lib/filters.test.ts::the way back to the list › is the plain list without one` | The navigation's link is fixed (`src/lib/nav.ts`). The back link of a message carries the list it was opened from, its page included, and is the plain list without one. |
| `Older loads the next page via ?cursor and is hidden on the last page` | renamed | `ui/e2e/messages.spec.ts::Older loads the next page with its cursor and is gone on the last page` |  |
| `an invalid cursor shows the API error, not a 500` | renamed | `ui/e2e/messages.spec.ts::a page the API refuses leads to the newest one, not to a 500` | The page leads to the newest one, as the same request again would be refused again. |
| `empty scenario shows an empty state` | renamed | `ui/e2e/messages.spec.ts::no match: an empty state and no Older` |  |
| `data endpoints down: the unavailable message with a retry link` | rewritten | `ui/src/routes/(app)/messages/page.test.ts::the message list with its API down › answers with the list and the facets as unavailable, not an error page`; `ui/src/routes/(app)/messages/page.test.ts::the message list with its API down › names what is missing, with Try again, and keeps the filters as text fields` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. The load answers 200, and the page shows the alert with Try again. |
| `tapping a card opens the detail page with metadata, timeline and attempts` | renamed | `ui/e2e/messages.spec.ts::a row opens the message with its attempts, timeline and details` |  |
| `a delivered message has Enqueued, Sent and Delivered in the timeline` | rewritten | `ui/src/routes/(app)/messages/page.test.ts::the message detail › of a delivered message has Enqueued, Sent and Delivered in the timeline` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). Enqueued and Sent also in e2e: `ui/e2e/messages.spec.ts::a row opens the message with its attempts, timeline and details`. |
| `a held email names the email channel` | rewritten | `ui/src/routes/(app)/messages/page.test.ts::the message detail › of a held email names the email channel` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). A held SMS also in e2e: `ui/e2e/probe.spec.ts::with app ops › SMS shows that no provider is configured, and the probe is held`. |
| `a held SMS says why and when it expires` | rewritten | `ui/e2e/probe.spec.ts::with app ops › SMS shows that no provider is configured, and the probe is held`; `ui/src/routes/(app)/messages/page.test.ts::the message detail › of a held SMS says why and when it expires, with no attempts yet` | The detail says "Held: no SMS provider configured" in e2e; the expiry in the render test. |
| `the detail page has no body or subject section` | kept | `ui/e2e/messages.spec.ts::the detail page has no body or subject section` |  |
| `unknown id ${id} gives a 404 page with a link back to the list` | renamed | `ui/e2e/messages.spec.ts::unknown id ${id.slice(0, 20)} is a 404 page with a link back to the list` | Adds a 201-character id. |
| `detail with its endpoint down is a 200 with a retry link` | rewritten | `ui/src/routes/(app)/messages/page.test.ts::the message detail › with its endpoint down answers 200 with the error, while the list still loads` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. |
| `with only the detail endpoint down, the list loads and the detail shows the error` | rewritten | `ui/src/routes/(app)/messages/page.test.ts::the message detail › with its endpoint down answers 200 with the error, while the list still loads` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. |
| `hostile data is text, fires no dialog and does not widen the list or detail page` | rewritten | `ui/e2e/messages.spec.ts::a hostile filter is text, fires no dialog and does not widen the list`; `ui/src/lib/components/MessageList.test.ts::MessageList › hostile stored data is text: escaped, never markup`; `ui/src/routes/(app)/messages/page.test.ts::the message detail › shows hostile stored text as text, never markup` | A hostile filter in e2e; hostile stored data, which the real API's validation keeps out of a run, in render tests. |
| `the hostile list does not widen the page at 1280 px either` | rewritten | `ui/e2e/messages.spec.ts::${theme} theme › the list, a page of it and a detail pass axe at every width` | No sideways scroll at every width, with the run's data. |
| `${colorScheme} scheme › ${name}: no serious or critical axe violations` | renamed | `ui/e2e/messages.spec.ts::${theme} theme › the list, a page of it and a detail pass axe at every width` | Any violation fails now. |
| `${colorScheme} scheme › list table at 1280 px: no serious or critical axe violations` | renamed | `ui/e2e/messages.spec.ts::${theme} theme › the list, a page of it and a detail pass axe at every width` | Every width, including 1280 px. |

### `ui/e2e/origin-theme.spec.ts` (3)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `a request whose origin differs from ORIGIN is rejected with 400` | replaced | replaced (§4.2) | U2/U4: the origin check is the kit's `originGuard` (`hooks.server.ts`, kit-generated). It refuses a request whose `Origin` header (or, on a non-GET without one, its `Referer`) is not `ORIGIN`, with 400 `Bad origin`: `ui/e2e/auth.spec.ts::a cross-origin POST to a form action is refused`. Legacy compared the host the request came through (`X-Forwarded-Host`) and refused a GET of `/login` too; the kit serves a GET that carries no `Origin`. |
| `/healthz ignores the origin check` | rewritten | `ui/e2e/health.spec.ts::/healthz and /healthz/api answer 200 while the API is up` | A probe's GET carries no `Origin`, which `originGuard` lets through on every path. Partly covered: see [Gaps](#gaps). |
| `dark and light colour schemes use different background tokens` | rewritten | `ui/e2e/palette.spec.ts::auto on a dark device shows the dark palette, with and without JavaScript`; `ui/e2e/theme.spec.ts::without JavaScript on a dark device › auto shows the dark tokens, served by the media block` | Kit-generated. |

### `ui/e2e/overview.spec.ts` (27)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `default view: 1h is the current range and the tiles show the totals` | renamed | `ui/e2e/overview.spec.ts::default view: 1h is the current range and the tiles show the filtered totals` |  |
| `tapping 7d asks the API for a 7-day window` | rewritten | `ui/e2e/overview.spec.ts::tapping 7d keeps the filters and makes 7d the current range`; `ui/src/lib/filters.test.ts::parseFilters › range %s resolves to the right span`; `ui/src/lib/server/filter.test.ts::toMessageFilter › always sends from/to instants plus the set filters, never the range name` | The chip in e2e; the 7-day window and the instants sent in unit tests. |
| `range chips work without JavaScript` | kept | `ui/e2e/overview.spec.ts::range chips work without JavaScript` |  |
| `filters sheet puts channel and app in the URL; Clear and Back work` | renamed | `ui/e2e/overview.spec.ts::the filters put channel, app and recipient in the URL and reach the API; Clear and Back work` |  |
| `in Mexico City › custom range converts local inputs to ISO UTC and unpresses every chip` | renamed | `ui/e2e/overview.spec.ts::in Mexico City › custom range converts local inputs to ISO UTC, and the page says which range it shows` | Every chip is still not the current one. |
| `in Mexico City › times and zone notes use the browser zone after hydration` | renamed | `ui/e2e/overview.spec.ts::in Mexico City › times and the zone's name use the browser zone after hydration` | The zone is named once, not at each time. |
| `in Mexico City › a refresh keeps the custom-range inputs in local time` | kept | `ui/e2e/overview.spec.ts::in Mexico City › a refresh keeps the custom-range inputs in local time` |  |
| `without JavaScript › times and zone notes are rendered in UTC` | kept | `ui/e2e/overview.spec.ts::without JavaScript › times and zone notes are rendered in UTC` |  |
| `without JavaScript › custom range submits the raw values, read as UTC` | kept | `ui/e2e/overview.spec.ts::without JavaScript › custom range submits the raw values, read as UTC` |  |
| `provider usage shows the day quota, reset time and held messages` | renamed | `ui/e2e/overview.spec.ts::provider usage shows the day and minute limits, the reset time and held messages` |  |
| `a paused provider shows the reason and when it resumes` | rewritten | `ui/src/lib/components/ProviderUsage.test.ts::ProviderUsage › a provider paused at its quota says so and when it resumes` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). |
| `a provider paused for a rejected API key says so` | rewritten | `ui/src/lib/components/ProviderUsage.test.ts::ProviderUsage › a provider paused for a rejected API key says so` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). |
| `a provider at its own daily limit shows the local limit, not a quota` | rewritten | `ui/src/lib/components/ProviderUsage.test.ts::ProviderUsage › a provider at its own daily limit shows the local limit, not a quota` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). |
| `stub stats never count more outcomes than sends, per bucket and in total` | dropped | dropped | It checked the legacy stub API's own generator; there is no stub now. The API's counts are pinned by `api/internal/store/query_admin_test.go::TestStatsCountsByEventTime` and `api/internal/store/query_admin_test.go::TestStatsSeriesIsDense`. |
| `hostile data is shown as text and does not widen the page` | rewritten | `ui/e2e/overview.spec.ts::a hostile filter is shown as text and does not widen the page` | Partly covered: see [Gaps](#gaps) (hostile stored data). |
| `auto-refresh reloads stats every 30 s only while the tab is visible` | renamed | `ui/e2e/overview.spec.ts::auto-refresh reloads the data every 30 s only while the tab is visible` |  |
| `the refresh button reloads the data` | renamed | `ui/e2e/overview.spec.ts::Refresh reloads the data` |  |
| `the Messages link carries the current filters` | renamed | `ui/e2e/overview.spec.ts::View messages carries the current filters` |  |
| `no horizontal scroll at ${width} px` | rewritten | `ui/e2e/overview.spec.ts::${theme} theme › the overview and its two sheets pass axe at every width`; `ui/e2e/overview.spec.ts::at 390 px the overview and its sheets keep the floor: 44 px targets, 12 px text, no sideways scroll` | No sideways scroll at every width. |
| `${colorScheme} scheme › no serious or critical axe violations` | renamed | `ui/e2e/overview.spec.ts::${theme} theme › the overview and its two sheets pass axe at every width` | Any violation fails now. |
| `empty scenario: zero tiles, an empty-chart message and no NaN` | renamed | `ui/e2e/overview.spec.ts::a range with no messages: zero tiles, an empty-chart sentence and no NaN` |  |
| `data endpoints down: each section says the API is not responding; healthz stays 200` | rewritten | `ui/src/routes/(app)/page.test.ts::the overview load › with every data endpoint down, it still answers, each section as unavailable`; `ui/src/routes/(app)/page.test.ts::the overview page › with everything down says so once, with Try again, and gives no time of numbers it has not` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. The `/healthz` half is the kit's: `ui/e2e/api-down.spec.ts::/healthz/api fails while the API is down; /healthz still answers`. |
| `an open filter sheet keeps its choices and pauses auto-refresh` | renamed | `ui/e2e/overview.spec.ts::an open filter sheet keeps its choices and holds the refresh` |  |
| `state, error type, sender and recipient land in the URL and reach the API` | renamed | `ui/e2e/overview.spec.ts::state, error type and sender land in the URL and narrow what the API counts`; `ui/e2e/overview.spec.ts::the filters put channel, app and recipient in the URL and reach the API; Clear and Back work` | The recipient is in the second test. |
| `with facets down, Apply keeps app and error type from the URL` | rewritten | `ui/src/routes/(app)/page.test.ts::the overview page › with facets down, the filters keep app and error type from the URL as text fields` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. |
| `with only stats down, provider usage still renders` | rewritten | `ui/src/routes/(app)/page.test.ts::the overview load › with only stats down, the provider usage and facets still load`; `ui/src/routes/(app)/page.test.ts::the overview page › with one section down names it, and the other still renders` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. |
| `mixed outcomes: Failed includes expired; legend and pauses use exact values` | rewritten | `ui/src/lib/components/StatTiles.test.ts::StatTiles › mixed outcomes: every tile is exact, and Failed notes the expired beside its own number`; `ui/src/lib/components/ProviderUsage.test.ts::ProviderUsage › mixed: a monthly quota with held messages, and a rate-limited provider without a day limit`; `ui/src/lib/components/OutcomeChart.test.ts::OutcomeChart › draws the stacked outcomes with a summary, a legend of exact totals and the data table` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). Failed counts failed alone, as the legend does, with the expired in a note. The tiles, the pauses and the legend, each in its component. |

### `ui/e2e/probe.spec.ts` (15)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `the header button opens the probe dialog on every signed-in page` | rewritten | `ui/e2e/probe.spec.ts::with app ops › Send probe opens the form in a sheet over the overview`; `ui/e2e/probe.spec.ts::with app ops › without JavaScript › Send probe is its own page that sends and answers` | Send probe is a navigation entry on every page (Assumption 12) and a link on the overview that opens `/probe` as a sheet. |
| `the options are fetched when the dialog opens, not on page load` | rewritten | `ui/e2e/probe.spec.ts::with app ops › Send probe opens the form in a sheet over the overview`; `ui/src/routes/(app)/page.test.ts::the overview load › does not fetch the probe options: they load with the probe form` | The options load with the `/probe` route, not with the overview. |
| `the open dialog has no accessibility violations and no sideways scroll at 390 px` | rewritten | `ui/e2e/probe.spec.ts::with app ops › ${theme} theme › the sheet, with an answer and a refused field, passes axe at every width`; `ui/e2e/probe.spec.ts::with app ops › at 390 px the sheet keeps the floor and does not scroll sideways` |  |
| `an email probe is queued once and links to its message` | renamed | `ui/e2e/probe.spec.ts::with app ops › an email probe is queued once, from the browser address, and links to its message` |  |
| `sending again after a success is a new probe with a new key` | renamed | `ui/e2e/probe.spec.ts::with app ops › another address after a success is a new probe; resending a submission is the same one` | Send is back only once the form was edited. |
| `a double click sends one probe` | kept | `ui/e2e/probe.spec.ts::with app ops › a double click sends one probe` |  |
| `SMS shows that no provider is configured and the probe is held` | renamed | `ui/e2e/probe.spec.ts::with app ops › SMS shows that no provider is configured, and the probe is held` |  |
| `a rate-limited probe says which limit and when to retry` | kept | `ui/e2e/probe.spec.ts::with app ops › a rate-limited probe says which limit and when to retry` |  |
| `a hostile or overlong destination is refused on the field and never sent` | kept | `ui/e2e/probe.spec.ts::with app ops › a hostile or overlong destination is refused on the field and never sent` |  |
| `options that changed since the dialog opened are reloaded and nothing is sent` | renamed | `ui/e2e/probe.spec.ts::with app ops › options that changed since the form opened are reloaded, and nothing is sent` |  |
| `without app ops the dialog explains and offers no form` | moved | `ui/src/routes/(app)/probe/page.test.ts::the probe page › without app ops explains and offers no Send` | A server render: the e2e run always has app ops. |
| `an app without a default sender is reported` | rewritten | `ui/src/lib/probe.test.ts::refusedProbe › names the refused field: the destination, the sender, or another`; `ui/src/routes/(app)/probe/page.test.ts::the probe page › an app without a default sender is reported` | `sender_required` maps to the sender field, and the page reports it. |
| `API down: the dialog says so, Retry recovers, and a failed send can be retried` | rewritten | `ui/src/routes/(app)/probe/page.test.ts::the probe server › loads the options as unavailable while the API is down, and again once it is back`; `ui/src/routes/(app)/probe/page.test.ts::the probe page › a send the API did not answer says so, and the form stays to send again`; `ui/src/routes/(app)/probe/page.test.ts::the probe server › a send the network failed keeps its key, so sending again is the same probe` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. A wording change: with the options down, the form shows the shared "The delivery API is not responding" alert with Retry, not the legacy dialog's "The API is unavailable."; a failed send says "Couldn't send." and why. |
| `with only probes down, the page renders and the dialog says the API is unavailable` | rewritten | `ui/src/routes/(app)/probe/page.test.ts::the probe page › with the choices down says that they are missing, with Try again, and offers no form` | The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or reach a final state; so these are rendered from fakes (`src/lib/testing/`). An outage is a section the load answers as `unavailable`. The same wording change as above: the shared alert that names what is missing. |
| `POST /probe refuses another origin, a bad body and a signed-out caller` | rewritten | `ui/e2e/probe.spec.ts::POST /probe refuses another origin and a signed-out caller`; `ui/src/lib/probe.test.ts::parseProbeInput › returns null for %j` | A bad body is refused by `parseProbeInput` before any call. |

### `ui/e2e/sso.spec.ts` (9)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `mode both shows the password form and "Sign in with SSO"; mode oidc has no password field` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::the provider signs a person in, with a session token the browser did not hold` signs in from "Sign in with SSO"; `kit/go/identity/sessionsvc/service_test.go::TestSignInRefusedInOIDCMode`. |
| `SSO success lands on next signed in through a same-site step` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::the provider signs a person in, with a session token the browser did not hold`. |
| `the callback answers 200 with a meta refresh and a Continue link to next` | replaced | replaced (§4.2) | U4. The callback is the kit's. |
| `an unlinked sub is refused: no session cookie, transaction cookie cleared` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::a person in none of this tenant's role groups is refused, with no session`, `kit/go/identity/sessionsvc/oidc_test.go::TestExistingAccountsAdmitOnlyLinkedPeople`. |
| `a mode that refuses SSO sessions says SSO sign-in is off` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/oidc_test.go::TestCreateOIDCSessionRefusals`. |
| `a tampered state, or no transaction cookie, has expired` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::a stray navigation to the callback, with no sign-in under way, asks to sign in again`, `ui/e2e/sso.spec.ts::a callback is spent at its first use: replaying it signs nobody in`. |
| `with the issuer down /login renders, SSO says unavailable and the password still works` | replaced | replaced (§4.2) | U4. The SSO routes send `?sso=unavailable` to `/login` (`src/routes/auth/*`). |
| `a hostile next (${name}) lands on "/"` | replaced | replaced (§4.2) | U4. `ui/e2e/sso.spec.ts::single sign-on returns to the page asked for, and never leaves the app`. |
| `a next of exactly OIDC_NEXT_MAX characters survives the round trip` | replaced | replaced (§4.2) | U4. The kit's flow holds `next`: `ui/e2e/sso.spec.ts::single sign-on returns to the page asked for, and never leaves the app`. |

### `ui/src/lib/components/OutcomeChart.test.ts` (6)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `buckets › spans from..to in bucket steps and zero-fills missing points` | moved | `ui/src/lib/outcomes.test.ts::buckets › spans from..to in bucket steps and zero-fills missing points` | The helpers moved to `src/lib/outcomes.ts`. |
| `buckets › returns no buckets for an unusable window instead of looping` | moved | `ui/src/lib/outcomes.test.ts::buckets › returns no buckets for an unusable window instead of looping` | The helpers moved to `src/lib/outcomes.ts`. |
| `stacked outcomes › stack only the five final outcomes, never sent` | moved | `ui/src/lib/outcomes.test.ts::stacked outcomes › stack only the five final outcomes, never sent` | The helpers moved to `src/lib/outcomes.ts`. |
| `emptyText › says no messages only when nothing was enqueued, sent or finished` | moved | `ui/src/lib/outcomes.test.ts::emptyText › says no messages only when nothing was enqueued, sent or finished` | The helpers moved to `src/lib/outcomes.ts`. |
| `emptyText › says no outcomes yet when messages exist but none has a final outcome` | moved | `ui/src/lib/outcomes.test.ts::emptyText › says no outcomes yet when messages exist but none has a final outcome` | The helpers moved to `src/lib/outcomes.ts`. |
| `emptyText › is null once any final outcome is in range` | moved | `ui/src/lib/outcomes.test.ts::emptyText › is null once any final outcome is in range` | The helpers moved to `src/lib/outcomes.ts`. |

### `ui/src/lib/filters.test.ts` (19)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `parseFilters › defaults to the last hour when the URL is empty` | kept | `ui/src/lib/filters.test.ts::parseFilters › defaults to the last hour when the URL is empty` |  |
| `parseFilters › range %s resolves to the right span` | kept | `ui/src/lib/filters.test.ts::parseFilters › range %s resolves to the right span` |  |
| `parseFilters › offers exactly the nine quick ranges` | kept | `ui/src/lib/filters.test.ts::parseFilters › offers exactly the nine quick ranges` |  |
| `parseFilters › resolves 3d to 259200s and 30d to 2592000s` | kept | `ui/src/lib/filters.test.ts::parseFilters › resolves 3d to 259200s and 30d to 2592000s` |  |
| `parseFilters › falls back to 1h for range=bogus` | kept | `ui/src/lib/filters.test.ts::parseFilters › falls back to 1h for range=bogus` |  |
| `parseFilters › falls back to 1h when the custom range is invalid: %s` | kept | `ui/src/lib/filters.test.ts::parseFilters › falls back to 1h when the custom range is invalid: %s` |  |
| `parseFilters › treats years outside 1970..9999 as invalid` | kept | `ui/src/lib/filters.test.ts::parseFilters › treats years outside 1970..9999 as invalid` |  |
| `parseFilters › parses a valid custom range` | kept | `ui/src/lib/filters.test.ts::parseFilters › parses a valid custom range` |  |
| `parseFilters › reads zone-less datetime-local values as UTC whatever the server zone` | kept | `ui/src/lib/filters.test.ts::parseFilters › reads zone-less datetime-local values as UTC whatever the server zone` |  |
| `` parseFilters › clamps a custom range longer than 30 days to 30 days ending at `to` `` | rewritten | `` ui/src/lib/filters.test.ts::parseFilters › clamps a custom range longer than the API's 31 days to 31 days ending at `to` `` | The form still refuses more than 30 days. An address is cut at the API's limit, since the overview's links carry the whole days it counted. |
| `parseFilters › drops channel/state values outside the known sets` | kept | `ui/src/lib/filters.test.ts::parseFilters › drops channel/state values outside the known sets` |  |
| `parseFilters › trims and truncates text filters to 200 UTF-8 bytes; empty means unset` | kept | `ui/src/lib/filters.test.ts::parseFilters › trims and truncates text filters to 200 UTF-8 bytes; empty means unset` |  |
| `parseFilters › truncates CJK and emoji text on a code point boundary within 200 bytes` | kept | `ui/src/lib/filters.test.ts::parseFilters › truncates CJK and emoji text on a code point boundary within 200 bytes` |  |
| `toSearchParams › a quick range serialises as ?range= only, so a bookmarked view stays relative` | kept | `ui/src/lib/filters.test.ts::toSearchParams › a quick range serialises as ?range= only, so a bookmarked view stays relative` |  |
| `toSearchParams › a custom range serialises as ISO UTC from/to without range` | kept | `ui/src/lib/filters.test.ts::toSearchParams › a custom range serialises as ISO UTC from/to without range` |  |
| `toSearchParams › round-trips every field through toSearchParams/parseFilters` | kept | `ui/src/lib/filters.test.ts::toSearchParams › round-trips every field through toSearchParams/parseFilters` |  |
| `toSearchParams › uses the URL parameter names` | kept | `ui/src/lib/filters.test.ts::toSearchParams › uses the URL parameter names` |  |
| `toApiParams › always sends from/to instants plus the set filters, no range` | rewritten | `ui/src/lib/server/filter.test.ts::toMessageFilter › always sends from/to instants plus the set filters, never the range name` | The filters become the RPC's `MessageFilter`. |
| `activeFilterCount › excludes the range and counts set filters` | rewritten | `ui/src/lib/filters.test.ts::activeFilters › names each filter that is set by its URL parameter, without the range` | The page shows each active filter, so the list replaces the count. |

### `ui/src/lib/format.test.ts` (2)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `formatBytes › %d -> %s` | kept | `ui/src/lib/format.test.ts::formatBytes › %d -> %s` |  |
| `formatBytes › does not print NaN or negatives` | kept | `ui/src/lib/format.test.ts::formatBytes › does not print NaN or negatives` |  |

### `ui/src/lib/login.test.ts` (5)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `loginOptions › local → password only` | replaced | replaced (§4.2) | U4. The kit's login page shows the forms `AUTH_MODE` allows. |
| `loginOptions › oidc + configured → sso only` | replaced | replaced (§4.2) | U4. The kit's login page shows the forms `AUTH_MODE` allows. |
| `loginOptions › oidc unconfigured → not_configured` | replaced | replaced (§4.2) | U4. The kit's login page shows the forms `AUTH_MODE` allows. |
| `loginOptions › both → both` | replaced | replaced (§4.2) | U4. The kit's login page shows the forms `AUTH_MODE` allows. |
| `loginOptions › null (API unreachable) → password` | replaced | replaced (§4.2) | U4. The kit's login page shows the forms `AUTH_MODE` allows. |

### `ui/src/lib/outcome-colors.test.ts` (2)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `outcome colours, %s scheme › %s has at least 3:1 against the card` | kept | `ui/src/lib/outcome-colors.test.ts::outcome colours, %s scheme › %s has at least 3:1 against the card` |  |
| `outcome colours, %s scheme › neighbouring stacked outcomes differ in lightness, not only in hue` | kept | `ui/src/lib/outcome-colors.test.ts::outcome colours, %s scheme › neighbouring stacked outcomes differ in lightness, not only in hue` |  |

### `ui/src/lib/probe.test.ts` (6)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `validDestination › accepts one bare email address` | kept | `ui/src/lib/probe.test.ts::validDestination › accepts one bare email address` |  |
| `validDestination › rejects the email destination %j` | kept | `ui/src/lib/probe.test.ts::validDestination › rejects the email destination %j` |  |
| `validDestination › accepts an E.164 number only` | kept | `ui/src/lib/probe.test.ts::validDestination › accepts an E.164 number only` |  |
| `parseProbeInput › returns the input with the destination trimmed` | renamed | `ui/src/lib/probe.test.ts::parseProbeInput › returns the input with the destination trimmed and the chosen channel's provider` |  |
| `parseProbeInput › returns null for %j` | kept | `ui/src/lib/probe.test.ts::parseProbeInput › returns null for %j` |  |
| `formatWait › formatWait(%d) is %j` | kept | `ui/src/lib/probe.test.ts::formatWait › formatWait(%d) is %j` |  |

### `ui/src/lib/server/api.test.ts` (22)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `createApi › sends Authorization: Bearer <token> and the API params` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. The filter fields: `ui/src/lib/server/filter.test.ts::toMessageFilter › carries every text filter under its field name`. |
| `createApi › applies a 5s abort signal to every call` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. Deadlines are the kit client's. |
| `createApi › maps a network error and a timeout to unavailable` | rewritten | `ui/src/lib/server/commsgun.test.ts::section › maps a network error and a timeout to unavailable` | The mapping is `section()`'s now. |
| `createApi › maps 503 to unavailable, 404 to not_found and other non-2xx (incl. 401) to error` | rewritten | `ui/src/lib/server/commsgun.test.ts::section › maps unavailable, a refused request, not found and permission denied to theirs, anything else to error`; `ui/e2e/messages.spec.ts::unknown id ${id.slice(0, 20)} is a 404 page with a link back to the list`; `ui/e2e/messages.spec.ts::a page the API refuses leads to the newest one, not to a 500` | By Connect code in `section()`, and not_found and a refused request through the real API. |
| `createApi › maps an unparsable 2xx body to error` | dropped | dropped | The Connect codec decodes the answer. |
| `createApi › requests /admin/v1/messages/<uuid> for a valid id` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. The detail is `GetMessage`: `ui/e2e/messages.spec.ts::a row opens the message with its attempts, timeline and details`. |
| `createApi › message(%j) is not_found without a request` | rewritten | `ui/e2e/messages.spec.ts::unknown id ${id.slice(0, 20)} is a 404 page with a link back to the list` | The API bounds the id (protovalidate) and answers not_found; the page is a 404. |
| `createApi › aborts after exactly 5s: still pending at 4999 ms, unavailable at 5000 ms` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. Deadlines are the kit client's. |
| `createApi › a body read failing with %s is unavailable` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. The kit client reads the body. |
| `createApi › never includes the token in a thrown or returned message` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. There is no bearer token in the UI's calls; the session is the kit's (`kit/go/identity/sessionsvc/service_test.go::TestNoSecretInLogs`). |
| `createApi › failure log › logs one fixed-shape line to stderr for %s` | rewritten | `ui/src/lib/server/commsgun.test.ts::section failure log › logs one fixed-shape line to stderr for %s`; `ui/src/lib/server/commsgun.test.ts::section failure log › logs one line for a timeout` | The line is `logFailure`'s (`src/lib/server/commsgun.ts`): the RPC and the status, never the request. |
| `createApi › failure log › logs nothing for a success or a missing message` | rewritten | `ui/src/lib/server/commsgun.test.ts::section failure log › logs nothing for a success, a missing record or a refused person` |  |
| `createApi › sendProbe › POSTs the probe with the token, the key and the client address` | rewritten | `ui/e2e/probe.spec.ts::with app ops › an email probe is queued once, from the browser address, and links to its message`; `ui/e2e/probe.spec.ts::with app ops › another address after a success is a new probe; resending a submission is the same one`; `api/internal/service/admin_test.go::TestSendProbeEmail` | The browser's address arrives as the message's source IP; one form key per submission. |
| `createApi › sendProbe › maps an idempotent repeat and a held message to queued` | rewritten | `ui/e2e/probe.spec.ts::with app ops › another address after a success is a new probe; resending a submission is the same one`; `ui/e2e/probe.spec.ts::with app ops › SMS shows that no provider is configured, and the probe is held` |  |
| `createApi › sendProbe › maps %i %j` | rewritten | `ui/src/lib/probe.test.ts::refusedProbe › names the refused field: the destination, the sender, or another`; `ui/src/lib/probe.test.ts::refusedProbe › reloads the options when they changed: a mismatch, a missing app or a refused channel`; `ui/src/lib/probe.test.ts::refusedProbe › is unavailable for a 503 and an error for anything else` |  |
| `createApi › sendProbe › maps 429 with its window and Retry-After` | rewritten | `ui/src/lib/probe.test.ts::refusedProbe › says which limit was reached and when to retry` |  |
| `createApi › sendProbe › maps a network error, a timeout and an aborted body read to unavailable` | rewritten | `ui/src/lib/probe.test.ts::refusedProbe › is unavailable for a 503 and an error for anything else`; `ui/src/routes/(app)/probe/page.test.ts::the probe server › a send the network failed keeps its key, so sending again is the same probe` | From the status the kit client reports; a network failure through the form action. A failure after the connection was made is "No answer" now, not unavailable: the API may have the message. |
| `createApi › sendProbe › logs a fixed-shape line that never carries the destination, key or token` | rewritten | `api/internal/service/admin_test.go::TestSendProbeLogHasNoDestination` | The API logs the probe now; the UI logs no probe line. |
| `createApi › probeOptions GETs /admin/v1/probes` | replaced | replaced (§4.2) | K2: the kit's server client calls the RPCs with the person's session. The options are `ListProbes`: `api/internal/service/admin_test.go::TestListProbes`, `ui/e2e/probe.spec.ts::with app ops › Send probe opens the form in a sheet over the overview`. |
| `createApi › bootstrapImport posts {"username":"admin","password"} with the bearer token and no session header` | replaced | replaced (§4.2) | U1: the start-up admin import becomes the kit CLI. |
| `createApi › sends commsgun-session on every call when created with a token, never in the URL` | replaced | replaced (§4.2) | U4. The kit client sends the session. |
| `createApi › maps 401 unauthorized, 401 invalid_credentials, 403 mode, 503 and a network error to distinct AccountResult codes` | replaced | replaced (§4.2) | U4. The account calls are the kit's. |

### `ui/src/lib/server/bootstrap.test.ts` (3)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `importAdmin › retries a network error and a 503, then resolves imported` | replaced | replaced (§4.2) | U1: the start-up admin import becomes the kit CLI (`kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly`). |
| `importAdmin › resolves skipped` | replaced | replaced (§4.2) | U1: the start-up admin import becomes the kit CLI (`kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly`). |
| `importAdmin › throws on %i %s, naming the code and never the password` | replaced | replaced (§4.2) | U1: the start-up admin import becomes the kit CLI (`kit/go/admincli/admincli_test.go::TestCreateReadsPasswordFromStdinOnly`). |

### `ui/src/lib/server/cookies.test.ts` (3)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `cookie helpers › sets the session cookie with its fixed attributes` | replaced | replaced (§4.2) | U4. The cookies are the kit's. |
| `cookie helpers › sets the OIDC transaction cookie with its fixed attributes` | replaced | replaced (§4.2) | U4. The cookies are the kit's. |
| `cookie helpers › deletes the OIDC transaction cookie on its path` | replaced | replaced (§4.2) | U4. The cookies are the kit's. |

### `ui/src/lib/server/env.test.ts` (11)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `loadEnv › rejects %s = %s` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv › rejects a missing %s` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv › never puts the value of %s in the error` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv › accepts an unset or empty ADMIN_PASSWORD as null; rejects 15 code points and "😀".repeat(15) (30 UTF-16 units); accepts "😀".repeat(16)` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv › accepts a valid environment` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv › stores the normalised origin for ORIGIN = %s` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv › has no OIDC block when the OIDC variables are unset or empty; oidcKey is derived from SESSION_SECRET` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv OIDC › rejects %s alone (all or none)` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv OIDC › rejects OIDC_ISSUER=%s` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv OIDC › rejects OIDC_AUTO_PROVISION=%s` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |
| `loadEnv OIDC › defaults OIDC_SCOPES to "openid profile email"` | replaced | replaced (§4.2) | K3/U2: the UI's env (`ADMIN_API_TOKEN`, `SESSION_SECRET`, `ADMIN_PASSWORD`, `ORIGIN`, `OIDC_*`) becomes the kit's (`INTERNAL_API_TOKEN`, `SESSION_SEAL_KEY`, ...). |

### `ui/src/lib/server/oidc-cookie.test.ts` (8)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `transaction cookie › round trips` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `transaction cookie › seals with a fresh IV each time` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `transaction cookie › one flipped byte → null` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `transaction cookie › at exp → null` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `transaction cookie › other key → null` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `transaction cookie › %s → null` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `session binding › bindingOf is the SHA-256 hex of the token` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |
| `session binding › bindingMatches is true only for the bound token` | replaced | replaced (§4.2) | U4. The SSO transaction cookie and its session binding are the kit's. |

### `ui/src/lib/server/oidc.test.ts` (12)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `beginAuth › authorization URL: response_type=code, code_challenge_method=S256, state, nonce, scope, redirect_uri; no prompt or max_age for login` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `beginAuth › link purpose adds prompt=login and max_age=1; tx.started == now` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. `ui/e2e/sso.spec.ts::linking asks the provider for a fresh sign-in and attaches it to the signed-in user`. |
| `beginAuth › an http: issuer passed to beginAuth directly is refused by openid-client` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › success returns iss, sub and preferred_username; the token request used HTTP Basic` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › link: auth_time absent → { ok: false, reason: "token", detail: "auth_time_missing" }` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › link: auth_time at started - 31 s → token; at started - 30 s → ok` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › login: an absent or old auth_time is not checked` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › %s → { ok: false }` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › a replayed code fails the second time` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. `ui/e2e/sso.spec.ts::a callback is spent at its first use: replaying it signs nobody in`. |
| `completeAuth › the jwks_uri fetch fails (fetchFn rejects that URL only) → { ok: false }` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › deps.jwksCache with uat = now - 301 s and the jwks_uri fetch failing → { ok: false }; uat = now - 10 s → ok` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |
| `completeAuth › discovery failure → unavailable, and the next beginAuth fetches discovery again` | replaced | replaced (§4.2) | U4. The OIDC client is the kit's. |

### `ui/src/lib/server/session.test.ts` (5)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `LoginLimiter › allows 5 then blocks until 60s have passed; keys are independent` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/service_test.go::TestSixthFailureIsRateLimited`, `kit/go/identity/sessionsvc/service_test.go::TestRateLimitIsPerAddressAndPerUsername`. |
| `LoginLimiter › does not count a blocked attempt toward the window` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/service_test.go::TestSixthFailureIsRateLimited`. |
| `LoginLimiter memory › drops stale keys and never exceeds the key cap` | replaced | replaced (§4.2) | U4. `kit/go/identity/sessionsvc/service_test.go::TestLimiterForgetsTheOldestKeyPastItsBound`. |
| `safeNext › safeNext(%s) is %s` | replaced | replaced (§4.2) | U4. The kit's `safeReturnTo`: `ui/e2e/auth.spec.ts::signing in returns to the page asked for, and never leaves the app`. |
| `SESSION_TOKEN › matches only 43 base64url characters, the API token shape` | replaced | replaced (§4.2) | U4. `kit/go/session/format_test.go::TestTokenFormatFixture`. |

### `ui/src/lib/time.test.ts` (5)

| Legacy test | Kind | New home | Note |
|---|---|---|---|
| `time › formats UTC with the zone shown` | rewritten | `ui/src/lib/time.test.ts::times of the app › are clock times on 24 hours, with seconds only where asked`; `ui/src/lib/time.test.ts::the zone › is UTC by its own name` | The page names the zone once, not at each time. |
| `time › formats in a given zone with a zone label present` | rewritten | `ui/src/lib/time.test.ts::times of the app › have the day before them only when it is not today`; `ui/src/lib/time.test.ts::the zone › is named without an offset, so it holds for a list on both sides of a time change` | As above. |
| `time › labels sub-day buckets with the time and day-or-longer buckets with the date` | rewritten | `ui/src/lib/time.test.ts::bucketLabel › has the date over 24 hours, and the clock time alone up to then`; `ui/src/lib/time.test.ts::bucketLabel › keeps shorter buckets in the zone, on both sides of a time change` | A bucket of a day is labelled in UTC, whatever the zone. |
| `time › compact times show time and zone, and the date only when it is not today` | rewritten | `ui/src/lib/time.test.ts::times of the app › have the day before them only when it is not today` | Without the zone. |
| `time › names a zone in its short form` | rewritten | `ui/src/lib/time.test.ts::the zone › is named without an offset, so it holds for a list on both sides of a time change` | By its long generic name. |

## Gaps

No legacy test is left uncovered: there is no `gap` row. Three groups were gaps until render and unit tests closed
them. The e2e run uses the real API with the fake provider, which cannot take an endpoint down, pause a provider or
reach a final state, so those tests render the pages and components from fakes (`ui/src/lib/testing/`).

### Closed

- **G1, an API outage on a page or the probe.** `section()` and its failure line (`logFailure`) are
  `ui/src/lib/server/commsgun.test.ts`. The outage pages are `ui/src/routes/(app)/messages/page.test.ts` (the list and
  the detail), `ui/src/routes/(app)/page.test.ts` (the overview's load and page) and
  `ui/src/routes/(app)/probe/page.test.ts` (the probe's load, action and page); the alert itself is
  `ui/src/lib/components/ApiError.test.ts`.
- **G2, provider pauses and expired messages on the overview.** `ui/src/lib/components/ProviderUsage.test.ts` and
  `ui/src/lib/components/StatTiles.test.ts`.
- **G3, states the fake provider never reaches.** `ui/src/routes/(app)/messages/page.test.ts` (a delivered message, a
  held email, a held SMS's expiry).

### Partly covered

Each of these rows maps to a test that covers the property's main case; the sub-case named here is not covered by a
commsgun test.

- `ui/e2e/overview.spec.ts::hostile data is shown as text and does not widen the page`: a hostile filter is covered,
  and hostile stored text on the list and the detail is (`MessageList.test.ts`, `messages/page.test.ts`), but no test
  renders the overview's breakdowns with hostile app names or error types. Svelte escapes interpolated text by
  construction, and the source has no `{@html}`.
- `ui/e2e/overview.spec.ts::data endpoints down: …; healthz stays 200`: the `/healthz` half is the kit's own spec,
  `ui/e2e/api-down.spec.ts`, which stops the API and requires `/healthz` 200.
- `ui/e2e/origin-theme.spec.ts::/healthz ignores the origin check`: legacy sent `/healthz` through a foreign
  `X-Forwarded-Host`. The kit's `originGuard` does not read the host, so that request is served; but a GET of `/healthz`
  that carries a foreign `Origin` header is refused with 400. Probes send no `Origin`, and the health spec sends none.

### Behaviour the kit changes

These rows are `replaced (§4.2)`, and the kit's tests cover the kit's behaviour, but it differs from legacy in a way
an operator could notice:

- `api/internal/admin/account_test.go::TestModeSwitchEndsRefusedSessions`: legacy ended a session whose kind the new
  `AUTH_MODE` refused. A kit session is not tied to the mode; it survives a switch until it expires or is revoked.
- `ui/e2e/origin-theme.spec.ts::a request whose origin differs from ORIGIN is rejected with 400`: legacy compared the
  host a request came through and refused even a GET of `/login`; the kit compares the `Origin` header (or a non-GET's
  `Referer`).
- `ui/e2e/probe.spec.ts`: with the probe options down, the form shows the shared "The delivery API is not responding"
  alert with Retry, where the legacy dialog said "The API is unavailable."; a failed send says "Couldn't
  send." and why.
- `api/cmd/commsgun-api/admin_test.go::TestAdminCreate`: the legacy CLI's `create` made the first user only ("users
  already exist"); the kit's `create` makes any user, with `--role`.

## Totals

| Area | Tests | kept | moved | renamed | rewritten | replaced | dropped | gap |
|---|---|---|---|---|---|---|---|---|
| Go | 289 | 232 | 7 | 2 | 21 | 24 | 3 | 0 |
| UI | 218 | 35 | 7 | 24 | 52 | 98 | 2 | 0 |
| **All** | **507** | **267** | **14** | **26** | **73** | **122** | **5** | **0** |
