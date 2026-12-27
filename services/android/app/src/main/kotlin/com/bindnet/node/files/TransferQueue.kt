package com.bindnet.node.files

import android.net.Uri
import android.os.SystemClock
import com.bindnet.node.core.files.TransferCancelled
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

/** Corre as transferências por ordem, com progresso, cancelamento e repetição. */
class TransferQueue(
    private val scope: CoroutineScope,
    private val state: MutableStateFlow<FilesState>,
    private val onDone: (Transfer, Uri?) -> Unit,
) {
    private val ids = AtomicLong()
    private val works = ConcurrentHashMap<Long, (Progress) -> Uri?>()

    /** O computador só aceita um envio de cada vez; receber não espera por enviar. */
    private val sending = Mutex()
    private val receiving = Mutex()

    fun nextId(): Long = ids.incrementAndGet()

    /** work devolve onde ficou guardado, nas descargas. */
    fun add(transfer: Transfer, work: (Progress) -> Uri?) {
        works[transfer.id] = work
        state.update { it.copy(transfers = it.transfers + transfer) }
        run(transfer)
    }

    fun retry(id: Long) {
        val transfer = find(id)?.takeUnless { it.running } ?: return
        change(id) { it.copy(stage = Stage.QUEUED, error = "", moved = 0, speed = 0) }
        run(transfer)
    }

    /** Sai logo da lista; o que estiver a correr para no bloco seguinte. */
    fun cancel(id: Long) {
        works.remove(id)
        state.update { state -> state.copy(transfers = state.transfers.filterNot { it.id == id }) }
    }

    private fun run(transfer: Transfer) {
        val id = transfer.id
        scope.launch {
            (if (transfer.sending) sending else receiving).withLock {
                val work = works[id] ?: return@withLock
                change(id) { it.copy(stage = Stage.PREPARING) }
                try {
                    val saved = work(Progress(id))
                    val done = find(id) ?: transfer
                    cancel(id)
                    onDone(done, saved)
                } catch (_: TransferCancelled) {
                    // Já saiu da lista.
                } catch (error: Exception) {
                    change(id) { it.copy(stage = Stage.FAILED, error = error.message ?: "falhou") }
                }
            }
        }
    }

    private fun find(id: Long) = state.value.transfers.firstOrNull { it.id == id }

    private fun change(id: Long, edit: (Transfer) -> Transfer) =
        state.update { state -> state.copy(transfers = state.transfers.map { if (it.id == id) edit(it) else it }) }

    /** Mostra o avanço umas dez vezes por segundo, e não a cada bloco. */
    inner class Progress(private val id: Long) {
        private var began = 0L
        private var shown = 0L
        private var last = 0L

        fun start(size: Long) {
            if (!works.containsKey(id)) throw TransferCancelled()
            change(id) { it.copy(stage = Stage.MOVING, size = size) }
        }

        fun moved(bytes: Long) {
            if (!works.containsKey(id)) throw TransferCancelled()
            val now = SystemClock.elapsedRealtime()
            // Noutro canal a transferência recomeça do zero.
            if (began == 0L || bytes < last) began = now
            last = bytes
            if (now - shown < 100) return
            shown = now
            val speed = if (now - began < 400) 0 else bytes * 1000 / (now - began)
            change(id) { it.copy(moved = bytes, speed = speed) }
        }
    }
}
