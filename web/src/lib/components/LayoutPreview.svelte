<!-- A sketch of a home screen on a TV: its rows, tiles and colors, with app names in place of artwork. -->
<script lang="ts">
	import type { Look, WidgetFeed } from '$lib/api';
	import { FOLDER_PREFIX, rowKinds, type KnownApp, type LayoutDoc, type Row } from '$lib/layout';

	let {
		doc,
		look,
		apps,
		feeds
	}: { doc: LayoutDoc; look: Look; apps: KnownApp[]; feeds: WidgetFeed[] } = $props();

	interface TileView {
		label: string;
		folder?: boolean;
	}

	const placeholders: Record<string, string> = {
		watchnext: 'Show or movie',
		recent: 'Recent app',
		channel: 'Video'
	};

	function tiles(row: Row): TileView[] {
		if (row.type === 'apps') {
			return (row.items ?? []).map((it) => {
				if (it.startsWith(FOLDER_PREFIX)) {
					const f = doc.folders?.find((x) => FOLDER_PREFIX + x.id === it);
					return { label: f?.name ?? 'Folder', folder: true };
				}
				return { label: apps.find((a) => a.packageName === it)?.label ?? it };
			});
		}
		if (row.type === 'widget') {
			const cards = feeds.find((f) => f.id === row.feed)?.cards ?? [];
			if (cards.length) return cards.slice(0, 8).map((c) => ({ label: c.title }));
		}
		return Array.from({ length: Math.min(row.limit ?? 5, 5) }, () => ({
			label: placeholders[row.type] ?? 'Card'
		}));
	}

	const size = (row: Row) =>
		row.type === 'apps' || row.type === 'recent' ? row.tile?.size : row.size;

	const background = $derived(
		look.palette?.length
			? `linear-gradient(160deg, ${look.palette[0]}, ${look.palette[1] ?? look.palette[0]} 60%, color-mix(in srgb, ${look.palette[3] ?? look.palette[0]} 35%, ${look.palette[0]}))`
			: look.background
	);
</script>

<figure>
	<div
		class="tv"
		role="img"
		aria-label="Preview of the home screen"
		style:background
		style:color={look.text}
		style:--tile={look.surface}
		style:--hl={look.accent}
	>
		<div class="top"><span>12:00</span></div>
		{#if doc.home?.hero ?? true}<div class="hero">Featured banner</div>{/if}
		<div class="rows {doc.home?.rowAlign ?? 'top'}">
			{#each doc.rows as row, i (row.id)}
				<div class="line">
					<div class="title">{row.title || rowKinds[row.type] || row.type}</div>
					<div class="tiles {size(row) ?? 'medium'}">
						{#each tiles(row) as t, j (j)}
							<span
								class="tile {row.tile?.style ?? 'banner'} {row.tile?.shape ?? 'rounded'}"
								class:focused={i === 0 && j === 0}>{t.folder ? '📁 ' : ''}{t.label}</span
							>
						{/each}
					</div>
				</div>
			{/each}
		</div>
	</div>
	<figcaption class="muted small">
		Theme: {look.theme}. Wallpaper: {look.wallpaper || 'none'}. A sketch: the TV shows real artwork.
	</figcaption>
</figure>

<style>
	figure {
		margin: 0 0 1rem;
	}
	figcaption {
		margin-top: 0.4rem;
	}
	.tv {
		container-type: inline-size;
		aspect-ratio: 16 / 9;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: var(--radius);
	}
	.tv > * {
		margin-inline: 4cqw;
	}
	.top {
		text-align: right;
		font-size: 1.8cqw;
		padding-top: 2cqw;
	}
	.hero {
		font-size: 3cqw;
		padding: 5cqw 0 3cqw;
		opacity: 0.6;
	}
	.rows {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 1.6cqw;
		padding: 1cqw 0 2cqw;
		margin-right: 0;
		overflow-y: auto;
		scrollbar-width: none;
	}
	/* auto margins, not justify-content, so rows that don't fit can still scroll */
	.rows.center .line:first-child,
	.rows.bottom .line:first-child {
		margin-top: auto;
	}
	.rows.center .line:last-child {
		margin-bottom: auto;
	}
	.title {
		font-size: 1.8cqw;
		margin-bottom: 0.7cqw;
	}
	.tiles {
		--h: 7cqw;
		display: flex;
		gap: 1.2cqw;
		padding: 0.3cqw;
		overflow: hidden;
	}
	.tiles.small {
		--h: 5cqw;
	}
	.tiles.large {
		--h: 10cqw;
	}
	.tile {
		flex: none;
		display: grid;
		place-items: center;
		text-align: center;
		overflow: hidden;
		height: var(--h);
		width: calc(var(--h) * 16 / 9);
		padding: 0.4cqw;
		font-size: 1.35cqw;
		line-height: 1.2;
		background: var(--tile);
		overflow-wrap: anywhere;
	}
	.tile.icon {
		width: var(--h);
	}
	.tile.rounded {
		border-radius: 0.9cqw;
	}
	.tile.circle {
		border-radius: 999px;
	}
	.tile.focused {
		outline: 0.3cqw solid var(--hl);
	}
</style>
