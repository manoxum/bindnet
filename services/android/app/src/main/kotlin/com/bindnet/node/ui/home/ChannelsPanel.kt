package com.bindnet.node.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.core.Channel
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.peer.ChannelHealth
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.checkChannels
import com.bindnet.node.state.ChannelsState
import com.bindnet.node.state.checkChannels
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.Pill

/** Por onde este celular chega ao computador e o que responde agora. */
@Composable
fun ChannelsPanel(model: NodeViewModel, pairing: Pairing) {
    val state by model.node.channels.collectAsStateWithLifecycle()
    LaunchedEffect(pairing.route) { model.checkChannels() }
    Panel {
        PanelHeader(Icons.Radar, "Canais", summary(state, pairing.route.size)) {
            if (state.checking) CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.dp)
            else IconButton(model::checkChannels) { Icon(Icons.Refresh, "Testar de novo", Modifier.size(20.dp)) }
        }
        pairing.route.forEach { channel ->
            ChannelRow(channel, state.results.firstOrNull { it.channel == channel }, channel == state.active)
        }
        if (pairing.gateway.isEmpty()) {
            Text(
                "Sem gateway: fora da rede do computador não há por onde chegar a ele. Configure-o no painel, em Malha.",
                style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

private fun summary(state: ChannelsState, total: Int): String = when {
    state.results.isEmpty() -> "A testar…"
    else -> "${state.working} de $total a funcionar"
}

@Composable
private fun ChannelRow(channel: String, health: ChannelHealth?, active: Boolean) =
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        val gateway = Channel.isGateway(channel)
        val muted = MaterialTheme.colorScheme.onSurfaceVariant
        val color = when {
            health == null -> muted
            health.working -> MaterialTheme.colorScheme.primary
            else -> MaterialTheme.colorScheme.error
        }
        Box(Modifier.size(10.dp).background(color, CircleShape))
        Icon(if (gateway) Icons.Cloud else Icons.Wifi, null, Modifier.size(20.dp), muted)
        Column(Modifier.weight(1f)) {
            Text(Channel.host(channel), style = MaterialTheme.typography.bodyLarge)
            val state = health?.let { if (it.working) "Funciona · ${it.millis} ms" else it.reason } ?: "A testar…"
            Text("${if (gateway) "Internet" else "Rede local"} · $state", style = MaterialTheme.typography.bodySmall, color = if (health?.working == false) color else muted)
        }
        if (active) Pill("Em uso", color = MaterialTheme.colorScheme.primary)
    }
