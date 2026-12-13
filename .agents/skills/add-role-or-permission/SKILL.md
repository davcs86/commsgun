---
# tenantkit: generated, do not edit
name: add-role-or-permission
description: Change a tenant-kit tenant's roles, permissions, token scopes or service classes in api/acl/roles.yaml, let the kit's role migration apply them, and keep the edge manifest's role list and SERVICE_KEYS equal. Use when a tenant adds, renames or removes a role, gives a role a permission, adds a scope for personal access tokens and MCP, or lets keyed services call its own listeners.
---

# Add a role or a permission

Who may call what is declared in one tenant-owned file, `api/acl/roles.yaml`. A permission is a string
`<resource>:<action>` that a method names in the contract; a role is a set of permissions; a scope is a set of
permissions a personal access token or MCP token can carry, narrowing its holder's roles.

```yaml
roles:
  admin: [item:read, item:write, tenantkit_users:read, tenantkit_users:manage]
  member: [item:read]
scopes:
  items.read: [item:read]
```

## Rules

- The role migration is the kit's, generated from `roles.yaml`: at every start (and in every test that runs
  `migrations.Run`) the role and permission tables are made equal to the file, after the migration files. Never
  write SQL for roles and never insert a user or an assignment in a migration.
- Removing or renaming a role that still has grants, assignments or directory roles stops the next start (`serve`,
  `admin` and `migrate` alike): the role migration refuses, naming the role and its row counts, never a person. To
  delete it with its rows, list it under `retired_roles` (default none): people holding it lose it. A retired name may
  not also be under `roles`. A role nobody holds is removed without it.

  ```yaml
  roles:
    admin: [item:read, item:write, tenantkit_users:read, tenantkit_users:manage]
  retired_roles: [member]
  ```
- Role and scope names match `^[a-z][a-z0-9_.-]{0,63}$`, permissions `^[a-z][a-z0-9_]*:[a-z][a-z0-9_]*$`. With `sso` or
  `ldap` in `identity`, people's roles come from directory groups `<name>-<role>`, so each role must also be a valid
  group name: `^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, at most 32 characters (no `_` or `.`). `tenantkit check` fails and names
  a role that is not.
- `tenantkit_users:read` and `tenantkit_users:manage` are the kit's: they open user administration. A role set where no
  role holds either is valid, but then nobody can use user administration; `tenantkit check` prints a notice naming
  the lines to add.
- A permission no method names grants nothing, and a method whose permission no role holds is refused to everyone.

## Service classes and keys

A caller of the tenant's own listeners (`listeners` in `tenantkit.yaml`), such as another app posting to an ingest
endpoint, is a keyed service: it sends a name and a key, and its class gives it permissions.

```yaml
service_classes:
  app: [message:enqueue]
```

- Class names follow the role-name pattern; `internal` is the kit's own caller and is refused. `services:` keeps its
  meaning (permissions by principal name, for mTLS peers).
- `SERVICE_KEYS` is then required at `serve` (and refused while no class is declared): a JSON object
  `{"<name>": {"key": "<at least 32 characters>", "class": "<class>"}}`. A tenant listener gets the keys from
  `app.Deps.ServiceKeys`: it calls `ServiceKeys.Authenticate(name, key)`, which compares SHA-256 digests in constant
  time, an unknown name included, then `Deps.Authorizer.Allow` with a permission. No Connect listener accepts a
  service key: the contract's RPCs stay with sessions, access tokens and the internal caller.
- Put `SERVICE_KEYS` in the manifest's `api` env, as an object setting (the `platform-manifest` skill): that is the
  one place a tenant sets it. The kit's smoke (`scripts/smoke.sh`) and, with `ui`, its end-to-end script
  (`scripts/ui-e2e.sh`, which `pnpm test:e2e` and the generated CI workflow's end-to-end step run) read the classes
  from `api/acl/roles.yaml` when they run, with tenantkit's roles subcommand, and give the API they start a throwaway
  key of each class, under the class's name; they print no key. A `SERVICE_KEYS` entry in `SMOKE_ENV`
  (`scripts/smoke-contract.sh`), or a `SERVICE_KEYS` in the environment `scripts/ui-e2e.sh` runs in, is used instead,
  for a test of your listener that needs a key it knows. The generated Go tests make their own.
- With `audit: {usernames: hashed}`, `AUDIT_KEY` is needed too, and the kit's files carry it the same way: the
  manifest skeleton declares `audit_key`, and the smoke and end-to-end scripts make a throwaway key. A tenant that
  turns it on later merges the manifest entries `go tool tenantkit check` names.

## Steps

1. **A new permission** starts in the contract: name it on the method (the `add-rpc` skill), then run
   `go tool tenantkit gen` for its constants.

2. **Edit `api/acl/roles.yaml`:** add the permission to the roles that need it, add or remove roles, or add a scope
   for tokens. A token scope should be coarse (`items.read`, not one per method).

3. **The edge manifest.** If `platform-tenant.yml` has a top-level `roles:` list (tenants with `sso` or `ldap`), keep it
   equal to the roles in `roles.yaml`: the platform creates one directory group `<name>-<role>` per entry, and a
   person outside every role group is refused. `go tool tenantkit check` prints a notice naming a missing role.

4. **Test** the change through the chain in `api/internal/service/service_test.go`: a person holding the role can
   call, a person without it gets `permission_denied` (the `add-rpc` skill shows the helpers).

5. **People.** With `local`, an operator assigns the role on the running service with
   `<name>-api admin assign <username> <role>` (and `admin revoke` to take it away). With `sso` or `ldap`, the platform's
   owner puts the person in the group `<name>-<role>`; it takes effect at their next sign-in.

## Check

```sh
go tool tenantkit check
go test -race ./...
scripts/platform-manifest-test.sh
```

All pass (the generated `TestServeRefusesWhenAHeldRoleIsRenamed` among them) and `tenantkit check` prints no notice about
roles. After a deploy, `<name>-api admin roles` on the running
service lists each role with the permissions in the file.
