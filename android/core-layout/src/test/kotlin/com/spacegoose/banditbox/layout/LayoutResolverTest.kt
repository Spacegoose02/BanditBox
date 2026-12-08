package com.spacegoose.banditbox.layout

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class LayoutResolverTest {
    private val doc = LayoutDocument(
        profileId = "p",
        profile = Profile("P"),
        rows = listOf(
            Row.Apps(id = "r1", items = listOf("a.plex", "folder:f1", "a.gone", "a.hidden", "a.plex", "folder:empty")),
            Row.Widget(id = "r2", feed = "x.y"),
            Row.Apps(id = "r3", items = listOf("a.gone")),
        ),
        folders = listOf(
            Folder("f1", "Sports", listOf("a.espn", "a.gone")),
            Folder("empty", "Empty", listOf("a.gone")),
        ),
        hiddenApps = listOf("a.hidden"),
    )
    private val installed = setOf("a.plex", "a.espn", "a.hidden", "a.youtube")

    @Test
    fun dropsHiddenUninstalledAndDuplicateApps() {
        val rows = LayoutResolver.appsRows(doc, installed)
        assertEquals(
            listOf(
                ResolvedItem.App("a.plex"),
                ResolvedItem.FolderItem("f1", "Sports", listOf("a.espn")),
            ),
            rows.single().items,
        )
    }

    @Test
    fun skipsEmptyRowsAndNonAppRows() {
        assertEquals(listOf("r1"), LayoutResolver.appsRows(doc, installed).map { it.id })
    }

    @Test
    fun allAppsHidesHiddenAndKeepsOrder() {
        assertEquals(listOf("a.espn", "a.plex", "a.youtube"), LayoutResolver.allApps(doc, listOf("a.espn", "a.hidden", "a.plex", "a.youtube")))
    }

    @Test
    fun defaultLayoutCapsFavorites() {
        val d = DefaultLayout.create((1..20).map { "a.app$it" })
        val favorites = d.rows.first() as Row.Apps
        assertEquals(8, favorites.items.size)
        assertEquals(Row.WatchNext(id = "continue", title = "Continue watching"), d.rows[1])
        assertTrue(d.topBar.containsAll(listOf("clock", "settings")))
    }

    @Test
    fun homeRowsKeepDocumentOrderAndContentRows() {
        val d = doc.copy(
            rows = listOf(
                Row.WatchNext(id = "w"),
                Row.Apps(id = "r1", items = listOf("a.plex")),
                Row.Apps(id = "empty", items = listOf("a.gone")),
                Row.Widget(id = "feed", feed = "x.y"),
                Row.Channel(id = "c", packageName = "a.youtube"),
            ),
        )
        assertEquals(listOf("w", "r1", "feed", "c"), LayoutResolver.homeRows(d, installed).map { it.id })
    }

    @Test
    fun contentAllowedFollowsHiddenInstalledAndKids() {
        val allowed = LayoutResolver.contentAllowed(doc, installed)
        assertEquals(listOf(true, false, false), listOf("a.plex", "a.hidden", "a.gone").map(allowed))

        val kids = doc.copy(profile = Profile("K", kids = Kids(approvedApps = listOf("a.youtube"))))
        val kidsAllowed = LayoutResolver.contentAllowed(kids, installed)
        assertEquals(listOf(false, true), listOf("a.plex", "a.youtube").map(kidsAllowed))
    }

    @Test
    fun recentRowFiltersAndLimits() {
        val withRecent = doc.copy(rows = doc.rows + Row.Recent(id = "recent", limit = 2))
        val recent = listOf("a.gone", "a.hidden", "a.youtube", "a.youtube", "a.plex", "a.espn")
        val row = LayoutResolver.homeRows(withRecent, installed, recent).last() as HomeRow.Apps
        // Gone and hidden apps drop out, duplicates collapse, and the limit applies after that.
        assertEquals(listOf(ResolvedItem.App("a.youtube"), ResolvedItem.App("a.plex")), row.row.items)
        assertEquals(false, row.row.editable)
        // Nothing opened yet: the row is skipped.
        assertTrue(LayoutResolver.homeRows(withRecent, installed).none { it.id == "recent" })
        // A kids profile shows only approved apps.
        val kids = withRecent.copy(profile = Profile("K", kids = Kids(approvedApps = listOf("a.espn"))))
        val kidsRow = LayoutResolver.homeRows(kids, installed, recent).last() as HomeRow.Apps
        assertEquals(listOf(ResolvedItem.App("a.espn")), kidsRow.row.items)
    }
}
