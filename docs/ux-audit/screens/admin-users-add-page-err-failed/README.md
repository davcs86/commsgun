# Add user page, the server fails: a toast (simulated)

`/admin/users/new` · operator (admin) · kit-owned screen

[All findings of commsgun](../../README.md)

**What works:** Every value is kept.

**Verdict:** The only word about the failure leaves after six seconds.

## Findings on this screen

| Severity | Finding | Status |
|---|---|---|
| major | [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon | fixed |
| major | [CG-33](../../README.md#cg-33) The current page is not marked in the navigation | fixed |
| major | [CG-34](../../README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes | fixed |
| major | [CG-35](../../README.md#cg-35) Kit pages do not follow the two-column decision or the 720 px cap | fixed |
| minor | [CG-45](../../README.md#cg-45) A failed save on a page is told in a toast that leaves | fixed |
| minor | [CG-51](../../README.md#cg-51) Actions change their name between the button and the form | fixed |
| minor | [CG-53](../../README.md#cg-53) A blank 48 px row sits above every title from 768 px up | fixed |
| minor | [CG-60](../../README.md#cg-60) A tenant's own secondary pages come after user administration | fixed |
| minor | [CG-61](../../README.md#cg-61) The phone tabs mark the current page by colour alone | fixed |
| polish | [CG-71](../../README.md#cg-71) Nothing says what a role allows where it is given | deferred |

## Screenshots

### phone-390-light

- **major:** [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon
- **minor:** [CG-45](../../README.md#cg-45) A failed save on a page is told in a toast that leaves; [CG-51](../../README.md#cg-51) Actions change their name between the button and the form; [CG-61](../../README.md#cg-61) The phone tabs mark the current page by colour alone
- **polish:** [CG-71](../../README.md#cg-71) Nothing says what a role allows where it is given

<img src="before/phone-390-light.webp" width="260" alt="Add user page, the server fails: a toast (simulated), phone-390-light">

### phone-390-dark

- **major:** [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon
- **minor:** [CG-45](../../README.md#cg-45) A failed save on a page is told in a toast that leaves; [CG-51](../../README.md#cg-51) Actions change their name between the button and the form; [CG-61](../../README.md#cg-61) The phone tabs mark the current page by colour alone
- **polish:** [CG-71](../../README.md#cg-71) Nothing says what a role allows where it is given

<img src="before/phone-390-dark.webp" width="260" alt="Add user page, the server fails: a toast (simulated), phone-390-dark">

### tablet-768-light

- **major:** [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon; [CG-33](../../README.md#cg-33) The current page is not marked in the navigation; [CG-34](../../README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes
- **minor:** [CG-45](../../README.md#cg-45) A failed save on a page is told in a toast that leaves; [CG-51](../../README.md#cg-51) Actions change their name between the button and the form; [CG-53](../../README.md#cg-53) A blank 48 px row sits above every title from 768 px up; [CG-60](../../README.md#cg-60) A tenant's own secondary pages come after user administration
- **polish:** [CG-71](../../README.md#cg-71) Nothing says what a role allows where it is given

<img src="before/tablet-768-light.webp" width="720" alt="Add user page, the server fails: a toast (simulated), tablet-768-light">

### desktop-1280-light

- **major:** [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon; [CG-33](../../README.md#cg-33) The current page is not marked in the navigation; [CG-34](../../README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes; [CG-35](../../README.md#cg-35) Kit pages do not follow the two-column decision or the 720 px cap
- **minor:** [CG-45](../../README.md#cg-45) A failed save on a page is told in a toast that leaves; [CG-51](../../README.md#cg-51) Actions change their name between the button and the form; [CG-53](../../README.md#cg-53) A blank 48 px row sits above every title from 768 px up; [CG-60](../../README.md#cg-60) A tenant's own secondary pages come after user administration
- **polish:** [CG-71](../../README.md#cg-71) Nothing says what a role allows where it is given

<img src="before/desktop-1280-light.webp" width="720" alt="Add user page, the server fails: a toast (simulated), desktop-1280-light">
