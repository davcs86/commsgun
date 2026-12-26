<!-- tenantkit: generated, do not edit -->
# Patterns: flows and states (product-neutral)

A pattern is a combination of components with a fixed behaviour. Each pattern lists its states, the wording rules, the
no-JS route and the checks. Components are in `COMPONENTS.md`; wording in `DESIGN.md` section 9. P1 to P8 hold in
every tenant; P9 to P15 hold in a tenant that has the feature they describe, and are written in the placeholder terms
of `DESIGN.md` §0.1.

## P1. Record form (add/edit) in a sheet, page as the fallback

| Step                                 | With JS                                                                                                                                                                                                                  | Without JS                                                                                              |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| Open                                 | click `a[data-drawer]` → a `FormSheet` with the same page in embed mode                                                                                                                                                  | the link navigates to the page                                                                          |
| Cannot open _(UX audit, 2026-12-23)_ | no answer, or a server error: the page stays and a toast says why, with Try again; a redirect, a 403 and a 404 are followed                                                                                              | the browser's or the app's error page                                                                   |
| Fill                                 | fields validate on submit (never while typing); first refused field gets focus                                                                                                                                           | same, server-rendered messages                                                                          |
| Refused                              | field messages + a form summary "Check the fields with a message."; one about no field stands where a failure does _(UX audit, 2026-12-23)_                                                                              | same, on the re-rendered page                                                                           |
| Failed (offline/server)              | sheet or page stays, values kept, Alert "Couldn’t save. {reason}" above the form until the next submit, in view at the top of what scrolls _(UX audit, 2026-12-23)_; same button retries, and stays where it was pressed | page re-renders with the Alert and the values                                                           |
| Saved                                | sheet closes, list refreshes in place, toast that names the result in the action's own words ("Item added", "Item deleted"; Undo where reversible)                                                                       | 303 redirect to the list, which says the same: `?saved=added`, a word from a fixed list, never the text |
| Cancel                               | closes, no toast, focus returns to the trigger                                                                                                                                                                           | link back to the list                                                                                   |

Edge states: the record was deleted by someone else (toast, row removed), the record changed (the conflict sentences
in DESIGN 8.2), the date is in the future or before the subject's start (field message).

The kit's parts:

- **The form page** wraps its form in `FormFrame` (`documentTitle`, and a `chrome` snippet with its `PageHeader` and
  back link, shown only as a page), uses `FormCancel` (`href` of the list: a link as a page, Close in a sheet) and
  submits with `use:enhance={savedAs('Item added')}`: in a sheet a saved result closes it, refreshes the page under it
  and toasts the message, as a page it toasts it after the redirect _(UX audit, 2026-12-23)_; a refusal stays with the
  page's answer; a failure keeps every value (`failedSave`). `isEmbed`
  says whether the page is in a sheet; `closeDrawer` closes it (Back), and is done once it has gone _(UX audit, 2026-12-23)_. `savedAs` also takes `SavedOptions`:
  `{ message, after, inPlace, undo }`. `after` is `'close'` (the default, as with a string), `'follow'` (close and go
  where the action redirected, a fresh page) or `'stay'` (keep the sheet open with the form reset, to add another);
  `inPlace: true` skips the refresh of the page under the sheet, which shows the change itself; `undo` (`SavedUndo`:
  `action`, `data`, `label`, `message`) puts Undo in the toast (P2), which posts that action with that data (a list as one value for each entry), then
  refreshes and toasts `message` ("Undone"); an Undo without an answer has no Try again, which could undo twice _(UX audit, 2026-12-23)_. Without JavaScript the action redirects to a page that shows `UndoAlert`
  (`message`, `action`, `data`): the saved sentence and an Undo form posting the same action. A post with JavaScript
  (it carries the header `x-sveltekit-action`) gets the plain redirect, so nothing is said twice. A form is sent once: a
  second tap while the first waits for its answer sends nothing. `once(submit)` is that part of `savedAs`, for a submit
  function of your own, also one around `savedAs` _(UX audit, 2026-12-23)_. After the session has ended, a save keeps the
  sheet, says so and offers Sign in; the next one is made only for the same person (DESIGN 8.2). A submit
  function of your own hands `saveFailure(result, online)` (a `SaveFailure`: `outcome`, `title`, `sentence`, `offer`; or
  undefined for a save and a refusal) to `failedSave` for the same _(UX audit, 2026-12-23)_. After a save without an
  answer the page under the sheet loads when the sheet closes, and so it does after a save that keeps the sheet open:
  what is typed there stays. `once` and `savedAs` leave somebody who has gone from the form where they are, and tell
  the outcome in a toast (DESIGN 8.2); a submit function of your own asks `stillAt(formElement)`, called as the form is
  sent, once the answer is there, and leaves the rest to `update()`. What is typed while the save runs stays, in a
  sheet kept open for the next one as well _(UX audit, 2026-12-23)_. An action of the page itself
  posts with `postAction(action, data)`, whose result `saveFailure` words, and calls `loadAgain()` after a stored change
  and after no answer, and a sheet or form page with a list of its own `loadAgain(load)` _(UX audit, 2026-12-23)_.
  A button whose second tap would store another entry awaits it, and is busy until the page shows the first
  _(kit 1.9.0)_.
