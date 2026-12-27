package com.bindnet.node.ui.control

import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.gestures.waitForUpOrCancellation
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.bindnet.node.control.ControlViewModel
import com.bindnet.node.control.hold
import com.bindnet.node.control.key
import com.bindnet.node.core.control.input.Hold
import com.bindnet.node.core.control.input.Keys
import com.bindnet.node.ui.design.Icons

private val special = listOf(
    "Esc" to Keys.ESC, "Tab" to Keys.TAB, "←" to Keys.LEFT, "↑" to Keys.UP, "↓" to Keys.DOWN, "→" to Keys.RIGHT,
    "Enter" to Keys.ENTER, "⌫" to Keys.BACKSPACE, "Del" to Keys.DELETE, "Home" to Keys.HOME, "End" to Keys.END,
    "PgUp" to Keys.PAGE_UP, "PgDn" to Keys.PAGE_DOWN, "Ins" to Keys.INSERT,
) + (1..12).map { "F$it" to Keys.function(it) }

/** Teclas que o teclado do Android não tem; as modificadoras ficam à esquerda. */
@Composable
fun KeyRow(model: ControlViewModel, modifiers: Map<Int, Hold>) = Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), Arrangement.spacedBy(6.dp)) {
    ControlViewModel.MODIFIERS.forEach { (code, label) -> KeyButton(label, code, model, modifiers[code] ?: Hold.OFF) }
    special.forEach { (label, code) -> KeyButton(label, code, model) }
}

@Composable
fun MediaRow(model: ControlViewModel) = Row(Modifier.fillMaxWidth(), Arrangement.spacedBy(6.dp)) {
    MediaButton(Icons.Mute, "Sem som", Keys.MUTE, model, Modifier.weight(1f))
    MediaButton(Icons.VolumeDown, "Baixar o volume", Keys.VOLUME_DOWN, model, Modifier.weight(1f))
    MediaButton(Icons.VolumeUp, "Subir o volume", Keys.VOLUME_UP, model, Modifier.weight(1f))
    MediaButton(Icons.Previous, "Anterior", Keys.PREVIOUS, model, Modifier.weight(1f))
    MediaButton(Icons.Play, "Reproduzir ou pausar", Keys.PLAY_PAUSE, model, Modifier.weight(1f))
    MediaButton(Icons.Next, "Seguinte", Keys.NEXT, model, Modifier.weight(1f))
}

@Composable
private fun KeyButton(label: String, code: Int, model: ControlViewModel, hold: Hold = Hold.OFF) {
    val colors = MaterialTheme.colorScheme
    val (background, content) = when (hold) {
        Hold.OFF -> colors.surfaceContainerHigh to colors.onSurface
        Hold.ONCE -> colors.primaryContainer to colors.onPrimaryContainer
        Hold.LOCKED -> colors.primary to colors.onPrimary
    }
    KeyBox(label, code, model, background, Modifier.widthIn(min = 46.dp)) {
        Text(label, Modifier.padding(horizontal = 10.dp), style = MaterialTheme.typography.labelLarge, color = content, maxLines = 1)
    }
}

@Composable
private fun MediaButton(icon: ImageVector, label: String, code: Int, model: ControlViewModel, modifier: Modifier) =
    KeyBox(label, code, model, MaterialTheme.colorScheme.surfaceContainerHigh, modifier) { Icon(icon, null, Modifier.size(18.dp)) }

/** Um toque é uma tecla; manter repete, como num teclado. As modificadoras só alternam. */
@Composable
private fun KeyBox(label: String, code: Int, model: ControlViewModel, color: Color, modifier: Modifier, content: @Composable () -> Unit) = Box(
    modifier.height(42.dp).clip(MaterialTheme.shapes.small).background(color)
        .semantics { contentDescription = label; onClick { model.key(code); true } }
        .pointerInput(code) {
            var held = false
            detectTapGestures(
                onPress = {
                    tryAwaitRelease()
                    if (held) model.hold(code, false)
                    held = false
                },
                onLongPress = {
                    if (ControlViewModel.MODIFIERS.any { it.first == code }) model.key(code)
                    else {
                        held = true
                        model.hold(code, true)
                    }
                },
                onTap = { model.key(code) },
            )
        },
    Alignment.Center,
) { content() }

/** Botões do rato: ficam premidos enquanto o dedo lá está, para arrastar com outro. */
@Composable
fun MouseButtons(model: ControlViewModel) = Row(Modifier.fillMaxWidth(), Arrangement.spacedBy(8.dp)) {
    MouseButton("Esquerdo", Keys.LEFT_BUTTON, model, Modifier.weight(1f))
    MouseButton("Direito", Keys.RIGHT_BUTTON, model, Modifier.weight(1f))
}

@Composable
private fun MouseButton(label: String, code: Int, model: ControlViewModel, modifier: Modifier) {
    var pressed by remember { mutableStateOf(false) }
    val color = if (pressed) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surfaceContainerHigh
    Box(
        modifier.height(56.dp).clip(MaterialTheme.shapes.medium).background(color).pointerInput(code) {
            awaitEachGesture {
                awaitFirstDown().consume()
                pressed = true
                model.button(code, true)
                try {
                    waitForUpOrCancellation()
                } finally {
                    pressed = false
                    model.button(code, false)
                }
            }
        },
        Alignment.Center,
    ) { Text(label, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant) }
}
