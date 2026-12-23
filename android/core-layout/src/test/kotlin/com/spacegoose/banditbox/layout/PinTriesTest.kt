package com.spacegoose.banditbox.layout

import org.junit.Assert.assertEquals
import org.junit.Test

class PinTriesTest {
    private fun wrong(times: Int, now: Long = 1_000_000L) = (1..times).fold(PinTries()) { t, _ -> t.afterWrong(now) }

    @Test
    fun theFirstFewWrongTriesDontWait() {
        assertEquals(0, wrong(4).waitMs(1_000_000L))
    }

    @Test
    fun theWaitDoublesUpToALimit() {
        assertEquals(30_000L, wrong(5).waitMs(1_000_000L))
        assertEquals(60_000L, wrong(6).waitMs(1_000_000L))
        assertEquals(PinTries.MAX_WAIT_MS, wrong(10).waitMs(1_000_000L))
        assertEquals(PinTries.MAX_WAIT_MS, wrong(5000).waitMs(1_000_000L))
    }

    @Test
    fun theWaitRunsOutAndAClockSetBackDoesntExtendIt() {
        assertEquals(0, wrong(5).waitMs(1_030_000L))
        assertEquals(PinTries.MAX_WAIT_MS, wrong(5).waitMs(-900_000_000L))
    }
}
