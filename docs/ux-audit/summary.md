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
