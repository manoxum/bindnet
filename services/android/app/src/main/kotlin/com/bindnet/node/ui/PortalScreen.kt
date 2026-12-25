package com.bindnet.node.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.FilledTonalIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.NodeViewModel
import com.bindnet.node.UiState
import com.bindnet.node.core.Pairing
import com.bindnet.node.core.PortalAccount
import com.bindnet.node.core.PortalQuota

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

@Composable
private fun VoucherPanel(busy: Boolean, redeem: (String) -> Unit, scan: () -> Unit) = Panel {
    var code by rememberSaveable { mutableStateOf("") }
    val send = { redeem(code); code = "" }
    PanelHeader(Icons.Ticket, "Adicionar crédito", "Escreva o código do voucher ou leia o QR do cartão.")
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        OutlinedTextField(
            code, { code = it.take(20) }, Modifier.weight(1f),
            placeholder = { Text("XXXX-XXXX-XXXX") }, singleLine = true, shape = MaterialTheme.shapes.medium,
            textStyle = MaterialTheme.typography.titleMedium.copy(fontFamily = FontFamily.Monospace),
            keyboardOptions = KeyboardOptions(KeyboardCapitalization.Characters, autoCorrectEnabled = false, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = { if (code.isNotBlank() && !busy) send() }),
        )
        FilledTonalIconButton(scan, Modifier.size(54.dp), enabled = !busy, shape = MaterialTheme.shapes.medium) {
            Icon(Icons.QrCode, "Ler QR do voucher", Modifier.size(22.dp))
        }
    }
    PrimaryButton("Resgatar crédito", Icons.Ticket, enabled = !busy && code.isNotBlank(), onClick = send)
}

private fun modality(type: String) = when (type) {
    "credit" -> "Crédito pré-pago"
    "quota" -> "Cota de dados"
    "time" -> "Por tempo"
    else -> "Sem limite de crédito"
}
