---
# tenantkit: generated, do not edit
name: add-screen
description: Add a page to a tenant-kit tenant's generated UI (ui/), from route and load function to the generated client call, design-system components and its end-to-end test. Use when a tenant needs a new screen, list, form or detail page, or its own app shell, account page sections, server hook or pages reachable without signing in.
---

# Add a screen to the UI

The UI in `ui/` is a SvelteKit app. Everything server-side comes from `@hom3lab/tenant-kit-server`, everything visual
from `@hom3lab/tenant-kit-ui`. A screen is a route that loads data on the server through the generated client and
renders it with the design system. Files whose first line says `tenantkit: generated, do not edit` belong to the kit;
change only the files this skill names.

The design system is a contract: `.agents/design-system/` holds its rules (`DESIGN.md`), the components and their sizes
(`COMPONENTS.md`), the flows (`PATTERNS.md`, P1 to P8 in every tenant), the palette (`PALETTE.md`), the checks
(`VERIFICATION.md`) and the rules a UI change follows (`AGENTS.md`). Read the parts your screen touches before writing
markup; where they are silent, ask rather than pick a look.

## Where things go

| What | Where | Owner |
|---|---|---|
| Pages for signed-in people, inside the app shell | `ui/src/routes/(app)/<screen>/` | you |
| A record's add and edit pages, which open in a sheet | `ui/src/routes/(app)/<screen>/new/`, `<screen>/[id]/edit/` | you |
| Main navigation entries | `ui/src/lib/nav.ts` | you |
| The shell around every page in `(app)` (the layout slot) | `ui/src/lib/slots/Layout.svelte` | you |
| Your sections of the account page | `ui/src/lib/slots/account.ts` | you |
| Your own server hook | `ui/src/lib/slots/handle.ts` | you |
| The palette | `ui/src/routes/layout.css` | you |
| The API client and environment | `ui/src/lib/server/api.ts` (`server()`) | kit |
| TypeScript for your contracts | `ui/src/lib/gen/<pkg>/v1/<pkg>_pb.ts`, from `go tool tenantkit gen` | generated |
| End-to-end tests | `ui/e2e/<screen>.spec.ts`; `ui/e2e/env.ts` has the run's accounts and `signIn` | you (env.ts: kit) |
| Visual tests | `ui/e2e/visual/<screen>.visual.spec.ts`; baselines in `ui/e2e/visual/__screenshots__/<project>/` | you |
| The kit's own checks: axe, targets, palette, shell, no-JS | `ui/e2e/*.spec.ts` with the header; `ui/e2e/views.ts` has `WIDTHS` and `viewport` | kit |

Every path except `/login`, `/logout`, the health routes and your `ui.public_paths` (below) already redirects an
anonymous visitor to `/login` (a GET with the page as `next`: signing in, with a password or single sign-on, returns
there when it is a path of this app; v1.4.2), and the `(app)` layout gives each page `data.user` (`username`, `roles`) and `data.canReadUsers`. The kit owns
`(app)/account/` (with `account/tokens/`) and `(app)/admin/` (users, roles): put your screens elsewhere.

## Slots

Three files under `ui/src/lib/slots/` are yours, written once with a default that changes nothing (by
`tenantkit upgrade` too, when absent); the kit's own files call them:

- `Layout.svelte` draws the shell around every page in `(app)`. The kit's layout hands it `appName` (the tenant's
  `name`; the name people read is `productName` of `lib/app.ts`, v1.9.0), `entries`
  (`lib/nav.ts`, then the kit's), `drawer` (the kit's pages a drawer link opens in a sheet), the signed-in `user` and
  `children`. The default draws the kit's `AppShell`; draw your own there, following the design system.
