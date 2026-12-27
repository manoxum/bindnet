package com.bindnet.node.files

import android.content.ContentResolver
import android.content.Context
import android.net.Uri
import com.bindnet.node.core.files.MeshNode
import com.bindnet.node.core.files.OutgoingFile
import com.bindnet.node.core.files.sendFile
import com.bindnet.node.state.NodeRepository
import java.io.IOException
import java.io.InputStream
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

/** O que sai deste celular: ficheiros escolhidos e texto. */
internal class Uploads(
    private val context: Context,
    private val node: NodeRepository,
    private val queue: TransferQueue,
    private val state: StateFlow<FilesState>,
) {
    fun send(uris: List<Uri>, scope: CoroutineScope) {
        val to = state.value.node
        scope.launch {
            uris.filter { it.scheme == ContentResolver.SCHEME_CONTENT }.forEach { uri ->
                val picked = context.contentResolver.describe(uri)
                upload(Transfer(queue.nextId(), picked.name, picked.type, sending = true, size = picked.size, source = uri), to) {
                    context.contentResolver.openInputStream(uri) ?: throw IOException("não foi possível ler o ficheiro")
                }
            }
        }
    }

    /** Texto ou link: segue como um ficheiro .txt. */
    fun sendText(text: String) {
        val name = "texto-${LocalDateTime.now().format(DateTimeFormatter.ofPattern("yyyy-MM-dd-HHmmss"))}.txt"
        val data = text.toByteArray()
        upload(Transfer(queue.nextId(), name, "text/plain", sending = true, size = data.size.toLong()), state.value.node) { data.inputStream() }
    }

    private fun upload(transfer: Transfer, to: MeshNode?, open: () -> InputStream) = queue.add(transfer.copy(peer = to?.name.orEmpty())) { progress ->
        val file = OutgoingFile.of(transfer.name, open)
        progress.start(file.size)
        node.client.sendFile(node.requirePairing(), file, to?.id.orEmpty(), progress::moved)
        null
    }
}
