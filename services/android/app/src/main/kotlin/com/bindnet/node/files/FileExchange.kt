package com.bindnet.node.files

import android.content.ContentResolver
import android.content.Context
import android.net.Uri
import com.bindnet.node.NodeRepository
import com.bindnet.node.core.MeshNode
import com.bindnet.node.core.OutgoingFile
import com.bindnet.node.core.Pairing
import com.bindnet.node.core.PeerException
import com.bindnet.node.core.PhoneFile
import com.bindnet.node.core.TransferCancelled
import com.bindnet.node.notify.FilesNotice
import java.io.IOException
import java.io.InputStream
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter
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
            if (mesh) refreshMesh(pairing)
        } catch (error: Exception) {
            val old = (error as? PeerException)?.status == 404
            mutable.update { it.copy(error = if (old) "Atualize o Bindnet do computador para trocar ficheiros." else error.message ?: "sem resposta") }
        }
    }

    private fun refreshMesh(pairing: Pairing) {
        val mesh = try {
            node.client.meshNodes(pairing)
        } catch (error: Exception) {
            // Recusa ou versão antiga: não há malha. Falha de rede: fica o que se sabia.
            if (error is PeerException) null else return
        }
        mutable.update { state ->
            val kept = state.node?.takeIf { chosen -> mesh?.nodes.orEmpty().any { it.id == chosen.id } }
            state.copy(mesh = mesh, node = kept, nodeFiles = state.nodeFiles.takeIf { kept != null })
        }
        state.value.node?.takeUnless { it.mobile }?.let { loadNode(pairing, it) }
    }

    private fun loadNode(pairing: Pairing, chosen: MeshNode) {
        val result = runCatching { node.client.nodeFiles(pairing, chosen.id) }
        mutable.update { state ->
            if (state.node?.id != chosen.id) state
            else state.copy(nodeFiles = result.getOrNull() ?: state.nodeFiles, nodeError = result.exceptionOrNull()?.let { it.message ?: "sem resposta" }.orEmpty())
        }
    }

    /** Escolhe com quem trocar; null é o computador emparelhado. */
    fun choose(chosen: MeshNode?) {
        if (state.value.node?.id == chosen?.id) return
        mutable.update { it.copy(node = chosen, nodeFiles = null, nodeError = "") }
        val pairing = node.usablePairing() ?: return
        if (chosen != null && !chosen.mobile) scope.launch { loadNode(pairing, chosen) }
    }

    fun setMeshVisible(visible: Boolean, failed: (String) -> Unit) {
        val before = state.value.mesh ?: return
        mutable.update { it.copy(mesh = before.copy(visible = visible)) }
        scope.launch {
            runCatching { node.client.setMeshVisible(pairing(), visible) }.onFailure { error ->
                mutable.update { it.copy(mesh = it.mesh?.copy(visible = before.visible)) }
                failed(error.message ?: "sem resposta")
            }
        }
    }

    private fun clear() {
        announced.clear()
        mutable.update { it.copy(available = null, error = "", mesh = null, node = null, nodeFiles = null, nodeError = "") }
    }

    fun send(uris: List<Uri>) {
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
        node.client.sendFile(pairing(), file, to?.id.orEmpty(), progress::moved)
        null
    }

    fun fetch(file: PhoneFile) {
        if (state.value.transfers.any { it.fileId == file.id && it.running }) return
        // Uma descarga falhada do mesmo ficheiro dá lugar à nova.
        state.value.transfers.filter { it.fileId == file.id }.forEach { cancel(it.id) }
        // Só o que se vê na lista de outro nó se vai buscar a ele.
        val source = state.value.node?.takeIf { _ -> state.value.nodeFiles.orEmpty().any { it.id == file.id } }
        val transfer = Transfer(queue.nextId(), file.name, file.contentType, sending = false, size = file.sizeBytes, fileId = file.id, peer = source?.name ?: file.from)
        queue.add(transfer) { progress ->
            progress.start(file.sizeBytes)
            runCatching { downloads.save(file.name, file.contentType) { open -> node.client.fetchFile(pairing(), file.id, source?.id.orEmpty(), open, progress::moved) } }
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

    private fun pairing() = node.usablePairing() ?: throw IOException("sem computador emparelhado")
}
