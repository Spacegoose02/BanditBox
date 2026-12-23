package com.spacegoose.banditbox.ui

import android.text.format.DateUtils
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Surface
import androidx.tv.material3.Text
import com.spacegoose.banditbox.R
import com.spacegoose.banditbox.layout.PinHash
import kotlinx.coroutines.delay

private val DIGIT_KEYS = mapOf(
    Key.Zero to '0', Key.One to '1', Key.Two to '2', Key.Three to '3', Key.Four to '4',
    Key.Five to '5', Key.Six to '6', Key.Seven to '7', Key.Eight to '8', Key.Nine to '9',
    Key.NumPad0 to '0', Key.NumPad1 to '1', Key.NumPad2 to '2', Key.NumPad3 to '3', Key.NumPad4 to '4',
    Key.NumPad5 to '5', Key.NumPad6 to '6', Key.NumPad7 to '7', Key.NumPad8 to '8', Key.NumPad9 to '9',
)

/**
 * A 4-digit PIN pad. Works with the on-screen buttons or the remote's number keys.
 * [onPin] gets each complete PIN and returns false to reject it (the pad clears and says so).
 * While [waitMs] is above 0 (too many wrong tries) digits do nothing and the time left shows.
 */
@Composable
fun PinDialog(title: String, onPin: (String) -> Boolean, onDismiss: () -> Unit, waitMs: () -> Long = { 0L }) {
    var entered by remember { mutableStateOf("") }
    var wrong by remember { mutableStateOf(false) }
    var wait by remember { mutableLongStateOf(waitMs()) }
    LaunchedEffect(wait > 0) {
        while (wait > 0) {
            delay(500)
            wait = waitMs()
        }
    }
    val firstKey = remember { FocusRequester() }

    fun type(digit: Char) {
        if (wait > 0 || entered.length >= PinHash.PIN_LENGTH) return
        wrong = false
        entered += digit
        if (entered.length == PinHash.PIN_LENGTH) {
            if (!onPin(entered)) wrong = true
            wait = waitMs()
            entered = ""
        }
    }

    BanditDialog(onDismissRequest = onDismiss) {
        Surface(
            shape = RoundedCornerShape(16.dp),
            modifier = Modifier
                .width(360.dp)
                .onPreviewKeyEvent { event ->
                    val digit = DIGIT_KEYS[event.key] ?: return@onPreviewKeyEvent false
                    if (event.type == KeyEventType.KeyUp) type(digit)
                    true
                },
        ) {
            Column(
                modifier = Modifier.padding(20.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Text(text = title, style = MaterialTheme.typography.titleLarge)
                Text(
                    text = "●".repeat(entered.length) + "○".repeat(PinHash.PIN_LENGTH - entered.length),
                    style = MaterialTheme.typography.headlineMedium,
                )
                Text(
                    text = when {
                        wait > 0 -> stringResource(R.string.pin_wait, DateUtils.formatElapsedTime((wait + 999) / 1000))
                        wrong -> stringResource(R.string.pin_wrong)
                        else -> " "
                    },
                    color = MaterialTheme.colorScheme.error,
                    style = MaterialTheme.typography.bodyMedium,
                )
                listOf("123", "456", "789").forEachIndexed { rowIndex, digits ->
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        digits.forEachIndexed { i, d ->
                            val focus = if (rowIndex == 0 && i == 0) Modifier.focusRequester(firstKey) else Modifier
                            Button(onClick = { type(d) }, modifier = focus.size(72.dp, 48.dp)) { Text(d.toString()) }
                        }
                    }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Button(onClick = { entered = entered.dropLast(1) }, modifier = Modifier.size(72.dp, 48.dp)) { Text("⌫") }
                    Button(onClick = { type('0') }, modifier = Modifier.size(72.dp, 48.dp)) { Text("0") }
                    Button(onClick = onDismiss, modifier = Modifier.size(72.dp, 48.dp)) { Text("✕") }
                }
            }
        }
    }
    LaunchedEffect(Unit) { firstKey.requestFocus() }
}