- `account.ts` exports `sections`, drawn in order after the kit's own on the account page, each in a card titled
  `title`: `{id, title, component, column?, load?}`. From 1280 px a section stands in the right column, or in the left
  one with `column: 'main'`. `load(event, api)` runs on the server with the API's clients for the
  signed-in person, and `component` gets what it returns as `data`. The module also reaches the browser, so it never
  imports `$lib/server`: call the API through `api` (`api.service(...)` reaches your own). `devicesSection` of the kit's
  `lib/devices-section.ts` (v1.7.0) is the list of the person's signed-in devices, each with Sign out: a new tenant
  lists it; an older one adds it to `sections`, in place of a list of its own. From v1.4.2 a section may also have `actions` and `visible` (the type is
  `AccountSection` in the kit's `lib/account-sections.ts`): `actions: { save: async (event, api, httpError) => ... }` is posted as
  `?/<id>.save` (`<form method="POST" action="?/nickname.save">`, letters, digits, `_` and `-` in both names), and what
  it returns, or its `fail()`'s data, comes back to that section only, as its `form`, with `section: <id>` added; the
  kit's password card never sees it. `httpError(err)` (v1.7.0) gives the `status` and the fixed words (`body.message`)
  for a call of `api` that failed, to hand to `fail()`. `visible: (user) => user.roles.includes('parent')` hides the section from anyone
  else: its `load` does not run for them and its actions answer 404. Once a section has actions, the password card posts
  `?/password` instead of the default action (SvelteKit allows no default beside named actions); nothing else changes.
- `handle.ts` exports `handle`, which the kit runs on every request after it has read the session
  (`event.locals.user`) and before it sends an anonymous visitor to `/login`.

`ui: {public_paths: [...]}` in `tenantkit.yaml` adds your paths an anonymous visitor reaches: an exact path such as
`/theme`, or a pattern such as `/invite/*` for every path below `/invite/` (not `/invite` itself). `/`, `/*`, a `.` or
`..` segment and a repeat are refused. Put a public page outside `(app)/`, whose layout still sends a visitor without
a session to `/login`, and never assume a signed-in person there. Unset, the kit's set is unchanged.

A public page calls the API through `server().api.anonymous()` and nothing else: its clients send no credential, so
the API sees an anonymous caller and only methods whose access is `public` answer. `forRequest` and `forService` send
the UI server's internal token, which would give a page open to the internet the UI server's privilege. The API cannot
see the visitor's address on an anonymous call; throttle such a page with the manifest's `rate_limits`.

With `ui: {offline: true}` a fourth slot, `worker.ts`, holds worker code of your own, and the layout slot is also
handed `sync`: the outbox's status for `SyncStatus`, the sync page's link, `open`, which shows the sync sheet over the
page (pass it on as `onopen`), and the sign-out that keeps unsent changes. A screen that must work with no connection
goes under `ui/src/routes/(offline)/`: the `add-offline-screen` skill.

## Steps

1. **Contract first.** If the screen needs a method the API lacks, add it to `proto/<pkg>/v1/` with its access
   rule, implement it in `api/internal/service/`, then run `go tool tenantkit gen`; it regenerates Go and
   `ui/src/lib/gen/`.

2. **Load on the server.** `ui/src/routes/(app)/items/+page.server.ts`:

   ```ts
   import { toHttpError } from '@hom3lab/tenant-kit-server';
   import { ReportsService } from '../../../lib/gen/reports/v1/reports_pb.js';
   import { server } from '../../../lib/server/api.js';
   import type { PageServerLoad } from './$types';

   export const load: PageServerLoad = async (event) => {
   	try {
   		const res = await server().api.forRequest(event).service(ReportsService).listItems({});
   		return { items: res.items.map(({ id, title }) => ({ id, title })) };
   	} catch (err) {
   		throw toHttpError(err);
   	}
   };
   ```

   `forRequest(event)` sends the signed-in person's session, so the API checks their permission. Return plain
   objects with only the fields the page shows. `toHttpError` turns a failed call into 401, 403, 429, 503, 504 or 500
   with a fixed message; 503 is an API that was not reached or said so itself. 504 is an answer that did not come, from
   the time limit or a connection that broke, so the call may have been done all the same (a page that failed to load
   says for it what it says for 503). The API's own text never reaches the browser. Never call the API from the browser
   and never read `process.env`: `server()` holds the environment.

3. **Render with the design system.** `ui/src/routes/(app)/items/+page.svelte`:

   ```svelte
   <script lang="ts">
   	import { EmptyState, Page, PageHeader, RowList } from '@hom3lab/tenant-kit-ui';

   	let { data } = $props();
   </script>

   <svelte:head><title>Items</title></svelte:head>

   <Page.Root>
   	<PageHeader title="Items" />
   	<Page.Main>
   		{#if data.items.length === 0}
   			<EmptyState title="No items yet" description="What an item is for, in one sentence." />
   		{:else}
   			<RowList.Root aria-label="Items">
   				{#each data.items as item (item.id)}
   					<RowList.Row title={item.title} />
   				{/each}
   			</RowList.Root>
   		{/if}
   	</Page.Main>
   </Page.Root>
   ```

   Use the package's components (`COMPONENTS.md` lists every one with its sizes: `Page.*`, `PageHeader`, `Card.*`,
   `RowList.*`, `Table.*`, `Chart`, `Field`, `Fieldset`, `Input`, `NativeSelect`, `Textarea`, `Checkbox`, `RadioGroup.*`, `ToggleGroup.*`, `Collapsible.*`, `Button`, `Alert.*`,
   `AlertDialog.*`, `Sheet.*`, `Badge`, `Progress`, `FormActions`, `FormErrorSummary`, `EmptyState`) and Tailwind classes that read its tokens
   (`bg-card`, `text-muted-foreground`). Never a raw colour, a `dark:` utility or an arbitrary size; restyle only by
   the palette in `ui/src/routes/layout.css` (`PALETTE.md`). Exactly one `h1` per page: `PageHeader` renders it. Every
   page's content stands in `Page.Root`, which holds its width: 720 px at most, or 448 px with `width="form"`; from
   1280 px it is the fixed two-column block, the task in `Page.Main` on the left and its context in `Page.Aside` on
   the right, in DOM order, and any other child (the title row, an alert) spans both (`DESIGN.md` §2.1). Only a
   workspace, a page read as several panels side by side, is `width="fluid"`: its panels are cards in `Page.Grid`,
   and one that needs the row takes `col-span-full` (`DESIGN.md` §2.2). Values over time are a `Chart`
   (`COMPONENTS.md` §12), in a card of its own. A list of
   things to act on is a `RowList`; a comparison of records is a `Table`. An empty list is an invitation:
   `EmptyState`, one sentence and the action that fills it (P4, P6). A date or a time is written by the package
   (`DESIGN.md` §9, rule 9): with `reader` from `readerZone()`, `when(item.at, Date.now(), reader.current ?? 'UTC')`
   with the instant itself in `<time datetime>`, and `dayHeading` over the entries of a day.

