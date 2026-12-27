package com.bindnet.node.ui.portal

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.bindnet.node.core.portal.PortalMessage
import com.bindnet.node.core.portal.PortalMovement
import com.bindnet.node.core.portal.markRead
import com.bindnet.node.model.markRead
import com.bindnet.node.state.markRead
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

/** Avisos do dono do hotspot, até a pessoa tocar em «Ok». */
@Composable
fun PortalMessages(messages: List<PortalMessage>, busy: Boolean, markRead: (String) -> Unit) = messages.forEach { message ->
    val tint = if (message.urgent) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary
    Panel {
        PanelHeader(if (message.urgent) Icons.Alert else Icons.Bell, message.title.ifEmpty { "Aviso" }, message.body, tint) {
            TextButton({ markRead(message.id) }, enabled = !busy) { Text("Ok") }
        }
    }
}

/** No início: o hotspot cortou a internet a este celular. */
@Composable
fun BlockedPanel(open: () -> Unit) = Panel(onClick = open) {
    PanelHeader(Icons.Wifi, "Internet do hotspot em pausa", "Veja o saldo e resgate um voucher.", MaterialTheme.colorScheme.error) {
        Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
fun MovementsPanel(history: List<PortalMovement>) {
    if (history.isEmpty()) return
    Panel {
        Text("Movimentos", style = MaterialTheme.typography.titleMedium)
        history.forEach { movement ->
            val credit = !movement.entryType.startsWith("session")
            Row(Modifier.fillMaxWidth(), Arrangement.SpaceBetween, Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(movementText(movement.entryType), style = MaterialTheme.typography.bodyLarge)
                    Text(moment(movement.createdAt), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                Text(
                    (if (credit) "+" else "−") + dataText(kotlin.math.abs(movement.amountBytes)),
                    style = MaterialTheme.typography.titleSmall,
                    color = if (credit) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

private fun movementText(type: String) = when (type) {
    "voucher_redemption" -> "Voucher resgatado"
    "manual_recharge" -> "Recarga do dono"
    "auto_recharge" -> "Recarga automática"
    "session_active" -> "Ligação em curso"
    else -> "Consumo"
}

private fun moment(value: String): String = runCatching {
    OffsetDateTime.parse(value).atZoneSameInstant(ZoneId.systemDefault()).format(DateTimeFormatter.ofLocalizedDateTime(FormatStyle.SHORT))
}.getOrDefault(value)

/** Valor e unidade, na mesma escala (GB de 1024³) do portal web. */
fun dataSize(bytes: Long): Pair<String, String> {
    val gigabytes = bytes / (1024.0 * 1024 * 1024)
    return if (gigabytes >= 1 || bytes == 0L) "%.2f".format(Locale.getDefault(), gigabytes) to "GB"
    else "%.0f".format(Locale.getDefault(), bytes / (1024.0 * 1024)) to "MB"
}

fun dataText(bytes: Long): String = dataSize(bytes).let { (value, unit) -> "$value $unit" }
