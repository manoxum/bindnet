package com.bindnet.node.core.files

import com.bindnet.node.core.pairing.toHex
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.security.MessageDigest
import kotlinx.serialization.Serializable

/** Ficheiro que o computador tem para este celular (services/backend/internal/files/peer_phone.go). */
@Serializable
data class PhoneFile(
    val id: String,
    val name: String,
    val sizeBytes: Long,
    val contentType: String = "application/octet-stream",
    /** Enviado só a este celular; senão é visível para todos os pares. */
    val sent: Boolean = false,
    /** Este celular já o descarregou. */
    val fetched: Boolean = false,
    /** Nó da malha que o enviou; vazio quando foi o próprio computador. */
    val from: String = "",
) {
    val isNew: Boolean get() = sent && !fetched
}

@Serializable
internal data class PhoneFileList(val files: List<PhoneFile> = emptyList())

/** Outro nó da malha, a que se chega através do computador emparelhado. */
@Serializable
data class MeshNode(
    val id: String,
    val name: String,
    val mobile: Boolean = false,
    /** Computador a que um celular de outro nó está ligado. */
    val via: String = "",
    /** Serviços desse nó que o computador pode passar a este celular. */
    val services: List<String> = emptyList(),
) {
    fun offers(service: String): Boolean = services.any { service == it || service.endsWith(".$it") }
}

@Serializable
data class MeshNodes(
    val nodes: List<MeshNode> = emptyList(),
    /** Os outros nós podem enviar ficheiros a este celular. */
    val visible: Boolean = false,
)

@Serializable
internal data class MeshVisibility(val visible: Boolean)

/** Tipo de ficheiro para o ícone e a procura; a extensão vale quando o tipo é genérico. */
enum class FileKind(private val types: List<String>, private val extensions: Set<String>) {
    IMAGE(listOf("image/"), setOf("jpg", "jpeg", "png", "gif", "webp", "heic", "svg")),
    VIDEO(listOf("video/"), setOf("mp4", "mkv", "mov", "webm", "avi")),
    AUDIO(listOf("audio/"), setOf("mp3", "m4a", "ogg", "opus", "wav", "flac")),
    ARCHIVE(listOf("application/zip", "application/gzip", "application/x-"), setOf("zip", "rar", "7z", "tar", "gz", "xz")),
    DOCUMENT(
        listOf("text/", "application/pdf", "application/msword", "application/vnd."),
        setOf("pdf", "txt", "md", "csv", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "odt", "ods"),
    ),
    OTHER(emptyList(), emptySet());

    companion object {
        fun of(name: String, type: String): FileKind {
            val extension = name.substringAfterLast('.', "").lowercase()
            return entries.firstOrNull { extension in it.extensions }
                ?: entries.firstOrNull { kind -> kind.types.any { type.startsWith(it, ignoreCase = true) } }
                ?: OTHER
        }
    }
}

/** A pessoa cancelou: não é falha de rede, por isso não se tenta o canal seguinte. */
class TransferCancelled : RuntimeException("cancelado")

/**
 * Ficheiro a enviar. A assinatura cobre o nome, o tamanho e o SHA-256, por isso
 * o conteúdo é lido duas vezes: uma para os calcular e outra para o enviar.
 */
class OutgoingFile private constructor(val name: String, val size: Long, private val digest: String, val open: () -> InputStream) {
    /** O destino só entra quando não é o próprio computador. */
    internal fun canonical(to: String = ""): ByteArray = listOf(name, size, digest, to).joinToString("\n").removeSuffix("\n").toByteArray()

    companion object {
        /** O mesmo limite do computador. */
        const val MAX_SIZE = 128L shl 20
        private const val MAX_NAME = 200

        fun of(name: String, open: () -> InputStream): OutgoingFile {
            val digest = MessageDigest.getInstance("SHA-256")
            val size = open().use { input ->
                input.copyCounting(object : OutputStream() {
                    override fun write(value: Int) = digest.update(value.toByte())
                    override fun write(data: ByteArray, offset: Int, length: Int) = digest.update(data, offset, length)
                }) { if (it > MAX_SIZE) throw IOException("maior do que 128 MB") }
            }
            if (size == 0L) throw IOException("está vazio")
            return OutgoingFile(cleanName(name), size, digest.digest().toHex(), open)
        }

        /** As regras de cleanName do computador: com outro nome a assinatura não confere. */
        fun cleanName(raw: String): String {
            val name = raw.replace('\\', '/').trim().trimEnd('/').substringAfterLast('/').filterNot { it.code < 32 || it.code == 127 }.trim()
            if (name.isEmpty() || name == "." || name == "..") return "ficheiro"
            var short = name
            while (short.toByteArray().size > MAX_NAME) short = short.drop(if (short[0].isHighSurrogate()) 2 else 1)
            return short.trim().ifEmpty { "ficheiro" }
        }
    }
}

/** Copia tudo, dizendo quantos bytes já passaram. */
internal fun InputStream.copyCounting(out: OutputStream, progress: (Long) -> Unit): Long {
    val buffer = ByteArray(64 * 1024)
    var total = 0L
    while (true) {
        val read = read(buffer)
        if (read < 0) return total
        out.write(buffer, 0, read)
        total += read
        progress(total)
    }
}
