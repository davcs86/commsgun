// tenantkit: generated, do not edit
/** The app's name in tenantkit.yaml: it names the session cookie and what the app keeps on a device. */
export const appName = 'commsgun';
/** The name people read: tenantkit.yaml's ui.product_name, or else the app's name. */
export const productName = 'commsgun';

/** local (passwords), oidc (single sign-on) or both. */
export type AuthMode = 'local' | 'oidc' | 'both';
/** The AUTH_MODE values the identity sources allow. */
export const authModes: readonly AuthMode[] = ['local', 'oidc', 'both'];
/** The mode when AUTH_MODE is unset. */
export const defaultAuthMode: AuthMode = 'both';
