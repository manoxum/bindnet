package com.bindnet.node

import android.Manifest
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.viewModels
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.bindnet.node.certificate.installByHand
import com.bindnet.node.certificate.installCertificate
import com.bindnet.node.core.portal.PortalCode
import com.bindnet.node.model.NodeViewModel
import com.bindnet.node.model.follow
import com.bindnet.node.model.openInvite
import com.bindnet.node.model.redeem
import com.bindnet.node.model.sendFiles
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.NodeScreen
import com.bindnet.node.ui.SplashScreen
import com.bindnet.node.ui.design.BindnetTheme
import com.bindnet.node.vpn.BindnetVpnService
import com.journeyapps.barcodescanner.ScanContract
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    private val model: NodeViewModel by viewModels()
    private val services = ServiceOpener(this, ::open, ::requestConnect)

    private val scanner = registerForActivityResult(ScanContract()) { result -> result.contents?.let(model::openInvite) }

    private val voucherScanner = registerForActivityResult(ScanContract()) { result ->
        when (val code = result.contents?.let(PortalCode::parse)) {
            is PortalCode.DropBox -> open(Intent(Intent.ACTION_VIEW, Uri.parse(code.url)))
            else -> result.contents?.let(model::redeem)
        }
    }

    private val picker = registerForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { model.sendFiles(it) }

    private val mediaPicker = registerForActivityResult(ActivityResultContracts.PickMultipleVisualMedia(MAX_MEDIA)) { model.sendFiles(it) }

    private val vpnPermission = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        if (result.resultCode == Activity.RESULT_OK) BindnetVpnService.start(this)
        else model.say("Sem a permissão de VPN os nomes do computador não resolvem neste celular.")
    }

    // A VPN funciona sem notificações; o pedido só a torna visível na barra.
    private val notifications = registerForActivityResult(ActivityResultContracts.RequestPermission()) { connect() }

    // Pedida logo ao abrir: um celular por emparelhar também recebe pedidos.
    private val firstNotifications = registerForActivityResult(ActivityResultContracts.RequestPermission()) {}

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val actions = NodeActions(
            scanQr = { scanner.scan("Aponte para o QR em Bindnets → Parear celular") },
            scanVoucher = { voucherScanner.scan("Aponte para o QR do voucher") },
            connect = ::requestConnect,
            disconnect = { BindnetVpnService.stop(this) },
            installCertificate = { installCertificate(model, ::open) },
            installByHand = { installByHand(model, ::open) },
            openService = services::open,
            openPrivateDns = { open(Intent(Settings.ACTION_WIRELESS_SETTINGS)) },
            pickFiles = { picker.launch(arrayOf("*/*")) },
            pickMedia = { mediaPicker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo)) },
            shareFile = { uri, type -> open(shareChooser(uri, type)) },
            openFile = { uri, type -> open(Intent(Intent.ACTION_VIEW).setDataAndType(uri, type).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)) },
        )
        if (savedInstanceState == null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            firstNotifications.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
        var ready by mutableStateOf(false)
        setContent { BindnetTheme { if (ready) NodeScreen(model, actions) else SplashScreen() } }
        lifecycleScope.launch {
            // Abrir o Keystore e decifrar o estado demora: nunca na thread principal.
            withContext(Dispatchers.IO) { (application as BindnetApp).node }
            ready = true
            if (savedInstanceState == null) openLink(model, intent)
            launch {
                BindnetVpnService.connection.collect { services.connection(it.running) }
            }
            repeatOnLifecycle(Lifecycle.State.STARTED) { model.follow() }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        openLink(model, intent)
    }

    private fun requestConnect() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) notifications.launch(Manifest.permission.POST_NOTIFICATIONS)
        else connect()
    }

    private fun connect() {
        lifecycleScope.launch(Dispatchers.IO) { model.node.setWanted(true) }
        val consent = VpnService.prepare(this)
        if (consent == null) BindnetVpnService.start(this) else vpnPermission.launch(consent)
    }

    private fun open(intent: Intent) {
        try {
            startActivity(intent)
        } catch (_: ActivityNotFoundException) {
            model.say("Este celular não tem um ecrã para abrir isto.")
        }
    }

    companion object {
        const val SHOW_FILES = "com.bindnet.node.SHOW_FILES"
        private const val MAX_MEDIA = 50
    }
}
