package com.spacegoose.banditbox.apps

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.ApplicationInfo
import androidx.core.content.ContextCompat
import java.io.DataInputStream
import java.io.DataOutputStream
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onStart

/** Lists the apps the launcher can open and tells you when that list changes. */
class AppIndex(context: Context) {
    private val appContext = context.applicationContext
    private val pm = appContext.packageManager

    /** Queries PackageManager. Does disk IO: call off the main thread. */
    fun load(): List<AppEntry> = mergeEntries(
        leanback = query(Intent.CATEGORY_LEANBACK_LAUNCHER),
        launcher = query(Intent.CATEGORY_LAUNCHER),
        selfPackage = appContext.packageName,
    )

    private val cacheFile = File(appContext.filesDir, "apps.cache")

    /**
     * The list saved last time first, so the home screen can draw at once after a restart,
     * then a fresh one from PackageManager, then another after every install, update or
     * uninstall. A fresh list equal to the one before is not sent again.
     */
    fun apps(): Flow<List<AppEntry>> = flow {
        readCache()?.let { emit(it) }
        emitAll(
            packageChanges()
                .onStart { emit(Unit) }
                .conflate()
                .map { load().also(::writeCache) },
        )
    }.distinctUntilChanged().flowOn(Dispatchers.IO)

    private fun readCache(): List<AppEntry>? = try {
        if (!cacheFile.isFile) {
            null
        } else {
            DataInputStream(cacheFile.inputStream().buffered()).use { input ->
                if (input.readInt() != CACHE_VERSION) return null
                List(input.readInt()) {
                    AppEntry(
                        packageName = input.readUTF(),
                        activityName = input.readUTF(),
                        label = input.readUTF(),
                        isLeanback = input.readBoolean(),
                        isSystem = input.readBoolean(),
                    )
                }
            }
        }
    } catch (_: IOException) {
        null
    }

    private fun writeCache(apps: List<AppEntry>) {
        try {
            val temp = File(cacheFile.path + ".tmp")
            DataOutputStream(temp.outputStream().buffered()).use { out ->
                out.writeInt(CACHE_VERSION)
                out.writeInt(apps.size)
                for (app in apps) {
                    out.writeUTF(app.packageName)
                    out.writeUTF(app.activityName)
                    out.writeUTF(app.label)
                    out.writeBoolean(app.isLeanback)
                    out.writeBoolean(app.isSystem)
                }
            }
            temp.renameTo(cacheFile)
        } catch (_: IOException) {
            // Only a head start for the next launch; the fresh list is already on screen.
        }
    }

    private fun query(category: String): List<AppEntry> {
        val intent = Intent(Intent.ACTION_MAIN).addCategory(category)
        @Suppress("DEPRECATION") // The ResolveInfoFlags overload is API 33+.
        val results = pm.queryIntentActivities(intent, 0)
        return results.mapNotNull { info ->
            val activity = info.activityInfo ?: return@mapNotNull null
            if (!activity.enabled || !activity.exported) return@mapNotNull null
            AppEntry(
                packageName = activity.packageName,
                activityName = activity.name,
                label = info.loadLabel(pm).toString(),
                isLeanback = category == Intent.CATEGORY_LEANBACK_LAUNCHER,
                isSystem = activity.applicationInfo.flags and ApplicationInfo.FLAG_SYSTEM != 0,
            )
        }
    }

    private fun packageChanges(): Flow<Unit> = callbackFlow {
        val receiver = object : BroadcastReceiver() {
            override fun onReceive(context: Context, intent: Intent) {
                trySend(Unit)
            }
        }
        val filter = IntentFilter().apply {
            addAction(Intent.ACTION_PACKAGE_ADDED)
            addAction(Intent.ACTION_PACKAGE_REMOVED)
            addAction(Intent.ACTION_PACKAGE_CHANGED)
            addAction(Intent.ACTION_PACKAGE_REPLACED)
            addDataScheme("package")
        }
        // Package broadcasts come from the system, which still reaches a not-exported receiver.
        ContextCompat.registerReceiver(appContext, receiver, filter, ContextCompat.RECEIVER_NOT_EXPORTED)
        awaitClose { appContext.unregisterReceiver(receiver) }
    }

    private companion object {
        const val CACHE_VERSION = 1
    }
}
