package com.spacegoose.banditbox.guard

/**
 * Lets a kids profile into Android's settings once, after a parent typed the PIN in BanditBox.
 *
 * [grant] arms the pass for [armMs], long enough for the settings screen to open. The first
 * settings window seen in that time starts the visit, and the visit lasts until BanditBox or
 * another app comes to the front: pressing Back or Home out of settings ends it, so the next
 * trip into settings needs the PIN again. Keyboards and system dialogs that settings opens
 * (the Wi-Fi password entry, for example) don't end it.
 */
class SettingsPass(private val armMs: Long = DEFAULT_ARM_MS) {
    private var armedUntilMs = 0L
    private var visiting = false

    /** The parent PIN was just typed and BanditBox is about to open a settings screen. */
    fun grant(nowMs: Long) {
        armedUntilMs = nowMs + armMs
        visiting = false
    }

    fun revoke() {
        armedUntilMs = 0L
        visiting = false
    }

    /** True when [pkg] may stay in front because of the pass. Changes nothing. */
    fun covers(pkg: String, nowMs: Long): Boolean =
        pkg in KidsGate.PASS_PACKAGES && (visiting || nowMs < armedUntilMs)

    /**
     * A window from [pkg] came to the front. [isApp] is true for BanditBox and apps with a
     * launcher entry. Returns true when the pass lets [pkg] stay.
     */
    fun onWindow(pkg: String, isApp: Boolean, nowMs: Long): Boolean {
        if (pkg in KidsGate.PASS_PACKAGES) {
            if (!covers(pkg, nowMs)) return false
            visiting = true
            armedUntilMs = 0L
            return true
        }
        // Left settings for the launcher or an app: the visit is over.
        if (isApp && visiting) revoke()
        return false
    }

    companion object {
        const val DEFAULT_ARM_MS = 60_000L
    }
}