- **The shell's sheet:** `AppShell` takes `drawer`, a `DrawerRoutes` from `drawerRoutes(import.meta.glob(...))`, and
  its `DrawerHost` opens a plain click on a `data-drawer` link to one of those pages in a `FormSheet`, the sheet's
  title from the attribute, the page's data from `preloadData`, asked anew each time it opens _(kit 1.10.0)_ (`DrawerState`, `DrawerLoader`). A `[param]` segment
  matches one path segment and a `(group)` none; a `[param=matcher]` segment matches one the matcher takes, passed as
  `drawerRoutes(pages, { matchers: { name: match } })` from `src/params/<name>.ts` (`DrawerRoutesOptions`,
  `DrawerMatcher`); rest and optional parameters, and a matcher not passed, are refused by name. In a tenant the kit-owned layout lists the kit's own form pages only.
- **One tap, one sheet:** a second tap on a link whose sheet still opens does nothing, a tap on another link takes its
  place, and a sheet whose page was left while it loaded does not open. A sheet that still closes is waited for, and so
  is a page tapped after the sheet and still on its way, which the sheet would stop _(UX audit, 2026-12-23)_. No sheet
  waits for a load of the page under it: one that the sheet stops is made once the sheet closes, because a load that
  fails would take the sheet away, and it keeps what is typed on the page _(kit 1.11.0)_.
- **A tenant's own list** opens its own form pages in a `DrawerHost` of its own, beside the shell's: `routes` are its
  pages (`drawerRoutes`), its links carry `data-drawer`, its forms `savedAs`, and it does all that the shell's sheet
  does. Each host opens only its own pages. Without JS the links go to the pages. The `add-screen` skill shows it
  _(UX audit, 2026-12-23)_.

## P2. Destructive action

Row action is a text button ("Remove", "Delete this item"). It reveals an inline confirm card, or an `AlertDialog`:
consequence sentence first, then a destructive button (same word as the trigger) and Cancel. Irreversible and
high-impact (delete a subject) adds a second step: list consequences, then type the name and tick the box. Reversible
changes use Undo in a toast instead of a confirm. After confirm: toast "Removed" (+ Undo if reversible). Last-manager
and access rules are enforced by the server and stated in the UI where they apply (DESIGN 8.6). In the kit: Disable and
Enable a user are direct, with Undo; Revoke an access token and Unlink single sign-on for a user ask first, in an
`AlertDialog` with JS and on the page without. A save or a confirm answered 404 (the item was deleted elsewhere while
the form was open) shows the Not found page, in a sheet or not: retrying cannot help, so it is not `failedSave`'s
"try again", which stays for a server error or a lost connection.

## P3. Toast outcomes

One toast at a time, bottom, above the tab bar; a new toast replaces the old one (`toast` clears it). A toast of one
phrase has no full stop ("Item added"); a fixed failure sentence keeps its own _(UX audit, 2026-12-23)_. Success 6 s;
failure with "Try again" 9 s (`role="alert"`, `toast.failure`), used for three things only: an Undo that failed, a sheet
that could not open, and a save or an action whose person has left the form or the page before the answer; any other
failure is told where it happened _(UX audit, 2026-12-23)_. Verbs are the same as the button that caused it. A toast
never carries the only copy of an error that needs reading in a sheet (that is the Alert).

## P4. Filters and selection

