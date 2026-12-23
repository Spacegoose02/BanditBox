package com.spacegoose.banditbox

import android.content.Context
import com.spacegoose.banditbox.layout.PinHash
import com.spacegoose.banditbox.layout.PinTries

/** Checks PINs and makes a guesser wait (see [PinTries]). Kept on this TV, so a restart doesn't clear it. */
class PinGuard(context: Context) {
    private val prefs = context.applicationContext.getSharedPreferences("pin_tries", Context.MODE_PRIVATE)

    /** Milliseconds until a PIN for any of [hashes] may be tried, or 0. */
    fun waitMs(hashes: List<String>, nowMs: Long = System.currentTimeMillis()): Long =
        hashes.maxOfOrNull { tries(it).waitMs(nowMs) } ?: 0

    /** True when [pin] matches one of [hashes]. A wrong one counts against all of them. */
    fun check(pin: String, hashes: List<String>, nowMs: Long = System.currentTimeMillis()): Boolean {
        if (waitMs(hashes, nowMs) > 0) return false
        val match = hashes.firstOrNull { PinHash.verify(pin, it) }
        val edit = prefs.edit()
        if (match != null) {
            edit.remove(WRONG + match).remove(UNTIL + match)
        } else {
            for (h in hashes) {
                val next = tries(h).afterWrong(nowMs)
                edit.putInt(WRONG + h, next.wrong).putLong(UNTIL + h, next.waitUntilMs)
            }
        }
        edit.apply()
        return match != null
    }

    private fun tries(hash: String) = PinTries(prefs.getInt(WRONG + hash, 0), prefs.getLong(UNTIL + hash, 0))

    private companion object {
        const val WRONG = "wrong_"
        const val UNTIL = "until_"
    }
}
