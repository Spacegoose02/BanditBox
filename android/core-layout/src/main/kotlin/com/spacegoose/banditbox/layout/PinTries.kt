package com.spacegoose.banditbox.layout

/**
 * Slows down PIN guessing: after [FREE] wrong tries in a row each further one starts a wait,
 * twice as long every time, up to [MAX_WAIT_MS]. Counted per PIN, so typing a PIN someone does
 * know doesn't clear the count for one they are guessing.
 */
data class PinTries(val wrong: Int = 0, val waitUntilMs: Long = 0) {

    fun afterWrong(nowMs: Long): PinTries {
        val n = wrong + 1
        if (n < FREE) return PinTries(n)
        val wait = (FIRST_WAIT_MS shl (n - FREE).coerceAtMost(10)).coerceAtMost(MAX_WAIT_MS)
        return PinTries(n, nowMs + wait)
    }

    /** Milliseconds until the next try is allowed, or 0. Never over [MAX_WAIT_MS], even if the TV's clock was set back. */
    fun waitMs(nowMs: Long): Long = (waitUntilMs - nowMs).coerceIn(0, MAX_WAIT_MS)

    companion object {
        const val FREE = 5
        const val FIRST_WAIT_MS = 30_000L
        const val MAX_WAIT_MS = 15 * 60_000L
    }
}
