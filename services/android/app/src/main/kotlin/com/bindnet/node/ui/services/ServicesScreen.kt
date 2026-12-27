package com.bindnet.node.ui.services

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.IconToggleButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.toggleFavorite
import com.bindnet.node.state.NodeState
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.ScreenTitle

/** Todos os serviços que o computador libertou, com procura e favoritos. */
@Composable
fun ServicesScreen(model: NodeViewModel, state: NodeState, pairing: Pairing, actions: NodeActions) {
    var search by rememberSaveable { mutableStateOf("") }
    val shown = pairing.services.filter { search.isBlank() || it.contains(search.trim(), ignoreCase = true) }
        .sortedWith(compareBy({ it !in state.favorites }, { it }))
    val files by model.files.state.collectAsStateWithLifecycle()
    // Os de outros nós da malha vêm depois, por nó de origem.
    val remote = files.mesh?.nodes.orEmpty().filter { it.services.isNotEmpty() }
    val groups = shown.groupBy { name -> remote.firstOrNull { it.offers(name) }?.name.orEmpty() }.toSortedMap()
    LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item { ScreenTitle("Serviços", "${pairing.services.size} disponíveis em ${pairing.peerName}") }
        item {
            OutlinedTextField(
                search, { search = it }, Modifier.fillMaxWidth(),
                placeholder = { Text("Procurar serviço") },
                leadingIcon = { Icon(Icons.Search, null, Modifier.size(20.dp)) },
                trailingIcon = { if (search.isNotEmpty()) IconButton({ search = "" }) { Icon(Icons.Close, "Limpar", Modifier.size(18.dp)) } },
                singleLine = true, shape = MaterialTheme.shapes.medium,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Search),
            )
        }
        groups.forEach { (node, names) ->
            if (node.isNotEmpty()) item("node-$node") { Text("De $node", Modifier.padding(start = 4.dp, top = 8.dp), style = MaterialTheme.typography.titleLarge) }
            items(names, key = { it }) { name ->
                Box(Modifier.animateItem()) { ServiceCard(name, name in state.favorites, model::toggleFavorite, actions.openService) }
            }
        }
        if (shown.isEmpty()) item {
            Text(
                if (pairing.services.isEmpty()) "O computador ainda não libertou serviços. Escolha-os no painel, em Bindnets → este celular → Serviços."
                else "Nenhum serviço com «$search».",
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

/** Um serviço, com o botão para o abrir no navegador. */
@Composable
fun ServiceCard(name: String, favorite: Boolean, toggleFavorite: ((String) -> Unit)?, open: (String) -> Unit) = Panel {
    val clipboard = LocalClipboardManager.current
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
        Monogram(name)
        Column(Modifier.weight(1f)) {
            Text(title(name), style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(name, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        toggleFavorite?.let {
            IconToggleButton(favorite, { _ -> it(name) }) {
                val tint = if (favorite) Color(0xFFE0A93B) else MaterialTheme.colorScheme.onSurfaceVariant
                Icon(Icons.Star, if (favorite) "Tirar dos favoritos" else "Pôr nos favoritos", Modifier.size(20.dp), tint)
            }
        }
    }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        FilledTonalButton({ open(name) }, Modifier.weight(1f), shape = MaterialTheme.shapes.small) {
            Icon(Icons.Open, null, Modifier.size(16.dp))
            Text("Abrir no navegador", Modifier.padding(start = 8.dp))
        }
        IconButton({ clipboard.setText(AnnotatedString("https://$name/")) }) { Icon(Icons.Copy, "Copiar endereço", Modifier.size(20.dp)) }
    }
}

@Composable
private fun Monogram(name: String) {
    val hue = Math.floorMod(name.hashCode(), 360).toFloat()
    val color = Color.hsl(hue, 0.42f, 0.42f)
    Box(Modifier.size(44.dp).background(color, MaterialTheme.shapes.medium), Alignment.Center) {
        Text(title(name).take(1), style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.Bold, color = Color.White)
    }
}

/** «admin.drcae.local.com» → «Admin · Drcae»: sem o domínio comum a todos. */
private fun title(name: String): String {
    val labels = name.split('.')
    val own = labels.dropLast(if (labels.size > 2) 2 else 1).ifEmpty { labels }
    return own.joinToString(" · ") { it.replace('-', ' ').replaceFirstChar(Char::uppercase) }
}
