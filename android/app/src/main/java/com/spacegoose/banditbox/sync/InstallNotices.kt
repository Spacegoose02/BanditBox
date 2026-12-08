package com.spacegoose.banditbox.sync

import android.content.Context
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

/** The outcome of an install the server sent, kept until the user clears it from the top bar. */
data class InstallNotice(val packageName: String, val success: Boolean, val detail: String)

/**
 * Remembers installs the server sent and how they ended, for the top bar's notifications.
 * Device-only; the server gets its own report from [ApkInstaller].
 */
class InstallNotices(context: Context) {
    private val prefs = context.applicationContext.getSharedPreferences("install_notices", Context.MODE_PRIVATE)

    /** Which package an install in progress is for, by the APK's hash. */
    fun started(sha256: String, packageName: String) {
        prefs.edit().putString(PENDING + sha256, packageName).apply()
    }

    fun finished(sha256: String, success: Boolean, detail: String) {
        val pkg = prefs.getString(PENDING + sha256, null) ?: return
        val line = listOf(pkg, if (success) "1" else "0", detail.replace('\n', ' ').replace('\t', ' ')).joinToString("\t")
        val lines = (listOf(line) + raw()).take(MAX)
        prefs.edit().remove(PENDING + sha256).putString(KEY, lines.joinToString("\n")).apply()
        changes.value++
    }

    fun list(): List<InstallNotice> = raw().mapNotNull { line ->
        val parts = line.split('\t')
        if (parts.size < 3) null else InstallNotice(parts[0], parts[1] == "1", parts[2])
    }

    fun clear() {
        prefs.edit().remove(KEY).apply()
        changes.value++
    }

    private fun raw(): List<String> = prefs.getString(KEY, null)?.split('\n')?.filter { it.isNotEmpty() }.orEmpty()

    companion object {
        private const val KEY = "notices"
        private const val PENDING = "pending:"
        private const val MAX = 10

        private val changes = MutableStateFlow(0)

        /** Goes up whenever the list changes, so the top bar can read it again. */
        val version: StateFlow<Int> = changes.asStateFlow()
    }
}
