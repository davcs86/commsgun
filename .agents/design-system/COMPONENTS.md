<!-- tenantkit: generated, do not edit -->
# Components: contract and mapping

Each entry gives the component `@hom3lab/tenant-kit-ui` exports, its exact dimensions, states, accessibility and
markup contract. Values are tokens (`PALETTE.md` lists the palette, the kit-ui README the fixed tokens); the numbers
in px are the design's, not suggestions. A tenant imports the components and never copies or wraps them; a change to
one is made in the kit, upstream.

```ts
import { Button, Field, Input, Sheet, FormSheet } from '@hom3lab/tenant-kit-ui';
```

Rules that apply to every component:

1. Target ≥ 44 px (control 48). `box-sizing: border-box` so the border counts inside the size.
2. Colour comes from tokens only. No raw hex, no `oklch()` literals in components (the kit's lint test).
3. Accessible names are stable (they are the e2e selectors) and never rely on colour or an icon alone.
4. Native elements stay native (`input`, `select`, `textarea`, `details`, `a`, `form`), styled by the control layer,
   so the page works without JS.

A compound component is a namespace of parts (`Alert`, `AlertDialog`, `Card`, `Collapsible`, `Dialog`, `RadioGroup`,
`Menu`, `RowList`, `Sheet`, `Table`, `Tabs`, `ToggleGroup`: `Card.Root`, `Card.Title`, …); the others are single components.

---

## 1. Button

`Button` renders a `button`, or an `a` when given `href`; `buttonVariants` gives the same classes to another element.
Its types are `ButtonProps`, `ButtonVariant` and `ButtonSize`.

| Variant                 | Look                                                      | Use                                                   |
| ----------------------- | --------------------------------------------------------- | ----------------------------------------------------- |
| `default` (primary)     | `--primary` fill, `--primary-foreground` text             | the one main action per screen or sheet               |
| `outline` (secondary)   | `--card` fill, 1 px `--border`                            | every other action                                    |
| `destructive` (confirm) | `--card` fill, **1.5 px** `--destructive` border and text | only the second step of a destructive action          |
| `ghost`                 | no fill, `--primary` text, underline on hover             | inline text actions ("Older", "Show more")            |
| `toast`                 | text only, `--toast-link`, 44 px                          | action inside a toast                                 |
| `secondary` (kit, v1.1) | the `outline` look                                        | kept so v1.1 pages compile; prefer `outline`          |
| `link` (kit, v1.1)      | `--primary-ink` text, underline on hover                  | an inline link drawn as a button; prefer a plain link |

| Size                                           | Height  | Radius | Text     |
| ---------------------------------------------- | ------- | ------ | -------- |
| `default`                                      | 48      | 12     | 15 / 600 |
| `lg` (sheet Done/Save and Cancel)              | 56      | 14     | 16 / 600 |
| `xl` (standalone pages: sign in, set password) | 52      | 12     | 15 / 600 |
| `icon` (repeated row actions)                  | 48 × 48 | 12     | –        |
| `sm` (kit, v1.1)                               | 48      | 12     | 15 / 600 |

_(kit owner decision, 2026-12-09: keep every v1.1 name and default (Button `default`, `secondary`, `link`, `sm` at
48 px height) and restyle them inside the design system; this file records them as the kit's additions. Looks follow
the design system; only the kit's API is wider.)_ The source's Button defaults to `outline`; the kit's to `default`,
so a v1.1 page keeps its primary button. The source's "Do not add a `sm` size. A smaller button breaks the 44 px floor"
holds in its intent: `sm` is narrower (12 px side padding), never lower. An icon button (`size="icon"`, `outline`) has a
stable `aria-label` and a `title`. A label wider than its place (200 % text on a phone) wraps in its button, centred, and
the button grows; a label that fits keeps its one line _(kit 1.9.0)_. Known limit, for a chip (section 4) too: one word
wider than its button is not broken and runs out of it. Choose a shorter word _(kit 1.10.0)_.

States: hover = the fill at 90 % (primary) or `--accent` fill (outline); active = same as hover; focus = global ring;
disabled = `opacity: .5` (on a link, `aria-disabled`), still readable (never below 3:1 for the label); busy = label
stays, no spinner replacing it (the label is the name), and `aria-busy="true"`: with `aria-disabled` where a second tap is
guarded, as in `savedAs`, `once` and every screen of the kit, so the focus stays on the button, otherwise with
`disabled` _(UX audit, 2026-12-23)_. Icons are 16-20 px, `aria-hidden`.

## 2. Input, Select, Textarea, Label, field message

| Part                  | Spec                                                                                                                                                                                                                       |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Input` (native)      | `min-height: 48px` (44 for narrow inline fields), `padding: 0 12px`, radius **8**, 1 px `--input`, `--background` fill, **16 px** text, line-height 1.4, shadow `0 1px 2px rgb(0 0 0 / .05)`; every type but `file`        |
| Select (native)       | `NativeSelect` _(UX audit, 2026-12-23)_: the same box, its `option`s as content; it hides the native arrow, `padding-right: 36px`, 16 px chevron at `right: 12px`; prefer `RadioGroup` rows for a single choice in a sheet |
| Focus (form controls) | border `--primary` + `0 0 0 3px` ring of `--primary` at 32 %; no outline. Buttons, links, chips use the 2 px outline instead                                                                                               |
| `Textarea`            | same box, `min-height: 96px`, `padding: 12px`, vertical resize only                                                                                                                                                        |
| `Label`               | 13.5 / 600, 6 px above the control, always visible (placeholder is never the label)                                                                                                                                        |
| Hint                  | 12.5 / 400 `--muted-foreground`, below the control, linked with `aria-describedby`; a password field leaves it out while its message says the same rule _(UX audit, 2026-12-23)_                                           |
| Field message         | 12.5 / **600**, `--destructive`, below the control, words that state the rule, linked with `aria-describedby`; no icon-only or colour-only signal                                                                          |
| Invalid               | `aria-invalid="true"` → border `--destructive`; the message is the signal                                                                                                                                                  |

`Field` draws a label, a hint and a message around one control: it takes `label`, `hint` and `error`, and hands its
content snippet the `FieldControl` attributes (`id`, `aria-describedby`, `aria-invalid`) to spread on the control.

`Fieldset` _(UX audit, 2026-12-23)_ is `Field` for a group of controls: a `legend` in the look of a `Label`, the controls as its content,
then `hint` and `error`, tied to the group with `aria-describedby`. A fieldset takes no focus, so a form's summary
links the first control of a refused group. Its one column is as wide as its place, not as its content: at 200 % text a
date field stays in its card _(kit 1.10.0)_.

`FormErrorSummary` stands above the fields of a refused form and takes `errors` (`FormError[]`: `field`, the id of the
control, and `message`): an alert in the look of an error (§8), "Check the fields with a message.", each error a link
of at least 44 px to its field. It moves the focus to the first field that its errors name, and takes the focus itself
only when none of them names a field; so its `errors` change when a submit is refused, never while the person types.
_(UX audit, 2026-12-23)_

`FormActions` _(UX audit, 2026-12-23)_ is the last row of every form, sheet and alert dialog: its buttons side by side at equal width while
every label fits and each has 150 px, otherwise each on its own line; a label wider than the row (200 % text) wraps
inside its button, at least 6 px clear of its edge above and below.

Forms use `novalidate`; the app's messages replace browser bubbles. Dates use `<input type="date">`, numbers
`inputmode="decimal"` (keep `type="text"` so locales with commas work). Autocomplete tokens are set on auth fields
(`username`, `new-password`, `current-password`). The `add-screen` skill shows a `Field` around an `Input` in a form
page.

An `Input` of a date, a time, a month or a week is 48 px high and grows where the browser's own date does not fit in one
line: its parts go on to the next, 6 px clear of the edge above and below _(kit 1.11.0)_.

## 3. Checkbox, RadioGroup, Switch

- **`Checkbox`**: a native `input[type=checkbox]`: 20 × 20 box, radius 4, 1 px `--input` border, `--background` fill;
  checked = `--primary` fill and border with a 14 px check. Given content, it renders the whole ≥ 44 px row as its
  label, the label being part of the hit area; without, the bare box for a row the caller draws. An optional one-line
  `description` stands under the label, 13.5 / 1.4 muted as in a radio row, and describes the box without being part of
  its name _(owner decision, 2026-12-24)_. Where the longest word does not fit beside the box (200 % text on a phone),
  the words stand under it, whole _(kit 1.10.0)_. `indeterminate` binds. Disabled, the row dims whole, box and label, as a
  radio row does; so does a `Label` right after a bare box or a `Switch` _(UX audit, 2026-12-23)_.
- **`RadioGroup`** (single choice in a sheet: theme, role, source): `RadioGroup.Root` is a `fieldset` with a
  `legend` (13.5/600, the look of a `Label`: it is a `Fieldset`, with its `hint` and `error`; _(UX audit, 2026-12-23)_) and the radios' `name`; each `RadioGroup.Item` is a `label` row, min-height 60, radius 12,
  padding `8 12`, gap 12, 1 px `--border` on `--card`; radio 20 px (border as the checkbox, checked = `--primary`
  border and a 10 px `--primary` dot); text 15/600 + an optional one-line `description` 13.5 / 1.4 muted, both under
  the radio where a checkbox's words would stand under its box; the 12 at the sides do not grow with the text
  _(kit 1.10.0)_. Selected row = `--accent` fill +
  `--primary` border. The whole row is the target; the arrow keys move the choice; the form posts
  `name=value` without JS.
- **`Switch`**: used for one thing (a module on/off). A 44 × 44 target around a 24 px track, with visible state words
  ("On"/"Off") next to it; never the only signal. Without JS it is a checkbox in a form.

## 4. ToggleGroup chip (filters and multi-select)

`ToggleGroup.Root` with `type="multiple"`: each `ToggleGroup.Item` is a chip at least 44 px high, radius 8, 1 px
`--border`, `--card` fill, 14/500 text, `padding: 0 14px`, gap 6 inside, 8 between chips (wraps); a label wider than its
place wraps in the chip, as in a button _(kit 1.10.0)_; optional 16 px leading icon.
Pressed: `--accent` fill, 1 px `--primary` border, 600 weight, plus a 14 px check **before** the label (the check makes
it non-colour-only). `aria-pressed` on each item. `Toggle` is one such chip on its own (`pressed` binds). Without JS:
each chip is a `label` around a visible checkbox in a GET form. A chip that is a link (a GET filter's choices, one of
them current) takes the same look from `toggleVariants({ pressed })`, `toggleClass` being the chip unpressed: mark the
current one with `aria-current` and the leading check.

Single-choice segmented controls use `Tabs` (section 7), not ToggleGroup.

## 5. Card and Collapsible (grouped card)

| Part                                 | Spec                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Card.Root`                          | `--card` fill, 1 px `--border`, no shadow, padding 12-14, content gap 10-12; radius by role, `tier` (`Card.CardTier`): `item` 12 for item cards in dense lists, `summary` 14 for summary and row cards, `section` 16 (the default) for form, settings, section and empty-state cards; an emphasised card (a running timer) uses a 1.5 px `--primary` border; an empty-state card uses a 1 px **dashed** `--border`, padding 22, and holds a chip, a 17/600 line, a 13.5 muted line and the add action                                                                                                                                                                                                                                                                                                                           |
| Card parts                           | `Card.Header`, `Card.Title` (`level` sets its heading level), `Card.Description` (the lead text, 4 px under the title, also where a section of Account brings its own _(UX audit, 2026-12-23)_), `Card.Content`, `Card.Footer`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Row (inside a card or a list)        | min-height 56 (60 with detail line), hairline between rows (1 px `--border`, `Separator`), tile + text left, time or action right; a list of things to act on is `RowList.Root`, a card of radius 14 named by `aria-label`, with a `RowList.Row` per thing: `title` 15/600, `detail` a muted 14 px line that wraps between its parts, and the action at the end, or under the text where both do not fit _(UX audit, 2026-12-23)_                                                                                                                                                                                                                                                                                                                                                                                               |
| `Collapsible.Root` (disclosure card) | native `details/summary`; the `details` is a card (1 px border, radius 14, padding `0 14`); `Collapsible.Trigger` is the summary, ≥ 52 px, chevron 16 px at the end rotating 180° when open (transition only when `prefers-reduced-motion: no-preference`); words that do not fit on one line wrap, and the chevron stays beside the first, but in the middle of a `row` _(kit 1.10.0)_; `Collapsible.Content` holds the rest; `open` binds, and the current group is open by default. A bare `details` with 13 px text is used for help and reference notes; with `row` it is a row of a `RowList` that opens: no border, radius or fill of its own, so no card stands in a card, the summary ≥ 60 px, and a thing with more than one action keeps them in it, as a wrapping row of `outline` buttons _(UX audit, 2026-12-23)_ |
| Empty                                | `EmptyState` _(UX audit, 2026-12-23)_: the empty-state card above, with `title` (what is empty), an optional `description` and the add action as its content; inside a card that stands anyway, one sentence + the add action                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |

`Separator` is the hairline: 1 px `--border`, horizontal or vertical, decorative unless told otherwise.

## 6. Badge

`Badge`: 12 / 600, `padding: 3px 8px`, radius 99, 1 px `--border`, `--muted-foreground` text on `--card`; height 24, and a name
wider than its row (a role, a permission) wraps inside it _(UX audit, 2026-12-23)_. Its
state is in its words ("Done", "Due", "Disabled"), always. Its v1.1 variants (`BadgeVariant`:
`default`, `secondary`, `outline`, `destructive`; `badgeVariants`) are kept and all draw this.
_(Owner decision, 2026-12-24: "Add tones to the kit Badge".)_ An app whose states have colours of their own gives a
badge a tone: a class of the app's that sets `--badge-tone` to one of its hue tokens (`.sell { --badge-tone:
var(--sell); }`, then `<Badge class="sell">Sell</Badge>`), as `Progress` takes its bar's colour (section 16). The text
and the 1 px border take the tone, the fill stays `--card`, and the tone passes 4.5:1 on `--card` in both themes; never
a raw colour, and never a tone in place of the word. The kit's own badges have no tone. A category's identity
uses the category chip (section 11), not the badge.

## 7. Tabs (segmented control)

Segmented control: `Tabs.List` is a track of `--muted`, padding 4, gap 4, radius 12 (52 px high overall). Each
`Tabs.Trigger`: `flex: 1`, min-height 44, radius 10, 14/600, no border. Selected: `--card` fill, `--foreground` text,
a small shadow. Unselected: transparent fill, `--muted-foreground`. Tabs that do not fit side by side, each with its
longest word and 4 px on both sides, go on to the next row of the track, and each row fills it; the arrow keys follow the
reading order _(kit 1.10.0)_. `Tabs.Root` holds the value and `Tabs.Content` each
panel. The kit's Tabs switch panels with JavaScript; a choice that must work without it is a set of links
(`?measure=weight`) drawn the same way, with `aria-current="page"` on the selected one, and Tabs only enhance it. A unit
selector is a different control: two or three 44 px segments, radius 10, 1 px `--border`, selected = `--accent` +
1.5 px `--primary` (`ToggleGroup` with a single value, or radios).

## 8. Alert, status, Toast

| Kind                  | Markup                                                    | Spec                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| --------------------- | --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Alert (error)         | `Alert.Root` with `variant="destructive"`: `role="alert"` | 1.5 px solid `--foreground` border, `--background` fill, radius 12, 13.5 px text / 1.5, bold lead (`Alert.Title`, "Couldn’t save."), `Alert.Description`, padding `10 12`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Status / notice       | `Alert.Root` (`default`): `role="status"`                 | 1 px `--border`, `--background` fill, radius 12, 13.5 px, padding `10 12`; for neutral outcomes and notices; pass `role="alert"` when it must be read at once                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| Toast (svelte-sonner) | `role="status"`; `role="alert"` for a failure             | inverse surface (`--foreground` fill, `--background` text), radius 12, 14 px, menu shadow; at least 48 px high, and no full stop after a phrase _(UX audit, 2026-12-23)_; inset 12 px left and right, `bottom: 84px` in both layouts (clears the phone tab bar), and 15 px over a tab bar that larger text makes higher _(kit 1.9.0)_; centred on the window on a phone, with `bare` and while a sheet or a dialog is open, else from 768 px on the main column _(UX audit, 2026-12-23)_; **6 s**, or **9 s** for a failure (`toast.failure`), which offers "Try again" (`{ retry }`) or, for a `SaveFailure` that brings it, "Sign in" or "Reload"; actions via the `toast` Button variant (44 px), beside the text while its longest word fits there, else under the whole text _(kit 1.9.0)_ |

`Alert.alertVariants` and `Alert.AlertVariant` give the two looks to another element. `Toaster` is mounted once (the
shell mounts it); `toast` is svelte-sonner's, with `failure` added, and clears the toast before it _(UX audit, 2026-12-23)_. A toast's button leaves with it, and the focus goes back to where it was before _(UX audit, 2026-12-23)_. An alert's own step (Sign in, Reload) is an `outline` Button 12 px under its text _(UX audit, 2026-12-23)_. A toast takes pointer events even while a sheet or
dialog holds the page (whose content then takes none), so its Undo can be tapped over an open sheet; the page behind
stays out of reach. While it leaves, only its buttons take a tap: what lies under it and beside it can be tapped at once
_(UX audit, 2026-12-23)_. `--toast-link` flips between themes on purpose; do not substitute `--primary`. `Spinner` is a labelled status (`label`, "Loading" by default) for a wait that has no
button to carry `aria-busy`.

## 9. Sheet (bottom drawer)

`Sheet.Root`, `Sheet.Trigger`, `Sheet.Close`, `Sheet.Content` (`side`, `Sheet.SheetSide`: `bottom`, the design
system's sheet, or `right`, a full-height panel for a wide screen), `Sheet.Header`, `Sheet.Title`, `Sheet.Description`,
`Sheet.Footer`. Dialog semantics: focus trap, Escape, overlay click, focus return.

| Part    | Spec                                                                                                                                                                                                                                                                                                                |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Overlay | `--overlay`                                                                                                                                                                                                                                                                                                         |
| Panel   | `--card`, max width 480 centred, `max-height: 92dvh`, scroll inside, radius `20 20 0 0`, shadow sheet, padding `10 16 20` + `env(safe-area-inset-bottom)`                                                                                                                                                           |
| Handle  | 36 × 4, radius 2, `--border`, decorative (`aria-hidden`); dragging, if added, is an enhancement with a visible Close button as the equivalent                                                                                                                                                                       |
| Title   | `Sheet.Title` 18 / 600; a long name wraps anywhere, and the header never shrinks _(UX audit, 2026-12-23)_                                                                                                                                                                                                           |
| Close   | 44+ px icon button, name "Close", right, centred on the first 48 px of the header: level with a one-line title _(UX audit, 2026-12-23)_                                                                                                                                                                             |
| Footer  | `Sheet.Footer`, a `FormActions` row: Done/Save (56, primary) and Cancel (56, outline). Side by side while both labels fit, each at least 150 px; otherwise on two lines. In a sheet that shows something once, such as a new token, Copy is the filled button until it was used, then Done _(UX audit, 2026-12-23)_ |

Opening moves focus to the first field (or the title when no field). The trigger keeps its name. A failed save keeps
the sheet open with an Alert at the top of the content; `FormFrame` as a page shows the same Alert above its form _(UX audit, 2026-12-23)_.

### Sheet-first routing

Add/Edit links are real `<a href="/…/new" data-drawer="Title">`. SvelteKit: shallow routing (`preloadData(href)`
then `pushState(href, { … })`; render the loaded page component inside a `FormSheet` while `page.state` holds it;
Back or Close calls `history.back()`), with the plain route serving direct visits and no-JS. The inner page is rendered
in embed mode (no header, tabs, back link, title or subject line). The kit's parts for it are in `PATTERNS.md` P1:
`DrawerHost` with `drawerRoutes` in the shell, `FormSheet`, `FormFrame`, `FormCancel`, `savedAs`, `failedSave`,
`isEmbed` and `closeDrawer`. Focus (a11y): an open sheet moves focus inside it as a dialog does, to its first field, and
returns it to the link when it closes. An Edit link for one field of a settings row names that field with
`data-drawer-focus="<field name>"` (`FormSheet`'s `initialFocus`), so the sheet opens on it rather than on the form's
first field; a name no field has falls back to the dialog's own focus.

## 10. Navigation components

| Component              | Spec                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Tab bar (phone)        | `role="navigation"` "Primary", up to three `primary` entries then More, min-height 52, 22 px icon over a 12/600 label, gap 2, equal columns that grow to a name that would not fit, so none is broken or cut _(UX audit, 2026-12-24)_, the label at most 6.2 % of the window's width, which acts only on large text below 390 px _(UX audit, 2026-12-24)_, `--card` fill, top 1 px border, padding `6 6 10` + safe area; current = `--primary` text + `aria-current="page"`, its icon in a pill of 56 × 28, never wider than its tab, with `--accent` fill and a 1 px `--primary` border, others `--muted-foreground`; More is marked the same way, with `aria-current="true"`, while the current entry is in its sheet _(UX audit, 2026-12-23)_ |
| Side nav (≥ 768)       | outer width 225 (200 content + padding `20 12` + 1 px right border), `--card` fill, gap 4; brand line 16/700 on top; items min-height 44, radius 10, padding `0 10`, gap 10, icon 18 + 14/600 label; current item = `--accent` fill + 1 px `--primary` border + `aria-current="page"`, hover the fill alone _(UX audit, 2026-12-23)_; a hairline after the primary entries, then the More entries, Sign out last                                                                                                                                                                                                                                                                                                                                 |
| Header                 | 48 px row: the app name, or the tenant's own control (a subject switcher: secondary button with an initial circle 28, name 15/600 one line ellipsis, chevron), icon buttons 48, a role badge                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| Subject switcher sheet | rows 64 px: initial 36, name wraps, its facts muted, check + `aria-current="true"` on the current subject                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| More sheet             | list rows 56 px: icon 20, label, one-line note, which goes under the label where it does not fit beside it; the words wrap as a radio row's do _(kit 1.10.0)_; entries from the single nav model; the current one has the side nav's look; the second tap of a double tap on More taps no row _(UX audit, 2026-12-23)_                                                                                                                                                                                                                                                                                                                                                                                                                           |

`AppShell` draws all of these but the switcher. With `entries` (`NavEntry[]`: `href`, `label`, `icon`, `primary`,
`note`, `match`, `permission`, `group`) it is the design system's shell; `navModel(entries, pathname)` returns its tabs, More
list and side list, the current entry marked; without a `primary` entry the tab is Users, or else the first entry
_(kit 1.9.0)_. An entry is current at or under its `href`, or at or under one of its `match` patterns
(v1.4.2): paths whose lone `*` segment stands for exactly one path segment, the rest literal, for an entry whose page
lives elsewhere, such as a Charts tab (`href: '/charts'`) for `/subjects/<id>/charts` with
`match: ['/subjects/*/charts']`. A
pattern starts with `/`, has no empty segment and no `**`; `navModel` refuses any other. Where several entries match,
the one covering the longest part of the path is current, the earlier entry on a tie.
An entry's `group` (v1.8, DESIGN §3.1) names the group it stands under: `navGroups(items)` cuts a list of the model
into the runs the shell draws (`NavGroup`: `label`, `actions`, `items`), neighbours of one group together, the shell's
two actions last. In the side nav a group is a `role="group"` named by its line (12.5/600, `--muted-foreground`,
padding `10 10 4`), and the side list is then in the entries' own order, the hairline over the two actions only; in
the More sheet each run is a list, named by the same line (padding `10 12 4`). Without a `group` on any entry both are
as before.
An entry without an `icon` shows a dot of 6 px in the icon's box; `navIcons` holds the icons of the kit's own entries
and of Home (`home`, `account`, `tokens`, `users`, `roles`), and a tenant's own come from `@lucide/svelte`. The shell
does not read `permission`: the generated layouts leave out an entry whose permission the person does not hold before
they hand the list on _(UX audit, 2026-12-23)_. Its other props: `appName`, `homeHref`, `header` (the header row's left), `actions` (its right),
`drawer` (a `DrawerRoutes` for its `DrawerHost`), `theme`, `signOutAction` (where Sign out posts), `onSignOut`
(called in place of the post; Sign out is busy until what it returns has settled _(kit 1.11.0)_) and
`bare` (DESIGN §2: the side nav, the tab bar and the header row are not drawn, `main` keeps no room for a tab bar, and
the skip link, the toaster and the sheets stay; the page is not mounted again when it changes) _(UX audit, 2026-12-23)_. v1.1's
`user` and `nav` (a header with an account menu) still work without `entries`. It mounts `Toaster` and `ThemeSheet`.

`PageHeader` is a page's title line (DESIGN §3.3): `title` (the `h1`), `description` (under the title and the actions),
`actions` (a snippet beside the title), `back` (`{ href, label }`, the "‹ {label}" link above it) and `rule` (the
hairline of an account page). It gives 18 px to what follows; a screen adds no gap of its own.

`Page` is a page's content and holds the widths of DESIGN §2 and §2.1 _(UX audit, 2026-12-23)_. `Page.Root` is one
column below 1280 px, 720 px at most, or 448 with `width="form"` for a form or a settings page, and the 920 px block
from 1280 px. `Page.Main` stands in its left column, what the person came to do, and `Page.Aside`, after it, in the
right one, what supports it. Everything else in it spans both: the `PageHeader`, an alert, controls. Its blocks stand
18 px apart and take no width and no margin of their own.

With `width="fluid"` (v1.8) `Page.Root` is a workspace (DESIGN §2.2): the whole main area at every width, its blocks
still 18 px apart. `Page.Grid` inside it holds the panels: columns of 448 px or more, as many as fit, 24 px between
them and 18 px between rows, filled in source order. Each block in it is one `Card.Root`; one that needs the row takes
`col-span-full`. `Page.Main` and `Page.Aside` are not for a workspace.

`FormFrame` has the same block. From 1280 px a form in it keeps to the left column. One with optional fields puts
`Page.Columns` inside the form, under its alert and its summary: `Page.Main` with the primary fields, `Page.Aside` with
the optional ones, then `FormActions`, which stands last in the source and under the left column. In a sheet and below
1280 px that is one column. A form with a grid of its own keeps it.

## 11. Category chip and avatar

Not kit components: a tenant draws them from tokens when it has categories. Category chip: 38 × 38 by default (36 in
dense home lists, 40 on running cards in a history, 44 on running cards on home), radius 12, centred icon 18 (20 on
running cards), fill and text from the category's own hue tokens, which a tenant defines beside its palette and checks
for contrast like any pair. The chip is decorative: the row's text names the category. Avatar initial: 28-36 px
circle, `--accent` fill, `--primary-ink` 600 text, decorative.

## 12. Charts

Every chart, whoever draws it: a name and a text summary; a "Chart data" `Collapsible` holding a real table (the
accessible equivalent, and what there is without JavaScript); marks in a category's colour or a hue token of the
app's; reference bands and lines in `--border` and `--muted-foreground`; ticks 11 px; no tooltip required to read a
value, and a tooltip shows nothing the table lacks. Empty and single-point charts show a sentence instead of an empty
plot. Zoom is three 48 px icon buttons. The [measurement] chart (owner decision 2026-12-02) adds [age]-axis zoom with
those three controls and a shared tooltip whose values are all also in the Chart data table.

`Chart` _(owner decision, 2026-12-24: "Bring lightweight-charts 5 to Kit")_ is the kit's chart of values over time,
drawn on a canvas by TradingView's Lightweight Charts 5, which loads in the browser only. A chart that is not over
time (shares of a whole, a comparison of categories) is still the tenant's own SVG with `role="img"`, by the rules
above.

| Part        | Spec                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Data        | `panes` (`ChartPane[]`: `name`, `series`): the series of a pane share a value scale, and every pane shares the time scale and the crosshair. A `ChartSeries` is `candles` (`ChartCandle`: `time`, `open`, `high`, `low`, `close`) or `line`, `area` or `bars` (`ChartPoint`: `time`, `value`); `time` is seconds since the epoch, UTC. A point with no `value` is a gap: the line breaks, and no zero is made up. Times are drawn ascending, the last point of a time kept                                                                                                                                                                                                                                                                             |
| Colour      | a series names tokens, never colours: `color`, or `up` and `down` for candles (`--primary` and `--muted-foreground` unless told). The chart reads their values where it stands and reads them again when the theme changes. A rising candle is hollow and a falling one filled, so the shape says it and not the colour alone. Grid, scale borders and pane separators `--border`; ticks 11 px `--muted-foreground` in the body font                                                                                                                                                                                                                                                                                                                   |
| Sizes       | the first pane 260 px, each further pane 120 px, both larger with the reader's text _(kit 1.9.0)_; as wide as what holds it; every pane's value scale 64 px at least, so the plots line up                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| Name        | the plot is `role="img"`, named by `label` and described by `summary`, a sentence that stands under it for everyone; `source` under that says where the data comes from and when it was read (PATTERNS P11)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| Legend      | with more than one series: a list named "Series", each name once beside a 10 px mark in its token (decorative)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| Zoom        | three `ghost` icon buttons of 48 px, named and titled "Zoom in", "Zoom out" (a quarter of what shows, the newest bar kept in place) and "Show all"; dragging and pinching the plot work too, no view goes past the first or the last point _(kit 1.9.0)_, and nothing glides under `prefers-reduced-motion`                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| Readout     | one 12.5 px line over the plot with each series' name and value at the crosshair, a dash for a gap; it keeps its height when empty, so nothing moves                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| Lines       | `lines` (`ChartLine[]`: `label`, `value`, `pane`, `color`): dashed reference lines with their label on the scale, `--muted-foreground` unless told, each also listed ("Reference lines") with the Chart data                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| Markers     | `markers` (`ChartMarker[]`: `time`, `label`, `color`) _(kit 1.10.0)_: an event at a time, such as a trade. A solid line of 1 px through every pane, `--muted-foreground` unless told, with its number at the head of the line in the first pane: 11 px, growing with the reader's text, counted in order of time, so the number tells two markers apart and not the colour. A marker stands at the last point at or before its time, and one before the first point is not drawn. Every marker is listed with the Chart data ("Markers", an ordered list: its time, then its label), and the readout names those at the crosshair ("Marker 2" and its label)                                                                                           |
| Times       | in the kit's form (DESIGN §9), at the crosshair and in the table alike; `timeFormat` replaces it in both. They are in the reader's zone, or in the `zone` the chart is given, and a line under the source names it where it is not the reader's. Where every time is a midnight UTC the points are days ("22 Dec"), the same in every zone. A time of an earlier year keeps its clock ("22 Dec 2025, 09:37"), or all points of a day would read the same. A mark of the axis has room for 8 characters: "09:37", "22 Dec", "Jan", "2027". The library starts a day, a month and a year at midnight UTC only: where it is another day in the zone then, the mark says that day ("31 Dec"), and the zone's own midnight is a plain "00:00" _(kit 1.9.0)_ |
| Labels      | the library draws the axes, the crosshair's labels and the names of the reference lines on its canvas, so they are pictures of text: nobody can select them and no screen reader finds them, and the summary and the table say what they say. They are 11 px and grow with the reader's text size, 22 px at 200 % text. The first and the last mark of the time axis are whole; zoomed in, the library may cut one at the side of the plot _(kit 1.9.0)_                                                                                                                                                                                                                                                                                               |
| Chart data  | a `Collapsible` row, closed, over a `Table.Root` named "Chart data: {label}": a row per time, a column per series, four for candles ("{name} open", "high", "low", "close"); values through `format` (two decimals at most by default) or the series' own, right-aligned, tabular; a dash for a gap                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Empty       | with fewer than two points with a value: the sentence "There is not enough data to draw a chart yet." (`empty`) in place of the plot and its controls; the table stays while it has a row                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| Without JS  | the plot, the legend, the zoom buttons and the readout are not shown; the summary, the source and the Chart data table are                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| Attribution | under the source, "Charts by", a 44 px link "TradingView Lightweight Charts™" to tradingview.com, and "Copyright (c) 2025 TradingView, Inc." in the same paragraph. This credit is the text of the library's NOTICE file and a condition of its licence: an app must not hide it _(kit 1.9.0)_. The library's own mark is not drawn, as it is a small link inside the image                                                                                                                                                                                                                                                                                                                                                                            |

In a workspace (DESIGN §2.2) a chart stands in a card that takes the row.

A chart of the tenant's own is an SVG, and its labels are HTML text beside the drawing; only the drawing scales
_(kit 1.9.0)_. Text inside the SVG would shrink with it, below the floor on a phone where the chart is as wide as its
card, and 200 % text would not enlarge it. `Chart` sizes its canvas text itself, so this is not for it:

- `role="img"`, its `aria-label` and `aria-describedby` with the summary's id stand on the box around both.
- The box is a grid: a column for the value axis, `minmax(0, 1fr)` for the plot, a row for the time axis. The value
  labels are a column spread from half a line above the plot to half a line below it, so each stands at its line.
- The SVG in it has a `viewBox`, `preserveAspectRatio="none"`, `overflow: visible` and only lines, bands and marks, with
  `vector-effect="non-scaling-stroke"`. A mark with a shape of its own (a point, a square) is HTML at a percentage of
  the plot, or the drawing keeps its ratio.
- A label on the picture, such as a map's scale, is HTML over it, placed in percent, and hidden by a container query
  where the picture has no room for it.

## 13. Print (PDF export)

Not kit components. A4, 12 mm margins, a print font (the source uses Noto Sans), greyscale, fixed light, no theme,
11 pt body. Page breaks avoid splitting a table row. The export flow is `PATTERNS.md` P12.

## 14. Dialog and AlertDialog

`Dialog.Root`, `Dialog.Trigger`, `Dialog.Close`, `Dialog.Content` (with a 48 px Close button; `closeLabel`, "Close" by
default), `Dialog.Header`, `Dialog.Title`, `Dialog.Description`, `Dialog.Footer`: a centred dialog for what is not a
form page. Prefer a `Sheet` for forms. The button that opens or closes a dialog, an alert dialog or a sheet never sends
the form it stands in; one that the app draws itself keeps the `type` the app gives it _(kit 1.9.0)_.

`AlertDialog.Root`, `AlertDialog.Trigger`, `AlertDialog.Content`, `AlertDialog.Header`, `AlertDialog.Title`,
`AlertDialog.Description`, `AlertDialog.Footer`, `AlertDialog.Action` and `AlertDialog.Cancel` (each takes a Button
`variant` and `size`; Cancel is `outline`, and never sends the form it stands in): the confirm of an irreversible action
(`PATTERNS.md` P2), named by its title, the consequence sentence first, the action keeping the trigger's word. It opens
with the focus on `AlertDialog.Cancel`, or on its title in a window too short to show Cancel with it, and the second tap
of a double tap on what opened it answers nothing _(UX audit, 2026-12-23)_.

Both are one box _(UX audit, 2026-12-23)_: `--card` over `--overlay`, 384 px at most and 16 px from the window's edges,
padding 16, radius `--radius-card-section`, text 15 px, scrolling inside when it is taller than the window; titles and
descriptions wrap anywhere. Both footers are a `FormActions` row, as a sheet's is, and show the buttons in the order of
the source: the action first, then Cancel.

## 15. Table

`Table.Root` (`label` names the scrolling region, which takes focus so a keyboard can scroll it), `Table.Caption`,
`Table.Header`, `Table.Body`, `Table.Row`, `Table.Head`, `Table.Cell`. Rows have a hairline; a row's first cell may be
a `Table.Head` with `scope="row"`; names wrap anywhere. A table is for comparing records; a list of things to act on is
rows in a card (section 5).

## 16. Progress

`Progress`: a native `progress`, 8 px track, radius full, `--muted` track, `--primary` bar, no transition; `value`
`null` is indeterminate. Name it (`aria-label` or a label) and show its value in words in the row above. Another bar
colour, such as a domain colour of the app's, comes from a class of the app's that sets `--progress-indicator` to a
token (`.goal { --progress-indicator: var(--goal); }`, then `<Progress class="goal" …>`); never a raw colour, and
the bar keeps 3:1 against the track.

## 17. Screens

Each screen renders from its props and reports what the person did through callbacks; every form it renders is a real
`<form method="POST">` that also works without JS. Props and callbacks are in the kit-ui README.

| Screen               | Props type                | What it is                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| -------------------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `LoginScreen`        | `LoginScreenProps`        | Sign in, a page outside the shell: password form (52 px primary), single sign-on, or both                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `ErrorScreen`        | `ErrorScreenProps`        | The page of a failed request, outside the shell in the card of Sign in: the words for its status or for no connection (DESIGN §8.3), and one 52 px action: Go to the home page, or Try again, which loads the data again (`onRetry`). `entries`, with no connection only: the screens that work offline, 48 px rows with their icon and a chevron, named "Available offline". `notice` (`title`, `text`, `action`) gives the words in place of a status, for the offline pages (PATTERNS P15), which list `entries` too _(UX audit, 2026-12-23)_ |
| `AccountScreen`      | `AccountScreenProps`      | Account: who you are and Change password, left; `SsoSection` with `SsoOutcome`, right; then the app's own sections (`main`, `aside`) _(UX audit, 2026-12-23)_                                                                                                                                                                                                                                                                                                                                                                                    |
| `UsersScreen`        | `UsersScreenProps`        | Users, a row per user that opens to that user's actions, closed at first: the roles or "No roles", Single sign-on and a Disabled badge show on it _(UX audit, 2026-12-23)_. Add user and Reset password (links to form pages, or its own sheets), roles in a sheet, and for a single sign-on user Change single sign-on (a link to its form page) and Unlink with an `AlertDialog`; a refused change is said in the row of `refusedId`; without local accounts, `directoryNote` under the title (PATTERNS P14)                                   |
| `RolesScreen`        | `RolesScreenProps`        | Roles and their permissions, read-only: a row per role with the number of its permissions, open at first _(UX audit, 2026-12-23)_; where roles come from, right                                                                                                                                                                                                                                                                                                                                                                                  |
| `AccessTokensScreen` | `AccessTokensScreenProps` | Access tokens: a row per token with its scopes, when it expires and Revoke, which asks in an `AlertDialog`; Create token (a link to its form page, or its own form); no Create token where `canCreate` is false, and the empty state says why _(UX audit, 2026-12-23)_                                                                                                                                                                                                                                                                           |

`DevicesSection` (`DevicesSectionProps`) is the kit's section of signed-in devices (PATTERNS P14), which a tenant lists in
`lib/slots/account.ts` as `devicesSection`; a new tenant does _(UX audit, 2026-12-23)_.

`SsoSection` (`SsoSectionProps`) is AccountScreen's single sign-on section: Link single sign-on, which posts to
`ssoLinkAction` without JS. With `ssoAccountLinked`, which the API answers and no address does, it says "This account is
linked to single sign-on." and offers no link _(UX audit, 2026-12-23)_. `SsoOutcome` shows how linking went
(`ssoLinkError`). `ssoLinked` is deprecated on both.

## 18. Theme, palette and helpers

| Export                                                | What it is                                                                                                              |
| ----------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `THEMES`, `Theme`                                     | `light`, `dark`, `auto`, and their type                                                                                 |
| `THEME_COOKIE`                                        | `tenantkit_theme`                                                                                                       |
| `readTheme(cookieHeader)`, `parseTheme(value)`        | the theme a cookie header or a value names; anything else is `auto`                                                     |
| `setTheme(theme)`, `getTheme()`                       | in the browser: store the choice (cookie and `localStorage`) and apply it; read it back                                 |
| `themeCookie(theme, secure)`                          | the cookie string `setTheme` writes                                                                                     |
| `resolvedTheme()`                                     | in the browser: `light` or `dark`, what the page shows                                                                  |
| `THEME_RESOLVE_SCRIPT`                                | the inline script that sets `data-resolved` before first paint (DESIGN §7)                                              |
| `ThemeSheet`                                          | Change theme: a `RadioGroup` of Light, Dark and Auto in a sheet (`open` binds; `PATTERNS.md` P8)                        |
| `PALETTE_TOKENS`, `PaletteToken`, `FIXED_TOKENS`      | the tokens a tenant may override, and those it may not (`PALETTE.md`)                                                   |
| `CONTRAST_PAIRS`, `contrastRatio`, `Srgb`             | the pairs a palette keeps, and WCAG 2's ratio of two sRGB colours                                                       |
| `SENTENCES`                                           | the fixed sentences of DESIGN §8.2 and §8.4 and PATTERNS P7, by event, for the app's own screens                        |
| `when`, `dayHeading`, `dayLabel`, `clock`, `zoneLine` | a date or a time in the one form of every app (DESIGN §9, rule 9), from the instant (`DateLike`), now and the time zone |
| `readerZone()`                                        | the time zone of the browser, `current`, once the component is mounted; undefined before that and on the server         |
| `cn`                                                  | class-name merging for Tailwind                                                                                         |

## 19. SyncStatus

`SyncStatus` (`status`, `href`, `deferSignIn`, `onopen`): the outbox's state of a tenant with offline screens, in the
shell header (`DESIGN.md` §8.7). It is a link of 48 px, with an icon and one word, never colour alone: the ghost
`Button` while it says "Synced", else the outline one, whose border says that something waits, was not accepted or needs
a sign-in _(UX audit, 2026-12-23)_. `status` is the offline library's `status` store value, and `href` is the sync page
that opens `SyncSheet` (`PATTERNS.md` P15). With `onopen` (the layout's `sync.open`) a plain click opens the sheet over
the page, which keeps its place; the link stays for a new tab _(UX audit, 2026-12-23)_.

| Word                  | When                                                                        | Icon      |
| --------------------- | --------------------------------------------------------------------------- | --------- |
| "Sign in to sync"     | the outbox waits for a sign-in; the link goes to `/login`                   | log in    |
| "N not accepted"      | refused plus stuck, N of them                                               | alert     |
| "Offline · N waiting" | the device is offline and N wait                                            | no signal |
| "N waiting"           | N wait                                                                      | clock     |
| "N not sent"          | the app keeps N things on this device alone (`status.unsent`) _(kit 1.9.0)_ | alert     |
| "Synced"              | none of the above (offline with nothing waiting is Synced)                  | check     |

The rows are tried in this order. While the layout still counts what is on this device (`status.counting`), nothing
stands in place of "Synced" _(kit 1.10.0)_, and so while the device's storage has not said yet what waits, or
has no store for this person _(kit 1.11.0)_. N is a number of rows of the sync sheet, so a thing sent in several parts
is one _(UX audit, 2026-12-23)_. `deferSignIn` is a sentence: where a sign-in would navigate away from a screen in the
middle of something, the tenant passes it. With `onopen` the status is then a button "Sign in to sync" of the same size, which
opens the sheet with that sentence as its first line; no link leads to a sign-in until the tenant passes it no more
_(UX audit, 2026-12-23)_. Without `onopen` the status shows "Sign in to sync" with that sentence under it and no link.

## 20. Menu

_(Owner decision, 2026-12-24: "Add a Menu to the kit".)_ `Menu` is a short list of actions that opens from a button,
for a row of a table whose actions do not fit beside it, and for a set of choices over a list. A thing with one or two
actions shows them as buttons; a list of things to act on that has room keeps the opening row of section 5.

| Part                | Spec                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Menu.Root`         | holds one trigger and one content; `open` binds                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `Menu.Trigger`      | with `label` alone, a `ghost` icon button of 48 px with three dots, named and titled by the label, which names the thing too ("Actions for {thing}"); with content of its own, a button with that text (`variant`, `size`). `aria-haspopup="menu"`, `aria-expanded`                                                                                                                                                                                                                                                 |
| `Menu.Content`      | `role="menu"`, with the name of its trigger unless the app gives it an `aria-label`, on the `--popover` surface: 1 px border, radius 12, padding 4, `--shadow-menu`, 192 px wide at least and never wider than the window less 32 px, at the end of its trigger, 4 px from it; it scrolls inside itself where the window is low. In the source it stands in the page's `main`, so its rows are in a landmark, or in the `body` where it opens from a sheet or a dialog, which would cut it off. It does not animate |
| `Menu.Item`         | a row of 44 px, 14 px text, radius 10, padding `0 12`; the row under the pointer or the keys has the `--accent` fill. Choosing it calls `onSelect` and closes the menu. `destructive` gives it `--destructive` text; its words still say what it does                                                                                                                                                                                                                                                               |
| `Menu.CheckboxItem` | a choice that is on or off (`checked` binds): a check of 16 px before its words when on, `aria-checked`. Ticking it keeps the menu open, so several are set in one visit                                                                                                                                                                                                                                                                                                                                            |
| `Menu.Separator`    | a hairline between groups of rows                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |

Keys: Enter, Space or Arrow Down on the trigger opens it with the first row current; the arrows, Home and End move;
Enter or Space chooses; Escape closes. Closing gives focus back to the trigger; an action that removes its own row
puts focus on the page's main region. A destructive action still asks in an `AlertDialog` (DESIGN 4.5): the menu
closes first, and the question stands alone over the page. An action that opens a form calls
`openDrawer(href, title, { from })` in its `onSelect`: the page opens in a sheet as its `data-drawer` link would, and
`from`, the menu's trigger, gets the focus back when the sheet closes, since the row of the menu is gone by then. Without JavaScript a menu does not open, so on a page
that works without it every action is also reachable from the thing's own page.
