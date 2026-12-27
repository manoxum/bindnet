package com.bindnet.node.files

import android.content.Context
import android.net.Uri
import com.bindnet.node.core.files.MeshNode
import com.bindnet.node.core.files.PhoneFile
import com.bindnet.node.core.files.TransferCancelled
import com.bindnet.node.core.files.fetchFile
import com.bindnet.node.core.files.files
import com.bindnet.node.core.files.setMeshVisible
import com.bindnet.node.core.peer.PeerException
import com.bindnet.node.model.choose
import com.bindnet.node.model.sendText
import com.bindnet.node.model.setMeshVisible
import com.bindnet.node.notify.FilesNotice
import com.bindnet.node.state.NodeRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** Troca de ficheiros com o computador; continua com o app fora do ecrã. */
class FileExchange(private val context: Context, private val node: NodeRepository) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val downloads = Downloads(context)
    private val notice = FilesNotice(context)
    private val store = TransferHistory(context)
    private val mutable = MutableStateFlow(FilesState())
    val state: StateFlow<FilesState> = mutable.asStateFlow()
    private val queue = TransferQueue(scope, mutable, ::remember)
    private val announced = mutableSetOf<String>()
    private val autoSaved = mutableSetOf<String>()
    private val meshExchange = MeshExchange(node, scope, mutable)
    private val uploads = Uploads(context, node, queue, state)

    init {
        scope.launch {
            val saved = store.load()
            mutable.update { it.copy(history = it.history + saved.records, autoSave = saved.autoSave) }
        }
    }

    /** Pergunta ao computador o que há e avisa do que ainda não se viu; sem mesh, só os ficheiros. */
    @Synchronized
    fun refresh(mesh: Boolean = true) {
        val pairing = node.usablePairing() ?: return clear()
        try {
            val files = node.client.files(pairing)
            mutable.update { it.copy(available = files, error = "") }
            val fresh = files.filter { it.isNew && !notice.isRefused(it.id) }
            notice.keep(files.filterNot { notice.isRefused(it.id) }.mapTo(mutableSetOf()) { it.id })
            // Uma tentativa por ficheiro: o que falhar fica à vista para repetir. O
            // que vem de outros nós da malha espera sempre pela pessoa.
            val automatic = if (state.value.autoSave) fresh.filter { it.from.isEmpty() } else emptyList()
            fresh.filterNot { it in automatic }.filter { announced.add(it.id) }.forEach { notice.offer(it, pairing.peerName) }
            automatic.filter { autoSaved.add(it.id) }.forEach(::fetch)
            if (mesh) meshExchange.refresh(pairing)
        } catch (error: Exception) {
            val old = (error as? PeerException)?.status == 404
            mutable.update { it.copy(error = if (old) "Atualize o Bindnet do computador para trocar ficheiros." else error.message ?: "sem resposta") }
        }
    }

    /** Escolhe com quem trocar; null é o computador emparelhado. */
    fun choose(chosen: MeshNode?) = meshExchange.choose(chosen)

    fun setMeshVisible(visible: Boolean, failed: (String) -> Unit) = meshExchange.setMeshVisible(visible, failed)

    private fun clear() {
        announced.clear()
        mutable.update { it.copy(available = null, error = "", mesh = null, node = null, nodeFiles = null, nodeError = "") }
    }

    fun send(uris: List<Uri>) = uploads.send(uris, scope)

    /** Texto ou link: segue como um ficheiro .txt. */
    fun sendText(text: String) = uploads.sendText(text)

    fun fetch(file: PhoneFile) {
        if (state.value.transfers.any { it.fileId == file.id && it.running }) return
        // Uma descarga falhada do mesmo ficheiro dá lugar à nova.
        state.value.transfers.filter { it.fileId == file.id }.forEach { cancel(it.id) }
        // Só o que se vê na lista de outro nó se vai buscar a ele.
        val source = state.value.node?.takeIf { _ -> state.value.nodeFiles.orEmpty().any { it.id == file.id } }
        val transfer = Transfer(queue.nextId(), file.name, file.contentType, sending = false, size = file.sizeBytes, fileId = file.id, peer = source?.name ?: file.from)
        queue.add(transfer) { progress ->
            progress.start(file.sizeBytes)
            runCatching { downloads.save(file.name, file.contentType) { open -> node.client.fetchFile(node.requirePairing(), file.id, source?.id.orEmpty(), open, progress::moved) } }
                .onFailure { if (it !is TransferCancelled) notice.failed(file, it.message ?: "falhou") }.getOrThrow()
        }
    }

    /** «Receber» na notificação: mostra o avanço e, se falhar, deixa repetir dali. */
    fun accept(file: PhoneFile) {
        notice.receiving(file)
        fetch(file)
    }

    fun refuse(id: String) = notice.refuse(id)

    fun fetchNew() = state.value.available.orEmpty().filter { it.isNew }.forEach(::fetch)

    fun cancel(id: Long) = queue.cancel(id)

    fun retry(id: Long) = queue.retry(id)

    fun setAutoSave(on: Boolean) {
        mutable.update { it.copy(autoSave = on) }
        scope.launch {
            persist()
            if (on) refresh()
        }
    }

    /** Só limpa a lista: os ficheiros guardados continuam no celular. */
    fun clearHistory() {
        mutable.update { it.copy(history = emptyList()) }
        scope.launch { persist() }
    }

    private fun remember(done: Transfer, saved: Uri?) {
        val record = TransferRecord(done.name, done.type, done.sending, done.size, System.currentTimeMillis(), saved?.toString().orEmpty(), done.fileId.orEmpty(), done.peer)
        mutable.update { state ->
            state.copy(history = (listOf(record) + state.history.filterNot { record.fileId.isNotEmpty() && it.fileId == record.fileId }).take(TransferHistory.LIMIT))
        }
        persist()
        if (done.sending) return
        if (saved != null) notice.saved(done.fileId.orEmpty(), done.name, done.type, saved)
        refresh()
    }

    @Synchronized
    private fun persist() = state.value.let { store.save(TransferHistory.Saved(it.history, it.autoSave)) }
}
