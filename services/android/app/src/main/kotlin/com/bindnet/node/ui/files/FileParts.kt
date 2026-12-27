package com.bindnet.node.ui.files

import android.graphics.Bitmap
import android.net.Uri
import android.os.Build
import android.util.Size
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.toggleable
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.bindnet.node.core.files.FileKind
import com.bindnet.node.files.FilesState
import com.bindnet.node.ui.design.IconTile
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** Miniatura das imagens e vídeos que estão no celular; o ícone do tipo nos outros. */
@Composable
fun FileThumb(kind: FileKind, uri: Uri?) {
    val resolver = LocalContext.current.contentResolver
    val visual = kind == FileKind.IMAGE || kind == FileKind.VIDEO
    val picture by produceState<Bitmap?>(null, uri) {
        if (uri != null && visual && Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            value = withContext(Dispatchers.IO) { runCatching { resolver.loadThumbnail(uri, Size(160, 160), null) }.getOrNull() }
        }
    }
    picture?.let { Image(it.asImageBitmap(), null, Modifier.size(44.dp).clip(MaterialTheme.shapes.medium), contentScale = ContentScale.Crop) }
        ?: IconTile(kind.icon, kind.tint())
}

private val FileKind.icon: ImageVector
    get() = when (this) {
        FileKind.IMAGE -> Icons.Image
        FileKind.VIDEO -> Icons.Video
        FileKind.AUDIO -> Icons.Music
        FileKind.ARCHIVE -> Icons.Archive
        FileKind.DOCUMENT -> Icons.Document
        FileKind.OTHER -> Icons.File
    }

/** Uma cor por tipo, para distinguir a lista de relance. */
@Composable
private fun FileKind.tint(): Color = when (this) {
    FileKind.IMAGE -> Color(0xFF3E9BD6)
    FileKind.VIDEO -> Color(0xFFB56CE0)
    FileKind.AUDIO -> Color(0xFFE0718B)
    FileKind.ARCHIVE -> Color(0xFFD99A2B)
    FileKind.DOCUMENT, FileKind.OTHER -> MaterialTheme.colorScheme.primary
}

@Composable
fun FileSwitch(title: String, note: String, on: Boolean, change: (Boolean) -> Unit) = Row(
    Modifier.fillMaxWidth().clip(MaterialTheme.shapes.medium).toggleable(on, role = Role.Switch, onValueChange = change).padding(horizontal = 4.dp, vertical = 6.dp),
    Arrangement.spacedBy(12.dp), Alignment.CenterVertically,
) {
    Column(Modifier.weight(1f)) {
        Text(title, style = MaterialTheme.typography.titleMedium)
        Text(note, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
    Switch(on, null)
}

@Composable
fun FileSearch(text: String, change: (String) -> Unit) = OutlinedTextField(
    text, change, Modifier.fillMaxWidth(),
    placeholder = { Text("Procurar ficheiro") },
    leadingIcon = { Icon(Icons.Search, null, Modifier.size(20.dp)) },
    trailingIcon = { if (text.isNotEmpty()) IconButton({ change("") }) { Icon(Icons.Close, "Limpar", Modifier.size(18.dp)) } },
    singleLine = true, shape = MaterialTheme.shapes.medium,
)

@Composable
fun EmptyState(icon: ImageVector, title: String, note: String) =
    Column(Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 28.dp), Arrangement.spacedBy(8.dp), Alignment.CenterHorizontally) {
        IconTile(icon, MaterialTheme.colorScheme.onSurfaceVariant)
        Text(title, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
        if (note.isNotEmpty()) Text(note, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center)
    }

/** Atalho no Início. */
@Composable
fun FilesShortcut(state: FilesState, open: () -> Unit) = Panel(onClick = open) {
    val moving = state.transfers.count { it.running }
    val text = when {
        moving == 1 -> "1 transferência em curso."
        moving > 1 -> "$moving transferências em curso."
        state.fresh == 1 -> "1 ficheiro novo do computador."
        state.fresh > 1 -> "${state.fresh} ficheiros novos do computador."
        else -> "Enviar ao computador ou receber dele."
    }
    PanelHeader(Icons.File, "Ficheiros", text) { Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
}
