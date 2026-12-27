package com.bindnet.node.ui.pairing

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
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
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.core.pairing.ComputerRequest
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.Proposal
import com.bindnet.node.model.UiState
import com.bindnet.node.model.unpair
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.SecondaryButton
import com.bindnet.node.ui.home.ConnectionOrb
import com.bindnet.node.ui.home.OrbState

/** Pedido enviado: o dono decide no painel. */
@Composable
fun PendingScreen(model: NodeViewModel, pairing: Pairing, ui: UiState) = Column(
    Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
    Arrangement.spacedBy(14.dp, Alignment.CenterVertically), Alignment.CenterHorizontally,
) {
    val error by model.node.contactError.collectAsStateWithLifecycle()
    ConnectionOrb(OrbState.WAITING, enabled = false) {}
    Text("À espera de ${pairing.peerName.ifEmpty { "o computador" }}", style = MaterialTheme.typography.headlineSmall, textAlign = TextAlign.Center)
    Text(
        "Aceite o pedido no painel do computador, em Bindnets. Lá escolhe se este celular recebe tudo ou só alguns serviços.",
        style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center,
    )
    if (error.isNotEmpty()) Text(error, color = MaterialTheme.colorScheme.error, textAlign = TextAlign.Center)
    SecondaryButton("Cancelar pedido", enabled = !ui.busy, onClick = model::unpair)
}

@Composable
fun ProposalDialog(proposal: Proposal, confirm: () -> Unit, dismiss: () -> Unit) = AlertDialog(
    onDismissRequest = dismiss,
    icon = { Icon(Icons.Computer, null) },
    title = { Text("Ligar a ${proposal.name.ifEmpty { "este computador" }}?") },
    text = {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text("O pedido aparece no painel do computador, onde o dono escolhe os serviços e aceita.")
            Text("Identificação ${proposal.fingerprint.take(16)}…", style = MaterialTheme.typography.bodySmall)
            Text(proposal.addresses.joinToString("\n"), style = MaterialTheme.typography.bodySmall)
        }
    },
    confirmButton = { TextButton(confirm) { Text("Enviar pedido") } },
    dismissButton = { TextButton(dismiss) { Text("Cancelar") } },
)

/** O computador pediu: a pessoa decide aqui. */
@Composable
fun ComputerRequestDialog(request: ComputerRequest, accept: () -> Unit, decline: () -> Unit) = AlertDialog(
    // Sem fechar ao tocar fora: o computador está à espera de uma resposta.
    onDismissRequest = {},
    icon = { Icon(Icons.Computer, null) },
    title = { Text("Emparelhar com ${request.nodeName.ifEmpty { "este computador" }}?") },
    text = {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            val count = request.offerServices.orEmpty().size
            Text("Este computador pediu para se ligar a este celular e liberta ${if (count == 1) "1 serviço" else "$count serviços"}. Aceite só se foi você que pediu no painel.")
            Text("Identificação ${request.fingerprint.take(16)}…", style = MaterialTheme.typography.bodySmall)
            Text(request.channels.first().substringBefore(':'), style = MaterialTheme.typography.bodySmall)
        }
    },
    confirmButton = { TextButton(accept) { Text("Aceitar") } },
    dismissButton = { TextButton(decline) { Text("Recusar") } },
)
