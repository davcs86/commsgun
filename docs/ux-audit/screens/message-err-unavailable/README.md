# Message, it cannot be loaded (answer changed in the browser)

`/messages/[id]` · operator (admin)

[All findings of commsgun](../../README.md)

**What works:** The page keeps its frame, its way back and a retry.

**Verdict:** It names the system and not the message, and the way back forgets the list.

## Findings on this screen

| Severity | Finding | Status |
|---|---|---|
| major | [CG-08](../../README.md#cg-08) The way back from a message drops the filters | fixed |
| major | [CG-09](../../README.md#cg-09) The page title and actions are not on the content's grid from 1280 px | open |
| major | [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon | fixed |
| major | [CG-33](../../README.md#cg-33) The current page is not marked in the navigation | open |
| major | [CG-34](../../README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes | open |
| minor | [CG-28](../../README.md#cg-28) Failed sections name the API and not what is missing | fixed |
| minor | [CG-53](../../README.md#cg-53) A blank 48 px row sits above every title from 768 px up | open |
| minor | [CG-60](../../README.md#cg-60) A tenant's own secondary pages come after user administration | open |
| minor | [CG-61](../../README.md#cg-61) The phone tabs mark the current page by colour alone | open |
| polish | [CG-29](../../README.md#cg-29) The app's own pages leave its name out of the document title | fixed |

## Screenshots

### phone-390-light

- **major:** [CG-08](../../README.md#cg-08) The way back from a message drops the filters; [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon
- **minor:** [CG-28](../../README.md#cg-28) Failed sections name the API and not what is missing; [CG-61](../../README.md#cg-61) The phone tabs mark the current page by colour alone
- **polish:** [CG-29](../../README.md#cg-29) The app's own pages leave its name out of the document title

<img src="before/phone-390-light.webp" width="260" alt="Message, it cannot be loaded (answer changed in the browser), phone-390-light">

### phone-390-dark

- **major:** [CG-08](../../README.md#cg-08) The way back from a message drops the filters; [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon
- **minor:** [CG-28](../../README.md#cg-28) Failed sections name the API and not what is missing; [CG-61](../../README.md#cg-61) The phone tabs mark the current page by colour alone
- **polish:** [CG-29](../../README.md#cg-29) The app's own pages leave its name out of the document title

<img src="before/phone-390-dark.webp" width="260" alt="Message, it cannot be loaded (answer changed in the browser), phone-390-dark">

### tablet-768-light

- **major:** [CG-08](../../README.md#cg-08) The way back from a message drops the filters; [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon; [CG-33](../../README.md#cg-33) The current page is not marked in the navigation; [CG-34](../../README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes
- **minor:** [CG-28](../../README.md#cg-28) Failed sections name the API and not what is missing; [CG-53](../../README.md#cg-53) A blank 48 px row sits above every title from 768 px up; [CG-60](../../README.md#cg-60) A tenant's own secondary pages come after user administration
- **polish:** [CG-29](../../README.md#cg-29) The app's own pages leave its name out of the document title

<img src="before/tablet-768-light.webp" width="720" alt="Message, it cannot be loaded (answer changed in the browser), tablet-768-light">

### desktop-1280-light

- **major:** [CG-08](../../README.md#cg-08) The way back from a message drops the filters; [CG-09](../../README.md#cg-09) The page title and actions are not on the content's grid from 1280 px; [CG-10](../../README.md#cg-10) The app's own navigation entries have no icon; [CG-33](../../README.md#cg-33) The current page is not marked in the navigation; [CG-34](../../README.md#cg-34) Most navigation entries have no icon and leave a hole where it goes
- **minor:** [CG-28](../../README.md#cg-28) Failed sections name the API and not what is missing; [CG-53](../../README.md#cg-53) A blank 48 px row sits above every title from 768 px up; [CG-60](../../README.md#cg-60) A tenant's own secondary pages come after user administration
- **polish:** [CG-29](../../README.md#cg-29) The app's own pages leave its name out of the document title

<img src="before/desktop-1280-light.webp" width="720" alt="Message, it cannot be loaded (answer changed in the browser), desktop-1280-light">
