# commsgun: UX/UI audit

commsgun shows the right facts in the wrong order. The operator wants to know whether mail goes out and why a message failed. On a phone the controls come first, a paused provider is in the fourth block, and the reason for a failure is at the end of the message page.

What matters most:

- The overview refreshes itself, and one lost connection turns it into "500 Internal Error" until someone reloads it (CG-39).
- The page does not say which range or filters it shows. Ranges of several days have no dates, and west of UTC the 30 day chart is a day off (CG-01, CG-02, CG-48).
- The controls, a paused provider and the reason for a failure need one new order (CG-03, CG-05, CG-06).
- The list is a narrow column of tall cards at every width, and the way back to it drops the filters (CG-04, CG-08).
- From the kit: on a phone the user actions are off screen, and a refused Disable is not seen (CG-31, CG-41).

Keep: every number is also text, the outcome colours in both themes, the pages without JavaScript, filters in the address, failed sections that leave the others working, the held message page, and the probe form's checks.

Not covered: a message page in the state sending. A daily limit, a missing sender, a failed or unreachable API on sending, single failed sections and four of the toasts were made in the browser, as their titles say. The toast after changing single sign-on, its other refusals, and a channel switched off for the probe were only read in the code. The new layouts were tried in the browser, not built. Real devices, Safari, screen readers and 200 % text were not tried. All data is synthetic.

**Progress.** All 75 findings are fixed: the first round on kit 1.5.3, the second with the upgrade to kit 1.7.0, and CG-71, a line that says what a role allows, with kit 1.9.0. Each finding says what was built, and where that differs from its text.

The pictures under "after" show 65 of the 95 screens at 390 and 1280 px, in light and dark. With kit 1.9.0 the 28 screens that look different were taken again; the others are of kit 1.7.0. The other 30 are mostly single error messages; they were checked by the tests or by hand, and have no new picture. Behind the open probe sheet the overview shows zeros in some pictures, because the test data were older than the last hour.

## Tracker

| Severity | open | fixed | kit | deferred | rejected | total |
|---|---|---|---|---|---|---|
| critical | 0 | 3 | 0 | 0 | 0 | 3 |
| major | 0 | 21 | 0 | 0 | 0 | 21 |
| minor | 0 | 45 | 0 | 0 | 0 | 45 |
| polish | 0 | 6 | 0 | 0 | 0 | 6 |

## Consolidated: one cause, several screens

