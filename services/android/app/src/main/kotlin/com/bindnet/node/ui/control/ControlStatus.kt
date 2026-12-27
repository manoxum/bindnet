package com.bindnet.node.ui.control

import android.Manifest
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.bindnet.node.control.bluetoothAllowed
import com.bindnet.node.core.control.link.LinkInfo
import com.bindnet.node.core.control.link.Medium
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Pill
import com.bindnet.node.ui.design.SecondaryButton
import com.bindnet.node.ui.files.EmptyState
import kotlin.math.roundToInt

/** Sem autorização o Bluetooth fica de fora; os outros canais funcionam na mesma. */
@Composable
internal fun AskBluetooth() {
    val context = LocalContext.current
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) {}
    LaunchedEffect(Unit) {
        if (!bluetoothAllowed(context)) ask.launch(Manifest.permission.BLUETOOTH_CONNECT)
    }
}

/** Canal em uso e o tempo de ida e volta. */
@Composable
fun LinkPill(link: LinkInfo?) {
    if (link == null) return Pill("Sem ligação", Icons.Alert, MaterialTheme.colorScheme.error)
    val (name, icon) = when (link.medium) {
        Medium.USB -> "USB" to Icons.Unplug
        Medium.BLUETOOTH -> "Bluetooth" to Icons.Wifi
        Medium.NETWORK -> link.host to Icons.Wifi
    }
    val time = link.millis?.let { if (it < 10) "%.1f ms".format(it) else "${it.roundToInt()} ms" } ?: "…"
    Pill("$name · $time", icon, MaterialTheme.colorScheme.primary)
}

@Composable
internal fun Over(leave: () -> Unit) {
    BackHandler(onBack = leave)
    Column(Modifier.fillMaxSize().safeDrawingPadding().padding(16.dp), Arrangement.Center) {
        EmptyState(Icons.Mouse, "O acordo de controle acabou", "Faça um novo pedido em «Controlar».")
        SecondaryButton("Voltar", onClick = leave)
    }
}
