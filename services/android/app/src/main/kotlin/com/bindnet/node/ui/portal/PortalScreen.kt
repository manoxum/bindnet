package com.bindnet.node.ui.portal

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.portal.PortalAccount
import com.bindnet.node.core.portal.PortalQuota
import com.bindnet.node.core.portal.markRead
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.UiState
import com.bindnet.node.model.markRead
import com.bindnet.node.model.redeem
import com.bindnet.node.model.refreshPortal
import com.bindnet.node.state.markRead
import com.bindnet.node.state.refreshPortal
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.DetailRow
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.ScreenTitle
import com.bindnet.node.ui.design.SecondaryButton

/** O portal do hotspot: saldo, cotas, vouchers e avisos deste celular. */
@Composable
fun PortalScreen(model: NodeViewModel, pairing: Pairing, ui: UiState, actions: NodeActions) {
    val portal by model.node.portal.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { model.refreshPortal() }
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        ScreenTitle("Wi-Fi do Bindnet", "O portal do hotspot de ${pairing.peerName}, sem abrir o navegador.")
        val view = portal
        val account = view?.me
        when {
            account != null && view.connected -> {
                PortalMessages(view.messages, ui.busy, model::markRead)
                AccountPanel(account)
                VoucherPanel(ui.busy, model::redeem, actions.scanVoucher)
                MovementsPanel(view.history)
            }
            view == null -> Panel {
                PanelHeader(Icons.Wifi, "Portal", ui.portalError.ifEmpty { "A perguntar ao computador…" })
                if (ui.portalError.isNotEmpty()) SecondaryButton("Tentar de novo", Icons.Refresh, onClick = model::refreshPortal)
            }
            else -> Panel {
                PanelHeader(
                    Icons.Wifi, "Fora do Wi-Fi do Bindnet",
                    "O saldo, os vouchers e os avisos aparecem aqui quando o celular estiver ligado ao hotspot de ${pairing.peerName}.",
                    MaterialTheme.colorScheme.onSurfaceVariant,
                )
                SecondaryButton("Verificar de novo", Icons.Refresh, onClick = model::refreshPortal)
            }
        }
    }
}

@Composable
private fun AccountPanel(account: PortalAccount) = Panel {
    val tint = if (account.blocked) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary
    val state = when {
        account.blockedByCredit -> "À espera de recarga"
        account.blocked -> "Ligação restrita"
        else -> "Ligado à rede"
    }
    PanelHeader(Icons.Wifi, state, account.alias.ifEmpty { account.mac }, tint)
    if (account.limitType == "credit") {
        Row(verticalAlignment = Alignment.Bottom, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            val (value, unit) = dataSize(account.balanceBytes)
            Text(value, Modifier.alignByBaseline(), style = MaterialTheme.typography.displayMedium)
            Text("$unit disponíveis", Modifier.alignByBaseline(), style = MaterialTheme.typography.titleMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    } else if (!account.blocked) {
        Text("Navegação libertada", style = MaterialTheme.typography.headlineSmall)
    }
    account.quotaPeriods.forEach { QuotaBar(it) }
    DetailRow("Modalidade", modality(account.limitType))
    if (account.profileName.isNotEmpty()) DetailRow("Perfil", account.profileName)
}

@Composable
private fun QuotaBar(quota: PortalQuota) = Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
    val label = when (quota.periodType) {
        "daily" -> "Hoje"
        "weekly" -> "Esta semana"
        else -> "Este mês"
    }
    Row(Modifier.fillMaxWidth(), Arrangement.SpaceBetween) {
        Text(label, style = MaterialTheme.typography.bodyMedium)
        Text(
            "${dataText(quota.usedBytes)} de ${dataText(quota.quotaBytes)}",
            style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
    LinearProgressIndicator(
        progress = { if (quota.quotaBytes > 0) (quota.usedBytes.toFloat() / quota.quotaBytes).coerceIn(0f, 1f) else 0f },
        modifier = Modifier.fillMaxWidth(),
        color = if (quota.blocked) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary,
    )
}

private fun modality(type: String) = when (type) {
    "credit" -> "Crédito pré-pago"
    "quota" -> "Cota de dados"
    "time" -> "Por tempo"
    else -> "Sem limite de crédito"
}
