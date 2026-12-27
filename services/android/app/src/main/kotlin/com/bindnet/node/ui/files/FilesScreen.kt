package com.bindnet.node.ui.files

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.bindnet.node.core.files.setMeshVisible
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.files.FilesState
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.choose
import com.bindnet.node.model.refreshFiles
import com.bindnet.node.model.sendText
import com.bindnet.node.model.setMeshVisible
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.ScreenTitle
import com.bindnet.node.ui.design.SecondaryButton
import kotlinx.coroutines.launch

/** Ficheiros nos dois sentidos: enviar ao computador e guardar o que ele enviou. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FilesScreen(model: NodeViewModel, pairing: Pairing, actions: NodeActions, back: () -> Unit) {
    val state by model.files.state.collectAsStateWithLifecycle()
    var history by rememberSaveable { mutableStateOf(false) }
    var search by rememberSaveable { mutableStateOf("") }
    var writing by rememberSaveable { mutableStateOf(false) }
    var refreshing by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    BackHandler(onBack = back)
    LaunchedEffect(Unit) { model.refreshFiles() }
    PullToRefreshBox(
        refreshing,
        {
            scope.launch {
                refreshing = true
                model.refreshFiles().join()
                refreshing = false
            }
        },
        Modifier.fillMaxSize(),
    ) {
        LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            item("title") {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    IconButton(back) { Icon(Icons.Back, "Voltar") }
                    ScreenTitle("Ficheiros", "Com ${state.node?.name ?: pairing.peerName}, até 128 MB cada")
                }
            }
            state.mesh?.let { mesh ->
                if (mesh.nodes.isNotEmpty()) item("nodes") { NodePicker(pairing.peerName, mesh.nodes, state.node, model.files::choose) }
                item("visible") {
                    FileSwitch("Receber da malha", "Os outros computadores e celulares podem enviar-lhe ficheiros.", mesh.visible, model::setMeshVisible)
                }
            }
            item("send") { SendPanel(state.node, actions) { writing = true } }
            items(state.transfers, key = { "t${it.id}" }) {
                Box(Modifier.animateItem()) { TransferRow(it, { model.files.cancel(it.id) }, { model.files.retry(it.id) }) }
            }
            item("tabs") { Sections(history, state) { history = it } }
            if (history) historyItems(state, model, actions) else receivedItems(state, search, { search = it }, model, actions)
        }
    }
    if (writing) TextSheet({ writing = false }) {
        writing = false
        model.files.sendText(it)
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun Sections(history: Boolean, state: FilesState, show: (Boolean) -> Unit) = SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth().padding(top = 8.dp)) {
    val received = state.node?.let { "De ${it.name}" } ?: "Para mim"
    val labels = listOf(if (state.node == null && state.fresh > 0) "$received (${state.fresh})" else received, "Histórico")
    labels.forEachIndexed { index, label ->
        SegmentedButton(history == (index == 1), { show(index == 1) }, SegmentedButtonDefaults.itemShape(index, labels.size, MaterialTheme.shapes.medium)) {
            Text(label, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

private fun LazyListScope.receivedItems(state: FilesState, search: String, onSearch: (String) -> Unit, model: NodeViewModel, actions: NodeActions) {
    val node = state.node
    if (node?.mobile == true) return item("phone") { EmptyState(Icons.File, "${node.name} é um celular", "O que ele lhe enviar aparece em «Para mim», no seu computador.") }
    val files = state.listed
    if (node == null) item("auto") {
        FileSwitch("Guardar sozinho o que chegar", "Em Transferências/Bindnet. Só o que vem do seu computador.", state.autoSave, model.files::setAutoSave)
    }
    if (node == null && state.fresh > 1) item("all") { SecondaryButton("Guardar os ${state.fresh} novos", Icons.Down, onClick = model.files::fetchNew) }
    if (files.orEmpty().size > SEARCH_FROM) item("search") { FileSearch(search, onSearch) }
    // Com poucos ficheiros a caixa de procura some-se, e o que lá estava deixa de contar.
    val term = if (files.orEmpty().size > SEARCH_FROM) search.trim() else ""
    val shown = files.orEmpty().filter { it.name.contains(term, ignoreCase = true) }.sortedByDescending { it.isNew }
    val saved = state.saved
    items(shown, key = { "f${it.id}" }) { file ->
        val transfer = state.transfers.firstOrNull { it.fileId == file.id && it.running }
        Box(Modifier.animateItem()) { ReceivedRow(file, saved[file.id], transfer, { model.files.fetch(file) }, actions) }
    }
    when {
        state.problem.isNotEmpty() -> item("error") { EmptyState(Icons.Alert, "Sem resposta do computador", state.problem) }
        files == null -> item("wait") { EmptyState(Icons.Computer, "A perguntar ao computador…", "") }
        files.isEmpty() && node != null -> item("empty") { EmptyState(Icons.File, "${node.name} não partilha ficheiros", "Só aparece o que esse computador marcou como visível para pares.") }
        files.isEmpty() -> item("empty") { EmptyState(Icons.File, "Nada por agora", "No painel, em Bindnets, use «Enviar ficheiro» no cartão deste celular.") }
        shown.isEmpty() -> item("none") { EmptyState(Icons.Search, "Nenhum ficheiro com «$term»", "") }
    }
}

private fun LazyListScope.historyItems(state: FilesState, model: NodeViewModel, actions: NodeActions) {
    items(state.history, key = { "h${it.time}${it.name}${it.sending}" }) { Box(Modifier.animateItem()) { HistoryRow(it, actions) } }
    if (state.history.isEmpty()) item("empty") { EmptyState(Icons.File, "Ainda sem transferências", "O que enviar e guardar aparece aqui.") }
    else item("clear") {
        Box(Modifier.fillMaxWidth(), Alignment.Center) { TextButton(model.files::clearHistory) { Text("Limpar histórico") } }
    }
}

/** A partir de quantos ficheiros vale a pena procurar. */
private const val SEARCH_FROM = 6
