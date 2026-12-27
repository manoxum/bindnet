package com.bindnet.node.ui.computer

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.bindnet.node.core.control.Session
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.UiState
import com.bindnet.node.model.unpair
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.Tab
import com.bindnet.node.ui.control.ControlShortcut
import com.bindnet.node.ui.design.DetailRow
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.ScreenTitle
import com.bindnet.node.ui.home.ChannelsPanel
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

/** O computador emparelhado: identidade, sessões, canais, certificado e fim. */
@Composable
fun ComputerScreen(model: NodeViewModel, pairing: Pairing, ui: UiState, actions: NodeActions, open: (Tab) -> Unit) = Column(
    Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
    verticalArrangement = Arrangement.spacedBy(14.dp),
) {
    ScreenTitle(pairing.peerName.ifEmpty { "Computador" }, "O único computador que este celular usa.")
    Panel {
        PanelHeader(Icons.Computer, "Emparelhamento", if (pairing.usable()) "Ativo" else "Já não vale")
        DetailRow("Código", "${pairing.verificationCode} (igual ao do painel)")
        DetailRow("Válido até", pairing.expiresAt?.let(::date) ?: "sem prazo")
    }
    if (pairing.usable()) {
        // Três sessões independentes, cada uma com a sua validade e o seu fim.
        Panel(onClick = { open(Tab.SERVICES) }) {
            PanelHeader(Icons.Services, "Serviços", servicesSummary(pairing)) { Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
            Text("O que se oferece, por quanto tempo, e o fim só desta sessão definem-se no computador.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        ControlShortcut(model.control, Session.DISPLAY) { open(Tab.DISPLAY) }
        ControlShortcut(model.control, Session.CONTROL) { open(Tab.CONTROL) }
    }
    ChannelsPanel(model, pairing)
    if (ui.caInstalled) Panel { PanelHeader(Icons.Check, "Certificado instalado", "O navegador reconhece os serviços do computador.") }
    else CertificatePanel(ui, actions)
    UnpairButton(pairing.peerName, ui.busy, model::unpair)
}

private fun servicesSummary(pairing: Pairing): String = when (val count = pairing.services.size) {
    0 -> "O computador não está a oferecer serviços."
    1 -> "1 serviço oferecido."
    else -> "$count serviços oferecidos."
}

private fun date(value: String): String = runCatching {
    OffsetDateTime.parse(value).atZoneSameInstant(ZoneId.systemDefault()).format(DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT))
}.getOrDefault(value)

@Composable
private fun UnpairButton(peer: String, busy: Boolean, unpair: () -> Unit) {
    var asking by rememberSaveable { mutableStateOf(false) }
    TextButton({ asking = true }, Modifier.fillMaxWidth(), enabled = !busy) {
        Text("Desemparelhar", color = MaterialTheme.colorScheme.error)
    }
    if (asking) {
        AlertDialog(
            onDismissRequest = { asking = false },
            title = { Text("Desemparelhar de $peer?") },
            text = { Text("Os serviços e a VPN deixam de funcionar neste celular. Para voltar a usá-los é preciso um novo pedido.") },
            confirmButton = { TextButton({ asking = false; unpair() }) { Text("Desemparelhar") } },
            dismissButton = { TextButton({ asking = false }) { Text("Cancelar") } },
        )
    }
}
