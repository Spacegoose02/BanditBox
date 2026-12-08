package com.spacegoose.banditbox

import android.content.Context

/**
 * The apps last opened from the launcher, newest first, kept per profile on this TV. Device-only
 * data: it never syncs, and it fills the layout's Recently used row.
 */
class RecentApps(context: Context) {
    private val prefs = context.applicationContext.getSharedPreferences("recent_apps", Context.MODE_PRIVATE)

    fun list(profileId: String?): List<String> =
        profileId?.let { prefs.getString(it, null) }?.split('\n')?.filter { it.isNotEmpty() }.orEmpty()

    /** Moves [packageName] to the front of the profile's list. */
    fun opened(profileId: String?, packageName: String) {
        if (profileId == null) return
        val next = (listOf(packageName) + list(profileId).filter { it != packageName }).take(MAX)
        prefs.edit().putString(profileId, next.joinToString("\n")).apply()
    }

    /** Forget a deleted profile's list. */
    fun forget(profileId: String) {
        prefs.edit().remove(profileId).apply()
    }

    private companion object {
        /** A little over the row's largest limit, so hidden or removed apps don't leave it short. */
        const val MAX = 30
    }
}