4. **Forms are sheets over their own pages** (`DESIGN.md` §4.1, `PATTERNS.md` P1). Each Add or Edit of a record is a
   page with a form action; with JavaScript the list opens that page in a `FormSheet` over itself, and without it
   the link goes to the page. Settings that are not a record stay pages. The form page,
   `ui/src/routes/(app)/items/new/+page.server.ts`:

   ```ts
   import { toHttpError } from '@hom3lab/tenant-kit-server';
   import { fail, redirect } from '@sveltejs/kit';
   import { ReportsService } from '../../../../lib/gen/reports/v1/reports_pb.js';
   import { server } from '../../../../lib/server/api.js';
   import type { Actions } from './$types';

   export const actions: Actions = {
   	default: async (event) => {
   		const title = String((await event.request.formData()).get('title') ?? '').trim();
   		if (title === '') return fail(400, { title, errors: { title: 'Enter a title' } });
   		try {
   			await server().api.forRequest(event).service(ReportsService).createItem({ title });
   		} catch (err) {
   			throw toHttpError(err);
   		}
   		redirect(303, '/items');
   	}
   };
   ```

   A refusal returns `fail(400, …)` with every value and a message per field, in words that state the rule; a
   failure of the API becomes an error, which keeps the sheet open with "Couldn’t save." and every value. Redirect with
   a path, never with the app's own address in full: that is how a proxy's redirect looks, which is not a save. Its page,
   `items/new/+page.svelte`, renders the same form as a page and, inside a sheet, without its header (`FormFrame`):

   ```svelte
   <script lang="ts">
   	import { enhance } from '$app/forms';
   	import {
   		Button,
   		Field,
   		FormActions,
   		FormCancel,
   		FormFrame,
   		Input,
   		PageHeader,
   		savedAs
   	} from '@hom3lab/tenant-kit-ui';

   	let { form } = $props();
   </script>

   <FormFrame documentTitle="Add item">
   	{#snippet chrome()}
   		<PageHeader title="Add item" back={{ href: '/items', label: 'Items' }} />
   	{/snippet}
   	<form
   		method="POST"
   		action="/items/new"
   		class="flex flex-col gap-3.5"
   		novalidate
   		use:enhance={savedAs('Item added')}
   	>
   		<Field label="Title" error={form?.errors?.title}>
   			{#snippet children(control)}
   				<Input {...control} name="title" autocomplete="off" value={form?.title ?? ''} />
   			{/snippet}
   		</Field>
   		<FormActions>
   			<Button type="submit" size="lg">Add item</Button>
   			<FormCancel href="/items" />
   		</FormActions>
   	</form>
   </FormFrame>
   ```

   `savedAs` closes the sheet after a save, loads the list again and toasts the message; a refusal stays in the sheet;
   a failure keeps the sheet and every value. As a page, SvelteKit applies the answer and the message is toasted after
   the redirect. Somebody who has left the form before the answer stays where they are, and a toast says what became of
   it. Its options (`after`, `inPlace`, `undo`) are in P1.

   A refusal about no field, such as an item that somebody else has locked, returns its sentence as `message`
   (`fail(409, { title, message: '…' })`), and the page hands the answer to its frame: `<FormFrame documentTitle="Add
   item" answer={form}>` shows it where a failure is shown. Draw no alert of your own for either.

   The shell's own sheet opens the kit's form pages only. The list opens yours with a `DrawerHost` of its own, given
   those pages. A link to one of them is marked `data-drawer` with the sheet's title: a plain click opens the sheet, and
   any other click, and every click without JavaScript, follows the link:

   ```svelte
   <script lang="ts">
   	import { Button, DrawerHost, drawerRoutes, Page, PageHeader } from '@hom3lab/tenant-kit-ui';

   	let { data } = $props();
   	// With an Edit page, '/src/routes/*/items/*/edit/+page.svelte' too.
   	const forms = drawerRoutes(import.meta.glob(['/src/routes/*/items/new/+page.svelte']));
   </script>

   {#snippet addItem()}
   	<Button href="/items/new" data-drawer="Add item">Add item</Button>
   {/snippet}

   <Page.Root>
   	<PageHeader title="Items" actions={data.items.length > 0 ? addItem : undefined} />
   	<!-- Page.Main with the list, as in step 3, and {@render addItem()} inside its EmptyState -->
   </Page.Root>

   <DrawerHost routes={forms} />
   ```

   **A lost answer is told as one.** When no answer came, or only a 504 (it was late, or lost on the way), nobody can
   tell whether the save is stored. `saveFailure` says so (`outcome` is `no-answer`), and the list loads when the sheet
   closes: `FormSheet` knows of it through `once`. An action of the page itself whose success changes the list (Disable,
   Remove) posts with `postAction('?/remove', { id })` and calls `loadAgain()` after a stored change and after no answer, a refusal with 504 included. It
   waits for an open sheet and for a connection. Do not await it, so the button is free with the answer, but where a
   second tap would store another entry, such as a dose given with one tap: there `loadAgain()`, awaited in the
   submit function inside `once`, keeps the button busy until the page shows the first, 5 s at most. It asks for the
   page's data before it loads them, so a `load` may run twice: it must not use up what it reads, such as a message that
   a cookie holds for one time. Such an action shows its "No answer" itself and not through `form`, which the load
   clears. A sheet or a form page with a list of its own calls `loadAgain(load)`, with a `load` that keeps what is typed;
   any other form that is open as a page loads nothing.

   **What is typed while a save runs stays.** Where its answer, or a load, writes to the fields of the page, `once` and
   `loadAgain` put back what the person typed or chose since, in their order, and tell each field with an `input` or a
   `change` event. A field's own `onchange` or `oninput` hears that like the person's own. A field is known by its
   element: where a choice changes what a number means, such as the unit of a weight, draw a new field for it
   (`{#key unit}`), or 80 typed as kilograms comes back as 80 pounds.

   **A form is sent once.** `once` drops a second tap while the first waits for its answer, and marks the button as
   busy; `savedAs` has it built in. A page with a submit function of its own around either wraps that function too:
   `use:enhance={once(submit)}`. It cannot stop a double tap without JavaScript, a reload that posts again, or a second
   Save after an answer that never arrived: there the API must know a repeated request by its `Idempotency-Key` header,
   and no request message changes for it. The method is marked in one of two ways (`add-rpc`):

   - `(tenantkit.auth.v1.replay) = {}`, with its work in `rpc.ReplayTx`: the kit does all of it, and keeps every answer
     for 90 days.
   - `(tenantkit.auth.v1.own_idempotency_key) = {}`: the kit only passes the header on. The method stores the key and a
     hash of what was sent with the item, under a unique index per person, and looks them up; there is no second copy
     of the item.

   In both a repeat with the same content gets the stored item, and the same key with other content is refused
   (`rpc.Refuse(connect.CodeFailedPrecondition, "idempotency_key_reused")`), or a correction would be lost under "Item
   added": `toHttpError` words it. The form asks for a key with a hidden field named `idempotency-key`:

   ```ts
   // items/new/+page.server.ts: the kit passes the key on unread, so the action checks it
   const KEY = /^[A-Za-z0-9_-]{22,64}$/;
   export const load: PageServerLoad = () => ({ key: crypto.randomUUID() });
   // in the action, with key from the form's idempotency-key: 400 unless KEY.test(key)
   const create = () =>
   	server()
   		.api.forRequest(event)
   		.service(ReportsService)
   		.createItem({ title }, { headers: { 'Idempotency-Key': key } });
   // 423: two presses at the same moment, so the same call once more, with the same key
   await create().catch((err) => (toHttpError(err).status === 423 ? create() : Promise.reject(err)));
   ```

   ```svelte
   <!-- items/new/+page.svelte, in the form -->
   <input type="hidden" name="idempotency-key" value={form?.key ?? data.key} />
   ```

   That value is for the page without JavaScript, where every `fail` returns the key with the values. With JavaScript
   `once` puts a key of its own in its place, since the page's data can be an earlier sheet's: one for each opening of
   the form, until its save is stored. So a retry after "No answer" repeats the key, and the next item has another. A
   form that is only a button (it adds something at once) also gets a new key when the page has loaded again and shows
   what is stored, or a second press that is meant would be dropped.

   An Edit page (`items/[id]/edit/`) is the same with a load function; the list opens whichever page the link names.
   The sheet's Escape, Close and overlay return to the list and focus the link. A destructive action keeps its word
   and asks in an `AlertDialog` or an inline confirm, or offers Undo in a toast when it can be undone (P2); a toast
   names the result in the action's own words (P3). Filters are `ToggleGroup` chips, or checkboxes in a GET form
   without JavaScript (P4).

