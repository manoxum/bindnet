package com.bindnet.node.files

import android.content.Context
import android.net.Uri
import android.util.AtomicFile
import com.bindnet.node.core.pairing.ProtocolJson
import java.io.File
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString

/** Histórico e preferência dos ficheiros, na pasta privada do app. */
class TransferHistory(private val context: Context) {
    @Serializable
    data class Saved(val records: List<TransferRecord> = emptyList(), val autoSave: Boolean = false)

    private val file = AtomicFile(File(context.filesDir, "files.json"))

    /** Deixa de fora o que entretanto foi apagado do celular. */
    fun load(): Saved = runCatching { ProtocolJson.decodeFromString<Saved>(String(file.readFully())) }.getOrDefault(Saved())
        .let { saved -> saved.copy(records = saved.records.filter { it.uri.isEmpty() || exists(Uri.parse(it.uri)) }) }

    fun save(value: Saved) {
        val output = file.startWrite()
        try {
            output.write(ProtocolJson.encodeToString(value).toByteArray())
            file.finishWrite(output)
        } catch (error: Exception) {
            file.failWrite(output)
            throw error
        }
    }

    private fun exists(uri: Uri): Boolean = runCatching { context.contentResolver.openFileDescriptor(uri, "r")?.use { true } }.getOrNull() ?: false

    companion object {
        const val LIMIT = 100
    }
}
