package com.bindnet.node.ui

import android.net.Uri
import androidx.compose.ui.graphics.vector.ImageVector
import com.bindnet.node.ui.design.Icons

/** O que os ecrãs pedem à atividade (permissões e ecrãs do sistema). */
class NodeActions(
    val scanQr: () -> Unit,
    val scanVoucher: () -> Unit,
    val connect: () -> Unit,
    val disconnect: () -> Unit,
    val installCertificate: () -> Unit,
    val installByHand: () -> Unit,
    val openService: (String) -> Unit,
    val openPrivateDns: () -> Unit,
    val pickFiles: () -> Unit,
    val pickMedia: () -> Unit,
    val openFile: (Uri, String) -> Unit,
    val shareFile: (Uri, String) -> Unit,
)

enum class Tab(val label: String, val icon: ImageVector, val inBar: Boolean = true) {
    HOME("Início", Icons.Home),
    SERVICES("Serviços", Icons.Services),
    VPN("VPN", Icons.Shield),
    PORTAL("Wi-Fi", Icons.Wifi),
    COMPUTER("PC", Icons.Computer),

    /** Abre-se do Início: a barra só tem lugar para cinco. */
    FILES("Ficheiros", Icons.File, inBar = false),
    CONTROL("Controlar", Icons.Mouse, inBar = false),
    DISPLAY("Ecrã externo", Icons.Monitor, inBar = false),
}
