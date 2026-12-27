package com.bindnet.node.ui.control

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import com.bindnet.node.control.PointerSpeed

/** Mais lento ou mais rápido o ponteiro deste computador. */
@Composable
fun PointerSpeedRow(speed: PointerSpeed) = Row(Modifier.fillMaxWidth(), Arrangement.SpaceBetween, Alignment.CenterVertically) {
    Text("Velocidade do ponteiro", style = MaterialTheme.typography.bodyMedium)
    Row(verticalAlignment = Alignment.CenterVertically) {
        TextButton({ speed.change(-1) }, Modifier.semantics { contentDescription = "Ponteiro mais lento" }) { Text("−") }
        Text("${speed.percent} %", style = MaterialTheme.typography.titleMedium)
        TextButton({ speed.change(1) }, Modifier.semantics { contentDescription = "Ponteiro mais rápido" }) { Text("+") }
    }
}
