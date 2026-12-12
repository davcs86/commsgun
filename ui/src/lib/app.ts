// tenantkit: generated, do not edit
/** The app's name: shown in the UI and naming its session cookie. */
export const appName = 'commsgun';

/** local (passwords), oidc (single sign-on) or both. */
export type AuthMode = 'local' | 'oidc' | 'both';
/** The AUTH_MODE values the identity sources allow. */
export const authModes: readonly AuthMode[] = ['local', 'oidc', 'both'];
/** The mode when AUTH_MODE is unset. */
export const defaultAuthMode: AuthMode = 'both';
