package com.bindnet.node.ui.home

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.bindnet.node.core.Channel
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.state.ChannelsState
import com.bindnet.node.state.NodeState
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.services.ServiceCard
import com.bindnet.node.ui.vpn.countryFlag
import com.bindnet.node.ui.vpn.countryName
import com.bindnet.node.vpn.Connection

@Composable
internal fun ChannelsShortcut(state: ChannelsState, pairing: Pairing, open: () -> Unit) {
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
internal fun VpnShortcut(state: NodeState, connection: Connection, open: () -> Unit) {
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
internal fun QuickServices(state: NodeState, pairing: Pairing, actions: NodeActions, seeAll: () -> Unit) {
    val quick = pairing.services.sortedByDescending { it in state.favorites }.take(3)
    Row(Modifier.fillMaxWidth().padding(start = 4.dp, top = 6.dp), Arrangement.SpaceBetween, Alignment.CenterVertically) {
        Text(if (state.favorites.isEmpty()) "Serviços" else "Favoritos", style = MaterialTheme.typography.titleLarge)
        androidx.compose.material3.TextButton(seeAll) { Text("Ver todos") }
    }
    if (quick.isEmpty()) Text("O computador ainda não libertou serviços para este celular.", color = MaterialTheme.colorScheme.onSurfaceVariant)
    quick.forEach { ServiceCard(it, it in state.favorites, null, actions.openService) }
}
