package com.spacegoose.banditbox.guard

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SettingsPassTest {
    private val self = "com.spacegoose.banditbox"
    private val settings = "com.android.tv.settings"

    @Test
    fun noPassMeansSettingsStayBlocked() {
        val pass = SettingsPass()
        assertFalse(pass.onWindow(settings, isApp = false, nowMs = 0))
        assertFalse(pass.covers(settings, 0))
    }

    @Test
    fun aGrantLetsSettingsOpenAndStayOpen() {
        val pass = SettingsPass(armMs = 1_000)
        pass.grant(nowMs = 0)
        // BanditBox's own dialog closing right after the PIN doesn't use up the pass.
        assertFalse(pass.onWindow(self, isApp = true, nowMs = 10))
        assertTrue(pass.onWindow(settings, isApp = true, nowMs = 500))
        // The Wi-Fi password keyboard pops up; settings is still allowed well after the arm time.
        assertFalse(pass.onWindow("com.google.android.inputmethod.latin", isApp = false, nowMs = 5_000))
        assertTrue(pass.onWindow(settings, isApp = true, nowMs = 60_000))
        assertTrue(pass.covers(settings, 120_000))
    }

    @Test
    fun leavingSettingsEndsThePass() {
        val pass = SettingsPass(armMs = 1_000)
        pass.grant(nowMs = 0)
        assertTrue(pass.onWindow(settings, isApp = false, nowMs = 100))
        pass.onWindow(self, isApp = true, nowMs = 200)
        assertFalse(pass.onWindow(settings, isApp = false, nowMs = 300))
    }

    @Test
    fun anUnusedGrantRunsOut() {
        val pass = SettingsPass(armMs = 1_000)
        pass.grant(nowMs = 0)
        assertFalse(pass.onWindow(settings, isApp = false, nowMs = 1_000))
    }

    @Test
    fun thePlayStoreIsNeverCovered() {
        val pass = SettingsPass()
        pass.grant(nowMs = 0)
        assertFalse(pass.onWindow("com.android.vending", isApp = true, nowMs = 10))
    }
}
