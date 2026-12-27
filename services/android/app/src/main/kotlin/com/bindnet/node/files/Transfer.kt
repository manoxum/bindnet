package com.bindnet.node.files

import android.net.Uri
import com.bindnet.node.core.files.FileKind
import com.bindnet.node.core.files.MeshNode
import com.bindnet.node.core.files.MeshNodes
import com.bindnet.node.core.files.PhoneFile
import kotlinx.serialization.Serializable

enum class Stage { QUEUED, PREPARING, MOVING, FAILED }

/** Envio ou descarga por acabar; ao terminar bem passa a TransferRecord. */
data class Transfer(
    val id: Long,
    val name: String,
    val type: String,
    val sending: Boolean,
    val stage: Stage = Stage.QUEUED,
    val size: Long = 0,
    val moved: Long = 0,
    /** Bytes por segundo desde o início. */
    val speed: Long = 0,
    val error: String = "",
    /** O que se envia, para a miniatura. */
    val source: Uri? = null,
    /** Identificador no computador, nas descargas. */
    val fileId: String? = null,
    /** O outro lado, quando não é o computador emparelhado. */
    val peer: String = "",
) {
    val kind: FileKind get() = FileKind.of(name, type)
    val running: Boolean get() = stage != Stage.FAILED
    val fraction: Float get() = if (size > 0) (moved.toFloat() / size).coerceIn(0f, 1f) else 0f
    val secondsLeft: Long? get() = if (speed > 0 && size > moved) (size - moved) / speed else null
}

/** Transferência concluída, guardada entre sessões. */
@Serializable
data class TransferRecord(
    val name: String,
    val type: String,
    val sending: Boolean,
    val size: Long,
    val time: Long,
    /** Onde ficou guardado; vazio nos envios. */
    val uri: String = "",
    val fileId: String = "",
    val peer: String = "",
) {
    val kind: FileKind get() = FileKind.of(name, type)
}

data class FilesState(
    /** null enquanto o computador não respondeu. */
    val available: List<PhoneFile>? = null,
    val error: String = "",
    val transfers: List<Transfer> = emptyList(),
    val history: List<TransferRecord> = emptyList(),
    /** Guardar sozinho o que o computador envia a este celular. */
    val autoSave: Boolean = false,
    /** null se o computador é antigo ou não libertou a malha a este celular. */
    val mesh: MeshNodes? = null,
    /** Com quem se troca; null é o computador emparelhado. */
    val node: MeshNode? = null,
    /** O que o nó escolhido partilha; null enquanto não respondeu. */
    val nodeFiles: List<PhoneFile>? = null,
    val nodeError: String = "",
) {
    val listed: List<PhoneFile>? get() = if (node == null) available else nodeFiles
    val problem: String get() = if (node == null) error else nodeError
    val fresh: Int get() = available.orEmpty().count { it.isNew }
    val saved: Map<String, TransferRecord> get() = history.filter { it.uri.isNotEmpty() }.associateBy { it.fileId }
}
