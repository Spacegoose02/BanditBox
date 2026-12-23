<!-- Settings → AI home screen builder: the admin's own Claude API key. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type AiView } from '$lib/api';

	let view = $state<AiView | null>(null);
	let key = $state('');
	let error = $state('');
	let message = $state('');
	let busy = $state(false);

	onMount(async () => {
		try {
			view = await api.ai();
		} catch (err) {
			error = (err as Error).message;
		}
	});

	async function store(value: string, done: string) {
		busy = true;
		error = message = '';
		try {
			view = await api.saveAiKey(value);
			key = '';
			message = done;
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	function save(e: SubmitEvent) {
		e.preventDefault();
		store(key, 'The key works and is saved. Open a profile to use the builder.');
	}

	function remove() {
		if (confirm('Remove the API key? The AI builder stops working until you add one.'))
			store('', 'Key removed.');
	}
</script>

<form class="panel" onsubmit={save}>
	<h2>AI home screen builder</h2>
	<p class="muted small">
		Describe a home screen in a profile's editor and Claude lays it out. It needs your own Claude
		API key from the <a href="https://platform.claude.com/" target="_blank" rel="noreferrer"
			>Claude Console</a
		>, and Anthropic bills that account for each request. A request sends your description, the
		names of installed apps and widget feeds, and the profile's rows, folders and theme. Names of
		profiles, PINs and kids rules stay on this server.
	</p>
	<label
		><span>Claude API key</span><input
			type="password"
			autocomplete="off"
			bind:value={key}
			placeholder={view?.hasKey ? 'Saved. Enter a new one to replace it' : ''}
			required
		/></label
	>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if message}<p role="status">{message}</p>{/if}
	<div class="row">
		<button class="primary" disabled={busy}>{busy ? 'Checking…' : 'Save key'}</button>
		{#if view?.hasKey}
			<button type="button" class="danger" disabled={busy} onclick={remove}>Remove key</button>
		{/if}
	</div>
</form>
