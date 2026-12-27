package com.bindnet.node.ui.control

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.control.ControlViewModel
import com.bindnet.node.control.RemoteState
import com.bindnet.node.core.control.input.Touchpad
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.PrimaryButton
import com.bindnet.node.ui.design.SecondaryButton

/** O celular como touchpad e teclado do computador, ou a ver o ecrã dele. */
@Composable
fun ControlScreen(model: ControlViewModel, leave: () -> Unit, onViewing: (Boolean, Boolean) -> Unit) {
    val state by model.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val keyboard = remember { SoftKeyboard(context, model::keys) }
    LaunchedEffect(state.viewing, state.view.monitor) { onViewing(state.viewing, state.view.monitor) }
    AskBluetooth()
    Box(Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background)) {
        AndroidView({ keyboard }, Modifier.size(1.dp))
        when {
            state.over -> Over(leave)
            state.viewing -> RemoteView(model, state, keyboard)
            !state.controls -> AwaitMonitor(state, leave)
            else -> Pad(model, state, keyboard, leave)
        }
    }
}

/** Só monitor: espera que o computador o peça. */
@Composable
private fun AwaitMonitor(state: RemoteState, leave: () -> Unit) = Column(
    Modifier.fillMaxSize().safeDrawingPadding().padding(24.dp),
    verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
    horizontalAlignment = Alignment.CenterHorizontally,
) {
    Icon(Icons.Monitor, null, Modifier.size(48.dp), MaterialTheme.colorScheme.primary)
    Text("Monitor extra", style = MaterialTheme.typography.titleLarge)
    LinkPill(state.link)
    Text(
        if (state.link == null) "À procura do computador…\n\nEle precisa do programa Bindnet aberto e de estar na mesma rede ou ligado por cabo."
        else "No computador: Ecrãs → este celular → Projetar (ou Monitor extra → Usar, no Bindnet da bandeja).",
        textAlign = TextAlign.Center, color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
    SecondaryButton("Voltar", onClick = leave)
}

@Composable
private fun Pad(model: ControlViewModel, state: RemoteState, keyboard: SoftKeyboard, leave: () -> Unit) = Column(
    Modifier.fillMaxSize().safeDrawingPadding().imePadding().padding(12.dp),
    verticalArrangement = Arrangement.spacedBy(8.dp),
) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        IconButton(leave) { Icon(Icons.Back, "Voltar") }
        Text(state.computer?.name.orEmpty().ifEmpty { "Computador" }, Modifier.weight(1f), style = MaterialTheme.typography.titleLarge, maxLines = 1, overflow = TextOverflow.Ellipsis)
        LinkPill(state.link)
    }
    val pad = remember(model) { Touchpad(model) }
    ReleaseOnLeave(pad)
    Surface(Modifier.fillMaxWidth().weight(1f), MaterialTheme.shapes.large, MaterialTheme.colorScheme.surfaceContainerLow, border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant)) {
        Box(Modifier.fillMaxSize().touches(pad).padding(24.dp), Alignment.Center) {
            Text(hint(state), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center)
        }
    }
    PointerSpeedRow(model.pointerSpeed)
    MouseButtons(model)
    KeyRow(model, state.modifiers)
    MediaRow(model)
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        SecondaryButton("Enviar cópia", Icons.Up, Modifier.weight(1f), onClick = model.clipboard::push)
        SecondaryButton("Trazer cópia", Icons.Down, Modifier.weight(1f), onClick = model.clipboard::pull)
    }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        PrimaryButton("Teclado", Icons.Keyboard, Modifier.weight(1f), onClick = keyboard::open)
        if (state.screen) PrimaryButton("Ver ecrã", Icons.Monitor, Modifier.weight(1f)) { model.watch(true) }
    }
}

private fun hint(state: RemoteState): String = when {
    state.link == null -> "À procura do computador…\n\nEle precisa do programa Bindnet aberto, com a sessão iniciada, e de estar na mesma rede ou ligado por cabo."
    state.computer?.accepts == false -> "O computador ainda não deixa controlar. Confirme lá o pedido do sistema."
    else -> "Um dedo move, um toque clica\nDois dedos rolam ou fazem o clique direito\nManter, ou tocar e voltar a tocar, arrasta"
}
