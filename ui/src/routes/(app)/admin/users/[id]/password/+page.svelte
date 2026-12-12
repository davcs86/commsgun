<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import {
		FormCancel,
		FormFrame,
		PageHeader,
		SetPasswordForm,
		savedAs
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../../../lib/app.js';

	// Reset password: in a sheet over Users with JavaScript, this page without it.
	let { data, form } = $props();

	const answer = $derived(form?.action === 'resetPassword' ? form : undefined);
	const title = $derived(`Reset password for ${data.user.username}`);
</script>

<FormFrame documentTitle="{title} · {appName}">
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/admin/users', label: 'Users' }} />
	{/snippet}
	<SetPasswordForm
		action="/admin/users/{data.user.id}/password"
		labels={{ new: 'New password', confirm: 'Repeat the new password' }}
		error={answer?.message}
		enhance={savedAs(`Password reset for ${data.user.username}`)}
	/>
	<FormCancel href="/admin/users" class="w-full" />
</FormFrame>
