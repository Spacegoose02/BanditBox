package com.spacegoose.banditbox.ui

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.gestures.BringIntoViewSpec
import androidx.compose.foundation.gestures.LocalBringIntoViewSpec
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.State
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.spacegoose.banditbox.R
import com.spacegoose.banditbox.apps.AppEntry
import com.spacegoose.banditbox.apps.AppVisuals
import com.spacegoose.banditbox.content.ContentSelect
import com.spacegoose.banditbox.content.TvProgram
import com.spacegoose.banditbox.content.TvSnapshot
import com.spacegoose.banditbox.layout.ContentRow
import com.spacegoose.banditbox.layout.HomeRow
import com.spacegoose.banditbox.layout.ItemRef
import com.spacegoose.banditbox.layout.ResolvedAppsRow
import com.spacegoose.banditbox.layout.ResolvedItem
import com.spacegoose.banditbox.layout.RowAlign
import com.spacegoose.banditbox.layout.WidgetFeed

/** Where a tile was long-pressed, which decides what its menu offers. */
sealed interface Place {
    data class InRow(val rowId: String) : Place
    data object AllApps : Place
    data class InFolder(val folderId: String) : Place
}

/** Callbacks shared by every place an app or folder tile appears. */
class TileActions(
    val onOpen: (AppEntry) -> Unit,
    val onAppMenu: (AppEntry, Place) -> Unit,
    val onFolderOpen: (ResolvedItem.FolderItem) -> Unit,
    val onFolderMenu: (ResolvedItem.FolderItem, String) -> Unit,
)

/** What Continue watching and channel rows need to draw. */
class ContentState(
    val tv: TvSnapshot,
    /** Which apps' cards the open profile may show. */
    val allowed: (String) -> Boolean,
    /** The row's own title, or a default such as "Continue watching" or the app's name. */
    val titleFor: (ContentRow) -> String,
    val onOpen: (TvProgram) -> Unit,
    /** Ask for permission to read TV listings. */
    val onAllow: () -> Unit,
)

/** A row as drawn: app tiles, a content row's cards, or the card that asks for permission. */
private sealed interface Drawn {
    val key: String

    class Apps(val row: ResolvedAppsRow) : Drawn {
        override val key: String get() = row.id
    }

    class Cards(val row: ContentRow, val programs: List<TvProgram>) : Drawn {
        override val key: String get() = row.id
    }

    class AskPermission(val row: ContentRow) : Drawn {
        override val key: String get() = row.id
    }

    class Widget(val id: String, val title: String, val feed: WidgetFeed) : Drawn {
        override val key: String get() = id
    }
}

/**
 * Content rows with nothing to show are skipped, like empty app rows. Until BanditBox may
 * read TV listings, only the first content row is drawn, as a card asking for permission.
 */
private fun drawnRows(rows: List<HomeRow>, content: ContentState, widgets: WidgetState): List<Drawn> {
    var asked = false
    return rows.mapNotNull { row ->
        when (row) {
            is HomeRow.Apps -> Drawn.Apps(row.row)
            is HomeRow.Content -> when {
                !content.tv.granted -> if (asked) null else Drawn.AskPermission(row.row).also { asked = true }
                else -> ContentSelect.cards(row.row, content.tv, content.allowed)
                    .takeIf { it.isNotEmpty() }
                    ?.let { Drawn.Cards(row.row, it) }
            }
            // A feed the server or the app hasn't sent (yet), or with no cards, is skipped.
            is HomeRow.Widget -> widgets.feed(row.row.feed)
                ?.takeIf { it.cards.isNotEmpty() }
                ?.let { Drawn.Widget(row.id, row.row.title ?: it.name, it) }
        }
    }
}

/** The main screen: top bar, the featured area for whatever is focused, then the layout's rows. */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun HomeScreen(
    rows: List<HomeRow>,
    apps: Map<String, AppEntry>,
    visuals: AppVisuals,
    content: ContentState,
    widgets: WidgetState,
    topBar: @Composable () -> Unit,
    actions: TileActions,
    modifier: Modifier = Modifier,
    /** Where the rows sit when they all fit under the featured area. */
    rowAlign: RowAlign = RowAlign.TOP,
    /** False hides the featured area, so more rows fit on screen. */
    showHero: Boolean = true,
    /** Show "Press OK to open" under an app's name in the featured area. */
    showHint: Boolean = true,
) {
    val drawn = remember(rows, content.tv, content.allowed, widgets) { drawnRows(rows, content, widgets) }
    // Start with the first tile focused, so the first D-pad press moves instead of only highlighting.
    val firstTile = remember { FocusRequester() }
    val firstAppsRow = drawn.indexOfFirst { it is Drawn.Apps && it.row.firstShown(apps) >= 0 }
    LaunchedEffect(firstAppsRow >= 0) { if (firstAppsRow >= 0) focusWhenReady(firstTile) }
    // Held in a state object that only the featured area reads, so moving focus redraws the
    // featured area and the two tiles involved, not the whole home screen.
    val hero = remember { mutableStateOf<HeroItem?>(null) }
    val onHero: (HeroItem) -> Unit = remember(hero) { { hero.value = it } }
    val density = LocalDensity.current
    // Room kept above the focused row when it scrolls up: its title, and the focused tile's
    // grow and glow, which would otherwise be cut off at the top edge.
    val pinSpec = remember(density) { PinFocusedRowNearTop(with(density) { ROW_LEAD.toPx() }) }

    // Rows keep their own sideways scrolling; only the column of rows pins the focused row
    // near the top, so moving down feels like paging through shelves.
    val rowScrolling = LocalBringIntoViewSpec.current
    Column(modifier = modifier.fillMaxSize().padding(top = 28.dp)) {
        Box(Modifier.padding(horizontal = SCREEN_GUTTER)) { topBar() }
        if (drawn.isEmpty()) {
            Text(
                text = stringResource(R.string.empty_home),
                style = MaterialTheme.typography.titleMedium,
                modifier = Modifier.padding(start = SCREEN_GUTTER, end = SCREEN_GUTTER, top = 48.dp),
            )
        } else if (showHero) {
            HeroSlot(hero, showHint, Modifier.padding(top = 8.dp))
        } else {
            Spacer(Modifier.height(16.dp))
        }
        CompositionLocalProvider(LocalBringIntoViewSpec provides pinSpec) {
            // The column takes all the space under the featured area, so rows that fit can sit at
            // its top, middle or bottom. Rows that don't fit scroll from the top as before.
            LazyColumn(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(ROW_GAP, rowAlign.vertical()),
                contentPadding = PaddingValues(top = 12.dp, bottom = rowAlign.bottomPadding()),
            ) {
                itemsIndexed(drawn, key = { _, row -> row.key }) { index, row ->
                    CompositionLocalProvider(LocalBringIntoViewSpec provides rowScrolling) {
                        when (row) {
                            is Drawn.Apps -> AppsRow(row.row, apps, visuals, actions, if (index == firstAppsRow) firstTile else null, onHero)
                            is Drawn.Cards -> ContentRowView(content.titleFor(row.row), row.row.size, row.programs, content.onOpen, onHero)
                            is Drawn.AskPermission -> ContentPermissionRow(content.titleFor(row.row), content.onAllow)
                            is Drawn.Widget -> WidgetRowView(row.title, row.feed, widgets)
                        }
                    }
                }
            }
        }
    }
}