5. **Navigation.** Add `{ href: '/items', label: 'Items' }` to `ui/src/lib/nav.ts`. The shell shows your entries,
   then the kit's, then Change theme and Sign out: as tabs and a More sheet on a phone, a side navigation from 768 px
   (`DESIGN.md` §3.1). The list is typed as the package's `NavEntry[]`: `primary: true` makes an entry one of the
   phone's tabs (up to three); `icon` is a Lucide icon, the default export of `@lucide/svelte/icons/<name>` (add
   `@lucide/svelte` to `ui/package.json` at the version the kit's package uses), and an entry without one gets a dot;
   `note` is its line in More; `group: 'Reports'` puts neighbouring entries under one name in the side navigation
   and in More, for an app with many entries. `permission: 'item:read'` leaves an entry out for a person who does not
   hold it; the API still refuses the page's calls. One of the kit's entries becomes a tab in
   `ui/src/lib/slots/Layout.svelte` (v1.9.0), where the shell gets `entries={shown}`:

   ```ts
   const shown = $derived(entries.map((e) => (e.href === '/admin/users' ? { ...e, primary: true } : e)));
   ```

   The first three `primary` entries are the tabs, so it is one for a person with at most two of yours.

6. **Test it** against the verification matrix (`VERIFICATION.md`): axe in light and dark at 390, 980 and 1280 px,
   the sheet with JavaScript and the page without. `ui/e2e/items.spec.ts`:

   ```ts
   import AxeBuilder from '@axe-core/playwright';
   import { expect, test } from '@playwright/test';
   import { person, signIn } from './env';
   import { viewport, WIDTHS } from './views';

   for (const theme of ['light', 'dark'] as const) {
   	test.describe(`${theme} theme`, () => {
   		test.use({ colorScheme: theme });
   		test('items passes axe at every width', async ({ page }) => {
   			await signIn(page, person);
   			for (const width of WIDTHS) {
   				await page.setViewportSize(viewport(width));
   				await page.goto('/items');
   				await expect(page.getByRole('heading', { level: 1, name: 'Items' })).toBeVisible();
   				expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
   			}
   		});
   	});
   }

   test('Add item opens a sheet and adds the item', async ({ page }) => {
   	await signIn(page, person);
   	await page.goto('/items');
   	await page.waitForLoadState('networkidle');
   	await page.getByRole('link', { name: 'Add item' }).click();
   	const sheet = page.getByRole('dialog', { name: 'Add item' });
   	await sheet.getByLabel('Title').fill('A new item');
   	await sheet.getByRole('button', { name: 'Add item' }).click();
   	await expect(sheet).toBeHidden();
   	await expect(page.getByText('Item added')).toBeVisible();
   });

   test.describe('without JavaScript', () => {
   	test.use({ javaScriptEnabled: false });
   	test('Add item is its own page, and refuses a blank title', async ({ page }) => {
   		await signIn(page, person);
   		await page.goto('/items/new');
   		await page.getByRole('button', { name: 'Add item' }).click();
   		await expect(page.getByText('Enter a title')).toBeVisible();
   	});
   });
   ```

   Every interactive element is at least 44 × 44 px and text at least 12 px; the kit's `targets.spec.ts` shows how
   to measure them on your pages too. Keep accessible names stable: a rename changes its test in the same change.

   Create what the test needs through the API, never as a fixed account or a literal password: the run's accounts
   come from `ui/e2e/env.ts`. The API limits failed sign-ins per client address and per username, so a test that
   fails a sign-in on purpose takes its own address and fails with a username no other test fails with:

   ```ts
   import { nobody, ownAddress } from './env';

   test.describe(() => {
   	test.use({ extraHTTPHeaders: ownAddress('items: a wrong password') }); // a label no other test uses
   	test('…', async ({ page }) => {
   		/* sign in as nobody() with any password */
   	});
   });
   ```

   For visual baselines add `ui/e2e/visual/items.visual.spec.ts`, captured as `e2e/visual/pages.visual.spec.ts`
   does (fonts loaded, the mouse at 0,0, animations disabled, the caret hidden). `pnpm test:visual` runs it in six
   projects, each layout in both themes (`light` and `dark` at 1280 px, `desktop-light` and `desktop-dark` at 980 px,
   `phone-light` and `phone-dark` at 390 px); run `pnpm test:visual:update`, look at every image and commit them.
   Rewrite a baseline only with the reviewed difference, never to hide a layout change.

## Check

```sh
cd ui && pnpm check && pnpm test:e2e
```

Both pass: `pnpm test:e2e` starts the API built from this checkout and the UI, and runs every end-to-end test: yours,
and the kit's axe, target, palette, shell and no-JS checks. With visual baselines, `pnpm test:visual` passes too. The
pull request says "Deviations from the design: none", or lists each with the owner decision that allows it
(`AGENTS.md`).