| Finding | Owner | Screens | Same cause as |
|---|---|---|---|
| [CG-01](README.md#cg-01) The page does not say which range or filters it shows | tenant | 5 | - |
| [CG-02](README.md#cg-02) Ranges of several days show clock times without a date | tenant | 4 | - |
| [CG-03](README.md#cg-03) The controls push the numbers off the first screen of a phone | tenant | 24 | - |
| [CG-04](README.md#cg-04) The message list is a narrow column of tall cards at every width | tenant | 5 | - |
| [CG-05](README.md#cg-05) The reason a message failed is the last thing on its page | tenant | 7 | - |
| [CG-07](README.md#cg-07) The chart has no scale and does not say how long a bar is | tenant | 11 | - |
| [CG-08](README.md#cg-08) The way back from a message drops the filters | tenant | 13 | - |
| [CG-09](README.md#cg-09) The page title and actions are not on the content's grid from 1280 px | tenant | 38 | KIT-06 |
| [CG-10](README.md#cg-10) The app's own navigation entries have no icon | tenant | 58 | KIT-05 |
| [CG-11](README.md#cg-11) Two different numbers are called Failed | tenant | 4 | - |
| [CG-12](README.md#cg-12) Queued ignores the range and does not say so | tenant | 11 | - |
| [CG-13](README.md#cg-13) Numbers lead nowhere | tenant | 11 | - |
| [CG-15](README.md#cg-15) A failed message looks like a delivered one in the list | tenant | 5 | - |
| [CG-16](README.md#cg-16) Code names are shown as text | tenant | 26 | - |
| [CG-17](README.md#cg-17) The time zone is repeated on every time | tenant | 15 | - |
| [CG-18](README.md#cg-18) The message page shows its times twice | tenant | 10 | - |
| [CG-22](README.md#cg-22) Refresh repeats what the page does, and nothing says how fresh it is | tenant | 14 | KIT-23 |
| [CG-23](README.md#cg-23) Send probe has two entries that behave differently, and is the primary action | tenant | 17 | - |
| [CG-24](README.md#cg-24) A person with no role meets two wordings and controls that cannot work | tenant | 4 | - |
| [CG-26](README.md#cg-26) The first tile breaks its label in two at 768 px | tenant | 11 | - |
| [CG-28](README.md#cg-28) Failed sections name the API and not what is missing | tenant | 7 | - |
| [CG-29](README.md#cg-29) The app's own pages leave its name out of the document title | tenant | 40 | - |
| [CG-31](README.md#cg-31) On a phone the actions of a user are off screen, and scrolling to them hides whose they are | kit | 8 | KIT-01 |
| [CG-32](README.md#cg-32) Three bare pages stand in for the error pages | kit | 4 | KIT-03 |
| [CG-33](README.md#cg-33) The current page is not marked in the navigation | kit | 58 | KIT-04 |
| [CG-34](README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes | kit | 58 | KIT-05 |
| [CG-35](README.md#cg-35) Kit pages do not follow the two-column decision or the 720 px cap | kit | 19 | KIT-06 |
| [CG-36](README.md#cg-36) The submit label of Change single sign-on overflows its button | kit | 2 | KIT-07 |
| [CG-38](README.md#cg-38) Add user checks one field at a time | kit | 1 | KIT-22 |
| [CG-40](README.md#cg-40) A probe that was not sent is a line of red text with words of its own | tenant | 7 | - |
| [CG-41](README.md#cg-41) A refused Disable is silent when the list is scrolled | kit | 2 | KIT-33 |
| [CG-42](README.md#cg-42) A refusal that belongs to a field is shown at the top of the form | kit | 2 | KIT-35 |
| [CG-43](README.md#cg-43) Change password does not say the rule, and its refusal does not say which password is wrong | kit | 6 | KIT-36 |
| [CG-44](README.md#cg-44) Fixed sentences are not used, and one event has several | kit | 7 | KIT-11 |
| [CG-45](README.md#cg-45) A failed save on a page is told in a toast that leaves | kit | 1 | KIT-38 |
| [CG-46](README.md#cg-46) Account offers to link single sign-on to someone who is linked | kit | 1 | KIT-41 |
| [CG-47](README.md#cg-47) Toasts end with and without a full stop, and differ in height | kit | 5 | KIT-40 |
| [CG-49](README.md#cg-49) The two breakdowns do not say what they count | tenant | 11 | - |
| [CG-50](README.md#cg-50) The probe sheet says twice that an SMS will be held | tenant | 3 | - |
| [CG-51](README.md#cg-51) Actions change their name between the button and the form | kit | 9 | KIT-12 |
| [CG-52](README.md#cg-52) The sheet title and the Close button are not on one line | kit | 27 | KIT-13 |
| [CG-53](README.md#cg-53) A blank 48 px row sits above every title from 768 px up | kit | 57 | KIT-14 |
| [CG-54](README.md#cg-54) Page titles sit at different heights | kit | 22 | KIT-15 |
| [CG-55](README.md#cg-55) The space under the page header is twice the rhythm | kit | 15 | KIT-16 |
| [CG-56](README.md#cg-56) A user with no role shows an empty cell | kit | 8 | KIT-17 |
| [CG-57](README.md#cg-57) Roles nests cards inside a table, and the names do not line up | kit | 1 | KIT-19 |
| [CG-58](README.md#cg-58) Two styles of label for one kind of group | kit | 16 | KIT-20 |
| [CG-59](README.md#cg-59) Reset password lays its buttons out unlike other sheets | kit | 2 | KIT-21 |
| [CG-60](README.md#cg-60) A tenant's own secondary pages come after user administration | kit | 58 | KIT-25 |
| [CG-61](README.md#cg-61) The phone tabs mark the current page by colour alone | kit | 57 | KIT-31 |
| [CG-62](README.md#cg-62) Several outcomes are not told, or not like the rest | kit | 2 | KIT-34 |
| [CG-63](README.md#cg-63) One thing has several names | kit | 6 | KIT-37 |
| [CG-64](README.md#cg-64) At 200 % text a long name pushes a dialog out of its own box | kit | 2 | KIT-42 |
| [CG-65](README.md#cg-65) A field says its rule twice when it is broken | kit | 2 | KIT-43 |
| [CG-66](README.md#cg-66) Buttons change sides between dialogs and sheets | kit | 1 | KIT-45 |
| [CG-67](README.md#cg-67) Words from the code on people's screens | kit | 3 | KIT-46 |
| [CG-68](README.md#cg-68) Blank fields are refused by the browser's bubble, not by the page | kit | 2 | KIT-48 |
| [CG-69](README.md#cg-69) Sign in clears the password when the connection was the problem | kit | 3 | KIT-49 |
| [CG-70](README.md#cg-70) Refused forms have no summary | kit | 4 | KIT-50 |
| [CG-71](README.md#cg-71) Nothing says what a role allows where it is given | kit | 10 | KIT-32 |
| [CG-72](README.md#cg-72) A second tap on Create user sends the form again | kit | 3 | KIT-61 |
| [CG-73](README.md#cg-73) From 768 px a toast is centred on the window, not on the page | kit | 5 | KIT-62 |
| [CG-74](README.md#cg-74) Account does not show where the person is signed in | kit | 1 | KIT-63 |
| [CG-75](README.md#cg-75) On a phone in landscape a failed Add user is told out of sight | kit | 1 | KIT-64 |
| [CG-76](README.md#cg-76) After the session has ended, a user who was not added is announced as added | kit | 1 | KIT-66 |
| [CG-77](README.md#cg-77) A save whose answer was lost is told as not saved | kit | 1 | KIT-67 |

## Critical

### CG-31

**On a phone the actions of a user are off screen, and scrolling to them hides whose they are** · usability · kit · **fixed**

- **Seen:** At 390 px the Users table shows 358 of its 541 px. Roles, Reset password, Change single sign-on, Unlink and Disable start between 359 and 479 px, past the right edge. Rows are 169 to 273 px tall and look empty. At 768 px the column is cut by 30 px.
- **Why it matters:** An administrator with a phone sees a list with nothing to do in it. Disabling an account is the urgent job of this page.
- **Fix:** Rows in one card (COMPONENTS 15 already asks for it), one native disclosure per user, so it works without JavaScript. Closed: username 15/600, a muted line with the roles and "Single sign-on" where it applies, a Disabled badge only when disabled. Open: Roles, Reset password, Change single sign-on, Unlink single sign-on and Disable or Enable as a wrapping row of 48 px sm buttons under the name. The same at every width: one more click on a desktop, in exchange for a list that can be read. Roles, passwords and Unlink keep their sheets and dialog, and focus returns to the button in the open row; Disable keeps its toast with Undo. Collapsible gets a row form without border, radius or fill of its own, with a hairline between rows (adds to COMPONENTS 5), so that no card stands in a card.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte
- **Same cause as:** KIT-01
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Users](screens/admin-users/README.md), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md), [Toast: after Undo](screens/admin-users-toast-undone/README.md), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md)

### CG-41

**A refused Disable is silent when the list is scrolled** · state · kit · **fixed**

- **Seen:** Disable on morgan, the only administrator, puts "That change would leave no one able to manage users" in an alert above the list. The button is at 397 px and the alert at -445 px on a phone, 318 and -524 px at 768 px. There is no toast and the row does not change. The same holds when the app cannot be reached.
- **Why it matters:** An administrator who has to lock someone out can walk away believing it is done.
- **Fix:** With KIT-01 the action is in the open row, so the refusal is an alert in that row, above the buttons, and the row is scrolled into view if it is not. Without JavaScript the page returns with that row open.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte:336
- **Same cause as:** KIT-33
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (phone-390-light, phone-390-dark, tablet-768-light), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (phone-390-light, phone-390-dark, tablet-768-light)

### CG-76

**After the session has ended, a user who was not added is announced as added** · state · kit · **fixed**

- **Seen:** Tried by dropping the cookie while Add user was open: Create user leads to Sign in, and after signing in Users says "User added". No user was stored. The picture is the same toast after a real save; nothing tells the two apart.
- **Why it matters:** The person has it in writing that the account exists.
- **Fix:** A redirect to the path /login, or an error 401, means that nothing was saved. The sheet and every value stay, and the alert says "You've been signed out, so this wasn't saved. Sign in, then save again." with a link Sign in that opens in a new tab. The next Save first asks who is signed in now: a small generated route, GET /api/session, answers with the username (the hooks already answer 401 under /api/ without a session). Nobody: the same alert. The same person: the save goes on. Somebody else: nothing is sent, and the alert says "Someone else is signed in on this device." with Reload, the words that the offline screens have; if the question itself gets no answer, nothing was sent, and the sentence for no connection or a failing server applies; without this check the fix would send one person's entry into another person's account. The package exports saveFailure(result, online): it returns the title, the sentence and whether to offer Sign in, and nothing for a save or a refusal. savedAs, Undo, FormFrame as a page (KIT-38), the helper in the add-screen skill, and the page actions use it, each where it shows its other failures; a failed Undo offers Sign in instead of Try again. happybabytracker and glpbuddy use it in their own helpers in place of their copies of the sentences. DESIGN 8.2 gets the row. Tests: drop the cookie, save, find the sheet open and no toast; sign in as somebody else, save, find nothing sent. Not known: whether a new tab shares the cookie with an installed app on an iPhone. The sentence stays true if it does not; it needs a try on a device. In commsgun: Send probe has a submit of its own and not savedAs. After the session has ended it goes to Sign in, and the typed address is lost. It asks saveFailure too, stays open and says "You've been signed out, so this wasn't sent. Sign in, then send again."
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts:176 (failedSave takes only a string), 192, 263 to 276; go/scaffold/templates/ui/kit/ui/src/routes/(app)/admin/users/+page.svelte.tmpl (send), account/tokens/+page.svelte.tmpl (revoke), account/+page.svelte.tmpl (changePassword); go/scaffold/templates/base/kit/.agents/skills/add-screen/SKILL.md.tmpl:221; ui/design-system/DESIGN.md 8.2; new: go/scaffold/templates/ui/kit/ui/src/routes/api/session/+server.ts.tmpl
- **Same cause as:** KIT-66
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md)

## Major

### CG-01

**The page does not say which range or filters it shows** · state · this repository · **fixed**

- **Seen:** With a custom range of 5 to 6 January applied, no range chip is current, the Custom range row carries no value and no date of the range is on the page: 0 elements with aria-current, on Overview and on Messages. Active filters are only a count ("Filters · 3").
- **Why it matters:** An operator who comes back to the tab, or opens a shared link, reads zeros without knowing that they belong to January or to one app. PATTERNS P4: the list below the chips always says what it shows.
- **Fix:** The line under the title names the range on both pages: "Last hour" or "5 Jan, 01:00 to 6 Jan, 01:00", and on Messages "Created in the last hour", because the list goes by creation time. Each active filter is a 44 px chip link that removes it ("trackstand ×"), with Clear for all of them at the end, in the row that CG-03 gives them. A chip is never wider than its row; a long address wraps in it. On Messages the state is not one of them and is not counted in "Filters · 2": it has a row of its own (CG-14), and Clear leaves it alone. Custom range has the pressed look of a chip while it is the range in use, with the check in the place of its chevron: at 360 px both do not fit in half a row.
- **Code:** ui/src/lib/components/FilterForm.svelte (triggers); ui/src/lib/components/RangeChips.svelte; the two pages (PageHeader)
- **Resolution:** Built as written.
- **Screens:** [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Messages, nothing matches](screens/messages-empty/README.md), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md), [Messages, Filters open](screens/messages-filters/README.md)

### CG-02

**Ranges of several days show clock times without a date** · content · this repository · **fixed**

- **Seen:** The axis of the 7 day chart reads "10:00, 21:00, 09:00", and 3 days reads the same. In Chart data, 83 of the 107 rows of the 7 day range repeat a time that is already in the table, 50 of 54 at 14 days and 20 of 44 at 3 days. The 24 hour range crosses midnight and says neither day. Only 30 days shows dates.
- **Why it matters:** A peak cannot be placed on a day, neither in the chart nor in the table that should explain it.
- **Fix:** bucketLabel takes the length of the range. Over 24 hours the ticks read "17 Dec, 10:00". At 24 hours the first and last tick have the date. The table groups its rows under day headings. The date format is that of CG-17.
- **Code:** ui/src/lib/time.ts (bucketLabel); ui/src/lib/components/OutcomeChart.svelte
- **Resolution:** Built as written. Since kit v1.9.0 the last two days are "Yesterday 10:00" and "Today 09:00" (owner, 2026-12-24).
- **Screens:** [Overview, 7 days](screens/overview-7d/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md)

### CG-03

**The controls push the numbers off the first screen of a phone** · hierarchy · this repository · **fixed**

- **Seen:** At 390 by 844 px the title, the two buttons, nine chips on two rows, Filters and Custom range fill the page down to 434 px. The first number is at 452 px and the chart card starts at 646 px, with the tab bar at 776 px. On Messages the first row starts at 365 px.
- **Why it matters:** The page is opened to see whether mail goes out. Half of the first screen is settings that are rarely changed. The product's own sketch (spec 7.3) has one row of ranges that scrolls sideways, with Filters and Custom range side by side.
- **Fix:** One layout for the top of Overview and Messages. This table is the rule for CG-01, CG-06, CG-14, CG-22 and CG-23 too, and its order is the order of the source and of the Tab key at every width: nothing is moved with CSS.

  | From the top | Phone | 768 to 1279 px | From 1280 px, across the 920 px block |
  |---|---|---|---|
  | Title | the page's name; on Overview also Refresh (icon, 48 px) and Send probe (outline, 48 px) beside it; the line of CG-01 and CG-22 under it, full width | the same | the same |
  | Alert, Overview only, when mail is stopped (CG-06) | full width | the same | the same |
  | Ranges, 44 px | one row that scrolls sideways | wraps (two rows at 768 px) | one row, shared with the next line |
  | Filters, then Custom range, 48 px | two halves of one row | two halves of one row | right of the ranges |
  | State, Messages only, 44 px (CG-14) | one row that scrolls sideways | wraps (two rows at 768 px) | one row |
  | Active filters, only when set, 44 px (CG-01) | one row that scrolls sideways | wraps | wraps |
  | Filters or Custom range opened without JavaScript | a full row of its own | the same, its form at most 448 px wide | the same |

  A scrolling row runs to both edges of the screen, so that a cut chip shows that there is more, and starts with the current chip in view. Without JavaScript it starts at its first chip, and the line under the title still names the range. COMPONENTS 4 has chips wrap, and spec 7.3 gives the sideways row to the ranges only, so the rows of states and of active filters are a deviation on a phone, to be named in the pull request: wrapped, the nine states take 148 px at 390 px, and scrolled 44. With JavaScript, Filters and Custom range open their form in the kit's Sheet each with a description of its own ("Choose filters, then press Apply." and "Choose a start and an end, then press Show range."). FormSheet does not fit: it tells a screen reader "Fill in the form, then save." Without JavaScript they stay `details`; an open one takes a full row.

  Tried in the browser at 360, 390, 768 and 1280 px, and without JavaScript, with a form open, at the last three. At 390 px the first number is at 268 px and the chart at 463 px, or at 401 and 614 px with an alert and active filters. On Messages the first row is at 321 px (365 px today), with one state chosen too, and at 373 px with another filter on. At 768 px the first number moves from 388 to 320 px and at 1280 px to 216 px, where ranges, Filters and Custom range take 821 px of the 920, with a count and a custom range in use.
- **Code:** ui/src/lib/components/RangeChips.svelte; ui/src/lib/components/FilterForm.svelte; ui/src/routes/(app)/+page.svelte; ui/src/routes/(app)/messages/+page.svelte
- **Resolution:** Built. On a phone the row of states and the row of active filters scroll sideways, a deviation from COMPONENTS 4 that the fix names. What was typed or chosen in an open form before the script ran goes on in its sheet.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, 24 hours](screens/overview-24h/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, 7 days](screens/overview-7d/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, 30 days](screens/overview-30d/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, a range with no messages](screens/overview-empty/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, Filters open](screens/overview-filters/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, email provider paused](screens/overview-paused/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview without JavaScript](screens/overview-nojs/README.md) (phone-390-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (phone-390-light, phone-390-dark), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (phone-390-light, phone-390-dark), [Messages, last hour (the default)](screens/messages/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, Filters open](screens/messages-filters/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (phone-390-light, phone-390-dark), [Messages, nothing matches](screens/messages-empty/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (phone-390-light, phone-390-dark), [Messages, the API refuses the request](screens/messages-error/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (phone-390-light, phone-390-dark), [Messages, a person with no role](screens/messages-no-role/README.md) (phone-390-light, phone-390-dark, phone-360-light)

### CG-04

**The message list is a narrow column of tall cards at every width** · layout · this repository · **fixed**

- **Seen:** At 1280 px the list is a 448 px column beside 448 px that is empty below the controls. The 50 rows are 6037 px tall there and 4868 px at 1024 px: the wider screen shows less. "Trackstand <rides@notify.homelab.example> · 1 attempt" wraps on most rows and leaves "attempt" alone on a line. Rows are 96 to 160 px tall.
- **Why it matters:** An operator compares messages: same app, same error, same minute. Nothing lines up, so each row has to be read. Spec 7.3 asks for cards on a phone and a table from tablet width up.
- **Fix:** From 768 px a Table with three columns: Time, State, and Recipient with the app and the error under it. From 1280 px six columns over the full 920 px block: Time, State, Recipient, App, Attempts, Error. The recipient is the link and wraps anywhere; it also shows whether the message is an email or an SMS. DESIGN 2.1 gives lists two columns and leaves the map to the tenant ("A tenant keeps its own map for its pages"); CG-09 has the map, and in it this table takes the whole block. A day heading (CG-17) is a row across all columns, 41 px, with a --muted fill and 13.5/600 text, a `th` with scope="rowgroup" for the rows of its day. On a phone the card stays, with the app and the error on its last line; sender and attempts are on the message page. Tried in the browser with the longest address of the data (74 characters): no sideways scroll at 768, 1024 or 1280 px, and 50 rows with their one day heading are 3613, 3424 and 2731 px tall. Tried too with 43 failed messages of 23 days: 3954, 3702 and 3492 px, against 5126, 4256 and 5273 today.
- **Code:** ui/src/lib/components/MessageList.svelte; ui/src/routes/(app)/messages/+page.svelte
- **Resolution:** Built. A row of the three-column table is 81 px high. From 1280 px the error has a column of at least 112 px, so it takes two lines at most, and at every width a long address breaks before its domain.
- **Screens:** [Messages, last hour (the default)](screens/messages/README.md), [Messages, 30 days, first page](screens/messages-30d/README.md), [Messages, 30 days, an older page](screens/messages-older/README.md), [Messages, Filters open](screens/messages-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (tablet-768-light, desktop-1280-light)

### CG-05

**The reason a message failed is the last thing on its page** · hierarchy · this repository · **fixed**

- **Seen:** On a phone a failed message opens with its state, two ids and eight more fields. After eight attempts the last error is 2244 px down; for a refused address it is 1492 px down. The field "Error type" says provider_rejected, 736 px down. A message that failed five times and will be tried again says only "queued" at the top. A bounced or complained message gives no reason anywhere: its one attempt reads "accepted · HTTP 200", which looks like a success. So does a message that the provider took and refused later: it is failed, with the error type provider_rejected and an accepted attempt.
- **Why it matters:** This page is opened to learn why. The held message shows the right pattern: its reason is an alert above the details.
- **Fix:** Under the title: the state, the channel and the recipient in 17/600, which wraps. Then one alert for each state that needs one, with times and words as in CG-16 and CG-17:

  | State | Alert |
  |---|---|
  | Failed | "Failed after 8 attempts. Provider unavailable (HTTP 503)." and the provider's text |
  | Failed, last attempt accepted | "Failed at 10:07. The provider accepted this message and later refused it. commsgun was given no reason: look it up at the provider with the id below." |
  | Queued, after a failed attempt | "Attempt 5 failed. Next try at 15:37." and the last error; without the second sentence when that time has passed, as it can while the provider is paused |
  | Bounced | "Bounced at 09:37. The provider accepted this message and could not deliver it. commsgun was given no reason: look it up at the provider with the id below." |
  | Complained | "The recipient marked this message as spam at 09:31." |
  | Expired | "Not sent in time. It expired at 08:37 after 2 attempts." and the last error, if there is one |
  | Held | as today |
  | Queued with no attempt, sending, sent, delivered | none |

  Then Attempts, newest first, Timeline, and the details with the ids last. At 1280 px Attempts is the left column, and Timeline and the details the right (CG-09). The h1 stays "Message", since a long address would take four lines of it, and the document title is "Message · commsgun", with no address in it. Everything here is in the answer of GetMessage. It does not carry the maximum number of attempts, so the alert does not say "of 8".
- **Code:** ui/src/routes/(app)/messages/[id]/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Message, failed after eight attempts](screens/message-failed/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md)

### CG-06

**A paused provider is announced in the fourth block of the page** · hierarchy · this repository · **fixed**

- **Seen:** With the monthly quota reached and sending stopped, the first screen of a phone looks as it always does. "Monthly quota reached · resumes 10:24 GMT+1" is one bold line in the Provider usage card, which starts 1142 px down. On a desktop it is a line of the same size as "412 / 1000 today". For this reason the word "resumes" is wrong too: after a monthly quota commsgun waits six hours and tries again, and when the quota is still used up it waits another six.
- **Why it matters:** While a provider is paused no message leaves. A daily limit ends by itself at midnight UTC. A monthly quota can last for days, and a refused API key lasts until someone acts, while the page promises a time.
- **Fix:** An alert on Overview, at the place that CG-03 gives it, for four of the pause reasons. Only a daily limit "resumes": "Email is paused: daily quota reached. Sending resumes 24 Dec, 01:00." for daily_quota, and "daily limit reached" for window_day. For monthly_quota: "Email is paused: monthly quota reached. commsgun tries again at 10:24." For auth: "Email is paused: the provider refused the API key. Check the key." No alert for a minute or rate limit, which would come and go with every refresh, nor for a channel without a provider, which is a setting and not an event. The line in the Provider usage card stays and follows the same rule: "resumes" for daily_quota and window_day, "tries again" for every other reason.
- **Code:** ui/src/routes/(app)/+page.svelte; ui/src/lib/components/ProviderUsage.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, email provider paused](screens/overview-paused/README.md)

### CG-07

**The chart has no scale and does not say how long a bar is** · usability · this repository · **fixed**

- **Seen:** Bars are stretched to the tallest one and no value is printed. In the last hour, one failed message draws a red bar a third of the height of the plot, as large as a serious failure would look in a busy hour. Neither the chart nor its table says that a bar is one minute, 15 minutes or a day.
- **Why it matters:** The height of a bar means something different in every range, so the chart alarms or reassures without cause.
- **Fix:** Print the peak as a tick on a hairline at the top of the plot ("3") and 0 at the base, 11 px, the size COMPONENTS 12 has for ticks. Put the length of a bar and the zone in the card's description: "Messages per minute, Central European Time", or "Messages per day, days in UTC" (CG-48). This replaces the separate "Times in" line.
- **Code:** ui/src/lib/components/OutcomeChart.svelte (peak)
- **Resolution:** Built, with ticks of 12 px and not 11: no text is smaller than 12 px.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md)

### CG-08

**The way back from a message drops the filters** · usability · this repository · **fixed**

- **Seen:** From /messages?range=30d&state=failed&app=trackstand, a message's "‹ Messages" link goes to /messages: the last hour, no filter, first page. From the second page it goes to the first. "Back to messages" on an unknown message does the same.
- **Why it matters:** Going through failed messages one by one is the main use of this list. Each return starts the search again. Only the browser's own Back keeps the list.
- **Fix:** The row link carries the list's query in one parameter, `list`, and the back link reads it, so it works without JavaScript. Only range, from, to, channel, app, state, error_type, sender, recipient and cursor are taken from it, and the target is always /messages. The value can hold an address, so it is never logged: logFailure writes only the method and the status, and the edge plan requires the access log to leave out the query and the Referer.
- **Code:** ui/src/routes/(app)/messages/[id]/+page.svelte (back), +error.svelte; ui/src/lib/components/MessageList.svelte (href)
- **Resolution:** Built as written.
- **Screens:** [Message, delivered](screens/message-delivered/README.md), [Message, sent and not confirmed yet](screens/message-sent/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, SMS held with no provider](screens/message-held/README.md), [Message, failed after eight attempts](screens/message-failed/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md), [Message, unknown id](screens/message-not-found/README.md), [Message, a person with no role](screens/message-no-role/README.md)

### CG-09

**The page title and actions are not on the content's grid from 1280 px** · layout · this repository · **fixed**

- **Seen:** At 1280 px the title starts at 241 px and the content at 293 px. At 1920 px it is 241 against 613 px: the title is 372 px left of the page it names, and Refresh and Send probe end 371 px right of it. The Send probe page puts its title on the grid. The refusal for a person with no role and the unknown message sit at the left edge with their title, off the grid that the other pages use.
- **Why it matters:** The title and the buttons read as part of the window, not of the page, and the eye crosses the screen to reach them. DESIGN 2.1: the content is a 920 px block, centred.
- **Fix:** Use the kit's Page component (KIT-06) for Overview, Messages and Message and their refusals, and drop the grid class that is copied in the three pages. A child of Page that is neither Page.Main nor Page.Aside spans the block; the title row does too. The map, to be written into spec 7.3:

  | Page | Across the block | Left (Page.Main) | Right (Page.Aside) |
  |---|---|---|---|
  | Overview | alert, controls | tiles, Outcomes, View messages | Provider usage, Errors by type, Messages by app |
  | Messages | controls, the table, Newest and Older | none | none |
  | Message | state and recipient, alert | Attempts | Timeline, details |

  A refusal or an error in place of the content spans the block.
- **Code:** ui/src/routes/(app)/+page.svelte; ui/src/routes/(app)/messages/+page.svelte; ui/src/routes/(app)/messages/[id]/+page.svelte, +error.svelte
- **Same cause as:** KIT-06
- **Resolution:** Built. The pages stand on the kit’s Page; the grid class that three pages had copied is gone.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 24 hours](screens/overview-24h/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 7 days](screens/overview-7d/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 30 days](screens/overview-30d/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, a range with no messages](screens/overview-empty/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Filters open](screens/overview-filters/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, email provider paused](screens/overview-paused/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview without JavaScript](screens/overview-nojs/README.md) (desktop-1280-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (desktop-1280-light), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (desktop-1280-light), [Overview, a person with no role](screens/overview-no-role/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, last hour (the default)](screens/messages/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, Filters open](screens/messages-filters/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (desktop-1280-light), [Messages, nothing matches](screens/messages-empty/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (desktop-1280-light), [Messages, the API refuses the request](screens/messages-error/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (desktop-1280-light), [Messages, a person with no role](screens/messages-no-role/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, delivered](screens/message-delivered/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, sent and not confirmed yet](screens/message-sent/README.md) (desktop-1280-light), [Message, waiting for its sixth attempt](screens/message-retrying/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, SMS held with no provider](screens/message-held/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after eight attempts](screens/message-failed/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) (desktop-1280-light), [Message, refused by the provider](screens/message-refused/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, bounced](screens/message-bounced/README.md) (desktop-1280-light), [Message, marked as spam by the recipient](screens/message-complained/README.md) (desktop-1280-light), [Message, expired after two attempts](screens/message-expired/README.md) (desktop-1280-light), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) (desktop-1280-light), [Message, unknown id](screens/message-not-found/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, a person with no role](screens/message-no-role/README.md) (desktop-1280-light)

### CG-10

**The app's own navigation entries have no icon** · consistency · this repository · **fixed**

- **Seen:** On a phone the tab bar shows an icon over More and blank space over Overview and Messages. In the side navigation Overview, Messages and Send probe are indented past an empty 18 px box.
- **Why it matters:** It is on every screen and looks like icons that failed to load. COMPONENTS 10: a tab is a 22 px icon over its label.
- **Fix:** Give Overview and Messages an icon in nav.ts (gauge and mail). NavEntry takes it. The kit does not export icons for this, so @lucide/svelte becomes a devDependency at the version that the kit pins, 1.75.0, as in happybabytracker; pnpm then installs one copy. Send probe leaves the navigation with CG-23.
- **Code:** ui/src/lib/nav.ts; ui/package.json
- **Same cause as:** KIT-05
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md), [Overview, a person with no role](screens/overview-no-role/README.md), [Messages, last hour (the default)](screens/messages/README.md), [Messages, 30 days, first page](screens/messages-30d/README.md), [Messages, 30 days, an older page](screens/messages-older/README.md), [Messages, Filters open](screens/messages-filters/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md), [Messages, nothing matches](screens/messages-empty/README.md), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md), [Messages, the API refuses the request](screens/messages-error/README.md), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md), [Messages, a person with no role](screens/messages-no-role/README.md), [Message, delivered](screens/message-delivered/README.md), [Message, sent and not confirmed yet](screens/message-sent/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, SMS held with no provider](screens/message-held/README.md), [Message, failed after eight attempts](screens/message-failed/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md), [Message, unknown id](screens/message-not-found/README.md), [Message, a person with no role](screens/message-no-role/README.md), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md), [Send probe, a person with no role](screens/probe-no-role/README.md), [Account](screens/account/README.md), [Change password, wrong current password](screens/account-err-current/README.md), [Change password, the two do not match](screens/account-err-mismatch/README.md), [Change password, saved (answer simulated)](screens/account-saved/README.md), [Account, linking single sign-on refused](screens/account-err-sso/README.md), [Account, single sign-on linked](screens/account-sso-linked/README.md), [Users](screens/admin-users/README.md), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md), [Toast: after Undo](screens/admin-users-toast-undone/README.md), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md), [Roles](screens/admin-roles/README.md), [More sheet](screens/more-sheet/README.md)

### CG-32

**Three bare pages stand in for the error pages** · state · kit · **fixed**

- **Seen:** An unknown address, a page without permission and a failed load show two lines of text in the top left corner: no navigation, no title, no link. axe reports a missing document title (serious) and no main landmark. With the API unreachable every page is the framework's own 503 in another font, because the session is checked first. Only a message has an error page of its own (messages/[id]/+error.svelte).
- **Why it matters:** A stale link or a short outage leaves the person with the browser's Back button and no word on whether they are still signed in.
- **Fix:** Two pages, because two things fail. (1) One generated +error.svelte at the root, drawing a new ErrorScreen (one centred card outside the shell, as DESIGN 3.4 asks: h1, one sentence, one action). 404 and 403: "Page not found", "It may have moved, or you may not have access to it.", "Go to the home page". 503: "Can't reach the server", "You are still signed in. Try again in a moment.", "Try again". Any other status: "Something went wrong", the kit's message for it, "Try again". Without a connection (navigator.onLine is false, also when SvelteKit reports a status of its own): "No connection", "Try again when you're back online.", "Try again", which loads the data again and not the page. A tenant with offline screens lists them there, as KIT-56 does. (2) With the API down the session check fails before any route is chosen, and it must keep failing there (letting the request through would serve pages without a check). SvelteKit answers that with the static error.html, so the kit generates one: the same card and words that hold for every status it can carry ("This page can't be shown", the message, "Try again"), in the device's own system colours, because the app's stylesheet and theme do not reach that file. Both files are the tenant's own, written once like app.html: an upgrade refuses to write a kit file where a tenant has its own, and one tenant has both already. A tenant with its own pages keeps them; the others get these. ErrorScreen stays in the package. In commsgun: that a lost connection reaches this page at all is CG-39. The page for an unknown message stays the app's own.
- **Code:** go/scaffold/templates/ui/tenant/ui/src/routes (no +error.svelte), go/scaffold/templates/ui/tenant/ui/src (no error.html), go/scaffold/repo.go (tenantFilesSince)
- **Same cause as:** KIT-03
- **Resolution:** Built in tenant kit v1.7.0. commsgun keeps the kit’s words on both error pages.
- **Screens:** [Unknown page, signed in](screens/not-found/README.md), [Users, opened by a person without that permission](screens/error-no-access/README.md), [Any page while the API is unreachable (503, a second UI with no API)](screens/overview-err-api-down/README.md), [Overview, refreshed with no connection](screens/overview-err-offline/README.md)

### CG-33

**The current page is not marked in the navigation** · usability · kit · **fixed**

- **Seen:** The current entry has a --background fill on a --card bar. Both are oklch(1 0 0) in light, and its text is oklch(0.205 0 0) against oklch(0.145 0 0) for the others at the same weight. In dark the fill shows and is darker than the bar. On message pages, whose title is only "Message", nothing else says where one is.
- **Why it matters:** A person cannot tell where they are, on every page from 768 px up, in every tenant that keeps the default palette.
- **Fix:** Use the selected look the kit already has for a radio row and a pressed chip: --accent fill and a 1 px --primary border, in the side navigation and in More. The border, not the fill, carries it (--accent on --card is 1.09:1); hover stays the fill alone. Changes COMPONENTS 10.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:101
- **Same cause as:** KIT-04
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 24 hours](screens/overview-24h/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 7 days](screens/overview-7d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 30 days](screens/overview-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, a range with no messages](screens/overview-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Filters open](screens/overview-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, email provider paused](screens/overview-paused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview without JavaScript](screens/overview-nojs/README.md) (desktop-1280-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (tablet-768-light, desktop-1280-light), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (tablet-768-light, desktop-1280-light), [Overview, a person with no role](screens/overview-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, last hour (the default)](screens/messages/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, Filters open](screens/messages-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (tablet-768-light, desktop-1280-light), [Messages, nothing matches](screens/messages-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (tablet-768-light, desktop-1280-light), [Messages, the API refuses the request](screens/messages-error/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Messages, a person with no role](screens/messages-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, delivered](screens/message-delivered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, sent and not confirmed yet](screens/message-sent/README.md) (tablet-768-light, desktop-1280-light), [Message, waiting for its sixth attempt](screens/message-retrying/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, SMS held with no provider](screens/message-held/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after eight attempts](screens/message-failed/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) (tablet-768-light, desktop-1280-light), [Message, refused by the provider](screens/message-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, bounced](screens/message-bounced/README.md) (tablet-768-light, desktop-1280-light), [Message, marked as spam by the recipient](screens/message-complained/README.md) (tablet-768-light, desktop-1280-light), [Message, expired after two attempts](screens/message-expired/README.md) (tablet-768-light, desktop-1280-light), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Message, unknown id](screens/message-not-found/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, a person with no role](screens/message-no-role/README.md) (tablet-768-light, desktop-1280-light), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Send probe, a person with no role](screens/probe-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Account](screens/account/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Change password, wrong current password](screens/account-err-current/README.md) (tablet-768-light, desktop-1280-light), [Change password, the two do not match](screens/account-err-mismatch/README.md) (tablet-768-light, desktop-1280-light), [Change password, saved (answer simulated)](screens/account-saved/README.md) (tablet-768-light, desktop-1280-light), [Account, linking single sign-on refused](screens/account-err-sso/README.md) (tablet-768-light, desktop-1280-light), [Account, single sign-on linked](screens/account-sso-linked/README.md) (tablet-768-light, desktop-1280-light), [Users](screens/admin-users/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (tablet-768-light, desktop-1280-light), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (tablet-768-light, desktop-1280-light), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (tablet-768-light, desktop-1280-light), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (tablet-768-light, desktop-1280-light), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (tablet-768-light, desktop-1280-light), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (tablet-768-light, desktop-1280-light), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (tablet-768-light, desktop-1280-light), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) (tablet-768-light, desktop-1280-light), [Roles](screens/admin-roles/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [More sheet](screens/more-sheet/README.md)

### CG-34

**Most navigation entries have no icon and leave a hole where it goes** · consistency · kit · **fixed**

- **Seen:** Account, Users and Roles are drawn beside an empty box in the side navigation and in More, while Change theme and Sign out have icons.
- **Why it matters:** The list is harder to scan and looks unfinished on every page.
- **Fix:** The package exports the icons of the kit's own entries and of Home (navIcons), the generated layout passes them, and an entry without an icon gets a small dot, so the column never has a hole. The layout cannot import an icon library itself: ui/package.json is the tenant's and need not have one. nav.ts is typed NavEntry[], so a tenant can give an icon and mark an entry primary, which its type forbids today; a tenant with entries of its own adds @lucide/svelte at the kit's version, as one already does. In commsgun: the kit cures its own entries. Overview and Messages need CG-10; until then they get the dot.
- **Code:** go/scaffold/templates/ui/kit/ui/src/routes/(app)/+layout.svelte.tmpl
- **Same cause as:** KIT-05
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 24 hours](screens/overview-24h/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 7 days](screens/overview-7d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 30 days](screens/overview-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, a range with no messages](screens/overview-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Filters open](screens/overview-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, email provider paused](screens/overview-paused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview without JavaScript](screens/overview-nojs/README.md) (desktop-1280-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (tablet-768-light, desktop-1280-light), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (tablet-768-light, desktop-1280-light), [Overview, a person with no role](screens/overview-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, last hour (the default)](screens/messages/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, Filters open](screens/messages-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (tablet-768-light, desktop-1280-light), [Messages, nothing matches](screens/messages-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (tablet-768-light, desktop-1280-light), [Messages, the API refuses the request](screens/messages-error/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Messages, a person with no role](screens/messages-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, delivered](screens/message-delivered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, sent and not confirmed yet](screens/message-sent/README.md) (tablet-768-light, desktop-1280-light), [Message, waiting for its sixth attempt](screens/message-retrying/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, SMS held with no provider](screens/message-held/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after eight attempts](screens/message-failed/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) (tablet-768-light, desktop-1280-light), [Message, refused by the provider](screens/message-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, bounced](screens/message-bounced/README.md) (tablet-768-light, desktop-1280-light), [Message, marked as spam by the recipient](screens/message-complained/README.md) (tablet-768-light, desktop-1280-light), [Message, expired after two attempts](screens/message-expired/README.md) (tablet-768-light, desktop-1280-light), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Message, unknown id](screens/message-not-found/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, a person with no role](screens/message-no-role/README.md) (tablet-768-light, desktop-1280-light), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Send probe, a person with no role](screens/probe-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Account](screens/account/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Change password, wrong current password](screens/account-err-current/README.md) (tablet-768-light, desktop-1280-light), [Change password, the two do not match](screens/account-err-mismatch/README.md) (tablet-768-light, desktop-1280-light), [Change password, saved (answer simulated)](screens/account-saved/README.md) (tablet-768-light, desktop-1280-light), [Account, linking single sign-on refused](screens/account-err-sso/README.md) (tablet-768-light, desktop-1280-light), [Account, single sign-on linked](screens/account-sso-linked/README.md) (tablet-768-light, desktop-1280-light), [Users](screens/admin-users/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (tablet-768-light, desktop-1280-light), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (tablet-768-light, desktop-1280-light), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (tablet-768-light, desktop-1280-light), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (tablet-768-light, desktop-1280-light), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (tablet-768-light, desktop-1280-light), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (tablet-768-light, desktop-1280-light), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (tablet-768-light, desktop-1280-light), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) (tablet-768-light, desktop-1280-light), [Roles](screens/admin-roles/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [More sheet](screens/more-sheet/README.md)

### CG-35

**Kit pages do not follow the two-column decision or the 720 px cap** · layout · kit · **fixed**

- **Seen:** At 1920 px Account is a 448 px column at the left edge of a 1695 px area, Users stretches from edge to edge, and Add user is a centred 920 px block with 920 px wide text fields. Send probe inherits the last from FormFrame.
- **Why it matters:** The eye has to travel across blank space to match a person with an action. Tenants inherit no width from the shell, so each invents its own.
- **Fix:** A Page component with the block built in: one column to 1279 px (720, or 448 for a form), then 448 + 24 + 448 centred, with Page.Main and Page.Aside; the title row spans both, and so does any other child of Page: controls, an alert, a table. FormFrame keeps its 920 px block and offers the same two columns: a form without optional fields uses the left one only, one with its own grid keeps it. Column map: Users left, its note under the title as P14 has it (owner decision, 2026-12-17); Roles and Access tokens left, their note right; Account: roles and password left, single sign-on and the tenant's sections right; Add user: username and passwords left, Roles right, buttons last on the left. A right column with little in it is accepted by 2.1. A tenant's section may name its column (`column: 'main'` in account-sections; right without it), because an approved design can have it on the left. In commsgun: Overview, Messages and Message need CG-09.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:153; ui/packages/tenant-kit-ui/src/lib/patterns/FormFrame.svelte
- **Same cause as:** KIT-06
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Account](screens/account/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Change password, wrong current password](screens/account-err-current/README.md) (desktop-1280-light), [Change password, the two do not match](screens/account-err-mismatch/README.md) (desktop-1280-light), [Change password, saved (answer simulated)](screens/account-saved/README.md) (desktop-1280-light), [Account, linking single sign-on refused](screens/account-err-sso/README.md) (desktop-1280-light), [Account, single sign-on linked](screens/account-sso-linked/README.md) (desktop-1280-light), [Users](screens/admin-users/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (desktop-1280-light), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (desktop-1280-light), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (desktop-1280-light), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (desktop-1280-light), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (desktop-1280-light), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (desktop-1280-light), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (desktop-1280-light), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) (desktop-1280-light), [Roles](screens/admin-roles/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Send probe, a person with no role](screens/probe-no-role/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### CG-36

**The submit label of Change single sign-on overflows its button** · usability · kit · **fixed**

- **Seen:** At 390 px the text is 171 px wide in a 175 px button and touches both edges. At 360 px the button is 160 px wide and the text is cut on both sides.
- **Why it matters:** The one action of the sheet looks broken, and part of its name is missing.
- **Fix:** One FormActions component for the footer of every form, in place of the copied grid class, and the same row inside AlertDialog.Footer: a wrapping row; each button flex 1 1 9.375rem, min-width fit-content, white-space normal. Tried in Chromium: two short labels stay side by side from 326 px up, a long one puts the buttons on two lines, and at 200 % text a label that is wider than the sheet wraps inside its button. In commsgun: the probe form has a footer of its own and takes FormActions too.
- **Code:** go/scaffold/templates/ui-sso/kit/ui/src/routes/(app)/admin/users/[id]/relink/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/components/alert-dialog/alert-dialog-footer.svelte
- **Same cause as:** KIT-07
- **Resolution:** Built in tenant kit v1.7.0; the probe’s form uses the same row of buttons.
- **Screens:** [Change single sign-on sheet](screens/admin-users-relink/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Change single sign-on sheet, refused](screens/admin-users-relink-err/README.md) (phone-390-light, phone-390-dark)

### CG-39

**The overview destroys itself when the connection drops** · state · this repository · **fixed**

- **Seen:** With the network off, the refresh that runs by itself every 30 seconds replaces the page with "500 Internal Error", two unstyled lines in the corner. The numbers, the range and the navigation are gone. 32 seconds after the network came back it was still there. Refresh and a range chip do the same.
- **Why it matters:** The operator did nothing: a phone in a lift or a laptop that wakes up is enough. A dashboard left open then says that the server is broken, and goes on saying it, until someone reloads it by hand.
- **Fix:** The timer and Refresh first send HEAD /account, which passes the same session check as the reload. Rejected: nothing is reloaded, the numbers stay and the line under the title says "Last hour · updated 09:38. No connection." An answer of 5xx: "The server is not responding." The next tick tries again. Tried on the bench: 200 in 14 ms, 503 with the API unreachable, rejected with the network off. /healthz/api is not the test for this: it also fails when only the sending worker has stalled, and then the numbers are needed most. A range chip pressed without a connection still ends on the error page, which CG-32 gives a "Try again".
- **Code:** ui/src/routes/(app)/+page.svelte:35 (refresh, invalidateAll)
- **Resolution:** Built. Two cases still end on the error page: a connection lost between the try and the reload, and a range chip pressed offline (CG-32).
- **Screens:** [Overview, refreshed with no connection](screens/overview-err-offline/README.md)

### CG-48

**West of UTC the 30 day chart shows every bar under the day before** · content · this repository · **fixed**

- **Seen:** Bars of a day are UTC days, but their labels are written in the browser's zone. With the browser set to New York the last bar, 23 December, reads 12-22, on the axis and in Chart data, over "Times in EST". The pictures were taken in Madrid, where the label is right.
- **Why it matters:** The operator looks for the cause on the wrong day.
- **Fix:** bucketLabel writes a bucket of a day or more in UTC, and the card says "Messages per day, days in UTC" (CG-07). Shorter buckets stay in the browser's zone.
- **Code:** ui/src/lib/time.ts (bucketLabel); ui/src/lib/components/OutcomeChart.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, 30 days](screens/overview-30d/README.md)

### CG-64

**At 200 % text a long name pushes a dialog out of its own box** · accessibility · kit · **fixed**

- **Seen:** Not tried in this app. The kit's audit measured it at 200 % text on these two, the Unlink dialog and the Change single sign-on sheet, with the same name, and commsgun shows them unchanged. The pictures here are at 100 %, where the names fit.
- **Why it matters:** DESIGN 2: the layout MUST survive 200 % text, and names use overflow-wrap: anywhere. The person who needs large text cannot read what they are about to confirm.
- **Fix:** Titles and descriptions of Dialog, AlertDialog and Sheet wrap anywhere, the content grid has a zero minimum width, and the sheet header does not shrink (the panel squeezes it below its own content today).
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/alert-dialog/alert-dialog-content.svelte; ui/packages/tenant-kit-ui/src/lib/components/sheet/sheet-title.svelte; ui/packages/tenant-kit-ui/src/lib/components/sheet/sheet-header.svelte
- **Same cause as:** KIT-42
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Unlink single sign-on dialog](screens/admin-users-unlink/README.md) (phone-390-light), [Change single sign-on sheet](screens/admin-users-relink/README.md) (phone-390-light)

### CG-72

**A second tap on Create user sends the form again** · state · kit · **fixed**

- **Seen:** While the save runs, the button stays enabled and has no aria-busy. Tried with an answer held back by 1.5 s: two taps, two requests. Reset password and Change single sign-on use the same helper. The probe has its own guard and a key per probe, so it is not concerned.
- **Why it matters:** On a slow line nothing shows that the tap was taken. A second request to add the same person can only be refused, because the username is taken by then (read in the code; the requests of the test were dropped before the server).
- **Fix:** savedAs cancels a submit while the same form waits for an answer, and marks the button that sent it with aria-busy and aria-disabled, its label unchanged. aria-disabled and not disabled: Button draws both the same, the guard already stops the second request, and the focus stays where it is. COMPONENTS 1 says: aria-busy, with aria-disabled where the submit is guarded (savedAs, once), otherwise disabled, as the sign-in and the password forms do. The guard ends with the answer, and also when the submit is cancelled or aborted, because SvelteKit does not call back then. It is exported as `once(submit)` for a helper that does not use savedAs. A page with a submit of its own around savedAs (New access token, Add user) wraps that submit in `once`, because savedAs sees an answer only if the page passes it on; the inner guard recognises the same submission by its controller and does not stop it. The add-screen skill gives out a savedInSheet without a guard, which glpbuddy copied: it uses `once`. A double tap without JavaScript, a reload that posts again and an answer that never arrives are not solved by it: there the API must know a repeated request. No request message changes for that; the kit has two ways. `replay` with rpc.ReplayTx (v1.5.0) does all of it, and keeps every answer for 90 days. `own_idempotency_key` (v1.5.1) only passes the Idempotency-Key header on to the method: the tenant stores the key and a hash of what was sent with the entry, under a unique index per person, and looks it up (commsgun has this, per app); no second copy of the entry exists. In both ways a repeat with the same content gets the stored entry, and the same key with other content is refused with "This was already saved, with the values from before your change. You can change it in the list.", a new row of DESIGN 8.2; answered with the old entry, a correction would be lost under "Saved". The add-screen skill says so, and how a form carries the key: a hidden field made with the page. A form with typed values keeps its key until its save is stored, also when the data of the page loads again; a button that adds something at once keeps it only until the page has loaded again and shows what is stored, or a second press that is meant would be dropped. After a stored save there is a new key at once. The key is checked against a pattern and a length, because the kit passes it on unread. One more try with the same key when the API answers Aborted (two presses at the same moment on Postgres). What the person is told when no answer arrives is KIT-67. errors.ts gives idempotency_key_reused the sentence of DESIGN 8.2 (today "That is not possible for this account") and tells Aborted apart; the action tries once more.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts:245 (savedAs); go/scaffold/templates/ui*/kit/ui/src/routes/(app)/account/tokens/new, admin/users/new; go/scaffold/templates/base/kit/.agents/skills/add-screen/SKILL.md.tmpl:221; ui/design-system/COMPONENTS.md 1; ui/packages/tenant-kit-server/src/errors.ts
- **Same cause as:** KIT-61
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Add user sheet](screens/admin-users-add/README.md) (phone-390-light), [Reset password sheet](screens/admin-users-password/README.md) (phone-390-light), [Change single sign-on sheet](screens/admin-users-relink/README.md) (phone-390-light)

### CG-75

**On a phone in landscape a failed Add user is told out of sight** · state · kit · **fixed**

- **Seen:** Tried with the connection dropped, from the Create user button: at 844 by 390 the message "Couldn't save." ends 61 px above the screen. At 390 by 844 and at 320 by 640 it is in view.
- **Why it matters:** The person sees a button that does nothing and presses it again, or leaves believing that it was saved.
- **Fix:** The alert sticks to the top of what scrolls: in the sheet at a negative `top` as large as the sheet's own padding, or the form shows in a gap of 10 px above it; in FormFrame as a page (KIT-38) at 0. Its background is opaque. Save stays under the finger as the retry: FormSheet and FormFrame measure the pressed button before and after the alert appears and scroll by the difference, with the browser's own scroll anchoring off for that moment (Safari has none, Chrome would correct twice). Focus does not move. While the alert stands, the scroller gets a scroll-padding of its height, so that a focused field is never under it. It goes at the next `submit` event of the form, which FormSheet listens to itself. PATTERNS P1 says so. A refusal is not touched: there the focus goes to the first refused field, or to the summary when no field was refused (KIT-50).
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/FormSheet.svelte, FormFrame.svelte; ui/design-system/PATTERNS.md P1
- **Same cause as:** KIT-64
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Add user sheet, the server fails (simulated)](screens/admin-users-add-err-failed/README.md) (landscape-844-light)

### CG-77

**A save whose answer was lost is told as not saved** · state · kit · **fixed**

- **Seen:** Add user uses the kit's savedAs (read in the code). Tried on the kit's own app: the change was stored, the answer was dropped, and the sheet said "Couldn't save. Something went wrong on our side and this wasn't saved."
- **Why it matters:** The person saves again. For a new user the second try is then refused as a name that is taken, and nothing says why.
- **Fix:** One more outcome, in the words "No answer. We can't tell whether it worked. Check before you try again.", for a save and for Disable or Revoke alike. saveFailure also returns which outcome it is, so that a form whose second try does no harm (a setting, a delete) can say so instead: there is nothing to check. saveFailure (KIT-66) uses it only where it is true. It reads `result.status`, or else the status that the error carries: a request of the browser that failed (500 without a status of its own) is "no answer", or "no connection" when the device was offline as the button was pressed, a value that every caller reads at that moment; 502 and 504 are "no answer"; 503 keeps "this wasn't saved". On the server only DeadlineExceeded changes: errors.ts answers 504 with this sentence, which a form that returns fail(status, message) then shows by itself, with or without JavaScript. The session check keeps 503 for its own time limit, because the action has not run. The error page and the add-screen skill treat 504 like 503, and Sign in says for both what KIT-11 has where nothing was being saved. Accepted: a call that breaks because the API was stopped keeps 503, although it may have been stored in the milliseconds between the commit and the answer. After every "No answer", a refusal with status 504 included, the list must show what is stored. One principle: a lost answer loads what a stored one would have loaded, and never replaces a typed value. The caller decides whether to load, and the package has one function for it, loadAgain(). That one knows two things by itself, both by registration: it waits for an open FormSheet, and does nothing on a page in FormFrame. It is called for the page under a FormSheet when that sheet closes and a save in it got no answer, whatever its alert says by then; and by an action whose success refreshes the page it stands on (Disable, Enable, roles, Revoke, Sign out of a device). It is not called by a form that is open as a page, because its success would have left the page; nor by a form whose fields are drawn from the page's data, because a second Save sets the same values, unless that Save would be refused without the load, as with a version (trackstand TS-12). loadAgain calls refreshAll (invalidateAll, which the generated pages and the skill use today, resets page.state and so closes an open sheet), waits while a FormSheet is open, as registerSheet knows it (Roles, More and dialogs do not count), and is dropped when the person goes to another page. It does nothing on a page in FormFrame, which registers itself (KIT-38), so that an Undo tapped there does not replace what is typed. A sheet or a form page that holds a list of its own gives its own load, loadAgain(load): that one neither waits for the sheet nor is skipped, keeps what is typed itself, and still starts only after the question below. A load of a sheet's own is dropped when that sheet closes, or it would open the sheet again over the next one; the page under it loads then, as after any save without an answer. The caller does not await it: busy ends with the answer. Undo and savedAs with after: "stay" load through it too, also after an answer: today they load at once, and what was typed in an open sheet can be lost (happybabytracker HB-86). An action that loads shows its "no answer" itself, a refusal with status 504 included, and does not put it into page.form, because the load clears that. (A page's form prop stays.) A toast never waits for a load: UsersScreen takes the outcome from its callbacks (onDisable and onEnable may return a promise of it) and not from the changed list. An Undo without an answer offers no "Try again" (KIT-38): the Undo of a delete adds the entry anew, and a second one would add it twice. Any of these loads starts only when GET /api/session (KIT-66) has answered 200, because a load without a connection would put an error page in its place; without that the question is asked again after 5 s, at the `online` event and when the page becomes visible. A 401 ends the asking. A failure with status 500 or more is drawn without the summary's title "Check the fields with a message." (KIT-50). New access token adds: "If the token is in the list, revoke it and create another.", since its text was in the lost answer. Change password has nothing to check, so it adds: "If your current password is refused next time, the new one is already set." DESIGN 8.2 gets the row. A second Save that stores twice is KIT-61. Tests: drop the answer after the server stored it; refuse the connection; hold the API past its limit. UsersScreen's part is in ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte:204. In commsgun: lib/server/commsgun.ts:40 only reads, so 504 gets the reason "unavailable" there. A probe is a send, and after a time limit or a lost answer it may have been sent: lib/probe.ts:62, STATUS in probe/+page.server.ts:18 and probe/+page.svelte:70 get the outcome "no answer", with the words of CG-40. Its tests for the time limit change with it.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts:259 to 262; ui/packages/tenant-kit-server/src/errors.ts:15, README.md:57, tests/errors.test.ts:13, auth.ts (currentUser); go/scaffold/templates/ui/kit/ui/src/routes/login/+page.server.ts.tmpl:47, :75; go/scaffold/templates/base/kit/.agents/skills/add-screen/SKILL.md.tmpl:101; ui/design-system/DESIGN.md 8.2, 8.3; PATTERNS P6; the reload: go/scaffold/templates/ui/kit/ui/src/routes/(app)/admin/users/+page.svelte.tmpl (send), account/tokens/+page.svelte.tmpl, account/tokens/new/+page.svelte.tmpl
- **Same cause as:** KIT-67
- **Resolution:** Built, in the kit for its forms and here for the probe. A probe whose answer was lost is remembered while the tab is open, with its key, so sending it again never makes a second message. A later failure says "Couldn’t send again." and that it may have been sent the first time.
- **Screens:** [Add user sheet, the username is taken](screens/admin-users-add-err-taken/README.md)

## Minor

### CG-11

**Two different numbers are called Failed** · content · this repository · **fixed**

- **Seen:** At 7 days the tile says Failed 15 ("incl. 3 expired") and the chart's legend, 400 px below, says Failed 12. At 30 days it is 54 and 43, at 24 hours 9 and 8. Complained is in the legend and in Errors by type but in no tile.
- **Why it matters:** Two counts with one name make the reader doubt both.
- **Fix:** The tile counts what the legend counts: Failed 12, with the note "+ 3 expired".
- **Code:** ui/src/lib/components/StatTiles.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md)

### CG-12

**Queued ignores the range and does not say so** · content · this repository · **fixed**

- **Seen:** In a range in January with no messages, five tiles show 0 and Queued shows 8. The value is what is waiting now.
- **Why it matters:** It looks like eight messages stuck since January.
- **Fix:** Label the tile "Queued now".
- **Code:** ui/src/lib/components/StatTiles.svelte (queuedNow)
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md)

### CG-13

**Numbers lead nowhere** · usability · this repository · **fixed**

- **Seen:** Errors by type, By app and the tiles are plain text. To see the messages of one app the operator opens Messages, opens Filters, picks the app and presses Apply. The one link, View messages, stands alone under the chart and looks like a label.
- **Why it matters:** The overview raises a question and the answer is five steps away.
- **Fix:** The rows of By app become 44 px links with a chevron, to Messages with the filters in use plus that app. The link carries the from and to of the overview's answer, which are rounded to whole bars, so that the list holds exactly the number that was pressed. While an error type filter is set the rows are plain text: the overview then counts the messages that ended with that error, and the list also finds those that had it in an earlier attempt. For provider_unavailable at 30 days that is 1 against 24. The other numbers stay text: they count when something happened, and the list goes by when a message was created. In the last hour "Bounced 4" would open a list of 1, and nine provider_unavailable attempts of a day a list of 4. The API does not change for this. View messages stays where it is, as an outline button, and one tap on a state there (CG-14) shows the failed ones.
- **Code:** ui/src/lib/components/Breakdown.svelte; ui/src/routes/(app)/+page.svelte
- **Resolution:** Built. The number and its list agree up to the API’s own limit of 31 days, where a longer range in an address is cut.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md)

### CG-14

**The common filters are selects behind a disclosure** · consistency · this repository · **fixed**

- **Seen:** State has eight values in a native select in a closed panel, so "show me what failed" takes four steps: open, pick, scroll, Apply.
- **Why it matters:** DESIGN 4.4 (owner decision): a list filter is a chip. The range right above works that way.
- **Fix:** On Messages the state is a row of chip links after Filters and Custom range, one tap and no Apply, like RangeChips: Any state, Failed, Bounced, Complained, Expired, Queued, Sending, Sent, Delivered. Any state takes it away again, so it is no chip among the active filters and does not count in "Filters · 2". The other filters stay in the Filters form, which carries the state in a hidden field: Apply builds the address from the fields of the form alone and would drop it. The Clear button of that form (clearHref in FilterForm.svelte) keeps the state on Messages too, as the Clear beside the chips does. On Overview State stays in the form, since the tiles and the chart already split by it.
- **Code:** ui/src/lib/components/FilterForm.svelte; ui/src/routes/(app)/messages/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Messages, Filters open](screens/messages-filters/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md)

### CG-15

**A failed message looks like a delivered one in the list** · visual · this repository · **fixed**

- **Seen:** Every row has the same grey badge with a lower-case word. In a page of 50 messages the failed, bounced and expired ones can only be found by reading each badge.
- **Why it matters:** Finding failures is the point of the list. The badge may not carry a status colour (COMPONENTS 6), but the chart already has a colour for each outcome.
- **Fix:** A 10 px swatch in the outcome's own token (--outcome-failed and so on) beside the badge and outside it, the same square as in the chart's legend. In the table of CG-04 it stands before the word in the State column. The word still says it. Only the five outcomes have a token: queued, sending and sent get none, and the table keeps the space so that the words line up.
- **Code:** ui/src/lib/components/MessageList.svelte
- **Resolution:** Built as written.
- **Screens:** [Messages, last hour (the default)](screens/messages/README.md), [Messages, 30 days, first page](screens/messages-30d/README.md), [Messages, 30 days, an older page](screens/messages-older/README.md), [Messages, Filters open](screens/messages-filters/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md)

### CG-16

**Code names are shown as text** · content · this repository · **fixed**

- **Seen:** provider_rejected, invalid_recipient and sender_not_verified in Errors by type, in rows and in filters; "retryable · provider_unavailable · HTTP 503 · service_unavailable" in attempts; "15000 ms"; "Bucket" as a column; states in lower case next to "Email" and "SMS".
- **Why it matters:** DESIGN 9.3: name things by what the user knows. ProviderUsage already turns its pause reasons into sentences, so the app speaks in two voices.
- **Fix:** One map of labels beside CHANNEL_LABELS: "Refused by the provider", "Provider unavailable", "Timed out", and states with a capital. Durations as "15 s". The raw code and the HTTP status stay on the message page, in the attempt's detail. "Bucket" becomes "Time".
- **Code:** ui/src/lib/types.ts; ui/src/lib/components/Breakdown.svelte; ui/src/lib/components/StateBadge.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md), [Messages, last hour (the default)](screens/messages/README.md), [Messages, 30 days, first page](screens/messages-30d/README.md), [Messages, 30 days, an older page](screens/messages-older/README.md), [Messages, Filters open](screens/messages-filters/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md), [Message, delivered](screens/message-delivered/README.md), [Message, sent and not confirmed yet](screens/message-sent/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, SMS held with no provider](screens/message-held/README.md), [Message, failed after eight attempts](screens/message-failed/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md)

### CG-17

**The time zone is repeated on every time** · redundancy · this repository · **fixed**

- **Seen:** "GMT+1" is on all 50 rows of the list and 13 times on the page of a message with eight attempts, each with the full date and seconds.
- **Why it matters:** It is the longest part of the time and the same everywhere, so it hides the digits that differ. DESIGN 9.7: state the zone once on the page. PATTERNS P5: a time list is grouped by day.
- **Fix:** One format for the times of the app: "09:37", with "22 Dec" before it where the day is not clear, and the year only when it is not this year. The list has day headings ("Today", "22 Dec"; in the table of CG-04 a row across all columns) and ends with one line, "Times are in Central European Time": the name of the zone and not its offset, because in a list of 30 days the offset can change. The message page has the same line at the end of its Timeline card. It shows the date on the first time and again wherever the day changes, so that Created 23 Dec, 09:30:46 and Expires 24 Dec, 09:30:46 stay apart, and keeps the seconds. Before the script runs, times and day headings are both in UTC and the line says UTC; they switch together, as LocalTime does today.
- **Code:** ui/src/lib/time.ts (formatLocal, formatCompact, zoneName); ui/src/lib/components/LocalTime.svelte
- **Resolution:** Built as written. Since kit v1.9.0 the day before today is "Yesterday", and the first time of a message has its day only when that is not today (owner, 2026-12-24).
- **Screens:** [Messages, last hour (the default)](screens/messages/README.md), [Messages, 30 days, first page](screens/messages-30d/README.md), [Messages, 30 days, an older page](screens/messages-older/README.md), [Messages, Filters open](screens/messages-filters/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md), [Message, delivered](screens/message-delivered/README.md), [Message, sent and not confirmed yet](screens/message-sent/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, SMS held with no provider](screens/message-held/README.md), [Message, failed after eight attempts](screens/message-failed/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md)

### CG-18

**The message page shows its times twice** · redundancy · this repository · **fixed**

- **Seen:** Created, Sent and Final in the details are the same instants as Enqueued, Sent and Delivered in Timeline, under other names. A delivered message also lists "Error type" with only a dash. A held message has "Next attempt", although it is not tried again while it is held.
- **Why it matters:** Two names for one moment make the reader check whether they differ. On a phone it adds three fields and a card to scroll past.
- **Fix:** Timeline keeps the instants, with Expires or Next attempt as its last step, and no Next attempt while the message is held or when that time has passed: a message that was never tried has its creation time there. The details keep what is not a time, and leave out a field with no value.
- **Code:** ui/src/routes/(app)/messages/[id]/+page.svelte (times, timeline)
- **Resolution:** Built. Expires and Next attempt stand in the timeline in the order of time, so they are not always its last step.
- **Screens:** [Message, delivered](screens/message-delivered/README.md), [Message, sent and not confirmed yet](screens/message-sent/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, SMS held with no provider](screens/message-held/README.md), [Message, failed after eight attempts](screens/message-failed/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md)

### CG-19

**The refused custom range is not tied to its fields** · accessibility · this repository · **fixed**

- **Seen:** "From must be before To." appears under the line about the time zone. Neither field has aria-invalid, a description or a red border. Pressing Show range with both fields empty gives the same sentence.
- **Why it matters:** A screen reader user on the field hears nothing wrong, and the sentence is false for an empty form. DESIGN 4.3 fixes how a refused field looks.
- **Fix:** Pass the message to the To field as its error, and "Enter a date and time" to an empty field. Focus the first one.
- **Code:** ui/src/lib/components/FilterForm.svelte (rangeError)
- **Resolution:** Built as written.
- **Screens:** [Overview, custom range refused](screens/overview-custom-refused/README.md)

### CG-20

**A custom range over 30 days is cut without a word** · state · this repository · **fixed**

- **Seen:** From 1 October to 20 December is applied as 20 November to 20 December. The page shows 30 days of numbers and no notice; the field, opened again, holds the new date. Tried in the browser; the picture shows the form before anything is entered.
- **Why it matters:** The operator compares two months and gets one.
- **Fix:** Refuse it on the From field: "Choose 30 days or less. Messages are kept for 30 days." The constants already hold the limit. The form checks it before it leaves the page. Without JavaScript, or from a saved link, the range is still cut to the last 30 days before To, and the line under the title names the days that are shown (CG-01).
- **Code:** ui/src/lib/filters.ts (resolveRange); ui/src/lib/components/FilterForm.svelte
- **Resolution:** Built. The form allows one hour more, so that 30 calendar days across a change of the clocks pass. A longer range in an address is cut at 31 days and not 30: that is what the API counts for 30 days and some minutes (CG-13).
- **Screens:** [Overview, Custom range open](screens/overview-custom-range/README.md)

### CG-21

**The chart's table hides the failures** · layout · this repository · **fixed**

- **Seen:** On a phone the table shows 298 of 478 px. Bucket, Delivered and Complained are in view; Bounced, Failed and Expired are not. At 1280 px it shows 388 of 478 px. For 24 hours it has 52 rows, for 7 days 107, most cells 0.
- **Why it matters:** The table is the accessible version of the chart. Its most useful columns need a sideways scroll at every width but one.
- **Fix:** Two columns that always fit: the time, and the outcomes that happened, in words and in the legend's order ("3 delivered, 1 failed"). Zeros go.
- **Code:** ui/src/lib/components/OutcomeChart.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, Chart data open](screens/overview-chart-data/README.md)

### CG-22

**Refresh repeats what the page does, and nothing says how fresh it is** · redundancy · this repository · **fixed**

- **Seen:** The overview reloads itself every 30 seconds while its tab is visible and no form is open. The Refresh button does the same and gives no sign that it did: no busy state, no message, no time. The line under the title says "Signed in as morgan", which Account says too.
- **Why it matters:** The operator cannot tell live numbers from stale ones, and presses Refresh without learning whether it worked.
- **Fix:** The line under the title becomes the range and the time: "Last hour · updated 09:38". It does not promise an interval, because the page does not refresh while a form is open or without JavaScript. Refresh becomes a 48 px icon button named "Refresh" beside the title (icon as in CG-10), busy until the answer arrives.
- **Code:** ui/src/routes/(app)/+page.svelte (PageHeader, refresh)
- **Same cause as:** KIT-23
- **Resolution:** Built. "Signed in as" is on Account now.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md)

### CG-23

**Send probe has two entries that behave differently, and is the primary action** · consistency · this repository · **fixed**

- **Seen:** The button on Overview opens a sheet over the page. The navigation entry of the same name leaves for a full page; its note leaves it 78 px in the More sheet, so its label breaks into two lines. The filled button makes the test tool the strongest element of a page about reading numbers. Both open something titled "Send a hello-world probe".
- **Why it matters:** DESIGN principle 3: one pattern per job. From the navigation the operator loses the range and filters they had.
- **Fix:** Keep the Overview button, as an outline button, and drop the entry from nav.ts. The page stays as the route for a new tab and for no JavaScript. The title becomes "Send probe", the name of the button (DESIGN 9.2).
- **Code:** ui/src/lib/nav.ts; ui/src/routes/(app)/+page.svelte; ui/src/routes/(app)/probe/sheet.ts
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md), [More sheet](screens/more-sheet/README.md), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md), [Send probe, a person with no role](screens/probe-no-role/README.md)

### CG-24

**A person with no role meets two wordings and controls that cannot work** · state · this repository · **fixed**

- **Seen:** Overview says "Your roles do not include reading messages."; Messages, a message and Send probe say "Your roles do not allow this". Messages keeps its range chips, Filters and Custom range above the refusal.
- **Why it matters:** PATTERNS P10: a control that a role cannot use is not shown, with one sentence where its absence would confuse. Nobody is told what to ask for.
- **Fix:** One sentence for the four pages: "Your account can sign in but cannot read messages. Ask an administrator for access." and on Send probe "… cannot send probes." No controls on Messages. The navigation keeps its entries: the layout is given the names of the roles and not the permissions, and without Overview the landing page would have no entry.
- **Code:** ui/src/lib/components/ApiError.svelte; ui/src/routes/(app)/+page.svelte; ui/src/routes/(app)/messages/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, a person with no role](screens/overview-no-role/README.md), [Messages, a person with no role](screens/messages-no-role/README.md), [Message, a person with no role](screens/message-no-role/README.md), [Send probe, a person with no role](screens/probe-no-role/README.md)

### CG-25

**The empty list does not say what to do** · state · this repository · **fixed**

- **Seen:** "No messages match these filters" stands alone. It also appears when no filter is set and the range is simply quiet.
- **Why it matters:** With the default of one hour an empty list is common on a quiet day. DESIGN 6: an empty state is one sentence and the action that fills it.
- **Fix:** With a filter or a state: "No messages match these filters" and Clear filters, which here takes the state away too. With none: "No messages in this range" and Show the last 30 days, which is left out when that is the range.
- **Code:** ui/src/lib/components/MessageList.svelte
- **Resolution:** Built as written.
- **Screens:** [Messages, nothing matches](screens/messages-empty/README.md), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md)

### CG-26

**The first tile breaks its label in two at 768 px** · visual · this repository · **fixed**

- **Seen:** At 768 px the six tiles share one row and "Delivered" breaks into "Delivere" and "d", which pushes its number a line below the other five. At 800 px it fits.
- **Why it matters:** It is the first number on the page on an upright tablet.
- **Fix:** Six columns from 1024 px and three below it; the grid already has three on a phone and in the desktop column.
- **Code:** ui/src/lib/components/StatTiles.svelte (md:grid-cols-6)
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (tablet-768-light), [Overview, 24 hours](screens/overview-24h/README.md) (tablet-768-light), [Overview, 7 days](screens/overview-7d/README.md) (tablet-768-light), [Overview, 30 days](screens/overview-30d/README.md) (tablet-768-light), [Overview, a range with no messages](screens/overview-empty/README.md) (tablet-768-light), [Overview, Filters open](screens/overview-filters/README.md) (tablet-768-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (tablet-768-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (tablet-768-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (tablet-768-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (tablet-768-light), [Overview, email provider paused](screens/overview-paused/README.md) (tablet-768-light)

### CG-28

**Failed sections name the API and not what is missing** · content · this repository · **fixed**

- **Seen:** "The delivery API returned an error" or "is not responding", with "Retry" where the design system says "Try again". When both sections of Overview fail the same alert stands there twice and neither says whether totals or provider usage are missing. In Filters it stands between two fields, without a retry, while the list behind it has loaded. Two retries do not help: with a page address that is not valid the same request fails again, and in the probe sheet Retry closes the sheet and opens the Send probe page, so the range behind it is lost.
- **Why it matters:** The operator asked for numbers or messages. The sentence is about a part of the system, and in Filters it is not true of the page.
- **Fix:** The caller names the section: "Couldn't load the totals. Try again in a moment." with "Try again". If everything fails, one alert. In Filters a hint under the two fields: "The list of apps couldn't be loaded. Type the name." For a refused cursor (the API answers 400, which section() can tell apart with one more reason) the action is Newest. When the API is only out of reach it is Try again, which keeps the page the operator was on. In the probe sheet Try again loads the choices again inside the sheet.
- **Code:** ui/src/lib/components/ApiError.svelte; ui/src/lib/components/FilterForm.svelte:131; ui/src/routes/(app)/+page.svelte; ui/src/routes/(app)/probe/+page.svelte (retryHref)
- **Resolution:** Built. Where the fix gives no text it was written: the hint for the error type, "the choices", and the names of some errors.
- **Screens:** [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md), [Messages, the API refuses the request](screens/messages-error/README.md), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md), [Send probe sheet, its choices cannot be loaded (answer changed in the browser)](screens/probe-err-options/README.md)

### CG-38

**Add user checks one field at a time** · state · kit · **fixed**

- **Seen:** Submitting the empty form marks only the password. The blank username is accepted without a word until the next try, and focus stays on the button.
- **Why it matters:** Two rounds to learn what one could have said. DESIGN 4.3 asks for a message on every refused field.
- **Fix:** Check every field before sending, on the client and on the server; show every message and focus the first refused field, as PATTERNS P1 has it.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl
- **Same cause as:** KIT-22
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Add user sheet, refused](screens/admin-users-add-refused/README.md)

### CG-40

**A probe that was not sent is a line of red text with words of its own** · consistency · this repository · **fixed**

- **Seen:** "The API is unavailable. Try again.", "The probe could not be sent." and the limits are a red paragraph between the last field and the buttons. In the Add user sheet of the same app a failure is a bordered alert at the top with a bold lead. With no connection the sentence is the general one and does not name the cause.
- **Why it matters:** DESIGN 8.1 and 8.2 fix how a failed write looks and what it says, so that people know it at a glance in every app.
- **Fix:** The kit's Alert at the top of the sheet for every outcome that is not a field: "Couldn't send." and the reason. No connection: "No connection, so this wasn't sent. Try again when you're back online." Server: "Something went wrong on our side and this wasn't sent. Try again in a moment." No answer: "No answer. This may not be sent. Send again." without "Couldn't send."; a second Send does no harm, because an unchanged probe keeps its key. The limits and the changed provider keep their sentences. The alert speaks (it has role="alert"), and the live region above the buttons keeps only "Probe queued." and "Probe accepted and held.", so nothing is said twice.
- **Code:** ui/src/routes/(app)/probe/+page.svelte:154; ui/src/lib/probe.ts
- **Resolution:** Built. "No answer" covers every case in which the API may have taken the probe: a lost or reset connection, a time limit, and any 5xx that is not the app’s own answer. The probe is remembered with its key while the tab is open, also after the sheet or the page is closed, and what became of it is told there, or in a toast.
- **Screens:** [Send probe sheet, the provider changed since the sheet opened](screens/probe-err-stale/README.md), [Send probe sheet, daily limit reached (answer simulated)](screens/probe-err-day/README.md), [Send probe sheet, the app has no sender (answer simulated)](screens/probe-err-sender/README.md), [Send probe sheet, the API is unreachable (answer simulated)](screens/probe-err-unavailable/README.md), [Send probe sheet, the server fails (answer simulated)](screens/probe-err-failed/README.md), [Send probe sheet, sent with no connection](screens/probe-err-offline/README.md), [Send probe sheet, rate limited](screens/probe-rate-limited/README.md)

### CG-42

**A refusal that belongs to a field is shown at the top of the form** · content · kit · **fixed**

- **Seen:** "That name is already taken", for a field called Username, and "Another user already signs in with that subject" are alerts above the form. No field is marked.
- **Why it matters:** DESIGN 4.3 puts the message under its field. The person has to work out which one is meant.
- **Fix:** The three pages return the field with the message. "That username is already taken" under Username; the subject message under New subject; "Choose at least one scope" under the boxes of Scopes, in a new Fieldset component (legend, controls, hint and message, aria-describedby on the fieldset). An alert stays for what no field caused. A fieldset cannot take focus, so for Scopes the focus and the link of the summary go to its first checkbox. The package gets a NativeSelect in the same step, with the refused state of Input: COMPONENTS 2 leaves it to its first user, and all four tenants have styled one by hand, one of them without that state (happybabytracker HB-63).
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.server.ts.tmpl:62; tokens/new; relink
- **Same cause as:** KIT-35
- **Resolution:** Built in tenant kit v1.7.0; commsgun’s filter form tells a refused range on its field.
- **Screens:** [Add user sheet, the username is taken](screens/admin-users-add-err-taken/README.md), [Change single sign-on sheet, refused](screens/admin-users-relink-err/README.md)

### CG-43

**Change password does not say the rule, and its refusal does not say which password is wrong** · content · kit · **fixed**

- **Seen:** A wrong current password answers "The current password is wrong, or the new one is not allowed", with no field marked. The card does not say "At least 16 characters", which the other password forms do.
- **Why it matters:** The person has two fields to suspect and one rule nobody told them.
- **Fix:** Show the hint and check the length first with passwordProblem, as Reset password does. The refusal left is then the current password: "The current password is wrong", at that field. The hint goes while the field has the message that says the same (KIT-43).
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte; go/scaffold/templates/ui/kit/ui/src/routes/(app)/account/+page.server.ts.tmpl:76
- **Same cause as:** KIT-36
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Account](screens/account/README.md), [Change password, wrong current password](screens/account-err-current/README.md), [Change password, the two do not match](screens/account-err-mismatch/README.md), [Change password, saved (answer simulated)](screens/account-saved/README.md), [Account, linking single sign-on refused](screens/account-err-sso/README.md), [Account, single sign-on linked](screens/account-sso-linked/README.md)

### CG-44

**Fixed sentences are not used, and one event has several** · content · kit · **fixed**

- **Seen:** A wrong password: "The username or password is not right", where DESIGN 8.4 fixes "Incorrect username or password". No answer: "The service is not responding, try again soon" and "The app cannot be reached, try again" on the same sign-in form. Too many attempts: "try again later", where DESIGN 8.2 says "try again in a minute". Different passwords: "The passwords do not match" and "The two new passwords do not match."
- **Why it matters:** The sentences are fixed so that a person meets one wording for one event in every tenant.
- **Fix:** The kit exports them once and the screens, the generated pages and errors.ts use them, telling offline from a server that fails as savedAs does. Where nothing was being saved (Sign in, Revoke, Disable): "No connection. Try again when you're back online." and "Something went wrong on our side. Try again in a moment." Adds these two to DESIGN 8.2.
- **Code:** ui/packages/tenant-kit-server/src/errors.ts:13; go/scaffold/templates/ui/kit/ui/src/routes/login/+page.server.ts.tmpl:74; ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte:52
- **Same cause as:** KIT-11
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Sign in, wrong password](screens/login-refused/README.md), [Sign in while the API is unreachable](screens/login-err-api-down/README.md), [Sign in, the app cannot be reached (request aborted in the browser)](screens/login-err-unreachable/README.md), [Sign in, too many attempts](screens/login-err-rate/README.md), [Change password, the two do not match](screens/account-err-mismatch/README.md), [Add user sheet, the passwords differ](screens/admin-users-add-err-mismatch/README.md), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md)

### CG-45

**A failed save on a page is told in a toast that leaves** · state · kit · **fixed**

- **Seen:** On the Add user page a server failure is said in a toast and nowhere else. In the sheet the same failure is an alert that stays.
- **Why it matters:** Look away for 6 seconds and the page looks saved: the form still shows the values.
- **Fix:** FormFrame, as a page, registers itself the way FormSheet does and shows the same alert above the form, "Couldn't save." and the reason; the submit button is the retry, and the alert goes at the next submit. That is what PATTERNS P1 has for the page. A failure that has a place on the page is said there (KIT-33 for Disable); only a failed Undo has none, and it moves to toast.failure, whose "Try again" posts the Undo again. DESIGN 4.3 gets that wording in place of "only when no sheet is open". When a sheet over such a page closes, the page is registered again: registerSheet holds one value today and lets it go with the sheet.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts:182; ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts (registerSheet)
- **Same cause as:** KIT-38
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md)

### CG-46

**Account offers to link single sign-on to someone who is linked** · state · kit · **fixed**

- **Seen:** "Your account is linked to single sign-on." stands between the text that explains linking and the button "Link single sign-on".
- **Why it matters:** The person cannot tell whether it worked, and links again.
- **Fix:** The card has two states. Linked: "This account is linked to single sign-on." and no button. Not linked: the text and the button. The page needs to know which: a new field sso_linked on the session answer (tenantkit.identity.v1.User, additive). In commsgun: the new field is on the kit's session answer, so the API takes the kit upgrade as well as the UI.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/SsoSection.svelte; go/scaffold/templates/ui/kit/ui/src/routes/(app)/account/+page.server.ts.tmpl:47
- **Same cause as:** KIT-41
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Account, single sign-on linked](screens/account-sso-linked/README.md)

### CG-49

**The two breakdowns do not say what they count** · content · this repository · **fixed**

- **Seen:** At 24 hours Errors by type adds up to 40, beside Failed 9, Bounced 7 and Complained 1. In the last hour By app adds up to 49 while Sent is 35. The first counts attempts that failed, plus messages that bounced, expired or drew a complaint; the second counts messages accepted from each app, sent or not.
- **Why it matters:** The totals do not match any tile, so the reader doubts the page or takes 40 errors for 40 lost messages.
- **Fix:** A description in each card. Errors by type: "Failed attempts, and messages that bounced, expired or drew a complaint". By app becomes "Messages by app": "Accepted in this range, sent or not".
- **Code:** ui/src/lib/components/Breakdown.svelte; ui/src/routes/(app)/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md)

### CG-51

**Actions change their name between the button and the form** · content · kit · **fixed**

- **Seen:** "Add user" opens "Add user" and submits "Create user". "Reset password" submits "Set password".
- **Why it matters:** The person checks twice that the button does what they came for.
- **Fix:** One name each. "Add user" opens "Add user" and submits "Add user". "Create token" opens "Create token" and submits "Create token". "Reset password" submits "Reset password" (SetPasswordForm takes the label). Listed in the release notes as deliberate renames. The default label of SetPasswordForm stays "Set password", which is right under "Set your password"; only the Reset password page passes its own.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte
- **Same cause as:** KIT-12
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Add user sheet](screens/admin-users-add/README.md), [Add user sheet, refused](screens/admin-users-add-refused/README.md), [Add user sheet, the username is taken](screens/admin-users-add-err-taken/README.md), [Add user sheet, the passwords differ](screens/admin-users-add-err-mismatch/README.md), [Add user sheet, the server fails (simulated)](screens/admin-users-add-err-failed/README.md), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md), [Reset password sheet](screens/admin-users-password/README.md), [Reset password sheet, too short](screens/admin-users-password-err/README.md)

### CG-52

**The sheet title and the Close button are not on one line** · visual · kit · **fixed**

- **Seen:** The title is centred 53 px from the top edge of the sheet and Close 33 px. On the Roles sheet of a user it is 42 and 33 px.
- **Why it matters:** It reads as a mistake at the first thing the person looks at.
- **Fix:** Close is centred on the 48 px header block: level with a one-line title, and between the lines of a title with a second line.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/sheet/sheet-content.svelte
- **Same cause as:** KIT-13
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Send probe sheet](screens/probe-sheet/README.md), [Send probe sheet, destination refused](screens/probe-refused/README.md), [Send probe sheet, queued](screens/probe-queued/README.md), [Send probe sheet, SMS accepted and held](screens/probe-held/README.md), [Send probe sheet, rate limited](screens/probe-rate-limited/README.md), [Send probe sheet, phone number refused](screens/probe-err-phone/README.md), [Send probe sheet, the provider changed since the sheet opened](screens/probe-err-stale/README.md), [Send probe sheet, daily limit reached (answer simulated)](screens/probe-err-day/README.md), [Send probe sheet, the app has no sender (answer simulated)](screens/probe-err-sender/README.md), [Send probe sheet, the API is unreachable (answer simulated)](screens/probe-err-unavailable/README.md), [Send probe sheet, the server fails (answer simulated)](screens/probe-err-failed/README.md), [Send probe sheet, sent with no connection](screens/probe-err-offline/README.md), [Send probe sheet, its choices cannot be loaded (answer changed in the browser)](screens/probe-err-options/README.md), [Send probe sheet, app ops is not configured (answer changed in the browser)](screens/probe-err-not-configured/README.md), [More sheet](screens/more-sheet/README.md), [Change theme sheet](screens/theme-sheet/README.md), [Roles sheet of a user](screens/admin-users-roles/README.md), [Role removal refused: the last administrator](screens/admin-users-err-roles/README.md), [Reset password sheet](screens/admin-users-password/README.md), [Reset password sheet, too short](screens/admin-users-password-err/README.md), [Change single sign-on sheet](screens/admin-users-relink/README.md), [Change single sign-on sheet, refused](screens/admin-users-relink-err/README.md), [Add user sheet](screens/admin-users-add/README.md), [Add user sheet, refused](screens/admin-users-add-refused/README.md), [Add user sheet, the username is taken](screens/admin-users-add-err-taken/README.md), [Add user sheet, the passwords differ](screens/admin-users-add-err-mismatch/README.md), [Add user sheet, the server fails (simulated)](screens/admin-users-add-err-failed/README.md)

### CG-53

**A blank 48 px row sits above every title from 768 px up** · layout · kit · **fixed**

- **Seen:** From 768 px the first 48 px of every page are blank, so the title starts at 64 px.
- **Why it matters:** It pushes the content of every page down for nothing, and the title does not line up with the app name beside it.
- **Fix:** Draw the header row from 768 px only when it has something in it (a header or actions snippet).
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:158
- **Same cause as:** KIT-14
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 24 hours](screens/overview-24h/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 7 days](screens/overview-7d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 30 days](screens/overview-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, a range with no messages](screens/overview-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Filters open](screens/overview-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, email provider paused](screens/overview-paused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview without JavaScript](screens/overview-nojs/README.md) (desktop-1280-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (tablet-768-light, desktop-1280-light), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (tablet-768-light, desktop-1280-light), [Overview, a person with no role](screens/overview-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, last hour (the default)](screens/messages/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, Filters open](screens/messages-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (tablet-768-light, desktop-1280-light), [Messages, nothing matches](screens/messages-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (tablet-768-light, desktop-1280-light), [Messages, the API refuses the request](screens/messages-error/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Messages, a person with no role](screens/messages-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, delivered](screens/message-delivered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, sent and not confirmed yet](screens/message-sent/README.md) (tablet-768-light, desktop-1280-light), [Message, waiting for its sixth attempt](screens/message-retrying/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, SMS held with no provider](screens/message-held/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after eight attempts](screens/message-failed/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) (tablet-768-light, desktop-1280-light), [Message, refused by the provider](screens/message-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, bounced](screens/message-bounced/README.md) (tablet-768-light, desktop-1280-light), [Message, marked as spam by the recipient](screens/message-complained/README.md) (tablet-768-light, desktop-1280-light), [Message, expired after two attempts](screens/message-expired/README.md) (tablet-768-light, desktop-1280-light), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Message, unknown id](screens/message-not-found/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, a person with no role](screens/message-no-role/README.md) (tablet-768-light, desktop-1280-light), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Send probe, a person with no role](screens/probe-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Account](screens/account/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Change password, wrong current password](screens/account-err-current/README.md) (tablet-768-light, desktop-1280-light), [Change password, the two do not match](screens/account-err-mismatch/README.md) (tablet-768-light, desktop-1280-light), [Change password, saved (answer simulated)](screens/account-saved/README.md) (tablet-768-light, desktop-1280-light), [Account, linking single sign-on refused](screens/account-err-sso/README.md) (tablet-768-light, desktop-1280-light), [Account, single sign-on linked](screens/account-sso-linked/README.md) (tablet-768-light, desktop-1280-light), [Users](screens/admin-users/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (tablet-768-light, desktop-1280-light), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (tablet-768-light, desktop-1280-light), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (tablet-768-light, desktop-1280-light), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (tablet-768-light, desktop-1280-light), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (tablet-768-light, desktop-1280-light), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (tablet-768-light, desktop-1280-light), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (tablet-768-light, desktop-1280-light), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) (tablet-768-light, desktop-1280-light), [Roles](screens/admin-roles/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### CG-54

**Page titles sit at different heights** · consistency · kit · **fixed**

- **Seen:** The title of Users starts at 75 px and those of Messages, Roles and Account at 64 px. On a phone the two buttons of Overview stand on a row of their own under its description.
- **Why it matters:** The title jumps as the person moves between pages.
- **Fix:** Title and action share a row, centred on each other; the description goes under both, over the full width. The action drops below only when the two do not fit on one line (Access tokens at 360 px).
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/page-header/page-header.svelte
- **Same cause as:** KIT-15
- **Resolution:** Built in tenant kit v1.7.0 as written: title and action are centred on each other. So a title beside a button stands 6 px lower than one without.
- **Screens:** [Users](screens/admin-users/README.md), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md), [Toast: after Undo](screens/admin-users-toast-undone/README.md), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md), [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md)

### CG-55

**The space under the page header is twice the rhythm** · layout · kit · **fixed**

- **Seen:** 40 px separate the title of Users from its table. On Messages it is 24 px.
- **Why it matters:** A phone loses a row of content on every page.
- **Fix:** The header gives 18 px to what follows, once: screens add no gap of their own. With a rule: 18 px above it and 18 px below.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/page-header/page-header.svelte
- **Same cause as:** KIT-16
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Users](screens/admin-users/README.md), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md), [Toast: after Undo](screens/admin-users-toast-undone/README.md), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md), [Account](screens/account/README.md), [Change password, wrong current password](screens/account-err-current/README.md), [Change password, the two do not match](screens/account-err-mismatch/README.md), [Change password, saved (answer simulated)](screens/account-saved/README.md), [Account, linking single sign-on refused](screens/account-err-sso/README.md), [Account, single sign-on linked](screens/account-sso-linked/README.md), [Roles](screens/admin-roles/README.md)

### CG-56

**A user with no role shows an empty cell** · content · kit · **fixed**

- **Seen:** Seven of eight people have nothing under Roles, and "Active" is repeated down the list.
- **Why it matters:** Blank can mean "none" or "not loaded". The badge that matters, Disabled, is the odd one out among identical pills.
- **Fix:** Say "No roles", and show a badge only for Disabled.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte
- **Same cause as:** KIT-17
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Users](screens/admin-users/README.md), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md), [Toast: after Undo](screens/admin-users-toast-undone/README.md), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md)

### CG-57

**Roles nests cards inside a table, and the names do not line up** · visual · kit · **fixed**

- **Seen:** The word "admin" stands against the top hairline, and the card with its four permissions starts below it, a border inside the table.
- **Why it matters:** The pairing of name and permissions takes a second look.
- **Fix:** One card with a row per role, as on Users (KIT-01): each row is a native disclosure whose summary is the name (15/600) with the count as a muted note, and the permissions are inside.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/RolesScreen.svelte
- **Same cause as:** KIT-19
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Roles](screens/admin-roles/README.md)

### CG-58

**Two styles of label for one kind of group** · consistency · kit · **fixed**

- **Seen:** "Message type" is 400 and muted above the options of the probe form, "Destination email" below them is 600 and dark.
- **Why it matters:** The weaker label reads as a note, not as the question.
- **Fix:** The Fieldset of KIT-35 draws every group's legend in the label style; RadioGroup uses it. ThemeSheet hides its legend, which repeats the title. Changes COMPONENTS section 3.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/radio-group/radio-group.svelte
- **Same cause as:** KIT-20
- **Resolution:** Built in tenant kit v1.7.0; the probe’s form uses the same labels.
- **Screens:** [Send probe sheet](screens/probe-sheet/README.md), [Send probe sheet, destination refused](screens/probe-refused/README.md), [Send probe sheet, queued](screens/probe-queued/README.md), [Send probe sheet, SMS accepted and held](screens/probe-held/README.md), [Send probe sheet, rate limited](screens/probe-rate-limited/README.md), [Send probe sheet, phone number refused](screens/probe-err-phone/README.md), [Send probe sheet, the provider changed since the sheet opened](screens/probe-err-stale/README.md), [Send probe sheet, daily limit reached (answer simulated)](screens/probe-err-day/README.md), [Send probe sheet, the app has no sender (answer simulated)](screens/probe-err-sender/README.md), [Send probe sheet, the API is unreachable (answer simulated)](screens/probe-err-unavailable/README.md), [Send probe sheet, the server fails (answer simulated)](screens/probe-err-failed/README.md), [Send probe sheet, sent with no connection](screens/probe-err-offline/README.md), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md), [Change theme sheet](screens/theme-sheet/README.md), [Roles sheet of a user](screens/admin-users-roles/README.md), [Role removal refused: the last administrator](screens/admin-users-err-roles/README.md)

### CG-59

**Reset password lays its buttons out unlike other sheets** · consistency · kit · **fixed**

- **Seen:** "Set password" is 358 by 52 px over a Cancel of 358 by 56 px. Add user has two buttons of 175 by 56 px side by side.
- **Why it matters:** Muscle memory for "primary left, Cancel right" fails here.
- **Fix:** SetPasswordForm takes the footer (submit label, cancel) and uses the shared FormActions.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/[id]/password/+page.svelte.tmpl
- **Same cause as:** KIT-21
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Reset password sheet](screens/admin-users-password/README.md), [Reset password sheet, too short](screens/admin-users-password-err/README.md)

### CG-60

**A tenant's own secondary pages come after user administration** · consistency · kit · **fixed**

- **Seen:** Send probe is listed under Roles, after user administration.
- **Why it matters:** The pages used daily are under the ones used once a year.
- **Fix:** Order: the tenant's entries, then Account, Access tokens, Users, Roles, then Change theme and Sign out. DESIGN 3.1 describes the present order without marking it as an owner decision, so the text changes with it. NavEntry gets an optional permission. The two generated layouts leave out an entry whose permission the person does not have, before they hand the entries to the slot, as DESIGN 3.1 asks: (app) takes the permissions from its server load, (offline) from the identity on the device. In commsgun: CG-23 takes the entry out, so nothing is left to order.
- **Code:** go/scaffold/templates/ui/kit/ui/src/routes/(app)/+layout.svelte.tmpl; go/scaffold/templates/ui/kit/ui/src/routes/(app)/+layout.server.ts.tmpl, ui-offline/kit/ui/src/routes/(offline)/+layout.svelte.tmpl
- **Same cause as:** KIT-25
- **Resolution:** Built in tenant kit v1.7.0. commsgun has no secondary pages of its own.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 24 hours](screens/overview-24h/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 7 days](screens/overview-7d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, 30 days](screens/overview-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, a range with no messages](screens/overview-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Filters open](screens/overview-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview, email provider paused](screens/overview-paused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Overview without JavaScript](screens/overview-nojs/README.md) (desktop-1280-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (tablet-768-light, desktop-1280-light), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (tablet-768-light, desktop-1280-light), [Overview, a person with no role](screens/overview-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, last hour (the default)](screens/messages/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, Filters open](screens/messages-filters/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (tablet-768-light, desktop-1280-light), [Messages, nothing matches](screens/messages-empty/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (tablet-768-light, desktop-1280-light), [Messages, the API refuses the request](screens/messages-error/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Messages, a person with no role](screens/messages-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, delivered](screens/message-delivered/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, sent and not confirmed yet](screens/message-sent/README.md) (tablet-768-light, desktop-1280-light), [Message, waiting for its sixth attempt](screens/message-retrying/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, SMS held with no provider](screens/message-held/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after eight attempts](screens/message-failed/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) (tablet-768-light, desktop-1280-light), [Message, refused by the provider](screens/message-refused/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, bounced](screens/message-bounced/README.md) (tablet-768-light, desktop-1280-light), [Message, marked as spam by the recipient](screens/message-complained/README.md) (tablet-768-light, desktop-1280-light), [Message, expired after two attempts](screens/message-expired/README.md) (tablet-768-light, desktop-1280-light), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) (tablet-768-light, desktop-1280-light), [Message, unknown id](screens/message-not-found/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Message, a person with no role](screens/message-no-role/README.md) (tablet-768-light, desktop-1280-light), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Send probe, a person with no role](screens/probe-no-role/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Account](screens/account/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Change password, wrong current password](screens/account-err-current/README.md) (tablet-768-light, desktop-1280-light), [Change password, the two do not match](screens/account-err-mismatch/README.md) (tablet-768-light, desktop-1280-light), [Change password, saved (answer simulated)](screens/account-saved/README.md) (tablet-768-light, desktop-1280-light), [Account, linking single sign-on refused](screens/account-err-sso/README.md) (tablet-768-light, desktop-1280-light), [Account, single sign-on linked](screens/account-sso-linked/README.md) (tablet-768-light, desktop-1280-light), [Users](screens/admin-users/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (tablet-768-light, desktop-1280-light), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (tablet-768-light, desktop-1280-light), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (tablet-768-light, desktop-1280-light), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (tablet-768-light, desktop-1280-light), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (tablet-768-light, desktop-1280-light), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (tablet-768-light, desktop-1280-light), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (tablet-768-light, desktop-1280-light), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) (tablet-768-light, desktop-1280-light), [Roles](screens/admin-roles/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [More sheet](screens/more-sheet/README.md)

### CG-61

**The phone tabs mark the current page by colour alone** · accessibility · kit · **fixed**

- **Seen:** The current tab is oklch(0.205 0 0) and the others oklch(0.52 0 0), at the same weight. Nothing else differs.
- **Why it matters:** Principle 2: colour is never the only signal.
- **Fix:** The icon of the current tab sits in a pill with the selected look of KIT-04 (56 by 28 px, --accent, 1 px --primary). More is marked in the same way when the current entry is in its sheet, and gets aria-current="true"; its name stays "More". Changes the current item of DESIGN 3.1 and the Tab bar row of COMPONENTS 10.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:187
- **Same cause as:** KIT-31
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, 24 hours](screens/overview-24h/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, 7 days](screens/overview-7d/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, 30 days](screens/overview-30d/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, a range with no messages](screens/overview-empty/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, Filters open](screens/overview-filters/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, Custom range open](screens/overview-custom-range/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, custom range refused](screens/overview-custom-refused/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, Chart data open](screens/overview-chart-data/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview, email provider paused](screens/overview-paused/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Overview without JavaScript](screens/overview-nojs/README.md) (phone-390-light), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) (phone-390-light, phone-390-dark), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) (phone-390-light, phone-390-dark), [Overview, a person with no role](screens/overview-no-role/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, last hour (the default)](screens/messages/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, 30 days, first page](screens/messages-30d/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, 30 days, an older page](screens/messages-older/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, Filters open](screens/messages-filters/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) (phone-390-light, phone-390-dark), [Messages, nothing matches](screens/messages-empty/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) (phone-390-light, phone-390-dark), [Messages, the API refuses the request](screens/messages-error/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) (phone-390-light, phone-390-dark), [Messages, a person with no role](screens/messages-no-role/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, delivered](screens/message-delivered/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, sent and not confirmed yet](screens/message-sent/README.md) (phone-390-light, phone-390-dark), [Message, waiting for its sixth attempt](screens/message-retrying/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, SMS held with no provider](screens/message-held/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, failed after eight attempts](screens/message-failed/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) (phone-390-light, phone-390-dark), [Message, refused by the provider](screens/message-refused/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, bounced](screens/message-bounced/README.md) (phone-390-light, phone-390-dark), [Message, marked as spam by the recipient](screens/message-complained/README.md) (phone-390-light, phone-390-dark), [Message, expired after two attempts](screens/message-expired/README.md) (phone-390-light, phone-390-dark), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) (phone-390-light, phone-390-dark), [Message, unknown id](screens/message-not-found/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Message, a person with no role](screens/message-no-role/README.md) (phone-390-light, phone-390-dark), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Send probe, a person with no role](screens/probe-no-role/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Account](screens/account/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Change password, wrong current password](screens/account-err-current/README.md) (phone-390-light, phone-390-dark), [Change password, the two do not match](screens/account-err-mismatch/README.md) (phone-390-light, phone-390-dark), [Change password, saved (answer simulated)](screens/account-saved/README.md) (phone-390-light, phone-390-dark), [Account, linking single sign-on refused](screens/account-err-sso/README.md) (phone-390-light, phone-390-dark), [Account, single sign-on linked](screens/account-sso-linked/README.md) (phone-390-light, phone-390-dark), [Users](screens/admin-users/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (phone-390-light, phone-390-dark), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (phone-390-light, phone-390-dark), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (phone-390-light, phone-390-dark), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (phone-390-light, phone-390-dark), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (phone-390-light, phone-390-dark), [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) (phone-390-light, phone-390-dark), [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) (phone-390-light, phone-390-dark), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) (phone-390-light, phone-390-dark, phone-360-light), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) (phone-390-light, phone-390-dark), [Roles](screens/admin-roles/README.md) (phone-390-light, phone-390-dark, phone-360-light)

### CG-62

**Several outcomes are not told, or not like the rest** · consistency · kit · **fixed**

- **Seen:** A changed password is told in the card and not in a toast. Add user, opened as a page, goes back to the list without a word (read in the code).
- **Why it matters:** Revoke cannot be undone, and after a password reset the list looks as before: the person cannot know whether it happened.
- **Fix:** Toasts "{name} revoked" and "Password changed". savedAs toasts after the redirect when it runs on a page. Without JavaScript (a post without the header x-sveltekit-action, which every enhanced post carries) the redirect says which save it was (?saved=added, a fixed list, never text from the address) and Users shows that sentence as it does for Unlink; a post with JavaScript gets the plain redirect, so nothing is said twice. Change password keeps its line in the page without JavaScript, and Access tokens gets one for Revoke, whose answer it ignores today. A sheet that cannot open because the request failed or the server answered 500 or more, keeps the page and says so in a toast with Try again, in the sentences of KIT-11: DrawerHost serves every link of the page and has no place beside one. Today it goes to the address, which shows an error page (glpbuddy GB-04). A redirect, a 403 and a 404 are still followed.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts (savedAs); ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte, AccessTokensScreen.svelte, AccountScreen.svelte; go/scaffold/templates/ui*/kit/ui/src/routes/(app)/admin/users (page, new, [id]/password, [id]/relink), account/tokens; ui/packages/tenant-kit-ui/src/lib/patterns/DrawerHost.svelte:31
- **Same cause as:** KIT-34
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Change password, saved (answer simulated)](screens/account-saved/README.md), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md)

### CG-63

**One thing has several names** · consistency · kit · **fixed**

- **Seen:** The button on Sign in reads "Sign in with SSO". Account and Users say "single sign-on".
- **Why it matters:** A person learns a word on one screen and does not find it on the next.
- **Fix:** "Repeat the password" where there is one password, "Repeat the new password" where there is a current one. "Sign in with single sign-on" on the sign-in button.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte; ui/packages/tenant-kit-ui/src/lib/screens/LoginScreen.svelte:75
- **Same cause as:** KIT-37
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Sign in](screens/login/README.md), [Sign in, wrong password](screens/login-refused/README.md), [Sign in while the API is unreachable](screens/login-err-api-down/README.md), [Sign in, the app cannot be reached (request aborted in the browser)](screens/login-err-unreachable/README.md), [Sign in, single sign-on needs linking first](screens/login-err-sso/README.md), [Sign in, too many attempts](screens/login-err-rate/README.md)

### CG-65

**A field says its rule twice when it is broken** · consistency · kit · **fixed**

- **Seen:** "At least 16 characters" and, right under it, "Use at least 16 characters".
- **Why it matters:** The eye has to compare two lines to learn that they are one.
- **Fix:** The kit's password fields leave their hint out while the field has the message that says the same rule: in SetPasswordForm, in Add user, and in Change password once it has the hint of KIT-36. Field itself stays as it is, with both lines: elsewhere the hint says something that the message does not, such as a unit or a time zone (glpbuddy), and must stay while a person corrects the value. The date of the sample loses its hint with KIT-44.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte:63; go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl:72
- **Same cause as:** KIT-43
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Reset password sheet, too short](screens/admin-users-password-err/README.md), [Add user sheet, refused](screens/admin-users-add-refused/README.md)

### CG-66

**Buttons change sides between dialogs and sheets** · consistency · kit · **fixed**

- **Seen:** From 640 px the dialog has Cancel left and Unlink right. On a phone Unlink comes first, and in every sheet the action is on the left.
- **Why it matters:** The place learned for "do it" is "leave it" in the next box.
- **Fix:** The action first and Cancel second everywhere, in the source order too, as PATTERNS P2 lists them. The component puts the focus on Cancel when a destructive dialog opens; today it is on the dialog's box.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/alert-dialog/alert-dialog-footer.svelte:16; ui/packages/tenant-kit-ui/src/lib/components/dialog/dialog-footer.svelte:16
- **Same cause as:** KIT-45
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Unlink single sign-on dialog](screens/admin-users-unlink/README.md)

### CG-67

**Words from the code on people's screens** · content · kit · **fixed**

- **Seen:** "The provider's subject for the person: their sso-sub" under New subject, and "Roles are defined in code; this list is read-only." on Roles.
- **Why it matters:** The administrator has to know how the kit is built to fill in a field.
- **Fix:** "The id your sign-in provider gives this person (its sso-sub claim)" keeps the term an administrator needs to look up. Roles: "Roles come with the app and cannot be changed here." Scopes keep their code, because a script needs it; a sentence beside it waits for KIT-32.
- **Code:** go/scaffold/templates/ui-sso/kit/ui/src/routes/(app)/admin/users/[id]/relink/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/screens/RolesScreen.svelte
- **Same cause as:** KIT-46
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Change single sign-on sheet](screens/admin-users-relink/README.md), [Change single sign-on sheet, refused](screens/admin-users-relink-err/README.md), [Roles](screens/admin-roles/README.md)

### CG-68

**Blank fields are refused by the browser's bubble, not by the page** · state · kit · **fixed**

- **Seen:** The forms of Sign in and Change password have required fields and no novalidate, so an empty submit gets the browser's own bubble. Read from the page; the picture shows the form before it.
- **Why it matters:** The same mistake is answered in two ways in one app, and the bubble leaves after a few seconds.
- **Fix:** novalidate on the three forms, each blank field refused under itself ("Enter your username", "Enter your password", "Enter a name").
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/LoginScreen.svelte; ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte; go/scaffold/templates/ui/kit/ui/src/routes/(app)/account/tokens/new/+page.svelte.tmpl
- **Same cause as:** KIT-48
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Sign in](screens/login/README.md), [Account](screens/account/README.md)

### CG-69

**Sign in clears the password when the connection was the problem** · state · kit · **fixed**

- **Seen:** With too many attempts, with the app out of reach and with the API down, the username stays and the password field is empty.
- **Why it matters:** On a phone a 16-character password is typed again for nothing.
- **Fix:** LoginScreen takes keepPassword, which the generated page sets for every status but a wrong password.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/LoginScreen.svelte; go/scaffold/templates/ui/kit/ui/src/routes/login/+page.svelte.tmpl
- **Same cause as:** KIT-49
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Sign in, too many attempts](screens/login-err-rate/README.md), [Sign in, the app cannot be reached (request aborted in the browser)](screens/login-err-unreachable/README.md), [Sign in while the API is unreachable](screens/login-err-api-down/README.md)

### CG-70

**Refused forms have no summary** · consistency · kit · **fixed**

- **Seen:** Add user, Reset password and Change password show a message under one field and nothing above the form.
- **Why it matters:** Without JavaScript the page comes back at its top, and nothing there says that the form was refused.
- **Fix:** FormErrorSummary above the fields of the kit's form pages and of Change password, with the wording and look of KIT-10. Focus goes to the first refused field (PATTERNS P1): the summary takes it only when none of its errors names a field, and role="alert" announces it either way. COMPONENTS 2 ("that takes focus") changes with it. The fields of these forms get an id, which the summary links to. A new refusal clears an older "Couldn't save" alert, in FormSheet and FormFrame. The summary itself moves the focus, to the first field that its errors name, so a form that uses it gets this without code of its own.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte; ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte; ui/packages/tenant-kit-ui/src/lib/components/form-error-summary/form-error-summary.svelte
- **Same cause as:** KIT-50
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Add user sheet, refused](screens/admin-users-add-refused/README.md), [Add user sheet, the passwords differ](screens/admin-users-add-err-mismatch/README.md), [Reset password sheet, too short](screens/admin-users-password-err/README.md), [Change password, the two do not match](screens/account-err-mismatch/README.md)

### CG-74

**Account does not show where the person is signed in** · usability · kit · **fixed**

- **Seen:** The API lists a person's sessions and ends one, and Account has no such section. A session elsewhere ends when the password is changed or after 12 hours.
- **Why it matters:** Somebody who loses a phone cannot see where they are still signed in, or end it alone.
- **Fix:** A `DevicesSection` in the package, taken from happybabytracker, whose page spec fixes its words: the title "Signed-in devices"; "Each row is a device or browser where you’re signed in. Signing one out ends that session only."; a row per session with the device, the Badge "This device" with "Active now", or "Last active 3 hours ago" and Sign out; "Sign out all other devices", which opens a second step that names the number, says that this device stays signed in, and works without JavaScript; "No other devices are signed in."; the toasts "Signed out {device}" and "Signed out of all other devices". One line is added: the API moves last_seen_at only for a sliding session, so when it equals created_at the row says "Signed in 3 hours ago". When the list cannot be read the section says so and the rest of Account stays. A generated file exports it as an account section with its load and its two actions; the starter slots/account.ts lists it. An app adds one line; the two that have a list of their own replace it with that line, and for the others it stays their choice.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/ (new); go/scaffold/templates/ui/kit/ui/src/lib/devices-section.ts.tmpl (new); ui/tenant/ui/src/lib/slots/account.ts.tmpl; proto/tenantkit/identity/v1/session.proto:39,45
- **Same cause as:** KIT-63
- **Resolution:** Built in tenant kit v1.7.0; the section is listed in ui/src/lib/slots/account.ts.
- **Screens:** [Account](screens/account/README.md)

## Polish

### CG-27

**After the probe was sent, Send sends another one and Cancel closes** · content · this repository · **fixed**

- **Seen:** After "Probe queued." the sheet still ends with a filled Send and Cancel. The address is still there and the form has a new key, so a second press sends a second probe.
- **Why it matters:** Cancel beside a message that has just left suggests that it can be called back, and a second press looks like a repeat of the first.
- **Fix:** After an answer of queued or held Send goes and the other button reads Close. The focus is on Send at that moment, so it moves to Close. Send returns when the type or the address is changed. FormCancel needs a label for that, or the sheet uses its own outline button with closeDrawer.
- **Code:** ui/src/routes/(app)/probe/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Send probe sheet, queued](screens/probe-queued/README.md), [Send probe sheet, SMS accepted and held](screens/probe-held/README.md)

### CG-29

**The app's own pages leave its name out of the document title** · consistency · this repository · **fixed**

- **Seen:** "Overview", "Messages", "Message", "Not found" and "Send a hello-world probe", next to "Users · commsgun" and "Account · commsgun".
- **Why it matters:** Several of these apps run side by side in browser tabs, and each has an Overview or a home.
- **Fix:** Use appName in the title of these pages, as the generated pages do.
- **Code:** ui/src/routes/(app)/+page.svelte; ui/src/routes/(app)/messages/+page.svelte; ui/src/routes/(app)/messages/[id]/+page.svelte, +error.svelte; ui/src/routes/(app)/probe/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Overview, last hour (the default)](screens/overview/README.md), [Overview, 24 hours](screens/overview-24h/README.md), [Overview, 7 days](screens/overview-7d/README.md), [Overview, 30 days](screens/overview-30d/README.md), [Overview, a range with no messages](screens/overview-empty/README.md), [Overview, Filters open](screens/overview-filters/README.md), [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md), [Overview, Custom range open](screens/overview-custom-range/README.md), [Overview, custom range refused](screens/overview-custom-refused/README.md), [Overview, Chart data open](screens/overview-chart-data/README.md), [Overview, email provider paused](screens/overview-paused/README.md), [Overview without JavaScript](screens/overview-nojs/README.md), [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md), [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md), [Overview, a person with no role](screens/overview-no-role/README.md), [Messages, last hour (the default)](screens/messages/README.md), [Messages, 30 days, first page](screens/messages-30d/README.md), [Messages, 30 days, an older page](screens/messages-older/README.md), [Messages, Filters open](screens/messages-filters/README.md), [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md), [Messages, nothing matches](screens/messages-empty/README.md), [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md), [Messages, the API refuses the request](screens/messages-error/README.md), [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md), [Messages, a person with no role](screens/messages-no-role/README.md), [Message, delivered](screens/message-delivered/README.md), [Message, sent and not confirmed yet](screens/message-sent/README.md), [Message, waiting for its sixth attempt](screens/message-retrying/README.md), [Message, SMS held with no provider](screens/message-held/README.md), [Message, failed after eight attempts](screens/message-failed/README.md), [Message, failed after the provider had accepted it](screens/message-failed-later/README.md), [Message, refused by the provider](screens/message-refused/README.md), [Message, bounced](screens/message-bounced/README.md), [Message, marked as spam by the recipient](screens/message-complained/README.md), [Message, expired after two attempts](screens/message-expired/README.md), [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md), [Message, unknown id](screens/message-not-found/README.md), [Message, a person with no role](screens/message-no-role/README.md), [Send probe, as a page (the navigation entry)](screens/probe-page/README.md), [Send probe, a person with no role](screens/probe-no-role/README.md)

### CG-47

**Toasts end with and without a full stop, and differ in height** · consistency · kit · **fixed**

- **Seen:** "jordan disabled." with Undo is 56 px high, "jordan enabled." is 33 px. "User added" and "Password reset for riley" have no full stop, the others do.
- **Why it matters:** At 33 px the toast is the smallest box on the page and is easy to miss above the tab bar; the full stops make one component read as two.
- **Fix:** A toast of one phrase has no full stop; the fixed failure sentences keep theirs. One minimum height, 48 px. One toast at a time: the package exports a toast that clears the one before, which the kit's own code does by hand and two tenants forget.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte; ui/packages/tenant-kit-ui/src/lib/components/toaster/toaster.svelte
- **Same cause as:** KIT-40
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md), [Toast: after Undo](screens/admin-users-toast-undone/README.md), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md)

### CG-50

**The probe sheet says twice that an SMS will be held** · redundancy · this repository · **fixed**

- **Seen:** With SMS chosen, "No provider: held, not delivered" stands in the option, and under the options "No SMS provider is configured. The message will be accepted and held, not delivered."
- **Why it matters:** The second sentence takes two lines above the field and adds nothing.
- **Fix:** Keep the line in the option and drop the paragraph.
- **Code:** ui/src/routes/(app)/probe/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Send probe sheet, SMS accepted and held](screens/probe-held/README.md), [Send probe sheet, rate limited](screens/probe-rate-limited/README.md), [Send probe sheet, phone number refused](screens/probe-err-phone/README.md)

### CG-71

**Nothing says what a role allows where it is given** · content · kit · **fixed**

- **Seen:** The Roles sheet and Add user offer "admin" without a word about it, and the Roles page lists only codes such as "message:read".
- **Why it matters:** The person grants access from memory.
- **Fix:** A role gets a description of one line in api/acl/roles.yaml, an additive field on tenantkit.identity.v1.Role, and it is shown under the name in the Roles sheet, in Add user and on the Roles page.
- **Code:** go/acl/roles.go; proto/tenantkit/identity/v1/admin.proto; ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte
- **Same cause as:** KIT-32
- **Resolution:** Built in tenant kit v1.9.0. commsgun’s line for admin is in api/acl/roles.yaml: "Manages people, reads messages and sends probes".
- **Screens:** [Roles sheet of a user](screens/admin-users-roles/README.md), [Role removal refused: the last administrator](screens/admin-users-err-roles/README.md), [Roles](screens/admin-roles/README.md), [Add user sheet](screens/admin-users-add/README.md), [Add user sheet, refused](screens/admin-users-add-refused/README.md), [Add user sheet, the username is taken](screens/admin-users-add-err-taken/README.md), [Add user sheet, the passwords differ](screens/admin-users-add-err-mismatch/README.md), [Add user sheet, the server fails (simulated)](screens/admin-users-add-err-failed/README.md), [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md), [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md)

### CG-73

**From 768 px a toast is centred on the window, not on the page** · layout · kit · **fixed**

- **Seen:** At 768 px the toast runs from 206 to 562 px and lies across the border of the side navigation.
- **Why it matters:** It looks misplaced, and on a tablet it covers the navigation.
- **Fix:** From 768 px the toaster is moved by half the width of the side navigation, to the middle of the main column. svelte-sonner fixes `left: 50%` above 600 px and ignores the offset there, so the shell sets it in CSS on the container. While a sheet or a dialog is open, with `bare` (KIT-58) and on a phone it stays in the middle of the window, where the sheet is. COMPONENTS 8 says so.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/toaster; app-shell/app-shell.svelte; ui/design-system/COMPONENTS.md 8
- **Same cause as:** KIT-62
- **Resolution:** Built in tenant kit v1.7.0, which commsgun uses now.
- **Screens:** [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) (tablet-768-light), [Toast: after Undo](screens/admin-users-toast-undone/README.md) (tablet-768-light), [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) (tablet-768-light), [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) (tablet-768-light), [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) (tablet-768-light)

## Screens

| Screen | Route | Screenshots | critical | major | minor | polish |
|---|---|---|---|---|---|---|
| [Overview, last hour (the default)](screens/overview/README.md) | `/` | 7 | 0 | 6 | 11 | 1 |
| [Overview, 24 hours](screens/overview-24h/README.md) | `/?range=24h` | 7 | 0 | 7 | 12 | 1 |
| [Overview, 7 days](screens/overview-7d/README.md) | `/?range=7d` | 7 | 0 | 7 | 12 | 1 |
| [Overview, 30 days](screens/overview-30d/README.md) | `/?range=30d` | 7 | 0 | 7 | 12 | 1 |
| [Overview, a range with no messages](screens/overview-empty/README.md) | `/?from=…&to=…` | 7 | 0 | 6 | 8 | 1 |
| [Overview, Filters open](screens/overview-filters/README.md) | `/` | 7 | 0 | 6 | 11 | 1 |
| [Overview, filtered to failed trackstand emails of 7 days](screens/overview-filtered/README.md) | `/?range=7d&channel=email&state=failed&app=trackstand` | 7 | 0 | 8 | 10 | 1 |
| [Overview, Custom range open](screens/overview-custom-range/README.md) | `/` | 7 | 0 | 6 | 12 | 1 |
| [Overview, custom range refused](screens/overview-custom-refused/README.md) | `/` | 7 | 0 | 6 | 12 | 1 |
| [Overview, Chart data open](screens/overview-chart-data/README.md) | `/?range=24h` | 7 | 0 | 7 | 13 | 1 |
| [Overview, email provider paused](screens/overview-paused/README.md) | `/` | 7 | 0 | 7 | 11 | 1 |
| [Overview, a person with no role](screens/overview-no-role/README.md) | `/` | 7 | 0 | 4 | 4 | 1 |
| [Overview without JavaScript](screens/overview-nojs/README.md) | `/` | 4 | 0 | 6 | 10 | 1 |
| [Messages, last hour (the default)](screens/messages/README.md) | `/messages` | 7 | 0 | 6 | 6 | 1 |
| [Messages, 30 days, first page](screens/messages-30d/README.md) | `/messages?range=30d` | 7 | 0 | 6 | 6 | 1 |
| [Messages, 30 days, an older page](screens/messages-older/README.md) | `/messages?range=30d&cursor=…` | 7 | 0 | 6 | 6 | 1 |
| [Messages, nothing matches](screens/messages-empty/README.md) | `/messages?range=1h&app=printqueue&state=complained` | 7 | 0 | 6 | 4 | 1 |
| [Messages, Filters open](screens/messages-filters/README.md) | `/messages?range=7d&state=failed` | 7 | 0 | 7 | 7 | 1 |
| [Messages, the API refuses the request](screens/messages-error/README.md) | `/messages?cursor=bogus` | 7 | 0 | 5 | 4 | 1 |
| [Messages, a person with no role](screens/messages-no-role/README.md) | `/messages` | 7 | 0 | 5 | 4 | 1 |
| [Message, delivered](screens/message-delivered/README.md) | `/messages/[id]` | 7 | 0 | 5 | 6 | 1 |
| [Message, waiting for its sixth attempt](screens/message-retrying/README.md) | `/messages/[id]` | 7 | 0 | 6 | 6 | 1 |
| [Message, failed after eight attempts](screens/message-failed/README.md) | `/messages/[id]` | 7 | 0 | 6 | 6 | 1 |
| [Message, refused by the provider](screens/message-refused/README.md) | `/messages/[id]` | 7 | 0 | 6 | 6 | 1 |
| [Message, SMS held with no provider](screens/message-held/README.md) | `/messages/[id]` | 7 | 0 | 5 | 6 | 1 |
| [Message, sent and not confirmed yet](screens/message-sent/README.md) | `/messages/[id]` | 5 | 0 | 5 | 6 | 1 |
| [Message, failed after the provider had accepted it](screens/message-failed-later/README.md) | `/messages/[id]` | 5 | 0 | 6 | 6 | 1 |
| [Message, bounced](screens/message-bounced/README.md) | `/messages/[id]` | 5 | 0 | 6 | 6 | 1 |
| [Message, marked as spam by the recipient](screens/message-complained/README.md) | `/messages/[id]` | 5 | 0 | 6 | 6 | 1 |
| [Message, expired after two attempts](screens/message-expired/README.md) | `/messages/[id]` | 5 | 0 | 6 | 6 | 1 |
| [Message, a person with no role](screens/message-no-role/README.md) | `/messages/[id]` | 5 | 0 | 5 | 4 | 1 |
| [Message, unknown id](screens/message-not-found/README.md) | `/messages/[id]` | 7 | 0 | 5 | 3 | 1 |
| [Send probe sheet](screens/probe-sheet/README.md) | `/ (sheet)` | 7 | 0 | 0 | 2 | 0 |
| [Send probe sheet, destination refused](screens/probe-refused/README.md) | `/ (sheet)` | 7 | 0 | 0 | 2 | 0 |
| [Send probe sheet, queued](screens/probe-queued/README.md) | `/ (sheet)` | 7 | 0 | 0 | 2 | 1 |
| [Send probe sheet, SMS accepted and held](screens/probe-held/README.md) | `/ (sheet)` | 7 | 0 | 0 | 2 | 2 |
| [Send probe sheet, rate limited](screens/probe-rate-limited/README.md) | `/ (sheet)` | 7 | 0 | 0 | 3 | 1 |
| [Send probe, as a page (the navigation entry)](screens/probe-page/README.md) | `/probe` | 7 | 0 | 4 | 5 | 1 |
| [Send probe, a person with no role](screens/probe-no-role/README.md) | `/probe` | 7 | 0 | 4 | 5 | 1 |
| [Sign in](screens/login/README.md) | `/login` | 7 | 0 | 0 | 2 | 0 |
| [Sign in, wrong password](screens/login-refused/README.md) | `/login` | 7 | 0 | 0 | 2 | 0 |
| [Unknown page, signed in](screens/not-found/README.md) | `/no-such-page` | 7 | 0 | 1 | 0 | 0 |
| [Account](screens/account/README.md) | `/account` | 7 | 0 | 4 | 7 | 0 |
| [More sheet](screens/more-sheet/README.md) | `/account (sheet)` | 3 | 0 | 3 | 3 | 0 |
| [Change theme sheet](screens/theme-sheet/README.md) | `/account (sheet)` | 7 | 0 | 0 | 2 | 0 |
| [Users](screens/admin-users/README.md) | `/admin/users` | 7 | 1 | 4 | 6 | 0 |
| [Add user sheet](screens/admin-users-add/README.md) | `/admin/users (sheet)` | 7 | 0 | 1 | 2 | 1 |
| [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) | `/admin/users/new` | 7 | 0 | 4 | 5 | 1 |
| [Add user sheet, refused](screens/admin-users-add-refused/README.md) | `/admin/users (sheet)` | 7 | 0 | 0 | 5 | 1 |
| [Roles sheet of a user](screens/admin-users-roles/README.md) | `/admin/users (sheet)` | 7 | 0 | 0 | 2 | 1 |
| [Reset password sheet](screens/admin-users-password/README.md) | `/admin/users (sheet)` | 7 | 0 | 1 | 3 | 0 |
| [Change single sign-on sheet](screens/admin-users-relink/README.md) | `/admin/users (sheet)` | 7 | 0 | 3 | 2 | 0 |
| [Unlink single sign-on dialog](screens/admin-users-unlink/README.md) | `/admin/users (dialog)` | 7 | 0 | 1 | 1 | 0 |
| [Roles](screens/admin-roles/README.md) | `/admin/roles` | 7 | 0 | 4 | 6 | 1 |
| [Overview, refreshed with no connection](screens/overview-err-offline/README.md) | `/` | 5 | 0 | 2 | 0 | 0 |
| [Any page while the API is unreachable (503, a second UI with no API)](screens/overview-err-api-down/README.md) | `/` | 4 | 0 | 1 | 0 | 0 |
| [Overview, the totals cannot be loaded (answer changed in the browser)](screens/overview-err-stats/README.md) | `/?range=3h` | 5 | 0 | 5 | 7 | 1 |
| [Overview, every section fails (answer changed in the browser)](screens/overview-err-all/README.md) | `/?range=3h` | 5 | 0 | 5 | 7 | 1 |
| [Messages, the filter choices cannot be loaded (answer changed in the browser)](screens/overview-err-facets/README.md) | `/messages?range=3h` | 5 | 0 | 6 | 8 | 1 |
| [Messages, the list cannot be loaded (answer changed in the browser)](screens/messages-err-unavailable/README.md) | `/messages?range=3h` | 5 | 0 | 5 | 4 | 1 |
| [Messages, no filter set and nothing in the range](screens/messages-empty-range/README.md) | `/messages?from=…&to=…` | 5 | 0 | 6 | 4 | 1 |
| [Message, it cannot be loaded (answer changed in the browser)](screens/message-err-unavailable/README.md) | `/messages/[id]` | 5 | 0 | 5 | 4 | 1 |
| [Send probe sheet, phone number refused](screens/probe-err-phone/README.md) | `/ (sheet)` | 4 | 0 | 0 | 2 | 1 |
| [Send probe sheet, the provider changed since the sheet opened](screens/probe-err-stale/README.md) | `/ (sheet)` | 4 | 0 | 0 | 3 | 0 |
| [Send probe sheet, daily limit reached (answer simulated)](screens/probe-err-day/README.md) | `/ (sheet)` | 5 | 0 | 0 | 3 | 0 |
| [Send probe sheet, the app has no sender (answer simulated)](screens/probe-err-sender/README.md) | `/ (sheet)` | 4 | 0 | 0 | 3 | 0 |
| [Send probe sheet, the API is unreachable (answer simulated)](screens/probe-err-unavailable/README.md) | `/ (sheet)` | 4 | 0 | 0 | 3 | 0 |
| [Send probe sheet, the server fails (answer simulated)](screens/probe-err-failed/README.md) | `/ (sheet)` | 4 | 0 | 0 | 3 | 0 |
| [Send probe sheet, sent with no connection](screens/probe-err-offline/README.md) | `/ (sheet)` | 5 | 0 | 0 | 3 | 0 |
| [Send probe sheet, its choices cannot be loaded (answer changed in the browser)](screens/probe-err-options/README.md) | `/ (sheet)` | 5 | 0 | 0 | 2 | 0 |
| [Send probe sheet, app ops is not configured (answer changed in the browser)](screens/probe-err-not-configured/README.md) | `/ (sheet)` | 4 | 0 | 0 | 1 | 0 |
| [Sign in while the API is unreachable](screens/login-err-api-down/README.md) | `/login` | 4 | 0 | 0 | 3 | 0 |
| [Sign in, the app cannot be reached (request aborted in the browser)](screens/login-err-unreachable/README.md) | `/login` | 4 | 0 | 0 | 3 | 0 |
| [Sign in, single sign-on needs linking first](screens/login-err-sso/README.md) | `/login?sso=link_required` | 4 | 0 | 0 | 1 | 0 |
| [Sign in, too many attempts](screens/login-err-rate/README.md) | `/login` | 4 | 0 | 0 | 3 | 0 |
| [Users, opened by a person without that permission](screens/error-no-access/README.md) | `/admin/users` | 5 | 0 | 1 | 0 | 0 |
| [Change password, wrong current password](screens/account-err-current/README.md) | `/account` | 5 | 0 | 4 | 5 | 0 |
| [Change password, the two do not match](screens/account-err-mismatch/README.md) | `/account` | 4 | 0 | 4 | 7 | 0 |
| [Change password, saved (answer simulated)](screens/account-saved/README.md) | `/account` | 4 | 0 | 4 | 6 | 0 |
| [Account, linking single sign-on refused](screens/account-err-sso/README.md) | `/account?sso=already_linked` | 4 | 0 | 4 | 5 | 0 |
| [Account, single sign-on linked](screens/account-sso-linked/README.md) | `/account?sso=linked` | 5 | 0 | 4 | 6 | 0 |
| [Toast: user disabled, with Undo](screens/admin-users-toast-disabled/README.md) | `/admin/users` | 4 | 1 | 4 | 6 | 2 |
| [Toast: after Undo](screens/admin-users-toast-undone/README.md) | `/admin/users` | 4 | 1 | 4 | 6 | 2 |
| [Toast: user added (answer simulated)](screens/admin-users-toast-added/README.md) | `/admin/users` | 4 | 2 | 4 | 6 | 2 |
| [Toast: single sign-on unlinked (answer simulated)](screens/admin-users-toast-unlinked/README.md) | `/admin/users` | 4 | 1 | 4 | 6 | 2 |
| [Toast: password reset (answer simulated)](screens/admin-users-toast-password/README.md) | `/admin/users` | 4 | 1 | 4 | 6 | 2 |
| [Disable refused: the last administrator](screens/admin-users-err-lockout/README.md) | `/admin/users` | 4 | 2 | 4 | 6 | 0 |
| [Role removal refused: the last administrator](screens/admin-users-err-roles/README.md) | `/admin/users (sheet)` | 4 | 0 | 0 | 2 | 1 |
| [Disable, the app cannot be reached (request aborted in the browser)](screens/admin-users-err-unreachable/README.md) | `/admin/users` | 4 | 2 | 4 | 7 | 0 |
| [Add user sheet, the username is taken](screens/admin-users-add-err-taken/README.md) | `/admin/users (sheet)` | 4 | 0 | 1 | 3 | 1 |
| [Add user sheet, the passwords differ](screens/admin-users-add-err-mismatch/README.md) | `/admin/users (sheet)` | 4 | 0 | 0 | 4 | 1 |
| [Add user sheet, the server fails (simulated)](screens/admin-users-add-err-failed/README.md) | `/admin/users (sheet)` | 5 | 0 | 1 | 2 | 1 |
| [Add user page, the server fails: a toast (simulated)](screens/admin-users-add-page-err-failed/README.md) | `/admin/users/new` | 4 | 0 | 4 | 5 | 1 |
| [Reset password sheet, too short](screens/admin-users-password-err/README.md) | `/admin/users (sheet)` | 4 | 0 | 0 | 5 | 0 |
| [Change single sign-on sheet, refused](screens/admin-users-relink-err/README.md) | `/admin/users (sheet)` | 4 | 0 | 1 | 3 | 0 |
