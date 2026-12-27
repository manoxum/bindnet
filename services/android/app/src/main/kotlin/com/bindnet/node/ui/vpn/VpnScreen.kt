package com.bindnet.node.ui.vpn

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.VpnGrant
import com.bindnet.node.core.vpn.VpnStatus
import com.bindnet.node.core.vpn.requestVpn
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.UiState
import com.bindnet.node.model.choose
import com.bindnet.node.model.refreshVpn
import com.bindnet.node.model.requestVpn
import com.bindnet.node.model.setServerVpn
import com.bindnet.node.state.NodeState
import com.bindnet.node.state.requestVpn
import com.bindnet.node.ui.design.DetailRow
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.PrimaryButton
import com.bindnet.node.ui.design.ScreenTitle
import com.bindnet.node.ui.design.SecondaryButton
import com.bindnet.node.vpn.BindnetVpnService

/** Internet deste celular pela VPN que o computador cria. */
@Composable
fun VpnScreen(model: NodeViewModel, state: NodeState, pairing: Pairing, ui: UiState) {
    val grant by model.node.vpnGrant.collectAsStateWithLifecycle()
    val connection by BindnetVpnService.connection.collectAsStateWithLifecycle()
    var choosing by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { model.refreshVpn() }
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        ScreenTitle("VPN do servidor", "A internet deste celular sai por uma VPN criada em ${pairing.peerName}.")
        val current = grant
        when {
            current == null -> VpnUnknown(ui) { model.refreshVpn() }
            current.state == VpnGrant.ALLOWED || state.serverVpn -> {
                VpnSwitch(state.serverVpn, connection.vpn, ui.busy, model::setServerVpn)
                CountryPanel(current, ui.busy) { choosing = true }
                Text(
                    "Se a VPN cair, a internet do celular fica em pausa até voltar: nada sai pela rede normal. A rede local continua acessível.",
                    Modifier.padding(horizontal = 4.dp), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            else -> VpnRequest(current, pairing, ui.busy, { choosing = true }) { model.requestVpn(current.country) }
        }
    }
    grant?.takeIf { choosing }?.let {
        CountryPicker(it.countries, it.country, { choosing = false }) { country ->
            choosing = false
            model.requestVpn(country)
        }
    }
}

@Composable
private fun VpnUnknown(ui: UiState, retry: () -> Unit) = Panel {
    PanelHeader(Icons.Shield, "Estado da VPN", ui.vpnError.ifEmpty { "A perguntar ao computador…" })
    if (ui.vpnError.isNotEmpty()) SecondaryButton("Tentar de novo", Icons.Refresh, onClick = retry)
}

@Composable
private fun VpnSwitch(on: Boolean, status: VpnStatus?, busy: Boolean, change: (Boolean) -> Unit) = Panel {
    val text = when {
        !on -> "Desligada: a internet sai pela rede normal."
        status == null -> "Ligue o Bindnet para a usar."
        status.ready -> "Protegido"
        else -> status.error.ifEmpty { "A preparar a saída no servidor…" }
    }
    PanelHeader(Icons.Shield, if (on) "VPN ligada" else "VPN", text) { Switch(on, change, enabled = !busy) }
    if (on && status?.ready == true) {
        Text("${countryFlag(status.country)}  ${countryName(status.country)}", style = MaterialTheme.typography.headlineSmall)
        DetailRow("IP de saída", status.exitIp.ifEmpty { "a confirmar" })
        status.roundTripMs?.let { DetailRow("Até ao computador", "$it ms") }
    }
}

@Composable
private fun CountryPanel(grant: VpnGrant, busy: Boolean, choose: () -> Unit) {
    if (!grant.choose) return Panel { PanelHeader(Icons.Globe, "Saída fixada", "O dono do computador escolheu por onde sai esta VPN.") }
    Panel(onClick = { if (!busy) choose() }) {
        PanelHeader(Icons.Globe, "País", "${countryFlag(grant.country)} ${countryName(grant.country)}") {
            Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
private fun VpnRequest(grant: VpnGrant, pairing: Pairing, busy: Boolean, choose: () -> Unit, request: () -> Unit) {
    if (grant.state == VpnGrant.REQUESTED) return Panel {
        PanelHeader(Icons.Shield, "Pedido enviado", "Falta permitir no painel de ${pairing.peerName}, em Bindnets → este celular.")
    }
    CountryPanel(grant.copy(choose = true), busy, choose)
    Panel {
        val refused = grant.state == VpnGrant.DENIED
        PanelHeader(
            Icons.Key, if (refused) "Sem permissão" else "Pedir ao dono",
            if (refused) "O dono do computador não permitiu a VPN a este celular." else "O dono recebe um aviso no painel e decide.",
        )
        PrimaryButton(if (refused) "Pedir de novo" else "Pedir VPN", Icons.Shield, enabled = !busy, onClick = request)
    }
}
