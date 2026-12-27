package com.bindnet.node.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.ChannelsState
import com.bindnet.node.NodeState
import com.bindnet.node.NodeViewModel
import com.bindnet.node.UiState
import com.bindnet.node.core.control.Session
import com.bindnet.node.core.Channel
import com.bindnet.node.core.Link
import com.bindnet.node.core.Pairing
import com.bindnet.node.countryFlag
import com.bindnet.node.countryName
import com.bindnet.node.vpn.BindnetVpnService
import com.bindnet.node.vpn.Connection

/** Início: a ligação, o que falta configurar e os atalhos. */
@Composable
fun HomeScreen(model: NodeViewModel, state: NodeState, pairing: Pairing, ui: UiState, actions: NodeActions, go: (Tab) -> Unit) {
    val connection by BindnetVpnService.connection.collectAsStateWithLifecycle()
    val error by model.node.contactError.collectAsStateWithLifecycle()
    val channels by model.node.channels.collectAsStateWithLifecycle()
    val portal by model.node.portal.collectAsStateWithLifecycle()
    val files by model.files.state.collectAsStateWithLifecycle()
    val link by model.node.link.collectAsStateWithLifecycle()
    val problem = when {
        pairing.ended.isNotEmpty() -> "Emparelhamento terminado: ${pairing.ended}."
        !pairing.usable() -> "A validade deste emparelhamento acabou."
        else -> error
    }
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Hero(connection, pairing, problem, link, actions)
        FilesShortcut(files) { go(Tab.FILES) }
        if (pairing.usable()) ControlShortcut(model.control, Session.CONTROL) { go(Tab.CONTROL) }
        ChannelsShortcut(channels, pairing) { go(Tab.COMPUTER) }
        portal?.let { PortalMessages(it.messages, ui.busy, model::markRead) }
        if (portal?.me?.blocked == true) BlockedPanel { go(Tab.PORTAL) }
        if (!ui.caInstalled) CertificatePanel(ui, actions)
        if (ui.privateDns) PrivateDnsPanel(actions)
        if (connection.running) TrafficPanel(connection)
        VpnShortcut(state, connection) { go(Tab.VPN) }
        QuickServices(state, pairing, actions) { go(Tab.SERVICES) }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Hero(connection: Connection, pairing: Pairing, problem: String, link: Link?, actions: NodeActions) = Column(
    Modifier.fillMaxWidth().padding(top = 8.dp),
    horizontalAlignment = Alignment.CenterHorizontally,
    verticalArrangement = Arrangement.spacedBy(6.dp),
) {
    val waiting = connection.running && (problem.isNotEmpty() || connection.vpn?.ready == false)
    val orb = if (!connection.running) OrbState.OFF else if (waiting) OrbState.WAITING else OrbState.ON
    ConnectionOrb(orb, connection.running || pairing.usable()) { if (connection.running) actions.disconnect() else actions.connect() }
    AnimatedContent(orb, label = "estado") { shown ->
        Text(
            when (shown) {
                OrbState.OFF -> "Desligado"
                OrbState.WAITING -> "A ligar…"
                OrbState.ON -> "Ligado"
            },
            Modifier.fillMaxWidth(), style = MaterialTheme.typography.headlineMedium, textAlign = TextAlign.Center,
        )
    }
    Text(
        if (connection.running) pairing.peerName else "Toque no logótipo para ligar a ${pairing.peerName}",
        style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center,
    )
    if (problem.isNotEmpty()) {
        Text(problem, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.error, textAlign = TextAlign.Center)
    }
    FlowRow(Modifier.padding(top = 6.dp), horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally)) {
        if (link != null && problem.isEmpty()) {
            val gateway = Channel.isGateway(link.channel)
            Pill(if (gateway) "Pela internet" else "Rede local", if (gateway) Icons.Cloud else Icons.Wifi, MaterialTheme.colorScheme.primary)
            Pill("${link.millis} ms")
        }
        Pill("${pairing.services.size} serviços")
    }
}

@Composable
private fun ChannelsShortcut(state: ChannelsState, pairing: Pairing, open: () -> Unit) {
    val working = state.results.filter { it.working }.joinToString { if (Channel.isGateway(it.channel)) "internet" else "rede local" }
    val text = when {
        state.results.isEmpty() -> "A testar os ${pairing.route.size} canais…"
        state.working == 0 -> "Nenhum dos ${pairing.route.size} canais responde."
        else -> "${state.working} de ${pairing.route.size} a funcionar: $working"
    }
    val tint = if (state.results.isNotEmpty() && state.working == 0) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary
    Panel(onClick = open) {
        PanelHeader(Icons.Radar, "Canais", text, tint) { Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
    }
}

@Composable
private fun VpnShortcut(state: NodeState, connection: Connection, open: () -> Unit) {
    val vpn = connection.vpn
    val text = when {
        vpn?.ready == true -> "${countryFlag(vpn.country)} ${countryName(vpn.country)} · ${vpn.exitIp}"
        vpn != null -> vpn.error.ifEmpty { "A preparar a saída…" }
        state.serverVpn -> "Ativa-se quando a ligação estiver ligada."
        else -> "Navegar pela VPN do computador."
    }
    Panel(onClick = open) {
        PanelHeader(Icons.Shield, "VPN do servidor", text) { Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
    }
}

@Composable
private fun QuickServices(state: NodeState, pairing: Pairing, actions: NodeActions, seeAll: () -> Unit) {
    val quick = pairing.services.sortedByDescending { it in state.favorites }.take(3)
    Row(Modifier.fillMaxWidth().padding(start = 4.dp, top = 6.dp), Arrangement.SpaceBetween, Alignment.CenterVertically) {
        Text(if (state.favorites.isEmpty()) "Serviços" else "Favoritos", style = MaterialTheme.typography.titleLarge)
        androidx.compose.material3.TextButton(seeAll) { Text("Ver todos") }
    }
    if (quick.isEmpty()) Text("O computador ainda não libertou serviços para este celular.", color = MaterialTheme.colorScheme.onSurfaceVariant)
    quick.forEach { ServiceCard(it, it in state.favorites, null, actions.openService) }
}
