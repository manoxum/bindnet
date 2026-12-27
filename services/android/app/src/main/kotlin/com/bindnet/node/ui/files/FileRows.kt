package com.bindnet.node.ui.files

import android.net.Uri
import android.text.format.DateUtils
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.bindnet.node.core.files.FileKind
import com.bindnet.node.core.files.PhoneFile
import com.bindnet.node.files.Stage
import com.bindnet.node.files.Transfer
import com.bindnet.node.files.TransferRecord
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.Icons
import java.util.Locale

/** Linha de ficheiro: miniatura, nome, detalhe e, à direita, o que se pode fazer. */
@Composable
private fun FileRow(
    kind: FileKind,
    picture: Uri?,
    name: String,
    detail: String,
    detailColor: Color = MaterialTheme.colorScheme.onSurfaceVariant,
    onClick: (() -> Unit)? = null,
    below: @Composable () -> Unit = {},
    trailing: @Composable () -> Unit,
) = Surface(
    { onClick?.invoke() }, Modifier.fillMaxWidth(), enabled = onClick != null, shape = MaterialTheme.shapes.large,
    color = MaterialTheme.colorScheme.surfaceContainerLow, border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
) {
    Column(Modifier.padding(start = 12.dp, top = 10.dp, bottom = 10.dp, end = 6.dp), Arrangement.spacedBy(10.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            FileThumb(kind, picture)
            Column(Modifier.weight(1f)) {
                Text(name, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
                Text(detail, style = MaterialTheme.typography.bodySmall, color = detailColor, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
            Row { trailing() }
        }
        below()
    }
}

@Composable
private fun RowAction(icon: ImageVector, label: String, tint: Color = MaterialTheme.colorScheme.onSurfaceVariant, onClick: () -> Unit) =
    IconButton(onClick) { Icon(icon, label, Modifier.size(20.dp), tint) }

@Composable
fun ReceivedRow(file: PhoneFile, saved: TransferRecord?, transfer: Transfer?, fetch: () -> Unit, actions: NodeActions) {
    val note = when {
        saved != null -> "guardado"
        file.isNew -> "novo"
        file.fetched -> "já recebido"
        else -> "partilhado"
    }
    val primary = MaterialTheme.colorScheme.primary
    val uri = saved?.let { Uri.parse(it.uri) }
    val color = if (file.isNew && saved == null) primary else MaterialTheme.colorScheme.onSurfaceVariant
    val open = { if (uri != null) actions.openFile(uri, file.contentType) else fetch() }
    FileRow(FileKind.of(file.name, file.contentType), uri, file.name, listOf(fileSize(file.sizeBytes), file.from.ifEmpty { null }?.let { "de $it" }, note).filterNotNull().joinToString(" · "), color, open.takeIf { transfer == null }) {
        when {
            transfer != null -> Waiting(transfer)
            uri != null -> RowAction(Icons.Share, "Partilhar") { actions.shareFile(uri, file.contentType) }
            else -> RowAction(Icons.Down, "Guardar", primary, fetch)
        }
    }
}

@Composable
private fun Waiting(transfer: Transfer) {
    val size = Modifier.padding(14.dp).size(20.dp)
    if (transfer.stage == Stage.MOVING) CircularProgressIndicator({ transfer.fraction }, size, strokeWidth = 2.dp)
    else CircularProgressIndicator(size, strokeWidth = 2.dp)
}

@Composable
fun TransferRow(transfer: Transfer, cancel: () -> Unit, retry: () -> Unit) {
    val failed = transfer.stage == Stage.FAILED
    val detail = when (transfer.stage) {
        Stage.QUEUED -> if (transfer.sending) "Na fila para enviar" else "Na fila para guardar"
        Stage.PREPARING -> "A preparar…"
        Stage.MOVING -> progressText(transfer)
        Stage.FAILED -> transfer.error
    }
    val color = if (failed) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant
    FileRow(transfer.kind, transfer.source, transfer.name, detail, color, below = {
        if (transfer.stage == Stage.MOVING) {
            val shown by animateFloatAsState(transfer.fraction, label = "avanço")
            LinearProgressIndicator({ shown }, Modifier.fillMaxWidth().padding(end = 6.dp))
        } else if (transfer.stage == Stage.PREPARING) LinearProgressIndicator(Modifier.fillMaxWidth().padding(end = 6.dp))
    }) {
        if (failed) RowAction(Icons.Refresh, "Tentar de novo", MaterialTheme.colorScheme.primary, retry)
        RowAction(Icons.Close, if (failed) "Tirar da lista" else "Cancelar", onClick = cancel)
    }
}

private fun progressText(transfer: Transfer): String = listOfNotNull(
    (if (transfer.sending) "A enviar" else "A guardar") + " ${(transfer.fraction * 100).toInt()}% de ${fileSize(transfer.size)}",
    transfer.speed.takeIf { it > 0 }?.let { "${fileSize(it)}/s" },
    transfer.secondsLeft?.let { if (it < 60) "faltam ${it + 1} s" else "faltam ${it / 60 + 1} min" },
).joinToString(" · ")

@Composable
fun HistoryRow(record: TransferRecord, actions: NodeActions) {
    val uri = record.uri.takeIf { it.isNotEmpty() }?.let(Uri::parse)
    val now = System.currentTimeMillis()
    val time = if (now - record.time < DateUtils.MINUTE_IN_MILLIS) "agora mesmo" else DateUtils.getRelativeTimeSpanString(record.time, now, DateUtils.MINUTE_IN_MILLIS)
    val peer = record.peer.ifEmpty { null }?.let { if (record.sending) " a $it" else " de $it" }.orEmpty()
    val detail = "${if (record.sending) "Enviado" else "Recebido"}$peer · ${fileSize(record.size)} · $time"
    FileRow(record.kind, uri, record.name, detail, onClick = uri?.let { { actions.openFile(it, record.type) } }) {
        if (uri != null) RowAction(Icons.Share, "Partilhar") { actions.shareFile(uri, record.type) }
        else Icon(Icons.Check, "Enviado", Modifier.padding(14.dp).size(20.dp), MaterialTheme.colorScheme.primary)
    }
}

/** Ao contrário de dataText, distingue ficheiros mais pequenos do que 1 MB. */
private fun fileSize(bytes: Long): String = when {
    bytes < 1_000 -> "$bytes B"
    bytes < 1_000_000 -> "${bytes / 1_000} KB"
    else -> String.format(Locale.getDefault(), "%.1f MB", bytes / 1_000_000.0)
}
