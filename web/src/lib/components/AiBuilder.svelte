<!-- Describe a home screen, look at what Claude makes of it, then save it or edit it further. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type AiView, type Suggestion, type WidgetFeed } from '$lib/api';
	import type { KnownApp, LayoutDoc } from '$lib/layout';
	import LayoutPreview from './LayoutPreview.svelte';

	let {
		doc,
		apps,
		feeds,
		disabled = false,
		onuse
	}: {
		/** The home screen as it is in the editor, unsaved changes included. */
		doc: LayoutDoc;
		apps: KnownApp[];
		feeds: WidgetFeed[];
		disabled?: boolean;
		onuse: (doc: LayoutDoc, save: boolean) => void;
	} = $props();

	let view = $state<AiView | null>(null);
	let prompt = $state('');
	let busy = $state(false);
	let error = $state('');
	let result = $state.raw<Suggestion | null>(null);

	onMount(async () => {
		view = await api.ai().catch(() => null);
	});

	async function ask(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = '';
		try {
			// A second request builds on the suggestion being shown.
			const from = result?.doc ?? $state.snapshot(doc);
			result = await api.suggest(from as LayoutDoc, prompt);
			prompt = '';
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	function use(save: boolean) {
		if (!result) return;
		onuse(result.doc as LayoutDoc, save);
		result = null;
	}
</script>

{#if view}
	<section class="panel">
		<h2>Design with AI</h2>
		{#if !view.hasKey}
			<p class="muted small">
				Describe the home screen you want and Claude lays it out. Add your Claude API key under
				<a href="/settings">Settings</a> to use it.
			</p>
		{:else}
			{#if result}
				<LayoutPreview doc={result.doc as LayoutDoc} look={result.look} {apps} {feeds} />
				<p role="status">{result.summary}</p>
				{#if result.notes.length}
					<ul class="muted small">
						{#each result.notes as note, i (i)}<li>{note}</li>{/each}
					</ul>
				{/if}
				<div class="row choices">
					<button class="primary" disabled={busy || disabled} onclick={() => use(true)}
						>Save to TVs</button
					>
					<button disabled={busy || disabled} onclick={() => use(false)}>Edit it first</button>
					<button disabled={busy} onclick={() => (result = null)}>Discard</button>
				</div>
			{/if}
			<form onsubmit={ask}>
				<label
					><span>{result ? 'Change something' : 'Describe your home screen'}</span>
					<textarea
						bind:value={prompt}
						rows="3"
						maxlength="2000"
						required
						disabled={busy}
						placeholder={result
							? 'Make the first row bigger'
							: 'Streaming apps in one big row, continue watching under it, games in a folder, and a dark blue space look'}
					></textarea></label
				>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<div class="row">
					<button class:primary={!result} disabled={busy || disabled || !prompt.trim()}
						>{busy ? 'Designing…' : result ? 'Update preview' : 'Preview'}</button
					>
					<span class="muted small" role="status"
						>{busy
							? 'This can take a minute.'
							: 'Nothing changes on your TVs until you save.'}</span
					>
				</div>
			</form>
		{/if}
	</section>
{/if}

<style>
	textarea {
		resize: vertical;
	}
	.choices {
		margin-bottom: 1.25rem;
	}
</style>
