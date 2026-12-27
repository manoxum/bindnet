package com.bindnet.node.ui.files

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import com.bindnet.node.core.files.MeshNode
import com.bindnet.node.model.choose
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.IconTile
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.PrimaryButton

/** O que se pode enviar ao computador. */
@Composable
fun SendPanel(node: MeshNode?, actions: NodeActions, write: () -> Unit) = Panel {
    Text(node?.let { "Enviar a ${it.name}" } ?: "Enviar ao computador", style = MaterialTheme.typography.titleMedium)
    Row(Modifier.fillMaxWidth(), Arrangement.spacedBy(10.dp)) {
        SendTile(Icons.Image, "Fotos", Modifier.weight(1f), actions.pickMedia)
        SendTile(Icons.File, "Ficheiros", Modifier.weight(1f), actions.pickFiles)
        SendTile(Icons.Text, "Texto", Modifier.weight(1f), write)
    }
    Text(
        if (node?.mobile == true) "Vai direto ao app desse celular, através do seu computador."
        else "Chegam a Ficheiros → Receber, no painel, para aceitar. De outra app, use «Partilhar».",
        style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
}

/** Com quem trocar: o computador emparelhado ou outro nó a que ele chega. */
@Composable
fun NodePicker(computer: String, nodes: List<MeshNode>, chosen: MeshNode?, choose: (MeshNode?) -> Unit) =
    Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), Arrangement.spacedBy(8.dp)) {
        NodeChip(computer, Icons.Computer, chosen == null) { choose(null) }
        nodes.forEach { node ->
            val label = if (node.via.isEmpty()) node.name else "${node.name} · ${node.via}"
            NodeChip(label, if (node.mobile) Icons.Phone else Icons.Computer, chosen?.id == node.id) { choose(node) }
        }
    }

@Composable
private fun NodeChip(label: String, icon: ImageVector, selected: Boolean, onClick: () -> Unit) = FilterChip(
    selected, onClick, { Text(label, maxLines = 1) }, Modifier.heightIn(min = 44.dp),
    leadingIcon = { Icon(icon, null, Modifier.size(18.dp)) }, shape = MaterialTheme.shapes.medium,
)

@Composable
private fun SendTile(icon: ImageVector, label: String, modifier: Modifier, onClick: () -> Unit) =
    Surface(onClick, modifier, shape = MaterialTheme.shapes.medium, color = MaterialTheme.colorScheme.surfaceContainerHigh) {
        Column(Modifier.padding(vertical = 14.dp), Arrangement.spacedBy(8.dp), Alignment.CenterHorizontally) {
            IconTile(icon)
            Text(label, style = MaterialTheme.typography.labelLarge, maxLines = 1)
        }
    }

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TextSheet(close: () -> Unit, send: (String) -> Unit) = ModalBottomSheet(close, containerColor = MaterialTheme.colorScheme.surfaceContainer) {
    var text by rememberSaveable { mutableStateOf("") }
    Column(Modifier.padding(horizontal = 20.dp).padding(bottom = 20.dp).navigationBarsPadding().imePadding(), Arrangement.spacedBy(16.dp)) {
        PanelHeader(Icons.Text, "Enviar texto", "Um link, uma nota ou um código. Chega como ficheiro .txt.")
        OutlinedTextField(
            text, { text = it }, Modifier.fillMaxWidth().heightIn(min = 120.dp, max = 260.dp),
            shape = MaterialTheme.shapes.medium, placeholder = { Text("Escreva ou cole aqui") },
        )
        PrimaryButton("Enviar", Icons.Up, enabled = text.isNotBlank()) { send(text) }
    }
}
