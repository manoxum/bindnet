package com.bindnet.node.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.NodeViewModel
import com.bindnet.node.UiState
import com.bindnet.node.core.FoundPeer

/** Sem computador: procura-o sozinho; o QR e o endereço servem quando não aparece. */
@Composable
fun PairScreen(model: NodeViewModel, ui: UiState, actions: NodeActions) {
    val state by model.node.current.collectAsStateWithLifecycle()
    val visibleAs by model.node.visibleAs.collectAsStateWithLifecycle()
    var writing by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(Unit) { if (ui.found == null) model.searchNetwork() }

    BoxWithConstraints(Modifier.fillMaxSize()) {
        // Ocupa o ecrã todo, com as ações em baixo; só desliza se não couber.
        Column(
            Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).heightIn(min = maxHeight).padding(horizontal = 20.dp, vertical = 16.dp),
            Arrangement.SpaceBetween, Alignment.CenterHorizontally,
        ) {
            Column(Modifier.fillMaxWidth(), Arrangement.spacedBy(8.dp), Alignment.CenterHorizontally) {
                Radar(ui.searching, ui.found.orEmpty().size)
                Text("O seu computador, no bolso", style = MaterialTheme.typography.headlineMedium, textAlign = TextAlign.Center)
                Text(
                    "Os serviços e a VPN dele, em qualquer rede.",
                    style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center,
                )
            }
            Nearby(ui, model::searchNetwork, model::choose)
            Column(Modifier.fillMaxWidth(), Arrangement.spacedBy(6.dp), Alignment.CenterHorizontally) {
                PrimaryButton("Ler o QR do painel", Icons.QrCode, enabled = !ui.busy, onClick = actions.scanQr)
                TextButton({ writing = true }, enabled = !ui.busy) { Text("Escrever o endereço") }
                Visibility(state.hidden, visibleAs) { model.setHidden(!state.hidden) }
            }
        }
    }
    if (writing) AddressSheet(ui.busy, { writing = false }) { address ->
        writing = false
        model.openAddress(address)
    }
}

/** Se os computadores da rede encontram este celular; um toque troca. */
@Composable
private fun Visibility(hidden: Boolean, visibleAs: String, toggle: () -> Unit) = Row(
    Modifier.fillMaxWidth().clip(MaterialTheme.shapes.medium).toggleable(!hidden, role = Role.Switch) { toggle() }.padding(horizontal = 12.dp, vertical = 6.dp),
    Arrangement.spacedBy(12.dp), Alignment.CenterVertically,
) {
    Icon(if (hidden) Icons.EyeOff else Icons.Eye, null, Modifier.size(20.dp), MaterialTheme.colorScheme.onSurfaceVariant)
    Column(Modifier.weight(1f)) {
        Text(if (hidden) "Escondido da rede" else "Visível na rede", style = MaterialTheme.typography.titleMedium)
        Text(
            if (hidden) "Nenhum computador encontra este celular." else "Aparece como ${visibleAs.ifEmpty { "este celular" }} com o app aberto.",
            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
    Switch(!hidden, null)
}

/** Resultado da procura: os computadores deste Wi-Fi, prontos a tocar. */
@Composable
private fun Nearby(ui: UiState, search: () -> Unit, choose: (FoundPeer) -> Unit) {
    val found = ui.found.orEmpty()
    AnimatedContent(ui.searching to found, Modifier.fillMaxWidth().padding(vertical = 20.dp), label = "procura") { (searching, peers) ->
        Column(Modifier.fillMaxWidth(), Arrangement.spacedBy(10.dp), Alignment.CenterHorizontally) {
            peers.forEach { peer ->
                Panel(onClick = { if (!ui.busy) choose(peer) }) {
                    PanelHeader(Icons.Computer, peer.info.nodeName.ifEmpty { "Computador" }, peer.address.substringBefore(':')) {
                        Icon(Icons.ChevronRight, "Emparelhar", Modifier.size(20.dp), MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
            val status = when {
                searching -> "A procurar computadores neste Wi-Fi…"
                peers.isEmpty() -> "Nenhum computador à vista. Ligue-se ao mesmo Wi-Fi ou leia o QR."
                else -> null
            }
            status?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center) }
            if (!searching) TextButton(search) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Icon(Icons.Refresh, null, Modifier.size(16.dp))
                    Text("Procurar de novo")
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun AddressSheet(busy: Boolean, close: () -> Unit, open: (String) -> Unit) = ModalBottomSheet(close, containerColor = MaterialTheme.colorScheme.surfaceContainer) {
    var address by rememberSaveable { mutableStateOf("") }
    Column(Modifier.padding(horizontal = 20.dp).padding(bottom = 20.dp).navigationBarsPadding().imePadding(), Arrangement.spacedBy(16.dp)) {
        PanelHeader(Icons.Keyboard, "Escrever o endereço", "O IP do computador ou o endereço do gateway.")
        OutlinedTextField(
            address, { address = it }, Modifier.fillMaxWidth(),
            singleLine = true, shape = MaterialTheme.shapes.medium,
            placeholder = { Text("192.168.1.10") },
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Go),
            keyboardActions = KeyboardActions(onGo = { if (address.isNotBlank()) open(address) }),
        )
        PrimaryButton("Continuar", enabled = !busy && address.isNotBlank()) { open(address) }
    }
}
