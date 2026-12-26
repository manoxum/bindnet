package com.bindnet.node.files

import android.annotation.TargetApi
import android.app.DownloadManager
import android.content.ContentValues
import android.content.Context
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import java.io.File
import java.io.IOException
import java.io.OutputStream

/** Guarda em Transferências/Bindnet, à vista das outras apps. */
class Downloads(private val context: Context) {
    /** write recebe quem abre o destino (do zero em cada tentativa). */
    fun save(name: String, type: String, write: (() -> OutputStream) -> Unit): Uri =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) saveShared(name, type, write) else saveLegacy(name, type, write)

    @TargetApi(Build.VERSION_CODES.Q)
    private fun saveShared(name: String, type: String, write: (() -> OutputStream) -> Unit): Uri {
        val resolver = context.contentResolver
        val values = ContentValues().apply {
            put(MediaStore.MediaColumns.DISPLAY_NAME, name)
            put(MediaStore.MediaColumns.MIME_TYPE, type)
            put(MediaStore.MediaColumns.RELATIVE_PATH, "${Environment.DIRECTORY_DOWNLOADS}/Bindnet")
            put(MediaStore.MediaColumns.IS_PENDING, 1)
        }
        val uri = resolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, values) ?: throw IOException("não foi possível criar o ficheiro")
        try {
            write { resolver.openOutputStream(uri, "wt") ?: throw IOException("não foi possível escrever o ficheiro") }
            resolver.update(uri, ContentValues().apply { put(MediaStore.MediaColumns.IS_PENDING, 0) }, null, null)
            return uri
        } catch (error: Exception) {
            resolver.delete(uri, null, null)
            throw error
        }
    }

    /** Até ao Android 9: pasta do app, registada nas transferências do sistema. */
    @Suppress("DEPRECATION")
    private fun saveLegacy(name: String, type: String, write: (() -> OutputStream) -> Unit): Uri {
        val folder = context.getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS) ?: throw IOException("armazenamento indisponível")
        val target = File(folder, "${System.currentTimeMillis()}-$name")
        try {
            write { target.outputStream() }
        } catch (error: Exception) {
            target.delete()
            throw error
        }
        val manager = context.getSystemService(DownloadManager::class.java)
        val id = manager.addCompletedDownload(name, "Recebido do computador", true, type, target.path, target.length(), true)
        return manager.getUriForDownloadedFile(id) ?: throw IOException("não foi possível registar o ficheiro")
    }
}
