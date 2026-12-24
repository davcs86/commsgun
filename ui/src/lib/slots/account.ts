import type { AccountSection } from '../account-sections.js';
import { devicesSection } from '../devices-section.js';

export type { AccountSection };

/**
 * The sections of the account page after the kit's own cards, in order (AccountSection, lib/account-sections.ts):
 * the kit's list of signed-in devices.
 */
export const sections: AccountSection[] = [devicesSection];