ToggleGroup chips filter a list (item kinds, an export's modules, a status). Pressed chips are the selection; with
nothing pressed, the list is unfiltered. Without JS each chip is a link or a checkbox in a GET form, so the filter
lives in the URL. The list below the chips always says what it shows; an empty result is an invitation (one sentence +
the action that fills it), never a blank area.

## P5. Lists and time

- Time-ordered lists (a history, a module's items) are grouped by day; each row is a link to the edit route and opens
  the Edit sheet with JS.
- "Older" is a link at the end of the list (a plain navigation without JS). The newest page is always first.
- Grouped records (items by a shared date or stage) use disclosure cards (`Collapsible`); the current group is open.
- Times display in the viewer's zone; the data layer stores UTC.

## P6. Page states (every page)

Normal, empty (an invitation), module off, not found (one page for unknown/no access/wrong role), can't reach the
server (503, or 504 when no answer came _(UX audit, 2026-12-23)_; session kept, "Try again"), loading (the shell and navigation render first; a page never blocks them).
Pages outside the shell (sign in, set password, 404, 503, 504) have their own copies of the states.

## P7. Authentication

Sign in (`LoginScreen`): one username field (`usernameLabel` names it where people sign in by something else, an
email, and the kit's sentences then say that: "Enter your email", "Incorrect email or password"), one password field, then the app's own `options` where it has any
("Remember me"; `ssoOptions` are those of the single sign-on form, over its button), one message for any wrong credential, username kept,
password cleared, and kept when it was not the problem _(UX audit, 2026-12-23)_; rate limit message fixed; no show-password toggle, no forgot-password link. Set password (invite,
reset, or an administrator's Reset password page): new + confirm (`SetPasswordForm`), at least `MIN_PASSWORD_LENGTH`
characters (16 in the kit; the source's 12 is below the kit's identity floor), mismatch on the confirm field
(`passwordProblems` gives every problem, each a `PasswordProblem`, and the form's `errors` shows those that the server
found under their fields, in the fixed sentences "Use at least 16 characters", "Use a shorter password" for more than 1024 bytes _(UX audit, 2026-12-23)_ and "The passwords do not match"); expired, used and unknown links share one message with the validity period. Sign out is
a POST that clears the local session even when the API is unreachable.

## P8. Theme

Change theme opens a RadioGroup sheet (`ThemeSheet`: Light, Dark, Auto); the choice applies immediately and persists
(cookie + local store); Done closes. Auto follows the device live. Details: DESIGN 7.

## P9. Switch subject

In an app with several subjects: the header button opens a sheet with one row per subject; choosing one saves the
choice and returns to the same module for that subject (allow-listed return target, default Home). Many subjects: a
"Find a [subject]" field. No back links on module pages. Its no-JS route is a page listing the subjects (DESIGN 4.1).

## P10. Access and roles

Roles split what a person may do (in the source: a manager role, a contributor role, and an administrator on a
separate surface). Controls that a role cannot use are not shown (not disabled), with a one-sentence explanation where
the absence would confuse ("Ask a manager to add one."). The server enforces everything; the UI hides. In the kit:
Users and Roles appear for a person whose roles grant `tenantkit_users:read`, and every change is checked by the API.
A role says what it allows _(owner decision, 2026-12-24)_: an optional `description` of one line in
`api/acl/roles.yaml`, shown under the role's name in the Roles sheet, in Add user and on the Roles page. A role without
one shows its name alone.

## P11. Reference data and charts

A chart always has its data table in a `Collapsible`, a one-line source with retrieval date (`Chart`'s `source`), a neutral "not scored"
reason for out-of-range values, and no judgement wording (DESIGN 9.5). Reference data never says a person is behind,
late, normal or at risk.

## P12. Export (PDF)

Module picker (ToggleGroup chips: switched-on modules ticked, switched-off ones unticked in a separate disclosure
"Switched off for this [subject]"), a start and end date (default: the last 30 days), one primary "Download PDF".
Refusals mirror the server: the start is before the subject's start date, the range is longer than 93 days, nothing is
selected. A failure shows the Alert "The PDF cannot be made right now, try again in a moment" and keeps the selection.
The PDF follows `COMPONENTS.md` §13, with no meaning carried by colour alone.

## P13. Notification settings

A page (not a sheet) with one section per channel the server supports: for example Web Push (explains when it is not
configured on the server) and a topic-based push service (topic and server in monospace, "New topic" replaces the
topic and says to subscribe again, a plain statement of how long the service keeps a message and what it holds). When
no channel is configured the page says where reminders still appear. There is no inbox and no unread dot.

## P14. Admin

A separate sign-in surface with no tabs, no subject pages and no link from the app; it never shows subjects, their
names or any count. List with a status filter (ToggleGroup chips, links without JS); "Create member", "New link" and
"Enable" are form POSTs (a sheet with JS). An invite or reset link is shown once in a selectable read-only field
("One-time link"), with a note to copy it now and hand it over by a trusted channel, and it states how long it lasts
(in the source: reset 1 hour, invite 72 hours, single use). "Disable" is a destructive confirm (P2); a member who is
the only active manager of any subject cannot be disabled and the server says why. In the kit, user administration
lives inside the app at `/admin/users` and `/admin/roles` (`UsersScreen`, `RolesScreen`), for the roles that grant it
(a tenant may switch these screens off); with single sign-on a user's identity is unlinked or changed there too;
an access token is shown once with a copy action (`AccessTokensScreen`). _(Owner decision, 2026-12-17:)_ where Users
offers no Add user (no local passwords, or `AUTH_MODE` `oidc`), a note under its title says where people come
from: "People are added in the directory: put them in the group {tenant} and in the group {tenant}-<role> of each
role they need." then "Their account appears here after their first sign-in.", or with `external_accounts: existing`
"An operator then adds their account with the admin command create-external." ({tenant} is the tenant's name).

**Signed-in devices** (`DevicesSection`, a card of Account) _(UX audit, 2026-12-23)_: "Each row is a device or browser
where you’re signed in. Signing one out ends that session only.", then a row per session: the device; "Last active 3
hours ago", or "Signed in 3 hours ago" where the API has no later use on record; and "Sign out",
which acts at once, with the toast "Signed out {device}". The session in use says "Active now" and has the Badge "This
device" in place of the button; it stands first. Until the new list is there no other button of the section acts, and the
second tap of a double tap does nothing, since the next row has come under the finger. "Sign out all other devices" asks first (P2): "You’ll be signed out on 2 other devices.
This device stays signed in.", then "Sign out 2 devices" and Cancel; its toast is "Signed out of all other devices".
The number is that of the list, also when the list changes while the question is open.
With one session only: "No other devices are signed in." Where the list cannot be read the card says so, and the rest
of Account stays.

## P15. Offline changes and the sync sheet

For a tenant with `ui.offline`. A screen under the `(offline)` route group saves to the device first and sends later
(`DESIGN.md` §8.2, second table; principle 4's exception for JavaScript). `SyncStatus` in the header (`COMPONENTS.md`
§19) opens `SyncSheet` (`open` binds; `outbox`, `store`, `names`, `refusals`, `unsent`, `note`, `updateReady`, `updateHeld`, `onUpdate`), a sheet
titled "Sync", over the page the person is on _(UX audit, 2026-12-23)_; its own page, `/offline/sync`, shows the same.
It opens with the focus on its title. Back closes it, as it closes a form sheet, and leaves the page under it as it was;
another page closes it too _(UX audit, 2026-12-23)_.

| Part                  | Content                                                                                                                                                                                                                                                                                                                                            |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Note                  | what the status said when it opened the sheet (`note`), the first line: a deferred sign-in's sentence _(UX audit, 2026-12-23)_                                                                                                                                                                                                                     |
| The app's own         | what the app keeps on this device with no entry to send it, as the app says it (`unsent`: its `sentence`, and a link to its screen) _(kit 1.9.0)_                                                                                                                                                                                                  |
| Waiting entry         | the display name from `names` (the method's own name in words, "Archive ride", when it has none _(UX audit, 2026-12-23)_) and its age; no actions                                                                                                                                                                                                  |
| Group                 | entries that share a group, a state and a refusal are one row, and one in every count (the status, the question before signing out) _(UX audit, 2026-12-23)_; its actions act on all of them                                                                                                                                                       |
| Refused entry         | the refused sentence of `DESIGN.md` §8.2, with the app's own sentence for the refusal from `refusals` _(owner decision, 2026-12-24)_, then "Discard" and "Copy details"                                                                                                                                                                            |
| Stuck entry           | the stuck sentence, then "Try again", "Discard" and "Copy details"; a stuck entry blocks the entries behind it                                                                                                                                                                                                                                     |
| Update ready          | a button "Update ready", only when `updateReady`; `onUpdate` applies the waiting update                                                                                                                                                                                                                                                            |
| An update that waits  | while the screen runs something that a reload would end (`updateHeld`), the sentence of that screen in place of the button; without one of its own, "An update is ready. You can apply it when you are done here."; the same while a form of the page under the sheet holds something typed and not stored (`holdsTyped`) _(UX audit, 2026-12-23)_ |
| Storage not persisted | "The browser may remove unsent changes", only when the outbox reports storage as not persisted; while something waits, "Open the app with a connection to send them." under it _(UX audit, 2026-12-23)_                                                                                                                                            |
| Loading, unreadable   | a spinner while reading; if the entries cannot be read, the alert "Couldn’t read what is saved on this phone." with "Try again"                                                                                                                                                                                                                    |
| Nothing to show       | "Nothing is waiting to be sent." (only after a successful read, and with nothing of the app's own)                                                                                                                                                                                                                                                 |

- **Discard** asks first, in an `AlertDialog` (P2): the title names the change ("Discard Start ride?"), then "It is removed from
  this phone and will not be sent.", or for a group of N "N parts of it are removed …" _(UX audit, 2026-12-23)_, then
  "Discard" (the word of the button that opened it) and "Keep it".
  It removes exactly the entries the row showed. Afterwards focus moves to the sheet's title. Nothing is dropped
  without the person.
- **Copy details** copies plain text: the display name, the procedure, the created time, the state, and the refusal's
  name and field. Never the request body. "Copied" or "Couldn’t copy" appears beside the button; a failed Discard or Try again says "Couldn’t discard" or "Couldn’t try again" the same way.
- **Try again** asks the outbox to send a stuck entry again; the status and the list follow the outbox.
- **Update ready** is busy from the tap until the page reloads, which is at most 3 seconds: the page does not wait for a
  browser that holds the new version back, and offers "Update ready" again if it still waits. Until then the sheet stays
  open, so nothing is typed that the reload would lose; where the page is still there after it, closing the sheet calls
  the update off. Only a tap reloads _(UX audit, 2026-12-23)_.
- **Signing out** with something unsent asks first: "Sign out with unsent changes?", "N changes have not been sent to
  your account yet.", then "Sign out and keep N changes on this device" and "Stay". What the app keeps itself is in
  the N, and its `sentence` stands after the kit's _(kit 1.11.0)_. Where what is saved cannot be read,
  nobody can count it: "Sign out?", "What is saved on this device can’t be read, so there may be changes that have not
  been sent to your account yet. They stay on this device.", then "Sign out" and "Stay" _(kit 1.9.0)_; so too where the
  device's storage does not open _(kit 1.11.0)_. After either answer nobody is signed in on the device, also without a
  connection: what stayed opens again, and is sent, once they sign in _(kit owner decision, 2026-12-25, kit 1.11.0)_.
- **Without JavaScript** an `(offline)` screen shows "This screen needs JavaScript" in the same centred card
  _(UX audit, 2026-12-23)_, and under it links to the app's screens outside the group that the person may open, and to
  Account _(kit 1.9.0)_. The sync page is one of the group.
- **Offline shell notices** are cards outside the shell (`ErrorScreen` with a `notice`): "You are offline", "These screens
  work without a connection.", the screens as rows of 48 px with their icon and a chevron, and "Try again"; "Sign in needs
  a connection" when no one has signed in on the device, "Connect this device once to sign in." and "Try again"; "This
  screen can’t open here" when the device's storage does not open, the reason in the words below and "Reload"
  _(UX audit, 2026-12-23)_.
  A list of the screens that work offline holds exactly those that the person signed in on this device may open. Where
  nobody has signed in, "You are offline" lists none and is "Sign in needs a connection" _(UX audit, 2026-12-23)_.
- **The device's storage stopped** _(UX audit, 2026-12-23)_: the shell says why, with Reload: "This app was updated in
  another tab. Reload to keep saving on this device."; "You signed out in another tab. Reload to sign in."; "This phone
  has no room left for this app. Free some space, then reload."; and where the browser gives no other cause, "This
  device’s storage is not available to this app." The page says "Couldn’t save." beside its form at every try, and no
  cause, since the shell's alert may be out of view. The next save that works takes the shell's alert away.
