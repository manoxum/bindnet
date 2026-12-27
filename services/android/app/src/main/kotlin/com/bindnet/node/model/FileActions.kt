package com.bindnet.node.model

import android.net.Uri
import androidx.lifecycle.viewModelScope
import com.bindnet.node.core.files.setMeshVisible
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

fun NodeViewModel.refreshFiles() = viewModelScope.launch(Dispatchers.IO) { files.refresh() }

/** Os outros nós da malha passam, ou não, a poder enviar ficheiros a este celular. */
fun NodeViewModel.setMeshVisible(visible: Boolean) = files.setMeshVisible(visible, ::say)

fun NodeViewModel.showFiles(show: Boolean) = mutable.update { it.copy(showFiles = show) }

/** Ficheiros escolhidos aqui ou partilhados por outra app. */
fun NodeViewModel.sendFiles(uris: List<Uri>) {
    if (uris.isNotEmpty()) sending { files.send(uris) }
}

/** Texto ou link partilhado por outra app. */
fun NodeViewModel.sendText(text: String) = sending { files.sendText(text) }

private fun NodeViewModel.sending(send: () -> Unit) {
    if (node.usablePairing() == null) return say("Ligue este celular a um computador para lhe enviar ficheiros.")
    send()
    showFiles(true)
}
