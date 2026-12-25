package com.bindnet.node.files

import android.content.ContentResolver
import android.net.Uri
import android.provider.OpenableColumns

/** O que a app de origem diz de um ficheiro escolhido ou partilhado. */
class PickedFile(val name: String, val type: String, val size: Long)

fun ContentResolver.describe(uri: Uri): PickedFile {
    val columns = arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE)
    val row = runCatching {
        query(uri, columns, null, null, null)?.use { if (it.moveToFirst()) it.getString(0) to it.getLong(1) else null }
    }.getOrNull()
    val type = runCatching { getType(uri) }.getOrNull() ?: "application/octet-stream"
    return PickedFile(row?.first ?: uri.lastPathSegment ?: "ficheiro", type, row?.second ?: 0)
}
