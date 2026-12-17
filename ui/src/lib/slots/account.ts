import type { AccountSection } from '../account-sections.js';

export type { AccountSection };

/**
 * The app's own sections of the account page, in order (AccountSection, lib/account-sections.ts): each a card after
 * the kit's, with its own load, form actions (posted as ?/<id>.<name>) and, if set, who sees it (visible).
 */
export const sections: AccountSection[] = [];
