commsgun shows the right facts in the wrong order. The operator wants to know whether mail goes out and why a message failed. On a phone the controls come first, a paused provider is in the fourth block, and the reason for a failure is at the end of the message page.

What matters most:

- The overview refreshes itself, and one lost connection turns it into "500 Internal Error" until someone reloads it (CG-39).
- The page does not say which range or filters it shows. Ranges of several days have no dates, and west of UTC the 30 day chart is a day off (CG-01, CG-02, CG-48).
- The controls, a paused provider and the reason for a failure need one new order (CG-03, CG-05, CG-06).
- The list is a narrow column of tall cards at every width, and the way back to it drops the filters (CG-04, CG-08).
- From the kit: on a phone the user actions are off screen, and a refused Disable is not seen (CG-31, CG-41).

Keep: every number is also text, the outcome colours in both themes, the pages without JavaScript, filters in the address, failed sections that leave the others working, the held message page, and the probe form's checks.

Not covered: a message page in the state sending. A daily limit, a missing sender, a failed or unreachable API on sending, single failed sections and four of the toasts were made in the browser, as their titles say. The toast after changing single sign-on, its other refusals, and a channel switched off for the probe were only read in the code. The new layouts were tried in the browser, not built. Real devices, Safari, screen readers and 200 % text were not tried. All data is synthetic.

**Progress.** First round of fixes, on kit 1.5.3: what the app can fix without the next kit. The pictures after the fixes are taken once, after the kit upgrade, because that changes every screen again; until then each finding says what was built.