private fun RowAlign.vertical(): Alignment.Vertical = when (this) {
    RowAlign.TOP -> Alignment.Top
    RowAlign.CENTER -> Alignment.CenterVertically
    RowAlign.BOTTOM -> Alignment.Bottom
}

/**
 * Room under the last row. At the top it leaves space to scroll the last rows up; at the
 * bottom it keeps the rows clear of the TV's overscan edge without floating them high.
 */
private fun RowAlign.bottomPadding() = when (this) {
    RowAlign.TOP -> 96.dp
    RowAlign.CENTER, RowAlign.BOTTOM -> 36.dp
}

/** Reads the featured item in its own scope, so only this part redraws as focus moves. */
@Composable
private fun HeroSlot(hero: State<HeroItem?>, showHint: Boolean, modifier: Modifier) {
    HeroBanner(hero.value, showHint, modifier)
}

/** Room above a focused tile: the row's title plus the focused tile's grow and glow. */
private val ROW_LEAD = 52.dp

/**
 * Scrolls the column so the focused row sits just under the featured area, [leadPx] below
 * the column's top so its title and the focused tile's glow stay in view. The list's own
 * ends stop it at the first and last rows.
 */
@OptIn(ExperimentalFoundationApi::class)
private class PinFocusedRowNearTop(private val leadPx: Float) : BringIntoViewSpec {
    override fun calculateScrollDistance(offset: Float, size: Float, containerSize: Float): Float = offset - leadPx
}

@Composable
private fun AppsRow(
    row: ResolvedAppsRow,
    apps: Map<String, AppEntry>,
    visuals: AppVisuals,
    actions: TileActions,
    /** Put on the row's first shown tile, when this row gets focus at start. */
    firstTile: FocusRequester?,
    showHero: (HeroItem) -> Unit,
) {
    val first = row.firstShown(apps)
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        row.title?.let { RowHeader(it) }
        LazyRow(
            horizontalArrangement = Arrangement.spacedBy(CARD_GAP),
            // Lined up with the screen gutter, with room for the focused tile to grow and glow.
            contentPadding = PaddingValues(horizontal = SCREEN_GUTTER, vertical = 14.dp),
        ) {
            itemsIndexed(row.items, key = { _, item -> item.key() }) { index, item ->
                val focus = if (firstTile != null && index == first) Modifier.focusRequester(firstTile) else Modifier
                when (item) {
                    is ResolvedItem.App -> apps[item.packageName]?.let { app ->
                        AppTile(
                            app = app,
                            visuals = visuals,
                            spec = row.tile,
                            onClick = { actions.onOpen(app) },
                            // Recently used fills itself, so its menu is the All apps one (no move or remove).
                            onLongClick = { actions.onAppMenu(app, if (row.editable) Place.InRow(row.id) else Place.AllApps) },
                            modifier = focus,
                            onFocused = { art, isBanner ->
                                showHero(HeroItem("app:" + app.packageName, app.label, row.title, image = art, imageIsBanner = isBanner))
                            },
                        )
                    }
                    is ResolvedItem.FolderItem -> FolderTile(
                        folder = item,
                        spec = row.tile,
                        onClick = { actions.onFolderOpen(item) },
                        onLongClick = { actions.onFolderMenu(item, row.id) },
                        modifier = focus,
                        onFocused = { showHero(HeroItem("folder:" + item.id, item.name, row.title, imageIsBanner = false)) },
                    )
                }
            }
        }
    }
}

private fun ResolvedItem.key(): String = rawRef()

/** Index of the first item that is drawn (an app that is gone draws nothing), or -1. */
private fun ResolvedAppsRow.firstShown(apps: Map<String, AppEntry>): Int =
    items.indexOfFirst { it !is ResolvedItem.App || it.packageName in apps }

/** The item as it is written in the layout document: a package name or folder:<id>. */
fun ResolvedItem.rawRef(): String = when (this) {
    is ResolvedItem.App -> packageName
    is ResolvedItem.FolderItem -> ItemRef.folder(id)
}
