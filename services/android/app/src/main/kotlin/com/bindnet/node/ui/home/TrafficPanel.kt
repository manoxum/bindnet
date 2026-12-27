package com.bindnet.node.ui.home

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.vpn.Connection
import kotlinx.coroutines.delay

private const val SAMPLES = 40

private data class Speed(val down: Long = 0, val up: Long = 0, val total: Long = 0, val history: List<Long> = List(SAMPLES) { 0L })

/** Tráfego com o computador: velocidade, total e os últimos 40 segundos. */
@Composable
fun TrafficPanel(connection: Connection) {
    val traffic = connection.traffic ?: return
    var speed by remember(traffic) { mutableStateOf(Speed()) }
    var minutes by remember { mutableStateOf(0L) }
    LaunchedEffect(traffic) {
        var received = traffic.received.get()
        var sent = traffic.sent.get()
        while (true) {
            delay(1000)
            val nowReceived = traffic.received.get()
            val nowSent = traffic.sent.get()
            val down = nowReceived - received
            speed = Speed(down, nowSent - sent, nowReceived + nowSent, speed.history.drop(1) + down)
            received = nowReceived
            sent = nowSent
            minutes = (System.currentTimeMillis() - connection.since) / 60_000
        }
    }
    Panel {
        Row(Modifier.fillMaxWidth(), Arrangement.SpaceBetween) {
            Rate(Icons.Down, "A receber", speed.down)
            Rate(Icons.Up, "A enviar", speed.up)
            Column(horizontalAlignment = Alignment.End) {
                Text("Total", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Text(bytes(speed.total), style = MaterialTheme.typography.titleMedium)
            }
        }
        Sparkline(speed.history, MaterialTheme.colorScheme.primary)
        Text("Ligado há ${duration(minutes)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
private fun Rate(icon: ImageVector, label: String, value: Long) = Column {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        Icon(icon, null, Modifier.size(13.dp), MaterialTheme.colorScheme.primary)
        Text(label, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
    Text("${bytes(value)}/s", style = MaterialTheme.typography.titleMedium)
}

@Composable
private fun Sparkline(values: List<Long>, color: Color) = Canvas(Modifier.fillMaxWidth().height(44.dp)) {
    val top = values.max().coerceAtLeast(4096).toFloat()
    val step = size.width / (values.size - 1)
    val line = Path()
    values.forEachIndexed { index, value ->
        val x = index * step
        val y = size.height - 2.dp.toPx() - (size.height - 4.dp.toPx()) * (value / top)
        if (index == 0) line.moveTo(x, y) else line.lineTo(x, y)
    }
    val area = Path().apply {
        addPath(line)
        lineTo(size.width, size.height)
        lineTo(0f, size.height)
        close()
    }
    drawPath(area, Brush.verticalGradient(listOf(color.copy(alpha = 0.28f), Color.Transparent)))
    drawPath(line, color, style = Stroke(2.dp.toPx(), cap = StrokeCap.Round))
}

private fun duration(minutes: Long): String = when {
    minutes < 1 -> "menos de um minuto"
    minutes < 60 -> "$minutes min"
    else -> "${minutes / 60} h ${minutes % 60} min"
}

private fun bytes(value: Long): String = when {
    value < 1024 -> "$value B"
    value < 1024 * 1024 -> "${value / 1024} KB"
    value < 1024L * 1024 * 1024 -> "%.1f MB".format(value / 1048576.0)
    else -> "%.2f GB".format(value / 1073741824.0)
}
