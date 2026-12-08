package com.spacegoose.banditbox.ui

import android.content.Intent
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import com.spacegoose.banditbox.R
import com.spacegoose.banditbox.guard.Guard
import com.spacegoose.banditbox.system.SystemShortcuts

/**
 * The quick settings panel: the few things people change from the couch, one press away.
 * Android doesn't let a launcher switch picture or sound modes itself, so those open the
 * TV's own pages for them.
 */
@Composable
internal fun QuickSettingsDialog(ctx: OverlayContext) {
    val close = { ctx.show(null) }
    // On a kids profile this sits behind the parent PIN, so let the guard keep settings open.
    val openSystem = { intents: List<Intent> -> close(); Guard.allowSettings(); ctx.deps.launch(intents) }
    ChoiceDialog(
        title = stringResource(R.string.quick_settings),
        choices = listOfNotNull(
            Choice(stringResource(R.string.qs_picture)) { openSystem(SystemShortcuts.display) },
            Choice(stringResource(R.string.qs_sound)) { openSystem(SystemShortcuts.sound) },
            Choice(sleepTimerLabel()) { ctx.show(Overlay.SleepTimer) },
            if (ctx.inputs.isNotEmpty() && !ctx.isKids) Choice(stringResource(R.string.inputs)) { ctx.show(Overlay.Inputs) } else null,
            if (!ctx.isKids) Choice(stringResource(R.string.network_settings)) { openSystem(SystemShortcuts.network) } else null,
            if (ctx.profiles.size > 1) Choice(stringResource(R.string.switch_profile)) { close(); ctx.profile.showPicker() } else null,
            ctx.startScreensaver?.let { start -> Choice(stringResource(R.string.qs_screensaver_now)) { close(); start() } },
        ),
        onDismiss = close,
    )
}

/** One line in the top bar's notifications. [onOpen] is where pressing it goes, if anywhere. */
class Notice(val key: String, val text: String, val onOpen: (() -> Unit)?)

/** The notifications, newest problems first. Pressing one opens what fixes it. */
@Composable
internal fun NoticesDialog(ctx: OverlayContext) {
    val close = { ctx.show(null) }
    val hasInstalls = ctx.notices.any { it.key.startsWith(INSTALL_NOTICE_PREFIX) }
    ChoiceDialog(
        title = stringResource(R.string.notices),
        choices = ctx.notices.map { notice ->
            Choice(notice.text) {
                val open = notice.onOpen
                if (open == null) close() else open()
            }
        } + listOfNotNull(
            if (hasInstalls) Choice(stringResource(R.string.notice_clear)) { ctx.clearInstallNotices(); close() } else null,
        ),
        onDismiss = close,
    )
}

/** Install outcomes are keyed with this prefix; they are the ones the user can clear. */
internal const val INSTALL_NOTICE_PREFIX = "install:"
